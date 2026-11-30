//go:build windows

package winsys

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestApplyPaletteFilesBacksUpUserFileOnce(t *testing.T) {
	appData := t.TempDir()
	t.Setenv("APPDATA", appData)
	themes := filepath.Join(appData, "helix", "themes")
	if err := os.MkdirAll(themes, 0o755); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(themes, "waifer.toml")
	if err := os.WriteFile(target, []byte("# my own theme\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	vars := map[string]string{"background": "#101010", "foreground": "#eeeeee", "accent": "#ff00aa"}
	for range 2 {
		applied, err := applyPaletteFiles(vars, map[string]bool{"helix": true})
		if err != nil || len(applied) != 1 || applied[0] != "helix" {
			t.Fatalf("applied=%v err=%v", applied, err)
		}
	}
	backup, err := os.ReadFile(target + ".waifer.bak")
	if err != nil || string(backup) != "# my own theme\n" {
		t.Fatalf("backup = %q, %v; want the user's original file", backup, err)
	}
	written, _ := os.ReadFile(target)
	if !strings.Contains(string(written), "#ff00aa") {
		t.Fatalf("theme not written: %s", written)
	}
}

func TestApplyPaletteFilesSkipsMissingAndDisabledApps(t *testing.T) {
	appData := t.TempDir()
	t.Setenv("APPDATA", appData)
	t.Setenv("PATH", "")
	applied, err := applyPaletteFiles(map[string]string{"accent": "#ff00aa"}, map[string]bool{"helix": true, "vesktop": false})
	if err != nil || len(applied) != 0 {
		t.Fatalf("applied=%v err=%v; want nothing for an app that is not installed", applied, err)
	}
	if pathExists(filepath.Join(appData, "helix")) {
		t.Fatal("created a config dir for an app that is not installed")
	}
}

func TestMergeCSSBlockKeepsUserRules(t *testing.T) {
	user := "body { font-size: 14px; }"
	once := mergeCSSBlock(user, "a { color: red; }\n")
	twice := mergeCSSBlock(once, "a { color: blue; }\n")
	if !strings.HasPrefix(twice, user) {
		t.Fatalf("user rules lost: %q", twice)
	}
	if strings.Count(twice, cssBlockBegin) != 1 || strings.Contains(twice, "red") || !strings.Contains(twice, "blue") {
		t.Fatalf("block not replaced in place: %q", twice)
	}
}

func TestScanSystemTargetsFindsConfigDirs(t *testing.T) {
	appData := t.TempDir()
	t.Setenv("APPDATA", appData)
	if err := os.MkdirAll(filepath.Join(appData, "Notepad++"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, target := range ScanSystemTargets() {
		if target.ID == "notepad-plus-plus" {
			if !target.Installed {
				t.Fatal("Notepad++ config dir present but not reported installed")
			}
			if target.ConfigPath != filepath.Join(appData, "Notepad++", "themes", "waifer.xml") {
				t.Fatalf("configPath = %q", target.ConfigPath)
			}
			return
		}
	}
	t.Fatal("notepad-plus-plus missing from scan")
}
