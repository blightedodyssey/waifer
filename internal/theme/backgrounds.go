package theme

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"aether/internal/platform"
)

func backgroundsUnchanged(dir string, sources map[string]string) bool {
	existing, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	matched := 0
	for _, entry := range existing {
		if entry.IsDir() {
			continue
		}
		key := entry.Name()
		if runtime.GOOS == "windows" {
			key = strings.ToLower(key)
		}
		source, known := sources[key]
		if !known || !entry.Type().IsRegular() || !platform.FilesEqual(source, filepath.Join(dir, entry.Name())) {
			return false
		}
		matched++
	}
	return matched == len(sources)
}
