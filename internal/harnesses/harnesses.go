// Package harnesses applies Aether themes to AI agent harnesses (OpenCode, Hermes,
// Pi, Claude Code, Jan, Aider) with a strict safe-merge contract: read existing
// config, skip on malformed data, backup before write, only touch theme keys.
package harnesses

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// HarnessInfo describes a detected AI harness installation.
type HarnessInfo struct {
	Name    string `json:"name"`
	Display string `json:"display"`
	// Path is the theme/config directory for that harness.
	Path    string `json:"path"`
	HasData bool   `json:"hasData"`
}

// DetectedHarnesses holds the full scan result for the UI.
type DetectedHarnesses struct {
	Harnesses []HarnessInfo `json:"harnesses"`
}

// ThemeResult reports what was applied and any warnings.
type ThemeResult struct {
	Applied  []string
	Warnings []string
}

var harnessRegistry = []struct {
	name    string
	display string
	detect  func() (string, bool)
	apply   func(map[string]string) ([]string, []string)
}{
	{name: "opencode", display: "OpenCode", detect: detectOpenCode, apply: applyOpenCode},
	{name: "hermes", display: "Hermes", detect: detectHermes, apply: applyHermes},
	{name: "pi", display: "Pi", detect: detectPi, apply: applyPi},
	{name: "claude-code", display: "Claude Code", detect: detectClaudeCode, apply: applyClaudeCode},
	{name: "jan", display: "Jan", detect: detectJan, apply: applyJan},
	{name: "aider", display: "Aider", detect: detectAider, apply: applyAider},
}

// Detect scans the filesystem for installed harnesses.
func Detect() DetectedHarnesses {
	var harnesses []HarnessInfo
	for _, h := range harnessRegistry {
		path, ok := h.detect()
		info := HarnessInfo{Name: h.name, Display: h.display, Path: path, HasData: ok}
		harnesses = append(harnesses, info)
	}
	return DetectedHarnesses{Harnesses: harnesses}
}

// ApplyTheme applies the Aether palette to all enabled harnesses.
func ApplyTheme(vars map[string]string, enabled map[string]bool) ThemeResult {
	var applied []string
	var warnings []string
	for _, h := range harnessRegistry {
		if !enabled[h.name] {
			continue
		}
		a, w := h.apply(vars)
		if len(a) == 0 && len(w) == 0 {
			w = append(w, h.name+": no supported installation or configuration found")
		}
		applied = append(applied, a...)
		warnings = append(warnings, w...)
	}
	return ThemeResult{Applied: applied, Warnings: warnings}
}

// --- safe merge helpers ---

// safeMergeJSON reads an existing JSON file, unmarshals it, calls updater on
// the map, marshals back, backs up the original, then writes atomically.
// If the file is missing, updater runs on an empty map and a new file is created.
// If unparseable, returns an error without writing anything.
func safeMergeJSON(path string, updater func(map[string]interface{}) error) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create parent dir: %w", err)
	}

	var data map[string]interface{}
	if raw, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(raw, &data); err != nil {
			return fmt.Errorf("existing config is malformed: %w", err)
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("read existing config: %w", err)
	}
	if data == nil {
		data = make(map[string]interface{})
	}

	if err := updater(data); err != nil {
		return err
	}

	out, err := jsonMarshal(data)
	if err != nil {
		return fmt.Errorf("marshal updated config: %w", err)
	}

	return backupAndWrite(path, out)
}

// safeMergeYAML reads existing YAML, calls updater for theme-specific keys,
// preserves all other keys, backs up, writes atomically.
func safeMergeYAML(path string, updater func(map[string]interface{}) error) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create parent dir: %w", err)
	}

	var data map[string]interface{}
	if raw, err := os.ReadFile(path); err == nil {
		var err2 error
		data, err2 = parseYAML(string(raw))
		if err2 != nil {
			return fmt.Errorf("existing config is malformed: %w", err2)
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("read existing config: %w", err)
	}
	if data == nil {
		data = make(map[string]interface{})
	}

	if err := updater(data); err != nil {
		return err
	}

	out := []byte(marshalYAML(data))
	return backupAndWrite(path, out)
}

