package platform

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWriteTextPreservesUnchangedFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "theme.css")
	if err := WriteText(file, ":root {}"); err != nil {
		t.Fatal(err)
	}
	old := time.Unix(1_700_000_000, 0)
	if err := os.Chtimes(file, old, old); err != nil {
		t.Fatal(err)
	}
	if err := WriteText(file, ":root {}"); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(file)
	if err != nil {
		t.Fatal(err)
	}
	if !info.ModTime().Equal(old) {
		t.Fatalf("unchanged theme was rewritten: modified %s", info.ModTime())
	}
}
