package repackager

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aether/internal/color"
	"aether/internal/platform"
)

func TestExportThemePublishesMatchingValues(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	t.Setenv("LOCALAPPDATA", t.TempDir())
	vars := map[string]string{
		"background": "#fff9ee", "foreground": "#41224a",
		"accent": "#642695", "accent_secondary": "#9b6b00",
	}
	if err := ExportTheme(vars, true); err != nil {
		t.Fatal(err)
	}
	dir, err := LiveThemeDir()
	if err != nil {
		t.Fatal(err)
	}
	jsonPath := filepath.Join(dir, LivePaletteFilename)
	snapshot, err := platform.ReadJSON[LiveTheme](jsonPath)
	if err != nil {
		t.Fatal(err)
	}
	css, err := platform.ReadText(filepath.Join(dir, "webui-theme.css"))
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Mode != "light" || len(snapshot.Tokens) != 11 || !strings.Contains(css, "color-scheme: light") {
		t.Fatalf("unexpected theme snapshot: %+v", snapshot)
	}
	for name, hex := range snapshot.Tokens {
		if !color.IsHexColor(hex) || !strings.Contains(css, name+": "+hex+";") {
			t.Errorf("missing or invalid CSS token %s: %s", name, hex)
		}
	}
	info, err := os.Stat(jsonPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := ExportTheme(vars, true); err != nil {
		t.Fatal(err)
	}
	repeated, err := os.Stat(jsonPath)
	if err != nil {
		t.Fatal(err)
	}
	if !os.SameFile(info, repeated) {
		t.Fatal("unchanged snapshot was replaced")
	}
}
