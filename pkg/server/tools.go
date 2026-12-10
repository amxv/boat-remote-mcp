package server

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Three fixed operations only. Never expose an arbitrary Boat API proxy.
func makeServer(boat *boatClient) *mcp.Server {
	// These tools are fixed. Do not let the SDK advertise list changes
	// and hold open idle subscription requests on the stateless endpoint.
	s := mcp.NewServer(&mcp.Implementation{Name: "boat-remote-mcp", Version: "1.0.0"}, &mcp.ServerOptions{
		Capabilities: &mcp.ServerCapabilities{
			Logging: &mcp.LoggingCapabilities{},
			Tools:   &mcp.ToolCapabilities{},
		},
	})
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_machines",
		Description: "List existing Boat VMs, including stopped ones. Returns names, machine IDs, states, sizes, deadlines and snapshot availability. Never creates a machine.",
		Annotations: toolAnnotations(),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, machineList, error) {
		result, err := boat.list(ctx)
		return nil, result, err
	})
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_machine",
		Description: "Inspect an existing Boat VM, including hardware, health, auto-stop deadline, persistent snapshot and lifetime usage/cost. Use to check completion after stop/resume.",
		Annotations: toolAnnotations(),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input machineInput) (*mcp.CallToolResult, machineDetails, error) {
		if err := validateMachineID(input.MachineID); err != nil {
			return nil, machineDetails{}, err
		}
		result, err := boat.get(ctx, input.MachineID)
		return nil, result, err
	})
	mcp.AddTool(s, &mcp.Tool{
		Name:        "control_machine",
		Description: "Stop or resume ONE existing Boat VM. Stop saves filesystem, resume preserves existing machine size and auto-stop configuration. No force-stop, resize, create, fork, delete, TTL or environment options. Choose action 'stop' or 'resume' only; then call get_machine to confirm completion.",
		Annotations: toolAnnotations(),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input controlInput) (*mcp.CallToolResult, controlOutput, error) {
		if err := validateMachineID(input.MachineID); err != nil {
			return nil, controlOutput{}, err
		}
		if input.Action != "stop" && input.Action != "resume" {
			return nil, controlOutput{}, fmt.Errorf("action must be exactly 'stop' or 'resume'")
		}
		result, err := boat.control(ctx, input.MachineID, input.Action)
		return nil, result, err
	})
	return s
}

// toolAnnotations marks a tool read-only, non-destructive and closed-world.
// MCP treats an omitted destructiveHint or openWorldHint as true, so both are
// set to false explicitly. The hints are client discovery metadata, not
// permissions.
func toolAnnotations() *mcp.ToolAnnotations {
	destructive, openWorld := false, false
	return &mcp.ToolAnnotations{ReadOnlyHint: true, DestructiveHint: &destructive, OpenWorldHint: &openWorld}
}
