package template

import "testing"

func TestCompiledTemplateUsesOnlyKnownTokens(t *testing.T) {
	renderer := Compile(`{accent.rgba:.5} {accent.strip} {mode.rgb} {unknown} {accent.rgb:2}`)
	got := renderer.Render(map[string]string{"accent": "#112233", "mode": "dark"})
	want := `rgba(17, 34, 51, 0.5) 112233 dark {unknown} {accent.rgb:2}`
	if got != want {
		t.Fatalf("rendered %q, want %q", got, want)
	}
}
