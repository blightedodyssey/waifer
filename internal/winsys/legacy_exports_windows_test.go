package winsys

import (
	"path/filepath"
	"strings"
	"testing"

	"aether/internal/platform"
)

// OpenCode rejects a legacy-format theme that lacks any of these keys.
var openCodeThemeKeys = strings.Fields(`
	primary secondary accent error warning success info text textMuted
	background backgroundPanel backgroundElement backgroundMenu selectedListItemText
	border borderActive borderSubtle
	diffAdded diffRemoved diffContext diffHunkHeader diffHighlightAdded diffHighlightRemoved
	diffAddedBg diffRemovedBg diffContextBg diffLineNumber diffAddedLineNumberBg diffRemovedLineNumberBg
	markdownText markdownHeading markdownLink markdownLinkText markdownCode markdownBlockQuote
	markdownEmph markdownStrong markdownHorizontalRule markdownListItem markdownListEnumeration
	markdownImage markdownImageText markdownCodeBlock
	syntaxComment syntaxKeyword syntaxFunction syntaxVariable syntaxString syntaxNumber
	syntaxType syntaxOperator syntaxPunctuation`)

func TestLegacyOpenCodeThemeIsComplete(t *testing.T) {
	for name, extra := range map[string]map[string]string{
		"with muted color":    {"bright_black": "#555577"},
		"without muted color": {},
	} {
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("USERPROFILE", home)
			vars := map[string]string{
				"background": "#040830", "lighter_bg": "#101440", "foreground": "#ffd487",
				"accent": "#739bff", "red": "#ff0000", "green": "#00ff00", "yellow": "#ffff00",
				"blue": "#0000ff", "magenta": "#ff00ff", "cyan": "#00ffff",
			}
			for key, value := range extra {
				vars[key] = value
			}
			if err := writeLegacyWaiferExports(Options{Variables: vars, IncludeOpencode: true}); err != nil {
				t.Fatal(err)
			}

			type exported struct {
				Defs  map[string]string            `json:"defs"`
				Theme map[string]map[string]string `json:"theme"`
			}
			got, err := platform.ReadJSON[exported](filepath.Join(home, ".config", "opencode", "themes", "waifer.json"))
			if err != nil {
				t.Fatal(err)
			}
			if len(got.Theme) != len(openCodeThemeKeys) {
				t.Errorf("theme has %d keys, want %d", len(got.Theme), len(openCodeThemeKeys))
			}
			for _, key := range openCodeThemeKeys {
				for _, mode := range []string{"dark", "light"} {
					ref := got.Theme[key][mode]
					if value := got.Defs[ref]; !strings.HasPrefix(value, "#") || len(value) != 7 {
						t.Errorf("theme.%s.%s = %q resolves to %q, want a hex color", key, mode, ref, value)
					}
				}
			}
			if want := extra["bright_black"]; want != "" && got.Defs["muted"] != want {
				t.Errorf("defs.muted = %q, want %q", got.Defs["muted"], want)
			}
		})
	}
}
