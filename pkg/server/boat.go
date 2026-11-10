package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const boatBaseURL = "https://boat.dev/api/v1"
const maxAPIResponseBytes = 4 << 20

var machineIDPattern = regexp.MustCompile("^bx_[23456789abcdefghjkmnpqrstuvwxyz]{8}$")

type machineInput struct {
	MachineID string `json:"machine_id" jsonschema:"Existing Boat machine identifier, e.g. bx_23456789"`
}
type controlInput struct {
	MachineID string `json:"machine_id" jsonschema:"Existing Boat machine identifier, e.g. bx_23456789"`
	Action    string `json:"action" jsonschema:"Exactly stop or resume; no other operations supported"`
}

type machine struct {
	ID                  string `json:"id"`
	Name                string `json:"name"`
	State               string `json:"state"`
	Type                string `json:"type,omitempty"`
	VCPU                int    `json:"vcpu,omitempty"`
	MemoryGB            int    `json:"memory_gb,omitempty"`
	ArchiveAfter        string `json:"auto_stop_at,omitempty"`
	TTLSeconds          *int   `json:"auto_stop_ttl_seconds,omitempty"`
	SnapshotAvailable   bool   `json:"snapshot_available"`
	SnapshotCompletedAt string `json:"snapshot_completed_at,omitempty"`
	StoppedAt           string `json:"stopped_at,omitempty"`
	DataExpiredAt       string `json:"data_expired_at,omitempty"`
	Health              string `json:"health,omitempty"`
	HealthReason        string `json:"health_reason,omitempty"`
	Error               string `json:"error,omitempty"`
	CreatedAt           string `json:"created_at,omitempty"`
	Stop                *struct {
		Status string `json:"status"`
	} `json:"stop,omitempty"`
}

// Only publish safe, relevant fields from Boat responses. Desktop URLs and
// embedded tokens are intentionally not forwarded.
type boatMachine struct {
	ID                  string `json:"id"`
	Name                string `json:"name"`
	State               string `json:"state"`
	Type                string `json:"type"`
	VCPU                int    `json:"vcpu"`
	MemoryGB            int    `json:"memoryGB"`
	ArchiveAfter        string `json:"archiveAfter"`
	TTLSeconds          *int   `json:"ttlSeconds"`
	SnapshotAvailable   bool   `json:"snapshotAvailable"`
	SnapshotCompletedAt string `json:"snapshotCompletedAt"`
	StoppedAt           string `json:"stoppedAt"`
	DataExpiredAt       string `json:"dataExpiredAt"`
	Health              string `json:"health"`
	HealthReason        string `json:"healthReason"`
	Error               string `json:"error"`
	CreatedAt           string `json:"createdAt"`
	Stop                *struct {
		Status string `json:"status"`
	} `json:"stop"`
}

func (m boatMachine) public() machine {
	return machine{
		ID: m.ID, Name: m.Name, State: m.State, Type: m.Type, VCPU: m.VCPU,
		MemoryGB: m.MemoryGB, ArchiveAfter: m.ArchiveAfter,
		TTLSeconds: m.TTLSeconds, SnapshotAvailable: m.SnapshotAvailable,
		SnapshotCompletedAt: m.SnapshotCompletedAt, StoppedAt: m.StoppedAt,
		DataExpiredAt: m.DataExpiredAt, Health: m.Health,
		HealthReason: m.HealthReason, Error: m.Error, CreatedAt: m.CreatedAt,
		Stop: m.Stop,
	}
}

type machineList struct {
	Machines []machine `json:"machines"`
	Count    int       `json:"count"`
}

type usage struct {
	Since                    string  `json:"since"`
	Until                    string  `json:"until"`
	BillableEquivalentHours  float64 `json:"billable_default_equivalent_hours"`
	BillableSeconds          float64 `json:"billable_default_equivalent_seconds"`
	CostUSD                  float64 `json:"cost_usd"`
	CurrentSizeMultiplier    float64 `json:"current_size_multiplier"`
	CurrentHourlyListRateUSD float64 `json:"current_hourly_list_rate_usd,omitempty"`
	RunningAtMeasurement     bool    `json:"running_at_measurement"`
}
type machineDetails struct {
	Machine machine `json:"machine"`
	Usage   usage   `json:"lifetime_usage"`
}
type controlOutput struct {
	MachineID    string `json:"machine_id"`
	Action       string `json:"action"`
	Status       string `json:"status"`
	MachineState string `json:"machine_state,omitempty"`
	StopStatus   string `json:"stop_status,omitempty"`
	Confirmation string `json:"confirmation"`
}
type boatClient struct {
	baseURL string
	key     string
	http    *http.Client
}

func newBoatClient(baseURL, key string, httpClient *http.Client) *boatClient {
	return &boatClient{baseURL: strings.TrimSuffix(baseURL, "/"), key: key, http: httpClient}
}
func defaultHTTPClient() *http.Client {
	return &http.Client{Timeout: 15 * time.Second}
}
func validateMachineID(id string) error {
	if !machineIDPattern.MatchString(id) {
		return errors.New("invalid machine_id: expected an existing bx_ machine identifier")
	}
	return nil
}

