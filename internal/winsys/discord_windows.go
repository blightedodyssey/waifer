//go:build windows

package winsys

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const discordThemeFileName = "aether.theme.css"

// ApplyDiscord writes the generated Vencord/Discord theme to Vencord, Vesktop,
// and BetterDiscord theme directories when present, and syncs Vencord's
// settings/quickCss.css if Vencord is installed.
func ApplyDiscord(vars map[string]string, themeDir string) error {
	css := renderDiscordCSS(themeDir, vars)
	appData := appDataDir()
	if strings.TrimSpace(appData) == "" {
		return fmt.Errorf("APPDATA is not set")
	}

	clientDirs := []struct {
		root      string
		themesDir string
		quickCSS  string
	}{
		{
			root:      filepath.Join(appData, "Vencord"),
			themesDir: filepath.Join(appData, "Vencord", "themes"),
			quickCSS:  filepath.Join(appData, "Vencord", "settings", "quickCss.css"),
		},
		{
			root:      filepath.Join(appData, "Vesktop"),
			themesDir: filepath.Join(appData, "Vesktop", "themes"),
			quickCSS:  filepath.Join(appData, "Vesktop", "settings", "quickCss.css"),
		},
		{
			root:      filepath.Join(appData, "BetterDiscord"),
			themesDir: filepath.Join(appData, "BetterDiscord", "themes"),
		},
	}

	if local := os.Getenv("LOCALAPPDATA"); local != "" && !strings.EqualFold(local, appData) {
		root := filepath.Join(local, "Vencord")
		clientDirs = append(clientDirs, struct{ root, themesDir, quickCSS string }{
			root, filepath.Join(root, "themes"), filepath.Join(root, "settings", "quickCss.css"),
		})
	}

	installedCount := 0
	var errs []error
	for _, client := range clientDirs {
		if info, err := os.Stat(client.root); err != nil || !info.IsDir() {
			continue
		}
		if err := writeDiscordClientTheme(client.themesDir, client.quickCSS, css); err != nil {
			errs = append(errs, err)
		}
		installedCount++
	}

	if installedCount == 0 {
		return fmt.Errorf("no Vencord, Vesktop, or BetterDiscord configuration found")
	}

	return errors.Join(errs...)
}

func writeDiscordClientTheme(themesDir, quickCSSPath string, css []byte) error {
	if err := os.MkdirAll(themesDir, 0o755); err != nil {
		return fmt.Errorf("create Discord themes directory %s: %w", themesDir, err)
	}
	themePath := filepath.Join(themesDir, discordThemeFileName)
	if quickCSSPath != "" {
		previous, err := os.ReadFile(themePath)
		if err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("read previous Discord theme: %w", err)
		}
		if err := mergeDiscordQuickCSS(quickCSSPath, css, previous); err != nil {
			return fmt.Errorf("write Vencord quickCss.css: %w", err)
		}
	}
	if err := writeFileAtomic(themePath, css); err != nil {
		return fmt.Errorf("write Discord theme %s: %w", themePath, err)
	}
	return nil
}

func mergeDiscordQuickCSS(path string, css, previous []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	raw, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	const start = "/* Waifer managed theme */\n"
	const end = "/* End Waifer managed theme */\n"
	user := raw
	before, managed, hasManaged := bytes.Cut(raw, []byte(start))
	if hasManaged {
		_, after, foundEnd := bytes.Cut(managed, []byte(end))
		if !foundEnd {
			return fmt.Errorf("could not find the end of the Waifer managed CSS")
		}
		user = append(bytes.Clone(before), after...)
	} else if len(previous) > 0 && bytes.HasPrefix(raw, previous) {
		user = raw[len(previous):]
	}
	// Put custom CSS last so it can override the generated palette.
	out := []byte(start)
	out = append(out, bytes.TrimRight(css, "\r\n")...)
	out = append(out, '\n')
	out = append(out, end...)
	out = append(out, user...)
	if bytes.Equal(raw, out) {
		return nil
	}
	backup := path + ".aether-backup"
	if _, backupErr := os.Stat(backup); os.IsNotExist(backupErr) {
		if err == nil {
			if err := copyFile(path, backup); err != nil {
				return fmt.Errorf("back up existing quick CSS: %w", err)
			}
		}
	} else if backupErr != nil {
		return backupErr
	}
	return writeFileAtomic(path, out)
}

func renderDiscordCSS(themeDir string, vars map[string]string) []byte {
	if themeDir != "" {
		if data, err := os.ReadFile(filepath.Join(themeDir, "vencord.theme.css")); err == nil && len(data) > 0 {
			return data
		}
	}
	c := func(key, fallback string) string {
		if v := normalizeHex(vars[key]); v != "" {
			return v
		}
		return fallback
	}
	content := fmt.Sprintf(`/**
* @name base16 Discord
* @author @bypass_
* @version 0.1.0
* @description Built using Aether and Pywal
* @source https://github.com/imbypass/base16-Discord
**/

/* import the parent */
@import url('https://imbypass.github.io/base16-discord/omarchy-discord.theme.css');

:root {
    --color00: %s;
    --color01: %s;
    --color02: %s;
    --color03: %s;
    --color04: %s;
    --color05: %s;
    --color06: %s;
    --color07: %s;
    --color08: %s;
    --color09: %s;
    --color10: %s;
    --color11: %s;
    --color12: %s;
    --color13: %s;
    --color14: %s;
    --color15: %s;
}
`,
		c("black", "#101014"),
		c("red", "#f38ba8"),
		c("green", "#a6e3a1"),
		c("yellow", "#f9e2af"),
		c("blue", "#89b4fa"),
		c("magenta", "#cba6f7"),
		c("cyan", "#94e2d5"),
		c("white", "#cdd6f4"),
		c("bright_black", "#45475a"),
		c("bright_red", "#f38ba8"),
		c("bright_green", "#a6e3a1"),
		c("bright_yellow", "#f9e2af"),
		c("bright_blue", "#89b4fa"),
		c("bright_magenta", "#cba6f7"),
		c("bright_cyan", "#94e2d5"),
		c("bright_white", "#ffffff"),
	)
	return []byte(content)
}

func restoreDiscordTheme() error {
	appData := appDataDir()
	if strings.TrimSpace(appData) == "" {
		return nil
	}
	for _, client := range []string{"Vencord", "Vesktop", "BetterDiscord"} {
		themePath := filepath.Join(appData, client, "themes", discordThemeFileName)
		_ = os.Remove(themePath)
		quickCSS := filepath.Join(appData, client, "settings", "quickCss.css")
		_ = restoreBackup(quickCSS)
	}
	return nil
}
