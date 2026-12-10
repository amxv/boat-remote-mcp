package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
)

func rpc(t *testing.T, handler http.Handler, body string) map[string]any {
	t.Helper()
	req := authorized(httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Mcp-Protocol-Version", "2025-11-25")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("MCP HTTP status %d: %s", w.Code, w.Body.String())
	}
	var reply map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &reply); err != nil {
		t.Fatalf("invalid JSON-RPC response: %v", err)
	}
	return reply
}

func toolCall(t *testing.T, handler http.Handler, name, args string) map[string]any {
	t.Helper()
	body := `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"` + name + `","arguments":` + args + `}}`
	reply := rpc(t, handler, body)
	output, ok := reply["result"].(map[string]any)
	if !ok {
		t.Fatalf("missing tool result: %#v", reply)
	}
	return output
}

func fakeBoat(t *testing.T, serve http.HandlerFunc) (http.Handler, *httptest.Server) {
	t.Helper()
	testIssuer(t)
	upstream := httptest.NewServer(serve)
	boat := newBoatClient(upstream.URL+"/api/v1", "boat-secret-for-tests", upstream.Client())
	return handlerWithClient(boat), upstream
}

func TestHandlerFailsClosed(t *testing.T) {
	t.Setenv("KEYMASTER_ISSUER", "")
	t.Setenv("MCP_RESOURCE_URL", testResource)
	t.Setenv("KEYMASTER_OWNER_SUBJECT", "owner")
	t.Setenv("BOAT_API_KEY", "anything")
	w := httptest.NewRecorder()
	Handler().ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/mcp", nil))
	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("missing keymaster configuration: %d", w.Code)
	}
	testIssuer(t)
	t.Setenv("BOAT_API_KEY", "")
	w = httptest.NewRecorder()
	Handler().ServeHTTP(w, authorized(httptest.NewRequest(http.MethodPost, "/mcp", nil)))
	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("missing Boat key: %d", w.Code)
	}
}

func TestMCPAuthentication(t *testing.T) {
	handler, upstream := fakeBoat(t, func(w http.ResponseWriter, r *http.Request) { t.Fatal("Unauthorized request reached Boat") })
	defer upstream.Close()
	for endpoint, token := range map[string]string{"/mcp": "", "/mcp?key=private-mcp-key": "", "/mcp?x=1": "wrong", "/mcp?y=1": currentIssuer.Token(map[string]any{"aud": "https://other.example.com/mcp"})} {
		req := httptest.NewRequest(http.MethodPost, endpoint, nil)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized || !strings.Contains(w.Header().Get("WWW-Authenticate"), `resource_metadata="https://mcp.example.com/.well-known/oauth-protected-resource/mcp"`) {
			t.Errorf("%s: got %d %v, want a 401 challenge", endpoint, w.Code, w.Header())
		}
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Error("missing no-store")
		}
	}
	for _, path := range []string{"/.well-known/oauth-protected-resource/mcp", "/api/mcp?keymaster=metadata"} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"resource":"https://mcp.example.com/mcp"`) {
			t.Errorf("metadata %s: %d %s", path, w.Code, w.Body.String())
		}
	}
}

func TestMCPHandshakeAndThreeTools(t *testing.T) {
	handler, upstream := fakeBoat(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("unexpected Boat API call: %s %s", r.Method, r.URL.Path)
	})
	defer upstream.Close()
	initialized := rpc(t, handler, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"test","version":"1"}}}`)
	if !strings.Contains(toJSON(initialized), "boat-remote-mcp") {
		t.Fatalf("wrong server name: %#v", initialized)
	}
	listed := rpc(t, handler, `{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`)
	var names []string
	tools := listed["result"].(map[string]any)["tools"].([]any)
	for _, v := range tools {
		names = append(names, v.(map[string]any)["name"].(string))
	}
	sort.Strings(names)
	if strings.Join(names, ",") != "control_machine,get_machine,list_machines" {
		t.Fatalf("unexpected tool surface: %v", names)
	}
}

