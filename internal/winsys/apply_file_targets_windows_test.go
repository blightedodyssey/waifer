//go:build windows

package winsys

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestApplyPublishesEnabledFileTargetsAndPreservesDisabledOnes(t *testing.T) {
	appData, local, home, themeDir := t.TempDir(), t.TempDir(), t.TempDir(), t.TempDir()
	t.Setenv("APPDATA", appData)
	t.Setenv("LOCALAPPDATA", local)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("YASB_CONFIG_HOME", "")
	write := func(path, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	verify := func(path, want string) {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil || !strings.Contains(string(data), want) {
			t.Errorf("%s missing %q: %v", path, want, err)
		}
	}

	alacritty := filepath.Join(appData, "alacritty")
	dropIn := filepath.Join(alacritty, "aether-colors.toml")
	const alacrittyConfig = "[general]\nimport = [\"aether-colors.toml\"]\n"
	write(filepath.Join(alacritty, "alacritty.toml"), alacrittyConfig)
	write(dropIn, "# existing drop-in")
	write(filepath.Join(themeDir, "alacritty.toml"), "[colors.primary]\nbackground = \"#07040c\"\n")
	write(filepath.Join(themeDir, "aether.zed.json"), `{"name":"Aether"}`)
	write(filepath.Join(appData, "Zed", "settings.json"), `{"buffer_font_size":16}`)
	write(filepath.Join(appData, "Vencord", "settings", "quickCss.css"), "/* custom */")
	write(filepath.Join(home, ".glzr", "glazewm", "config.yaml"), "general:\n  startup_commands: []\n")
	write(filepath.Join(home, ".config", "yasb", "styles.css"), `@import "../../.cache/wal/colors.css";
.yasb-bar { background: var(--background); }`)
	vault := filepath.Join(home, "vault")
	write(filepath.Join(vault, ".obsidian", "appearance.json"), `{"enabledCssSnippets":["custom"]}`)
	registry, err := json.Marshal(map[string]any{"vaults": map[string]any{"test": map[string]string{"path": vault}}})
	if err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(appData, "obsidian", "obsidian.json"), string(registry))
	terminal := terminalSettingsCandidates()[0]
	write(terminal, realisticSettings)

	opts := Options{
		Variables: testPaletteVars(), ThemeDir: themeDir,
		IncludeTerminal: true, IncludeZed: true, IncludeNeovim: true,
		IncludeDiscord: true, IncludeObsidian: true, IncludeGlazeWM: true,
		IncludeYasb: true, IncludeWebUIApps: true,
	}
	result, err := Apply(opts)
	if err != nil || len(result.Warnings) > 0 {
		t.Fatalf("file target apply: %+v, %v", result.Warnings, err)
	}
	for _, name := range []string{"windows-terminal", "zed", "neovim", "vencord", "obsidian", "glazewm", "yasb", "webui-apps"} {
		if !slices.Contains(result.Applied, name) {
			t.Errorf("missing target result %q in %v", name, result.Applied)
		}
	}
	verify(terminal, `"theme": "Waifer"`)
	verify(filepath.Join(appData, "Zed", "settings.json"), `"dark": "Aether"`)
	verify(filepath.Join(local, "nvim", "colors", "aether.lua"), "#07040c")
	verify(filepath.Join(appData, "Vencord", "settings", "quickCss.css"), "/* custom */")
	verify(filepath.Join(vault, ".obsidian", "appearance.json"), "waifer-graph")
	verify(filepath.Join(home, ".config", "yasb", "styles.css"), "--background: #07040c;")
	verify(filepath.Join(home, ".glzr", "glazewm", "config.yaml"), "#ac1c3b")
	verify(filepath.Join(local, "Waifer", "webui-palette.json"), "--waifer-accent")
	verify(dropIn, "# existing drop-in")

	result, err = Apply(Options{ThemeDir: themeDir, Variables: opts.Variables, IncludeAlacritty: true})
	if err != nil || len(result.Warnings) != 0 || !slices.Contains(result.Applied, "alacritty-colors") {
		t.Fatalf("enabled Alacritty: %+v, %v", result, err)
	}
	verify(dropIn, "#07040c")
	verify(filepath.Join(alacritty, "alacritty.toml"), alacrittyConfig)
}
