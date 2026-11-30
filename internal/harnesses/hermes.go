package harnesses

import (
	"fmt"
	"os"
	"path/filepath"
)

func detectHermes() (string, bool) {
	dir := hermesConfigDir()
	if _, err := os.Stat(dir); err == nil {
		return dir, true
	}
	return "", false
}

func hermesConfigDir() string {
	if configured := os.Getenv("HERMES_HOME"); filepath.IsAbs(configured) {
		return configured
	}
	return filepath.Join(homeDir(), ".hermes")
}

func applyHermes(vars map[string]string) ([]string, []string) {
	hermesDir := hermesConfigDir()
	if _, err := os.Stat(hermesDir); os.IsNotExist(err) {
		return nil, nil
	}

	var applied []string
	var warnings []string

	bg := firstHex(vars["background"], "#1e1e2e")
	fg := firstHex(vars["foreground"], "#cdd6f4")
	accent := firstHex(vars["accent"], "#89b4fa")
	muted := firstHex(vars["bright_black"], "#45475a")
	green := firstHex(vars["base0B"], "#a6e3a1")
	yellow := firstHex(vars["base0A"], "#f9e2af")
	red := firstHex(vars["base08"], "#f38ba8")

	// 1. Dashboard theme (web UI)
	dashDir := filepath.Join(hermesDir, "dashboard-themes")
	if err := os.MkdirAll(dashDir, 0o755); err != nil {
		warnings = append(warnings, fmt.Sprintf("hermes dashboard dir: %v", err))
		return applied, warnings
	}

	dashYAML := fmt.Sprintf(`name: aether
label: Waifer
palette:
  background: %q
  midground: %q
colorOverrides:
  primary: %q
  ring: %q
  destructive: %q
`, bg, fg, accent, accent, red)

	dashPath := filepath.Join(dashDir, "aether.yaml")
	if err := writeFileAtomic(dashPath, []byte(dashYAML)); err != nil {
		warnings = append(warnings, fmt.Sprintf("hermes dashboard theme: %v", err))
	} else {
		applied = append(applied, "hermes-dashboard")
	}

	// 2. Skin (CLI/TUI)
	skinDir := filepath.Join(hermesDir, "skins")
	if err := os.MkdirAll(skinDir, 0o755); err != nil {
		warnings = append(warnings, fmt.Sprintf("hermes skins dir: %v", err))
		return applied, warnings
	}

	skinYAML := fmt.Sprintf(`name: aether
description: Waifer palette
colors:
  banner_border: %q
  banner_title: %q
  banner_dim: %q
  banner_text: %q
  ui_accent: %q
  ui_label: %q
  ui_ok: %q
  ui_warn: %q
  ui_error: %q
  prompt: %q
  response_border: %q
`, accent, accent, muted, fg, accent, fg, green, yellow, red, fg, accent)

	skinPath := filepath.Join(skinDir, "aether.yaml")
	if err := writeFileAtomic(skinPath, []byte(skinYAML)); err != nil {
		warnings = append(warnings, fmt.Sprintf("hermes skin: %v", err))
	} else {
		applied = append(applied, "hermes-skin")
	}

	return applied, warnings
}
