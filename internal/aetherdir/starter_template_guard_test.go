//go:build windows

package aetherdir

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLegacyStarterTemplatesDoNotOverwriteLiveTargets(t *testing.T) {
	appData, home := t.TempDir(), t.TempDir()
	t.Setenv("APPDATA", appData)
	t.Setenv("LOCALAPPDATA", t.TempDir())
	t.Setenv("USERPROFILE", home)
	if err := Ensure(); err != nil {
		t.Fatal(err)
	}
	testCases := []struct{ name, raw, path string }{
		{"alacritty-aether.toml.tpl", `%APPDATA%\alacritty\aether-colors.toml`, filepath.Join(appData, "alacritty", "aether-colors.toml")},
		{"vscode-settings-aether.json.tpl", `%APPDATA%\Code\User\settings.json`, filepath.Join(appData, "Code", "User", "settings.json")},
		{"aider-aether-colors.yml.tpl", `%USERPROFILE%\.aider.conf.yml`, filepath.Join(home, ".aider.conf.yml")},
		{"pi-aether-theme.json.tpl", `%USERPROFILE%\.pi\agent\themes\aether.json`, filepath.Join(home, ".pi", "agent", "themes", "aether.json")},
		{"glazewm-aether-colors.yaml.tpl", `%USERPROFILE%\.glzr\glazewm\aether-colors.yaml`, filepath.Join(home, ".glzr", "glazewm", "aether-colors.yaml")},
	}
	for _, tc := range testCases {
		if err := os.MkdirAll(filepath.Dir(tc.path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(tc.path, []byte("live settings"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(TemplatesDir(), tc.name), []byte("# target: "+tc.raw+"\n{{accent}}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := SeedStarterTemplates(); err != nil {
		t.Fatal(err)
	}
	templates, err := ParseUserTemplates(map[string]string{"accent": "#123456"})
	if err != nil || len(templates) != len(testCases) {
		t.Fatalf("templates: %v, %v", templates, err)
	}
	if errs := RenderAll(templates); len(errs) != 0 {
		t.Fatal(errs)
	}
	for _, tc := range testCases {
		got, err := os.ReadFile(tc.path)
		if err != nil || string(got) != "live settings" {
			t.Errorf("%s overwritten: %s, %v", tc.name, got, err)
		}
	}
	for _, template := range templates {
		if !strings.HasPrefix(template.TargetPath, CurrentDir()+string(filepath.Separator)) {
			t.Errorf("output is outside Waifer's export directory: %s", template.TargetPath)
		}
	}
}
