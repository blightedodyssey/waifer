package winsys

import (
	"regexp"
	"strings"
	"testing"
)

func TestRenderObsidianGraphCSSUsesPalette(t *testing.T) {
	vars := map[string]string{
		"background": "#101010", "foreground": "#EEEEEE", "accent": "#89b4fa",
		"bright_magenta": "#f5c2e7", "muted": "#777777",
		"red": "#ff0000", "green": "#003300", "blue": "#89b4fa", "magenta": "#f5c2e7",
	}
	css := string(renderObsidianGraphCSS(vars))
	for _, want := range []string{
		"--waifer-bg: #101010;", "--waifer-fg: #eeeeee;", "--waifer-accent: #89b4fa;",
		"--waifer-accent-2: #f5c2e7;", "--waifer-muted: #777777;", "--waifer-group-1:",
		".graph-view.color-fill-unresolved", ".graph-view.color-arrow",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("css missing %q", want)
		}
	}
	hex := regexp.MustCompile(`--waifer-[a-z0-9-]+: ([^;]+);`)
	for _, m := range hex.FindAllStringSubmatch(css, -1) {
		if normalizeHex(m[1]) == "" {
			t.Errorf("invalid hex %q", m[1])
		}
	}
}

func TestGraphGroupColorsMidLuminanceAndDistinct(t *testing.T) {
	vars := map[string]string{"blue": "#000033", "green": "#ccffcc", "accent": "#000033", "red": "bad"}
	got := graphGroupColors(vars)
	if len(got) != 2 {
		t.Fatalf("want 2 distinct groups, got %v", got)
	}
	for _, g := range got {
		r, gg, b, err := parseHexColor(g)
		if err != nil {
			t.Fatal(err)
		}
		_, _, l := rgbToHSL(float64(r)/255, float64(gg)/255, float64(b)/255)
		if l < 0.54 || l > 0.69 {
			t.Errorf("%s lightness %.2f not mid", g, l)
		}
	}
}
