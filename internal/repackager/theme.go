package repackager

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"aether/internal/color"
	"aether/internal/platform"
)

// LiveTheme is the versioned palette consumed by packaged WebUI apps.
type LiveTheme struct {
	Version int               `json:"version"`
	Mode    string            `json:"mode"`
	Tokens  map[string]string `json:"tokens"`
}

const LivePaletteFilename = "webui-palette.json"

func LiveThemeDir() (string, error) {
	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData == "" {
		return "", errors.New("LOCALAPPDATA is unavailable")
	}
	return filepath.Join(localAppData, "Waifer"), nil
}

// ExportTheme publishes the CSS for web consumers and a single JSON snapshot
// for launchers. Each file is replaced atomically when its bytes change.
func ExportTheme(vars map[string]string, light bool) error {
	dir, err := LiveThemeDir()
	if err != nil {
		return err
	}
	secondary := vars["accent_secondary"]
	if secondary == "" {
		secondary = vars["cyan"]
	}
	roles := color.NewSemantic(vars["background"], vars["foreground"], vars["accent"], secondary, light)
	mode := "dark"
	if light {
		mode = "light"
	}
	snapshot := LiveTheme{
		Version: 1,
		Mode:    mode,
		Tokens: map[string]string{
			"--waifer-bg-darker":        roles.Darker,
			"--waifer-bg-dark":          roles.Dark,
			"--waifer-bg-base":          roles.Base,
			"--waifer-bg-lighter":       roles.Lighter,
			"--waifer-fg-muted":         roles.Muted,
			"--waifer-fg-base":          roles.Foreground,
			"--waifer-fg-bright":        roles.Bright,
			"--waifer-accent":           roles.Accent,
			"--waifer-accent-secondary": roles.Secondary,
			"--waifer-sel-bg":           roles.Selection,
			"--waifer-sel-fg":           roles.SelectionText,
		},
	}
	keys := make([]string, 0, len(snapshot.Tokens))
	for key := range snapshot.Tokens {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var css strings.Builder
	fmt.Fprintf(&css, ":root {\n  color-scheme: %s;\n", mode)
	for _, key := range keys {
		fmt.Fprintf(&css, "  %s: %s;\n", key, snapshot.Tokens[key])
	}
	css.WriteString("}\n")
	data, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return err
	}
	if err = platform.WriteText(filepath.Join(dir, "webui-theme.css"), css.String()); err != nil {
		return fmt.Errorf("publish WebUI stylesheet: %w", err)
	}
	if err = platform.WriteText(filepath.Join(dir, LivePaletteFilename), string(data)+"\n"); err != nil {
		return fmt.Errorf("publish WebUI palette: %w", err)
	}
	return nil
}