func (b *boatClient) request(ctx context.Context, method, endpoint string, body any, target any) error {
	if strings.TrimSpace(b.key) == "" {
		return errors.New("Boat API key is not configured")
	}
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode Boat request: %w", err)
		}
		reader = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, b.baseURL+endpoint, reader)
	if err != nil {
		return fmt.Errorf("create Boat request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+b.key)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := b.http.Do(req)
	if err != nil {
		// Do not leak the original request URL or its credentials.
		return errors.New("Boat API request failed")
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxAPIResponseBytes+1))
	if err != nil {
		return errors.New("could not read Boat API response")
	}
	if len(raw) > maxAPIResponseBytes {
		return errors.New("Boat API response exceeded size limit")
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		var failure struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(raw, &failure)
		code := failure.Error
		if code == "" || len(code) > 80 || strings.ContainsAny(code, " \n\r\t/?&#") {
			code = "upstream_error"
		}
		return fmt.Errorf("Boat API returned HTTP %d (%s)", res.StatusCode, code)
	}
	if err := json.Unmarshal(raw, target); err != nil {
		return fmt.Errorf("decode Boat API response: %w", err)
	}
	return nil
}

func (b *boatClient) list(ctx context.Context) (machineList, error) {
	result := machineList{Machines: []machine{}}
	var cursor string
	seen := map[string]struct{}{}
	for page := 0; page < 25; page++ {
		endpoint := "/sandboxes?limit=200"
		if cursor != "" {
			endpoint += "&cursor=" + url.QueryEscape(cursor)
		}
		var payload struct {
			Sandboxes []boatMachine `json:"sandboxes"`
			PageInfo  struct {
				NextCursor string `json:"nextCursor"`
			} `json:"pageInfo"`
		}
		if err := b.request(ctx, http.MethodGet, endpoint, nil, &payload); err != nil {
			return machineList{}, err
		}
		for _, item := range payload.Sandboxes {
			if _, duplicate := seen[item.ID]; !duplicate {
				seen[item.ID] = struct{}{}
				result.Machines = append(result.Machines, item.public())
			}
		}
		if payload.PageInfo.NextCursor == "" {
			result.Count = len(result.Machines)
			return result, nil
		}
		if payload.PageInfo.NextCursor == cursor {
			return machineList{}, errors.New("Boat pagination did not advance")
		}
		cursor = payload.PageInfo.NextCursor
	}
	return machineList{}, errors.New("Boat machine list exceeds maximum pages")
}

func (b *boatClient) get(ctx context.Context, id string) (machineDetails, error) {
	var detail struct {
		Sandbox boatMachine `json:"sandbox"`
	}
	if err := b.request(ctx, http.MethodGet, "/sandboxes/"+id, nil, &detail); err != nil {
		return machineDetails{}, err
	}
	var meter struct {
		Since             string  `json:"since"`
		Until             string  `json:"until"`
		Seconds           float64 `json:"seconds"`
		Dollars           float64 `json:"dollars"`
		BillingMultiplier float64 `json:"billingMultiplier"`
		SecondsPerDollar  float64 `json:"secondsPerDollar"`
		Running           bool    `json:"running"`
	}
	if err := b.request(ctx, http.MethodGet, "/sandboxes/"+id+"/usage", nil, &meter); err != nil {
		return machineDetails{}, err
	}
	result := machineDetails{Machine: detail.Sandbox.public(), Usage: usage{
		Since: meter.Since, Until: meter.Until,
		BillableSeconds: meter.Seconds, BillableEquivalentHours: meter.Seconds / 3600,
		CostUSD: meter.Dollars, CurrentSizeMultiplier: meter.BillingMultiplier,
		RunningAtMeasurement: meter.Running,
	}}
	if meter.SecondsPerDollar > 0 {
		result.Usage.CurrentHourlyListRateUSD = 3600 * meter.BillingMultiplier / meter.SecondsPerDollar
	}
	return result, nil
}

func (b *boatClient) control(ctx context.Context, id, action string) (controlOutput, error) {
	var endpoint string
	var body any
	switch action {
	case "stop":
		endpoint = "/sandboxes/" + id + "/stop"
		// No force field, so a failed snapshot does NOT discard unsaved changes.
	case "resume":
		endpoint = "/sandboxes/" + id + "/resume"
		body = struct{}{} // No type/TTL/environment; preserve existing settings.
	default:
		return controlOutput{}, errors.New("unsupported action")
	}
	var response struct {
		Status  string `json:"status"`
		Sandbox *struct {
			State string `json:"state"`
		} `json:"sandbox"`
		Operation *struct {
			Status string `json:"status"`
		} `json:"operation"`
	}
	if err := b.request(ctx, http.MethodPost, endpoint, body, &response); err != nil {
		return controlOutput{}, err
	}
	result := controlOutput{
		MachineID: id, Action: action, Status: response.Status,
		Confirmation: "Operation accepted by Boat; call get_machine to verify completion.",
	}
	if response.Sandbox != nil {
		result.MachineState = response.Sandbox.State
	}
	if response.Operation != nil {
		result.StopStatus = response.Operation.Status
	}
	return result, nil
}
