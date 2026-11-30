package cli

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"

	"aether/internal/winsys"
	"aether/ipc"
)

type toolArgs struct {
	Name          string `json:"name"`
	Prompt        string `json:"prompt"`
	Wallpaper     string `json:"wallpaper"`
	LightMode     *bool  `json:"light_mode"`
	ApplyToEditor bool   `json:"apply_to_editor"`
	Category      string `json:"category"`
	Enabled       *bool  `json:"enabled"`
}

func (s MCPServer) callTool(name string, raw json.RawMessage) map[string]any {
	var args toolArgs
	if len(raw) > 0 && string(raw) != "null" {
		if err := json.Unmarshal(raw, &args); err != nil {
			return toolResult(nil, errors.New("invalid arguments: "+err.Error()))
		}
	}
	switch name {
	case "get_active_palette":
		resp, err := s.ipc(ipc.Request{Cmd: "status"})
		return toolResult(statusView(resp), err)
	case "list_themes":
		resp, err := s.ipc(ipc.Request{Cmd: "list-blueprints"})
		return toolResult(resp.Data, err)
	case "apply_theme":
		req := ipc.Request{Cmd: "apply"}
		if args.Name != "" {
			req = ipc.Request{Cmd: "apply-blueprint", Name: args.Name}
		}
		_, err := s.ipc(req)
		return toolResult(map[string]any{"applied": true, "theme": args.Name}, err)
	case "generate_palette":
		return s.generatePalette(args)
	case "scan_targets":
		return toolResult(s.Scan(), nil)
	case "set_target_group":
		if !slices.Contains(winsys.TargetCategories, args.Category) || args.Enabled == nil {
			return toolResult(nil, errors.New("set_target_group needs a valid category and enabled"))
		}
		resp, err := s.ipc(ipc.Request{Cmd: "set-target-group", Name: args.Category, Enabled: args.Enabled})
		return toolResult(resp.Data, err)
	}
	return toolResult(nil, errors.New("unknown tool: "+name))
}

func statusView(resp ipc.Response) map[string]any {
	view := map[string]any{"palette": resp.Palette, "mode": resp.Mode, "wallpaper": resp.Wallpaper}
	if resp.LightMode != nil {
		view["light_mode"] = *resp.LightMode
	}
	return view
}

func (s MCPServer) generatePalette(args toolArgs) map[string]any {
	light := args.LightMode != nil && *args.LightMode
	switch {
	case args.Wallpaper != "":
		path, err := filepath.Abs(args.Wallpaper)
		if err != nil {
			return toolResult(nil, err)
		}
		resp, err := s.ipc(ipc.Request{Cmd: "extract", Path: path, LightMode: args.LightMode})
		return toolResult(statusView(resp), err)
	case args.Prompt != "":
		palette, err := s.Generate(args.Prompt, light)
		if err != nil || !args.ApplyToEditor {
			return toolResult(palette, err)
		}
		if _, err := s.ipc(ipc.Request{Cmd: "set-palette", Palette: palette.Colors[:]}); err != nil {
			return toolResult(nil, err)
		}
		return toolResult(map[string]any{"palette": palette, "loaded_into_editor": true}, nil)
	}
	return toolResult(nil, errors.New("generate_palette needs a prompt or a wallpaper path"))
}
