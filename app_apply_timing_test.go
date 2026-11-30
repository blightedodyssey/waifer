package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"aether/internal/theme"
)

func TestWriterApplyFixtureTiming(t *testing.T) {
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)
	t.Setenv("APPDATA", filepath.Join(home, "Roaming"))
	t.Setenv("LOCALAPPDATA", filepath.Join(home, "Local"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	vault := filepath.Join(home, "vault")
	if err := os.Mkdir(vault, 0o755); err != nil {
		t.Fatal(err)
	}
	obsidianConfig, err := json.Marshal(map[string]any{"vaults": map[string]any{"test": map[string]string{"path": vault}}})
	if err != nil {
		t.Fatal(err)
	}
	terminalSettings := filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "Windows Terminal", "settings.json")
	for path, data := range map[string][]byte{
		filepath.Join(os.Getenv("APPDATA"), "obsidian", "obsidian.json"): obsidianConfig,
		terminalSettings: []byte(`{"profiles":{"list":[{"name":"Test Shell"}]}}`),
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	targets := map[string]bool{"colors": true, "windows-terminal": true, "obsidian": true}
	for _, target := range []string{"system", "browser", "yasb", "glazewm", "windhawk", "discord", "vencord",
		"win11-start-menu", "win11-notifications", "win11-taskbar", "win11-file-explorer",
		"opencode", "hermes", "pi", "claude-code", "jan", "aider", "webui-apps"} {
		targets[target] = false
	}
	settings := theme.Settings{IncludedApps: targets}
	writer := theme.NewWriter(EmbeddedTemplates, "templates")
	state := theme.NewThemeState()
	for _, name := range []string{"initial", "palette changed", "identical reapply"} {
		if name == "palette changed" {
			palette := state.Palette
			palette[4] = "#3377bb"
			state.SetPalette(palette)
		}
		result, err := writer.ApplyTheme(state, settings)
		if err != nil || !result.Success {
			t.Fatalf("%s apply failed: result=%+v error=%v", name, result, err)
		}
		timing := result.Timings
		t.Logf("%s with Windows native disabled: extract_ms=%.2f render_ms=%.2f windows_native_ms=%.2f targets_ms=%.2f total_ms=%.2f",
			name, timing.ExtractMS, timing.RenderMS, timing.WindowsNativeMS, timing.TargetsMS, timing.TotalMS)
		if timing.WindowsNativeMS != 0 || timing.ExtractMS != 0 || timing.TargetsMS <= 0 || timing.TotalMS < timing.RenderMS {
			t.Fatalf("inconsistent timings: %+v", timing)
		}
		if len(result.Warnings) > 0 || !slices.Contains(result.Applied, "windows-terminal") || !slices.Contains(result.Applied, "obsidian") {
			t.Fatalf("target did not apply in the fixture: %+v", result)
		}
		for _, file := range []string{"colors.toml", "obsidian.css", "windows-terminal.json"} {
			if _, err := os.Stat(filepath.Join(result.ThemePath, file)); err != nil {
				t.Fatal(err)
			}
		}
	}
}