func TestBoatOperationsAndUsage(t *testing.T) {
	id := "bx_23456789"
	calls := []string{}
	handler, upstream := fakeBoat(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer boat-secret-for-tests" {
			t.Errorf("missing Boat bearer")
		}
		calls = append(calls, r.Method+" "+r.URL.RequestURI())
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == "GET" && r.URL.Path == "/api/v1/sandboxes":
			io.WriteString(w, `{"ok":true,"sandboxes":[{"id":"bx_23456789","name":"example-machine","state":"archived","type":"small","vcpu":2,"memoryGB":4,"snapshotAvailable":true,"archiveAfter":null,"desktopUrl":"https://private.example/?token=SECRET"}],"pageInfo":{"nextCursor":null}}`)
		case r.Method == "GET" && r.URL.Path == "/api/v1/sandboxes/"+id:
			io.WriteString(w, `{"ok":true,"sandbox":{"id":"bx_23456789","name":"example-machine","state":"archived","type":"small","vcpu":2,"memoryGB":4,"snapshotAvailable":true,"stoppedAt":"2026-11-11T01:00:00Z","desktopUrl":"https://private.example/?token=SECRET"}}`)
		case r.Method == "GET" && r.URL.Path == "/api/v1/sandboxes/"+id+"/usage":
			io.WriteString(w, `{"ok":true,"since":"2026-11-11T00:00:00Z","until":"2026-11-11T01:00:00Z","seconds":1800,"dollars":0.018,"billingMultiplier":0.5,"secondsPerDollar":100000,"running":false}`)
		case r.Method == "POST" && r.URL.Path == "/api/v1/sandboxes/"+id+"/stop":
			if r.Body == nil { /* Accept no body for ordinary stop. */
			}
			io.WriteString(w, `{"ok":true,"id":"bx_23456789","status":"stopping","operation":{"status":"pending"},"sandbox":{"state":"archiving"}}`)
		case r.Method == "POST" && r.URL.Path == "/api/v1/sandboxes/"+id+"/resume":
			b, _ := io.ReadAll(r.Body)
			if string(b) != "{}" {
				t.Errorf("resume must preserve options, got %q", b)
			}
			w.WriteHeader(http.StatusAccepted)
			io.WriteString(w, `{"ok":true,"id":"bx_23456789","status":"resuming","sandbox":{"state":"provisioning"}}`)
		default:
			t.Errorf("unexpected Boat call: %s %s", r.Method, r.URL)
			http.Error(w, "unexpected", 500)
		}
	})
	defer upstream.Close()

	result := toolCall(t, handler, "list_machines", `{}`)
	if strings.Contains(toJSON(result), "SECRET") {
		t.Fatal("leaked provider desktop token")
	}
	structured := result["structuredContent"].(map[string]any)
	if structured["count"] != float64(1) {
		t.Fatalf("list result: %#v", result)
	}
	machines := structured["machines"].([]any)
	if machines[0].(map[string]any)["name"] != "example-machine" {
		t.Fatalf("list mismatch: %#v", result)
	}

	result = toolCall(t, handler, "get_machine", `{"machine_id":"bx_23456789"}`)
	if strings.Contains(toJSON(result), "SECRET") {
		t.Fatal("leaked desktop token")
	}
	structured = result["structuredContent"].(map[string]any)
	u := structured["lifetime_usage"].(map[string]any)
	if u["billable_default_equivalent_hours"] != 0.5 || u["cost_usd"] != 0.018 || u["current_hourly_list_rate_usd"] != 0.018 {
		t.Fatalf("incorrect usage metrics: %#v", u)
	}
	for _, action := range []string{"stop", "resume"} {
		result = toolCall(t, handler, "control_machine", `{"machine_id":"bx_23456789","action":"`+action+`"}`)
		structured = result["structuredContent"].(map[string]any)
		if structured["action"] != action {
			t.Fatalf("%s result: %#v", action, structured)
		}
	}
	if len(calls) != 5 {
		t.Fatalf("wrong Boat API call count %v", calls)
	}
}

func TestPaginationValidationAndReadOnlyScope(t *testing.T) {
	calls := 0
	handler, upstream := fakeBoat(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Query().Get("cursor") == "" {
			io.WriteString(w, `{"sandboxes":[{"id":"bx_23456789","name":"first"}],"pageInfo":{"nextCursor":"next page"}}`)
		} else if r.URL.Query().Get("cursor") == "next page" {
			io.WriteString(w, `{"sandboxes":[{"id":"bx_23456789","name":"duplicate"},{"id":"bx_2345678a","name":"second"}],"pageInfo":{}}`)
		} else {
			t.Error("bad pagination cursor")
		}
	})
	defer upstream.Close()
	result := toolCall(t, handler, "list_machines", `{}`)
	if result["structuredContent"].(map[string]any)["count"] != float64(2) {
		t.Fatalf("pagination failed: %v", result)
	}
	if calls != 2 {
		t.Fatalf("expected 2 pages, got %d", calls)
	}
	for _, args := range []string{
		`{"machine_id":"../whatever","action":"stop"}`,
		`{"machine_id":"bx_23456789","action":"delete"}`,
		`{"machine_id":"bx_23456789","action":"resize"}`,
		`{"machine_id":"bx_23456789","action":"force-stop"}`,
	} {
		_ = toolCall(t, handler, "control_machine", args)
	}
	if calls != 2 {
		t.Fatalf("invalid commands reached Boat: calls=%d", calls)
	}
}

func TestUpstreamErrorsAreRedacted(t *testing.T) {
	handler, upstream := fakeBoat(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		io.WriteString(w, `{"error":"api_key_action_forbidden","message":"Bearer boat-secret-for-tests"}`)
	})
	defer upstream.Close()
	result := toolCall(t, handler, "control_machine", `{"machine_id":"bx_23456789","action":"resume"}`)
	output := toJSON(result)
	if !strings.Contains(output, "403") || strings.Contains(output, "boat-secret-for-tests") {
		t.Fatalf("unexpected provider error handling: %s", output)
	}
}

func toJSON(v any) string { b, _ := json.Marshal(v); return string(b) }