// safeMergeJSONC reads an existing JSON / JSONC file, strips comments,
// unmarshals it, calls updater on the map, marshals back, backs up the
// original, then writes atomically. It is like safeMergeJSON but tolerates
// JSONC syntax (// and /* */ comments, trailing commas).
func safeMergeJSONC(path string, updater func(map[string]interface{}) error) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create parent dir: %w", err)
	}

	var data map[string]interface{}
	if raw, err := os.ReadFile(path); err == nil {
		cleaned := removeTrailingCommas(stripJSONComments(raw))
		if err := json.Unmarshal(cleaned, &data); err != nil {
			return fmt.Errorf("existing config is malformed: %w", err)
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("read existing config: %w", err)
	}
	if data == nil {
		data = make(map[string]interface{})
	}

	if err := updater(data); err != nil {
		return err
	}

	out, err := jsonMarshal(data)
	if err != nil {
		return fmt.Errorf("marshal updated config: %w", err)
	}

	return backupAndWrite(path, out)
}

func stripJSONComments(data []byte) []byte {
	data = []byte(strings.TrimPrefix(string(data), "\ufeff"))
	out := make([]byte, 0, len(data))
	inString, escaped := false, false
	for i := 0; i < len(data); i++ {
		c := data[i]
		if inString {
			out = append(out, c)
			switch {
			case escaped:
				escaped = false
			case c == '\\':
				escaped = true
			case c == '"':
				inString = false
			}
			continue
		}
		switch {
		case c == '"':
			inString = true
			out = append(out, c)
		case c == '/' && i+1 < len(data) && data[i+1] == '/':
			for i < len(data) && data[i] != '\n' {
				i++
			}
			if i < len(data) {
				out = append(out, '\n')
			}
		case c == '/' && i+1 < len(data) && data[i+1] == '*':
			i += 2
			for i+1 < len(data) && !(data[i] == '*' && data[i+1] == '/') {
				i++
			}
			i++ // skip closing /
		default:
			out = append(out, c)
		}
	}
	return out
}

func removeTrailingCommas(data []byte) []byte {
	out := make([]byte, 0, len(data))
	inString, escaped := false, false
	for i := 0; i < len(data); i++ {
		c := data[i]
		if inString {
			out = append(out, c)
			switch {
			case escaped:
				escaped = false
			case c == '\\':
				escaped = true
			case c == '"':
				inString = false
			}
			continue
		}
		if c == '"' {
			inString = true
			out = append(out, c)
			continue
		}
		if c == ',' {
			j := i + 1
			for j < len(data) && strings.ContainsRune(" \t\r\n", rune(data[j])) {
				j++
			}
			if j < len(data) && (data[j] == '}' || data[j] == ']') {
				continue
			}
		}
		out = append(out, c)
	}
	return out
}

// backupAndWrite keeps the first pre-Waifer version before writing atomically.
func backupAndWrite(path string, data []byte) error {
	raw, err := os.ReadFile(path)
	if err == nil {
		if string(raw) == string(data) {
			return nil
		}
		backup := path + ".aether.bak"
		if _, err := os.Stat(backup); os.IsNotExist(err) {
			if err := os.WriteFile(backup, raw, 0o600); err != nil {
				return fmt.Errorf("backup failed: %w", err)
			}
		} else if err != nil {
			return fmt.Errorf("check backup: %w", err)
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	return writeFileAtomic(path, data)
}

func writeFileAtomic(path string, data []byte) error {
	tmp := path + ".aether-tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func safeHex(v string) string {
	v = strings.TrimSpace(v)
	if v == "" || !strings.HasPrefix(v, "#") {
		if v == "" {
			return "#000000"
		}
		return "#" + v
	}
	return v
}

func firstHex(value, fallback string) string {
	v := strings.TrimSpace(value)
	if v == "" || !strings.HasPrefix(v, "#") || len(v) != 7 {
		return fallback
	}
	return v
}

func jsonMarshal(v interface{}) ([]byte, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

func homeDir() string {
	h, _ := os.UserHomeDir()
	if h == "" {
		h = "."
	}
	return h
}

func timestampBackupName(path string) string {
	ext := filepath.Ext(path)
	base := strings.TrimSuffix(path, ext)
	return fmt.Sprintf("%s.aether.bak.%d%s", base, time.Now().Unix(), ext)
}
