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
		if _, present := annotations["openWorldHint"]; present {
			t.Errorf("%s: openWorldHint must remain omitted", tool["name"])
		}
		if annotations["readOnlyHint"] != true {
			t.Errorf("%s: readOnlyHint=%v, want true for every tool", tool["name"], annotations["readOnlyHint"])
		}
		if _, present := annotations["destructiveHint"]; present {
			t.Errorf("%s: destructiveHint must be omitted", tool["name"])
		}
	}
}
