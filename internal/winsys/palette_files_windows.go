//go:build windows

package winsys

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	cssBlockBegin = "/* waifer:begin — " + waiferMarker + "; edits inside this block are replaced */"
	cssBlockEnd   = "/* waifer:end */"
)

// applyPaletteFiles writes the generated theme file of every enabled target
// whose app is installed. Before replacing a file Waifer did not write, it
// copies it to <file>.waifer.bak (once; an existing backup is never
// overwritten). Stylesheets the user owns get a marked block instead of a
// rewrite, so their own rules survive.
func applyPaletteFiles(vars map[string]string, enabled map[string]bool) ([]string, error) {
	p := pal{vars: vars}
	var applied []string
	var errs []error
	for _, s := range targetCatalog {
		render, ok := paletteRenderers[s.id]
		if !ok || !enabled[s.id] || !specInstalled(s) {
			continue
		}
		var failed bool
		for _, file := range render(p) {
			path := expandTargetPath(file.path)
			if path == "" {
				continue
			}
			if err := writePaletteFile(path, file); err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", s.name, err))
				failed = true
			}
		}
		if !failed {
			applied = append(applied, s.id)
		}
	}
	return applied, errors.Join(errs...)
}

// specInstalled checks one catalog entry's config paths, then PATH.
func specInstalled(s targetSpec) bool {
	one := []targetSpec{s}
	return probePaths(one)[s.id] || (len(s.exes) > 0 && probeExecutables(one)[s.id])
}

func writePaletteFile(path string, file paletteFile) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	existing, readErr := os.ReadFile(path)
	if readErr == nil && !strings.Contains(string(existing), waiferMarker) {
		if err := backupWaiferOnce(path); err != nil {
			return err
		}
	}
	content := file.content
	if file.cssBlock {
		content = mergeCSSBlock(string(existing), file.content)
	}
	return writeFileAtomic(path, []byte(content))
}

// backupWaiferOnce copies path to path.waifer.bak unless a backup already exists,
// so the first, user-authored version is the one that is kept.
func backupWaiferOnce(path string) error {
	backup := path + ".waifer.bak"
	if pathExists(backup) {
		return nil
	}
	if err := copyFile(path, backup); err != nil {
		return fmt.Errorf("back up %s: %w", filepath.Base(path), err)
	}
	return nil
}

// mergeCSSBlock replaces (or appends) Waifer's marked block in a stylesheet
// and leaves everything outside it untouched.
func mergeCSSBlock(existing, block string) string {
	managed := cssBlockBegin + "\n" + strings.TrimRight(block, "\n") + "\n" + cssBlockEnd + "\n"
	start := strings.Index(existing, cssBlockBegin)
	end := strings.Index(existing, cssBlockEnd)
	if start >= 0 && end > start {
		tail := existing[end+len(cssBlockEnd):]
		tail = strings.TrimPrefix(strings.TrimPrefix(tail, "\r\n"), "\n")
		return existing[:start] + managed + tail
	}
	if existing != "" && !strings.HasSuffix(existing, "\n") {
		existing += "\n"
	}
	return existing + managed
}
