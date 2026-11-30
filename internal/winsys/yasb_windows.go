//go:build windows

package winsys

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// ApplyYasbTheme reads the user's live styles.css, replaces all color values
// (hex, rgba, and CSS var() calls) with the active Aether palette, creates a
// backup, performs an atomic write back to styles.css so YASB's file
// watcher hot-reloads the new colours immediately, and invokes yasbc reload
// if the yasbc CLI is available.
func ApplyYasbTheme(vars map[string]string) error {
	if err := writeYasbTheme(vars); err != nil {
		return err
	}
	reloadYasb()
	return nil
}

func writeYasbTheme(vars map[string]string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("resolve user home: %w", err)
	}

	// Probe both possible YASB config locations in priority order.
	candidates := []string{filepath.Join(home, ".config", "yasb", "styles.css")}
	if appData := os.Getenv("APPDATA"); appData != "" {
		candidates = append(candidates, filepath.Join(appData, "yasb", "styles.css"))
	}
	if config := os.Getenv("YASB_CONFIG_HOME"); filepath.IsAbs(config) {
		candidates = []string{filepath.Join(config, "styles.css")}
	}

	var stylesPath string
	var original string
	for _, p := range candidates {
		if data, err := os.ReadFile(p); err == nil {
			stylesPath = p
			original = string(data)
			break
		} else if !os.IsNotExist(err) {
			return fmt.Errorf("read YASB styles.css: %w", err)
		}
	}

	// No existing file — fall back to primary path and create from template.
	if stylesPath == "" {
		stylesPath = candidates[0]
		original = defaultYasbStyles()
		if err := os.MkdirAll(filepath.Dir(stylesPath), 0o755); err != nil {
			return fmt.Errorf("create YASB config directory: %w", err)
		}
	}

	content := renderYasbStyles(original, vars)
	if content == original {
		return nil
	}
	backupPath := stylesPath + ".aether.bak"
	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		if err := os.WriteFile(backupPath, []byte(original), 0o644); err != nil {
			return fmt.Errorf("create styles.css backup: %w", err)
		}
	} else if err != nil {
		return fmt.Errorf("check styles.css backup: %w", err)
	}
	if err := writeFileAtomic(stylesPath, []byte(content)); err != nil {
		return fmt.Errorf("write styles.css: %w", err)
	}

	return nil
}

var (
	yasbPywalImport    = regexp.MustCompile(`(?m)^[ \t]*@import[ \t]+["'](?:\.\.[/\\])+\.cache[/\\]wal[/\\]colors\.css["'];?[ \t]*\r?\n?`)
	yasbManagedPalette = regexp.MustCompile(`(?s)/\* Waifer palette \*/.*?/\* End Waifer palette \*/\r?\n?`)
	yasbStaleImport    = regexp.MustCompile(`(?m)^[ \t]*@import[ \t]+["']aether-colors\.css["'];?[ \t]*\r?\n?`)
	yasbRoot           = regexp.MustCompile(`(?s):root\s*\{[^}]*\}`)
	yasbRootColor      = regexp.MustCompile(`--(bg|text|accent|border)-color\s*:\s*(#[\da-fA-F]{6})\s*;`)
)

func renderYasbStyles(original string, vars map[string]string) string {
	if yasbPywalImport.MatchString(original) || yasbManagedPalette.MatchString(original) {
		content := yasbManagedPalette.ReplaceAllString(original, "")
		content = yasbPywalImport.ReplaceAllString(content, "")
		var block strings.Builder
		block.WriteString("\n/* Waifer palette */\n:root {\n")
		for _, role := range []string{"background", "foreground", "cursor"} {
			fmt.Fprintf(&block, "    --%s: %s;\n", role, firstHex(vars[role], "#000000"))
		}
		for i := range 16 {
			role := "color" + strconv.Itoa(i)
			fmt.Fprintf(&block, "    --%s: %s;\n", role, firstHex(vars[role], "#000000"))
		}
		for _, token := range yasbSemanticTokens(vars) {
			fmt.Fprintf(&block, "    --%s: %s;\n", token[0], token[1])
		}
		block.WriteString("}\n/* End Waifer palette */\n")
		return strings.TrimRight(content, "\r\n") + "\n" + block.String()
	}

	content := yasbStaleImport.ReplaceAllString(original, "")
	colours := yasbColourMap(vars)
	hover := "rgba(" + hexToRGB(colours["text"]) + ", 0.05)"
	replacements := []string{
		"rgba(255, 255, 255, 0.05)", hover,
		"rgba(255,255,255,0.05)", hover,
	}
	for _, role := range []string{"bg", "text", "accent", "border"} {
		replacements = append(replacements, "var(--"+role+"-color)", colours[role])
	}
	for _, match := range yasbRootColor.FindAllStringSubmatch(yasbRoot.FindString(content), -1) {
		replacements = append(replacements, match[2], colours[match[1]])
		if match[1] == "text" {
			replacements = append(replacements, "rgba("+hexToRGB(match[2])+", 0.05)", hover)
		}
	}
	for _, hex := range []string{"#cba6f7", "#f5c2e7", "#9ccfd8", "#89b4fa"} {
		replacements = append(replacements, hex, colours["accent"], strings.ToUpper(hex), colours["accent"])
	}
	content = strings.NewReplacer(replacements...).Replace(content)
	return yasbRoot.ReplaceAllStringFunc(content, func(root string) string {
		return yasbRootColor.ReplaceAllStringFunc(root, func(property string) string {
			match := yasbRootColor.FindStringSubmatch(property)
			return "--" + match[1] + "-color: " + colours[match[1]] + ";"
		})
	})
}

