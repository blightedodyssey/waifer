package harnesses

import (
	"fmt"
	"os"
	"path/filepath"
)

func detectPi() (string, bool) {
	dir := filepath.Join(homeDir(), ".pi", "agent")
	if _, err := os.Stat(dir); err == nil {
		return dir, true
	}
	return "", false
}

func applyPi(vars map[string]string) ([]string, []string) {
	piDir := filepath.Join(homeDir(), ".pi", "agent")
	if _, err := os.Stat(piDir); os.IsNotExist(err) {
		return nil, nil
	}

	var applied []string
	var warnings []string

	bg := firstHex(vars["background"], "#1e1e2e")
	fg := firstHex(vars["foreground"], "#cdd6f4")
	accent := firstHex(vars["accent"], "#89b4fa")
	surface := firstHex(vars["dark_bg"], "#181825")
	muted := firstHex(vars["bright_black"], "#45475a")
	red := firstHex(vars["base08"], "#f38ba8")
	green := firstHex(vars["base0B"], "#a6e3a1")
	yellow := firstHex(vars["base0A"], "#f9e2af")
	cyan := firstHex(vars["base0C"], "#94e2d5")
	purple := firstHex(vars["base0E"], "#cba6f7")
	appearance := "dark"
	if vars["theme_type"] == "light" {
		appearance = "light"
	}

	// 1. Write theme JSON
	themeDir := filepath.Join(piDir, "themes")
	if err := os.MkdirAll(themeDir, 0o755); err != nil {
		warnings = append(warnings, fmt.Sprintf("pi themes dir: %v", err))
		return applied, warnings
	}

	theme := map[string]interface{}{
		"name":       "aether",
		"appearance": appearance,
		"colors": map[string]string{
			"accent": accent, "border": muted, "borderAccent": accent, "borderMuted": muted,
			"success": green, "error": red, "warning": yellow,
			"muted": muted, "dim": muted, "text": fg, "thinkingText": muted,
			"selectedBg": surface, "userMessageBg": surface, "userMessageText": fg,
			"customMessageBg": surface, "customMessageText": fg, "customMessageLabel": accent,
			"toolPendingBg": bg, "toolSuccessBg": surface, "toolErrorBg": surface,
			"toolTitle": accent, "toolOutput": fg,
			"mdHeading": accent, "mdLink": accent, "mdLinkUrl": cyan, "mdCode": green,
			"mdCodeBlock": fg, "mdCodeBlockBorder": muted, "mdQuote": fg,
			"mdQuoteBorder": muted, "mdHr": muted, "mdListBullet": accent,
			"toolDiffAdded": green, "toolDiffRemoved": red, "toolDiffContext": fg,
			"syntaxComment": muted, "syntaxKeyword": purple, "syntaxFunction": accent,
			"syntaxVariable": fg, "syntaxString": green, "syntaxNumber": yellow,
			"syntaxType": cyan, "syntaxOperator": purple, "syntaxPunctuation": fg,
			"thinkingOff": muted, "thinkingMinimal": muted, "thinkingLow": cyan,
			"thinkingMedium": accent, "thinkingHigh": purple, "thinkingXhigh": red,
			"bashMode": yellow,
		},
	}

	themeData, _ := jsonMarshal(theme)
	themePath := filepath.Join(themeDir, "aether.json")
	if err := writeFileAtomic(themePath, themeData); err != nil {
		warnings = append(warnings, fmt.Sprintf("pi theme file: %v", err))
		return applied, warnings
	}
	applied = append(applied, "pi-theme")

	// 2. Safely update settings.json "theme" key only
	settingsPath := filepath.Join(piDir, "settings.json")
	if err := safeMergeJSON(settingsPath, func(data map[string]interface{}) error {
		data["theme"] = "aether"
		return nil
	}); err != nil {
		warnings = append(warnings, fmt.Sprintf("pi settings.json: %v", err))
	} else {
		applied = append(applied, "pi-config")
	}

	return applied, warnings
}
