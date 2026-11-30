package cli

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"

	"aether/internal/copilot"
	"aether/internal/winsys"
	"aether/ipc"
)

// mcp.go implements `waifer mcp`: a Model Context Protocol server over stdio
// (newline-delimited JSON-RPC 2.0) so coding agents such as Claude Code,
// Codex, OpenCode and Hermes can read and drive Waifer. Commands that change
// the editor go through the running GUI's IPC socket; target scans and mood
// palettes run locally and work without the GUI.

const mcpProtocolVersion = "2025-06-18"

type mcpTool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

func objectSchema(props map[string]any, required ...string) map[string]any {
	s := map[string]any{"type": "object", "properties": props}
	if len(required) > 0 {
		s["required"] = required
	}
	return s
}

var mcpTools = []mcpTool{
	{"get_active_palette", "Current 16-color palette, wallpaper, extraction mode and light/dark mode of the running Waifer editor.", objectSchema(map[string]any{})},
	{"list_themes", "Saved Waifer themes (blueprints).", objectSchema(map[string]any{})},
	{"apply_theme", "Apply a saved theme by name, or the editor's current palette when no name is given.",
		objectSchema(map[string]any{"name": map[string]any{"type": "string", "description": "Saved theme (blueprint) name"}})},
	{"generate_palette", "Generate a palette from a mood prompt (local, offline) or extract one from a wallpaper file. Set apply_to_editor to load it into the running editor.",
		objectSchema(map[string]any{
			"prompt":          map[string]any{"type": "string", "description": "Mood description, e.g. 'rainy neon city'"},
			"wallpaper":       map[string]any{"type": "string", "description": "Absolute path of an image to extract from"},
			"light_mode":      map[string]any{"type": "boolean"},
			"apply_to_editor": map[string]any{"type": "boolean"},
		})},
	{"scan_targets", "Scan this PC for themable apps in the seven Waifer categories (os, wm, terminals, editors, browsers, harnesses, apps).", objectSchema(map[string]any{})},
	{"set_target_group", "Turn every installed, themable target in one category on or off.",
		objectSchema(map[string]any{
			"category": map[string]any{"type": "string", "enum": winsys.TargetCategories},
			"enabled":  map[string]any{"type": "boolean"},
		}, "category", "enabled")},
}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

// MCPServer dispatches MCP requests. Its dependencies are fields so tests
// can run it without a GUI.
type MCPServer struct {
	Send     func(ipc.Request) (ipc.Response, error)
	Scan     func() []winsys.TargetInfo
	Generate func(prompt string, light bool) (copilot.Palette, error)
	Version  string
}

// RunMCP serves MCP on stdin/stdout until stdin closes.
func RunMCP() int {
	server := MCPServer{
		Send:     func(r ipc.Request) (ipc.Response, error) { return ipc.Send(ipc.DefaultSocketPath(), r) },
		Scan:     winsys.ScanSystemTargets,
		Generate: copilot.Generate,
		Version:  "1",
	}
	if err := server.Serve(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "waifer mcp:", err)
		return 1
	}
	return 0
}

// Serve reads one JSON-RPC message per line and writes one reply per request.
func (s MCPServer) Serve(in io.Reader, out io.Writer) error {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 64<<10), 4<<20)
	encoder := json.NewEncoder(out)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		if resp, ok := s.Handle(line); ok {
			if err := encoder.Encode(resp); err != nil {
				return err
			}
		}
	}
	return scanner.Err()
}

// Handle processes one message; ok is false for notifications (no reply).
func (s MCPServer) Handle(line []byte) (rpcResponse, bool) {
	var req rpcRequest
	if err := json.Unmarshal(line, &req); err != nil {
		return rpcResponse{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{-32700, "parse error"}}, true
	}
	if len(req.ID) == 0 {
		return rpcResponse{}, false // notification, e.g. notifications/initialized
	}
	resp := rpcResponse{JSONRPC: "2.0", ID: req.ID}
	switch req.Method {
	case "initialize":
		var p struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(req.Params, &p)
		version := p.ProtocolVersion
		if version == "" {
			version = mcpProtocolVersion
		}
		resp.Result = map[string]any{
			"protocolVersion": version,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "waifer", "version": s.Version},
		}
	case "ping":
		resp.Result = map[string]any{}
	case "tools/list":
		resp.Result = map[string]any{"tools": mcpTools}
	case "tools/call":
		var p struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			resp.Error = &rpcError{-32602, "invalid params"}
			break
		}
		if !slices.ContainsFunc(mcpTools, func(t mcpTool) bool { return t.Name == p.Name }) {
			resp.Error = &rpcError{-32602, "unknown tool: " + p.Name}
			break
		}
		resp.Result = s.callTool(p.Name, p.Arguments)
	default:
		resp.Error = &rpcError{-32601, "method not found: " + req.Method}
	}
	return resp, true
}

// toolResult wraps a value as MCP text content; errors set isError so the
// agent sees the message instead of a protocol failure.
func toolResult(value any, err error) map[string]any {
	if err != nil {
		return map[string]any{"isError": true, "content": []map[string]string{{"type": "text", "text": err.Error()}}}
	}
	data, _ := json.MarshalIndent(value, "", "  ")
	return map[string]any{"content": []map[string]string{{"type": "text", "text": string(data)}}}
}

func (s MCPServer) ipc(req ipc.Request) (ipc.Response, error) {
	resp, err := s.Send(req)
	if err != nil {
		return resp, fmt.Errorf("%w (start Waifer to use this tool)", err)
	}
	if !resp.OK {
		return resp, fmt.Errorf("%s", resp.Error)
	}
	return resp, nil
}
