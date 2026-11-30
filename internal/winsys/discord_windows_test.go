//go:build windows

package winsys

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDiscordQuickCSSPreservesUserRulesAcrossApplies(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	t.Setenv("LOCALAPPDATA", t.TempDir())
	dir := t.TempDir()
	path := filepath.Join(dir, "settings", "quickCss.css")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	const custom = ".custom { padding: 5px; }\n"
	if err := os.WriteFile(path, []byte(custom), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, css := range []string{".app { color: #123456; }", ".app { color: #654321; }"} {
		if err := writeDiscordClientTheme(filepath.Join(dir, "themes"), path, []byte(css)); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(data), custom) || !strings.Contains(string(data), "#654321") ||
		strings.Contains(string(data), "#123456") {
		t.Fatalf("second apply replaced user rules or kept stale colors: %s, %v", data, err)
	}
}
