package blueprint

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadLegacyBlueprintTimestampAndWallpaper(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	t.Setenv("LOCALAPPDATA", t.TempDir())
	dir := t.TempDir()
	service := &Service{dir: dir}
	wallpaper := filepath.Join(dir, "wallpaper.jpg")
	if err := os.WriteFile(wallpaper, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	stamp := time.Date(2025, 4, 2, 0, 0, 0, 0, time.UTC)
	for _, timestamp := range []int64{0, stamp.Unix(), stamp.UnixMilli()} {
		bp := testBlueprint()
		bp.Palette.Wallpaper = "wallpaper.jpg"
		bp.Timestamp = timestamp
		data, err := json.Marshal(bp)
		if err != nil {
			t.Fatal(err)
		}
		filename := "legacy.json"
		path := filepath.Join(dir, filename)
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, stamp, stamp); err != nil {
			t.Fatal(err)
		}
		got, err := service.loadFromFile(path, filename)
		if err != nil {
			t.Fatal(err)
		}
		if got.Timestamp != stamp.UnixMilli() || got.Palette.Wallpaper != wallpaper {
			t.Errorf("timestamp %d loaded as %d with wallpaper %q", timestamp, got.Timestamp, got.Palette.Wallpaper)
		}
	}
}
