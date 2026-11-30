package template

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHSLSModifierInBothEngines(t *testing.T) {
	vars := map[string]string{"accent": "#ff0000", "mode": "dark"}
	const want = "0.0 100.0% 50.0% dark"
	if got := Compile(`{accent.hsls} {mode.hsls}`).Render(vars); got != want {
		t.Fatalf("compiled: got %q, want %q", got, want)
	}
	if got := ProcessTemplate(`{accent.hsls} {mode.hsls}`, vars); got != want {
		t.Fatalf("legacy: got %q, want %q", got, want)
	}
}

// The desktop AI stylesheets are injected verbatim, so a placeholder that
// fails to resolve would ship broken CSS into the app.
func TestDesktopAITemplatesResolveEveryPlaceholder(t *testing.T) {
	vars := BuildVariables(sampleRoles(), false, nil)
	for _, name := range []string{"claude-desktop.css", "chatgpt-desktop.css", "claude-web.css"} {
		raw, err := os.ReadFile(filepath.Join("..", "..", "templates", name))
		if err != nil {
			t.Fatal(err)
		}
		for _, rendered := range []string{Compile(string(raw)).Render(vars), ProcessTemplate(string(raw), vars)} {
			if leftover := placeholderPattern.FindString(rendered); leftover != "" {
				t.Fatalf("%s: unresolved placeholder %s", name, leftover)
			}
			if strings.Count(rendered, "{") != strings.Count(rendered, "}") {
				t.Fatalf("%s: unbalanced braces after rendering", name)
			}
		}
	}
}
