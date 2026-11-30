package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"aether/internal/copilot"
	"aether/internal/winsys"
	"aether/ipc"
)

type fakeGUI struct {
	requests []ipc.Request
	down     bool
}

func (g *fakeGUI) send(req ipc.Request) (ipc.Response, error) {
	if g.down {
		return ipc.Response{}, errors.New("aether is not running")
	}
	g.requests = append(g.requests, req)
	switch req.Cmd {
	case "status":
		lm := false
		return ipc.Response{OK: true, Palette: []string{"#000000", "#ff0000"}, Mode: "normal", LightMode: &lm}, nil
	case "list-blueprints":
		return ipc.Response{OK: true, Data: json.RawMessage(`[{"name":"dusk"}]`)}, nil
	case "set-target-group":
		return ipc.Response{OK: true, Data: json.RawMessage(`{"targets":["opencode"]}`)}, nil
	}
	return ipc.Response{OK: true}, nil
}

func newTestMCP(g *fakeGUI) MCPServer {
	return MCPServer{
		Send: g.send,
		Scan: func() []winsys.TargetInfo {
			return []winsys.TargetInfo{{ID: "opencode", Category: "harnesses", Installed: true, Supported: true}}
		},
		Generate: copilot.Generate,
		Version:  "test",
	}
}

func call(t *testing.T, s MCPServer, tool string, args any) map[string]any {
	t.Helper()
	params, _ := json.Marshal(map[string]any{"name": tool, "arguments": args})
	line, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 7, "method": "tools/call", "params": json.RawMessage(params)})
	resp, ok := s.Handle(line)
	if !ok || resp.Error != nil {
		t.Fatalf("%s: ok=%v error=%+v", tool, ok, resp.Error)
	}
	return resp.Result.(map[string]any)
}

func text(result map[string]any) string {
	return result["content"].([]map[string]string)[0]["text"]
}

func TestMCPHandshakeOverStdio(t *testing.T) {
	in := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"claude-code"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"bogus"}`,
		`not json`,
	}, "\n")
	var out bytes.Buffer
	if err := newTestMCP(&fakeGUI{}).Serve(strings.NewReader(in), &out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 4 {
		t.Fatalf("want 4 replies (notification gets none), got %d:\n%s", len(lines), out.String())
	}
	if !strings.Contains(lines[0], `"protocolVersion":"2025-03-26"`) || !strings.Contains(lines[0], `"name":"waifer"`) {
		t.Errorf("initialize reply: %s", lines[0])
	}
	for _, tool := range []string{"get_active_palette", "list_themes", "apply_theme", "generate_palette", "scan_targets", "set_target_group"} {
		if !strings.Contains(lines[1], `"name":"`+tool+`"`) {
			t.Errorf("tools/list is missing %s", tool)
		}
	}
	if !strings.Contains(lines[2], "-32601") || !strings.Contains(lines[3], "-32700") {
		t.Errorf("error replies: %s / %s", lines[2], lines[3])
	}
}

func TestMCPToolDispatch(t *testing.T) {
	gui := &fakeGUI{}
	s := newTestMCP(gui)

	if got := text(call(t, s, "get_active_palette", nil)); !strings.Contains(got, "#ff0000") {
		t.Errorf("get_active_palette: %s", got)
	}
	if got := text(call(t, s, "list_themes", nil)); !strings.Contains(got, "dusk") {
		t.Errorf("list_themes: %s", got)
	}
	call(t, s, "apply_theme", map[string]any{"name": "dusk"})
	call(t, s, "apply_theme", map[string]any{})
	if got := text(call(t, s, "scan_targets", nil)); !strings.Contains(got, "opencode") {
		t.Errorf("scan_targets: %s", got)
	}
	call(t, s, "set_target_group", map[string]any{"category": "harnesses", "enabled": true})
	generated := call(t, s, "generate_palette", map[string]any{"prompt": "deep forest at night", "apply_to_editor": true})
	if generated["isError"] != nil || !strings.Contains(text(generated), "loaded_into_editor") {
		t.Errorf("generate_palette: %v", generated)
	}

	var cmds []string
	for _, r := range gui.requests {
		cmds = append(cmds, r.Cmd)
	}
	want := "status,list-blueprints,apply-blueprint,apply,set-target-group,set-palette"
	if strings.Join(cmds, ",") != want {
		t.Fatalf("IPC commands = %v, want %s", cmds, want)
	}
	group := gui.requests[4]
	if group.Name != "harnesses" || group.Enabled == nil || !*group.Enabled {
		t.Errorf("set-target-group request = %+v", group)
	}
	if len(gui.requests[5].Palette) != 16 {
		t.Errorf("set-palette sent %d colors", len(gui.requests[5].Palette))
	}
}

func TestMCPToolErrorsAreReportedNotFatal(t *testing.T) {
	s := newTestMCP(&fakeGUI{down: true})
	res := call(t, s, "get_active_palette", nil)
	if res["isError"] != true || !strings.Contains(text(res), "start Waifer") {
		t.Errorf("GUI down: %v", res)
	}
	if res := call(t, s, "set_target_group", map[string]any{"category": "nope", "enabled": true}); res["isError"] != true {
		t.Errorf("bad category accepted: %v", res)
	}
	// Local tools keep working without the GUI.
	if res := call(t, s, "scan_targets", nil); res["isError"] != nil {
		t.Errorf("scan_targets needs the GUI: %v", res)
	}
	if res := call(t, s, "generate_palette", map[string]any{"prompt": "cherry blossom"}); res["isError"] != nil {
		t.Errorf("offline generate failed: %v", res)
	}
}
