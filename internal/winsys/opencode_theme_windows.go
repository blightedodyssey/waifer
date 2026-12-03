package winsys

import "maps"

// openCodeTheme builds OpenCode's legacy theme format. OpenCode fails to load a
// theme that lacks any key, so every one must map to a def.
func openCodeTheme(tokens, vars map[string]string) map[string]any {
	defs := maps.Clone(tokens)
	defs["muted"] = pal{vars}.get("muted", pal{vars}.get("bright_black", "#888888"))

	theme := make(map[string]map[string]string)
	for token, names := range map[string][]string{
		"accent":  {"primary", "accent", "border", "borderActive", "markdownHeading", "markdownListItem"},
		"bg":      {"background", "selectedListItemText"},
		"surface": {"backgroundPanel", "backgroundElement", "backgroundMenu", "borderSubtle", "diffAddedBg", "diffRemovedBg", "diffContextBg", "diffAddedLineNumberBg", "diffRemovedLineNumberBg"},
		"fg":      {"text", "markdownText", "markdownStrong", "markdownCodeBlock", "syntaxVariable", "syntaxPunctuation"},
		"muted":   {"textMuted", "diffContext", "diffLineNumber", "markdownHorizontalRule", "syntaxComment"},
		"red":     {"error", "diffRemoved", "diffHighlightRemoved"},
		"green":   {"success", "diffAdded", "diffHighlightAdded", "markdownCode", "syntaxString"},
		"yellow":  {"warning", "markdownBlockQuote", "markdownEmph", "syntaxNumber"},
		"blue":    {"markdownLink", "markdownImage", "syntaxFunction"},
		"purple":  {"secondary", "syntaxKeyword"},
		"cyan":    {"info", "diffHunkHeader", "markdownLinkText", "markdownListEnumeration", "markdownImageText", "syntaxType", "syntaxOperator"},
	} {
		for _, name := range names {
			theme[name] = map[string]string{"dark": token, "light": token}
		}
	}
	return map[string]any{"$schema": "https://opencode.ai/theme.json", "defs": defs, "theme": theme}
}