func reloadYasb() {
	if executable, err := exec.LookPath("yasbc"); err == nil {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, executable, "reload")
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
		cmd.Stdout = io.Discard
		cmd.Stderr = io.Discard
		_ = cmd.Run() // best-effort; don't fail theme apply if reload errors
	}

}

// yasbSemanticTokens names palette roles so stylesheets can follow the theme's
// accent and status colours instead of a fixed ANSI slot such as --color6.
func yasbSemanticTokens(vars map[string]string) [][2]string {
	pick := func(role, slot string) string {
		return firstHex(vars[role], firstHex(vars[slot], "#000000"))
	}
	return [][2]string{
		{"accent", pick("accent", "color4")},
		{"surface", pick("lighter_bg", "color0")},
		{"muted", pick("bright_black", "color8")},
		{"selection", pick("selection_background", "color8")},
		{"success", pick("green", "color2")},
		{"warning", pick("yellow", "color3")},
		{"error", pick("red", "color1")},
		{"info", pick("blue", "color4")},
	}
}

// yasbColourMap builds the semantic colour table for YASB from the active
// Aether palette.
func yasbColourMap(vars map[string]string) map[string]string {
	m := map[string]string{
		"bg":     firstHex(vars["base00"], "#1e1e2e"),
		"text":   firstHex(vars["base05"], "#cdd6f4"),
		"accent": firstHex(vars["base0D"], "#89b4fa"),
		"border": firstHex(vars["base0E"], "#cba6f7"),
	}
	return m
}

func firstHex(value, fallback string) string {
	v := strings.TrimSpace(value)
	if v == "" || !strings.HasPrefix(v, "#") || len(v) != 7 {
		return fallback
	}
	return v
}

// hexToRGB converts "#RRGGBB" to "R, G, B" (decimal) for use in rgba().
func hexToRGB(hex string) string {
	hex = strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(hex) != 6 {
		return "205, 214, 244"
	}
	var r, g, b uint8
	fmt.Sscanf(hex, "%02x%02x%02x", &r, &g, &b)
	return fmt.Sprintf("%d, %d, %d", r, g, b)
}

// defaultYasbStyles returns a safe minimal QSS template when the user does
// not yet have a styles.css.  It uses CSS custom properties so the same
// replacement pipeline works for both fresh and existing files.
func defaultYasbStyles() string {
	return `:root {
    --bg-color: #1e1e2e;
    --text-color: #cdd6f4;
    --accent-color: #cba6f7;
    --border-color: #f5c2e7;
}

* {
    font-family: "JetBrainsMono Nerd Font", monospace;
    font-size: 13px;
    font-weight: bold;
    color: var(--text-color);
}

.yasb-bar {
    background-color: var(--bg-color);
    border-bottom: 2px solid var(--border-color);
}

.widget {
    padding: 0px 10px;
    margin: 0px 2px;
}

.systray-widget {
    padding: 0px 6px;
    background-color: transparent;
}

.systray-widget QWidget {
    background-color: transparent;
}

.shortcuts-menu {
    color: var(--accent-color);
    padding: 0px 8px;
}

.shortcuts-menu:hover {
    color: #9ccfd8;
    background-color: rgba(255, 255, 255, 0.05);
}
`
}
