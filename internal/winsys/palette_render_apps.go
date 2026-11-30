package winsys

// Renderers for app, notes and desktop-widget targets. See palette_render.go.

import (
	"fmt"
	"strings"
)

func renderVesktop(p pal) []paletteFile {
	body := fmt.Sprintf(`/**
 * @name Waifer
 * @author Waifer
 * @description %s from the active palette.
 */
:root, .theme-dark, .theme-light, .visual-refresh {
    --background-primary: %s;
    --background-secondary: %s;
    --background-secondary-alt: %s;
    --background-tertiary: %s;
    --background-floating: %s;
    --text-normal: %s;
    --text-muted: %s;
    --header-primary: %s;
    --interactive-normal: %s;
    --brand-experiment: %s;
    --brand-500: %s;
    --text-link: %s;
}
`, waiferMarker, p.bg(), p.bg2(), p.bg2(), p.bg(), p.bg2(), p.fg(), p.dim(), p.fg(), p.fg(), p.accent(), p.accent(), p.accent())
	return []paletteFile{{path: `$APPDATA\Vesktop\themes\waifer.theme.css`, content: body}}
}

func renderSpicetify(p pal) []paletteFile {
	body := fmt.Sprintf(`; %s
[Waifer]
text               = %s
subtext            = %s
main               = %s
sidebar            = %s
player             = %s
card               = %s
shadow             = 000000
selected-row       = %s
button             = %s
button-active      = %s
button-disabled    = %s
tab-active         = %s
notification       = %s
notification-error = %s
misc               = %s
`, waiferMarker, noHash(p.fg()), noHash(p.dim()), noHash(p.bg()), noHash(p.bg2()), noHash(p.bg()), noHash(p.bg2()),
		noHash(p.fg()), noHash(p.accent()), noHash(p.accent()), noHash(p.dim()), noHash(p.bg2()), noHash(p.accent()),
		noHash(p.get("red", "#ff5555")), noHash(p.dim()))
	return []paletteFile{{path: `$APPDATA\spicetify\Themes\Waifer\color.ini`, content: body}}
}

func renderYazi(p pal) []paletteFile {
	c := p.ansi(false)
	body := fmt.Sprintf(`# %s
[mgr]
cwd = { fg = "%s" }
hovered = { fg = "%s", bg = "%s" }
preview_hovered = { underline = true }
border_style = { fg = "%s" }

[filetype]
rules = [
    { mime = "image/*", fg = "%s" },
    { mime = "video/*", fg = "%s" },
    { mime = "audio/*", fg = "%s" },
    { name = "*/", fg = "%s" },
]
`, waiferMarker, c[6], p.bg(), p.accent(), p.dim(), c[3], c[5], c[2], c[4])
	return []paletteFile{{path: `$APPDATA\yazi\config\theme.toml`, content: body}}
}

func renderJoplin(p pal) []paletteFile {
	note := fmt.Sprintf(`body { background: %s; color: %s; }
a { color: %s; }
code, pre { background: %s; }
`, p.bg(), p.fg(), p.accent(), p.bg2())
	chrome := fmt.Sprintf(`.rli-sideBar, .rli-noteList { background-color: %s !important; color: %s !important; }
.rli-editor { background-color: %s !important; }
.rli-noteList .list-item.-selected { box-shadow: inset 3px 0 0 %s !important; }
`, p.bg2(), p.fg(), p.bg(), p.accent())
	return []paletteFile{
		{path: `~\.config\joplin-desktop\userstyle.css`, content: note, cssBlock: true},
		{path: `~\.config\joplin-desktop\userchrome.css`, content: chrome, cssBlock: true},
	}
}

func renderRainmeter(p pal) []paletteFile {
	var b strings.Builder
	fmt.Fprintf(&b, "; %s\n[Variables]\nWaiferBackground=%s\nWaiferSurface=%s\nWaiferForeground=%s\nWaiferMuted=%s\nWaiferAccent=%s\n",
		waiferMarker, rgbTriplet(p.bg()), rgbTriplet(p.bg2()), rgbTriplet(p.fg()), rgbTriplet(p.dim()), rgbTriplet(p.accent()))
	for i, v := range p.ansi(false) {
		fmt.Fprintf(&b, "WaiferColor%d=%s\n", i, rgbTriplet(v))
	}
	return []paletteFile{{path: `~\Documents\Rainmeter\Skins\Waifer\@Resources\colors.inc`, content: b.String()}}
}
