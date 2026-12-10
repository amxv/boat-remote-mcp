package server

import (
	"testing"
)

func TestToolAnnotationsMatchCapabilities(t *testing.T) {
	handler, upstream := fakeBoat(t, nil)
	defer upstream.Close()
	listed := rpc(t, handler, `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`)
	tools := listed["result"].(map[string]any)["tools"].([]any)
	if len(tools) != 3 {
		t.Fatalf("expected exactly three tools, got %d", len(tools))
	}
	for _, v := range tools {
		tool := v.(map[string]any)
		annotations := tool["annotations"].(map[string]any)
		if annotations["readOnlyHint"] != true {
			t.Errorf("%s: readOnlyHint=%v, want true for every tool", tool["name"], annotations["readOnlyHint"])
		}
		if annotations["openWorldHint"] != false {
			t.Errorf("%s: openWorldHint=%v, want false", tool["name"], annotations["openWorldHint"])
		}
		if annotations["destructiveHint"] != false {
			t.Errorf("%s: destructiveHint=%v, want false", tool["name"], annotations["destructiveHint"])
		}
	}
}
