//go:build windows

package winsys

import (
	"os"
	"path/filepath"
	"strings"
	"sync"

	"golang.org/x/sys/windows/registry"
)

// scanCatalog resolves presence for every catalog entry. Registry, PATH and
// filesystem probes are independent, so the three sources run in parallel;
// the slow one is usually the registry Uninstall enumeration (~50-200 ms).
func scanCatalog(detected map[string]bool) []TargetInfo {
	var (
		wg        sync.WaitGroup
		installed []string
		onPath    map[string]bool
		onDisk    map[string]bool
	)
	wg.Go(func() { installed = uninstallDisplayNames() })
	wg.Go(func() { onPath = probeExecutables(targetCatalog) })
	wg.Go(func() { onDisk = probePaths(targetCatalog) })
	wg.Wait()

	out := make([]TargetInfo, 0, len(targetCatalog))
	for _, s := range targetCatalog {
		present := detected[s.id] || onPath[s.id] || onDisk[s.id] || matchesUninstall(installed, s.uninstall)
		info := s.info(present)
		info.ConfigPath = expandTargetPath(s.config)
		out = append(out, info)
	}
	return out
}

// probeExecutables lists each PATH directory once (in parallel) instead of
// calling exec.LookPath per name, which stats every directory times every
// PATHEXT for each of ~70 names and takes seconds on a long PATH.
func probeExecutables(specs []targetSpec) map[string]bool {
	names := pathExecutables()
	found := make(map[string]bool)
	for _, s := range specs {
		for _, exe := range s.exes {
			if names[strings.ToLower(exe)] {
				found[s.id] = true
				break
			}
		}
	}
	return found
}

func pathExecutables() map[string]bool {
	dirs := filepath.SplitList(os.Getenv("PATH"))
	lists := make([][]os.DirEntry, len(dirs))
	var wg sync.WaitGroup
	for i, dir := range dirs {
		if dir == "" {
			continue
		}
		wg.Go(func() { lists[i], _ = os.ReadDir(dir) })
	}
	wg.Wait()
	names := make(map[string]bool)
	for _, entries := range lists {
		for _, entry := range entries {
			if !entry.IsDir() {
				names[strings.ToLower(entry.Name())] = true
			}
		}
	}
	return names
}

func probePaths(specs []targetSpec) map[string]bool {
	found := make(map[string]bool)
	for _, s := range specs {
		for _, p := range s.paths {
			if pathExists(expandTargetPath(p)) {
				found[s.id] = true
				break
			}
		}
	}
	return found
}

func matchesUninstall(displayNames []string, needles []string) bool {
	for _, needle := range needles {
		n := strings.ToLower(needle)
		for _, name := range displayNames {
			if strings.HasPrefix(name, n) {
				return true
			}
		}
	}
	return false
}

// uninstallDisplayNames returns the lower-cased DisplayName of every program
// registered under the per-machine, per-user and 32-bit Uninstall keys.
func uninstallDisplayNames() []string {
	const path = `Software\Microsoft\Windows\CurrentVersion\Uninstall`
	sources := []struct {
		root registry.Key
		path string
	}{
		{registry.LOCAL_MACHINE, path},
		{registry.CURRENT_USER, path},
		{registry.LOCAL_MACHINE, `Software\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall`},
	}
	var names []string
	for _, src := range sources {
		key, err := registry.OpenKey(src.root, src.path, registry.ENUMERATE_SUB_KEYS|registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		subkeys, _ := key.ReadSubKeyNames(-1)
		key.Close()
		for _, sub := range subkeys {
			k, err := registry.OpenKey(src.root, src.path+`\`+sub, registry.QUERY_VALUE)
			if err != nil {
				continue
			}
			if name, _, err := k.GetStringValue("DisplayName"); err == nil && name != "" {
				names = append(names, strings.ToLower(name))
			}
			k.Close()
		}
	}
	return names
}

// expandTargetPath resolves the catalog's path tokens for this user.
func expandTargetPath(p string) string {
	if p == "" {
		return ""
	}
	replacements := []struct{ token, env string }{
		{"$LOCALAPPDATA", "LOCALAPPDATA"},
		{"$APPDATA", "APPDATA"},
		{"$PROGRAMFILES86", "ProgramFiles(x86)"},
		{"$PROGRAMFILES", "ProgramFiles"},
	}
	for _, r := range replacements {
		if strings.HasPrefix(p, r.token) {
			base := os.Getenv(r.env)
			if base == "" {
				return ""
			}
			return filepath.Join(base, strings.TrimPrefix(p, r.token))
		}
	}
	if strings.HasPrefix(p, "~") {
		home := detectHomeDir()
		if home == "" {
			return ""
		}
		return filepath.Join(home, strings.TrimPrefix(p, "~"))
	}
	return p
}
