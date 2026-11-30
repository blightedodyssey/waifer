package copilot

import (
	"fmt"
	"math"
	"regexp"
	"strings"

	"aether/internal/color"
)

// Palette contains the editor's 16 ANSI slots and semantic overrides.
type Palette struct {
	Colors         [16]string        `json:"palette"`
	ExtendedColors map[string]string `json:"extendedColors"`
	Name           string            `json:"name"`
}

type mood struct {
	label     string
	hue       float64
	chroma    float64
	accent    float64
	secondary float64
	// harmony is how far the six ANSI hues bend toward the mood's accent and
	// secondary hues: ~0.1 keeps a classic terminal set, 0.9 is monochrome.
	// Zero means unset (the model or the default decides).
	harmony float64
}

// harmonyPull maps the model's harmony answer to a hue pull.
var harmonyPull = map[string]float64{"full": .12, "complementary": .3, "analogous": .5, "monochrome": .85}

var presets = []struct {
	keyword string
	mood
}{
	{"dracula", mood{"Dracula", 287, .17, 302, 353, .12}},
	{"nord", mood{"Nord", 251, .095, 218, 158, .3}},
	{"gruvbox", mood{"Gruvbox", 61, .135, 79, 132, .3}},
	{"catppuccin", mood{"Catppuccin", 283, .115, 296, 356, .12}},
	{"tokyo night", mood{"Tokyo Night", 264, .16, 263, 310, .3}},
	{"cyberpunk", mood{"Cyberpunk", 295, .24, 337, 194, .3}},
	{"solarized", mood{"Solarized", 220, .10, 85, 245, .12}},
	{"grayscale", mood{"Grayscale", 260, .015, 260, 260, .85}},
	{"greyscale", mood{"Grayscale", 260, .015, 260, 260, .85}},
}

// moodWords shape the offline palette, but unlike presets they don't outrank
// the local model, which reads them in context ("sunset over the ocean").
var moodWords = []struct {
	keyword string
	mood
}{
	{"celtic", mood{"Celtic", 150, .10, 155, 85, .55}},
	{"forest", mood{"Forest", 145, .11, 140, 85, .5}},
	{"ocean", mood{"Ocean", 220, .12, 204, 183, .5}},
	{"autumn", mood{"Autumn", 55, .13, 49, 85, .5}},
	{"desert", mood{"Desert", 65, .09, 55, 30, .5}},
	{"synthwave", mood{"Synthwave", 300, .2, 328, 204, .3}},
	{"vaporwave", mood{"Vaporwave", 310, .16, 340, 190, .3}},
}

var namedHues = map[string]float64{
	"red": 26, "orange": 49, "gold": 85, "yellow": 105, "green": 144,
	"mint": 163, "teal": 183, "cyan": 204, "blue": 256, "indigo": 277,
	"violet": 296, "purple": 306, "magenta": 328, "pink": 350,
}

// hueSynonyms resolve common color words straight to a hue, so prompts like
// "lavender fields" don't depend on the small model's guess.
var hueSynonyms = map[string]float64{
	"crimson": 20, "scarlet": 26, "lava": 30, "fire": 35, "ember": 40, "coral": 40,
	"rust": 45, "peach": 55, "amber": 75, "olive": 110, "lime": 130,
	"emerald": 155, "jade": 160, "turquoise": 190,
	"navy": 262, "lavender": 296, "lilac": 300, "rose": 5, "cherry": 15,
}

var promptWords = regexp.MustCompile(`[\p{L}\p{N}]+`)

func validatePrompt(prompt string) (string, error) {
	trimmed := strings.TrimSpace(prompt)
	if trimmed == "" || len(trimmed) > 1000 {
		return "", fmt.Errorf("enter a palette description of 1–1000 bytes")
	}
	return trimmed, nil
}

// moodOptions are the prompt modifiers that shape a palette beyond its hues.
type moodOptions struct {
	pastel, muted, light, dark, highContrast, oled, monochrome bool
}

// Generate creates an OKLCH palette entirely in process.
func Generate(prompt string, light bool) (Palette, error) {
	prompt, err := validatePrompt(prompt)
	if err != nil {
		return Palette{}, err
	}
	style, opts, _ := parseMood(prompt)
	return buildMoodPalette(style, opts, light), nil
}

// parseMood reads presets, named hues and modifiers from the prompt. explicit
// reports whether the prompt named a preset or a hue, which then outranks the
// local model's interpretation.
func parseMood(prompt string) (style mood, opts moodOptions, explicit bool) {
	words := promptWords.FindAllString(strings.ToLower(prompt), -1)
	normalized := " " + strings.Join(words, " ") + " "
	has := func(term string) bool { return strings.Contains(normalized, " "+term+" ") }
	style = mood{"Mood palette", 268, .145, 278, 78, 0}
	for _, preset := range presets {
		if has(preset.keyword) {
			style, explicit = preset.mood, true
			break
		}
	}
	for _, word := range moodWords {
		if !explicit && has(word.keyword) {
			style = word.mood
			break
		}
	}
	count := 0
	for _, word := range words {
		hue, ok := namedHues[word]
		if !ok {
			hue, ok = hueSynonyms[word]
		}
		if !ok {
			continue
		}
		explicit = true
		if count == 0 {
			style.hue, style.accent = hue, hue
		} else if hue != style.accent {
			style.secondary = hue
			break
		}
		count++
	}
	opts = moodOptions{
		pastel: has("pastel"), muted: has("muted"), light: has("light"), dark: has("dark"),
		highContrast: has("high contrast"), oled: has("oled"),
		monochrome: has("monochrome") || has("monochromatic") || has("mono"),
	}
	return style, opts, explicit
}

func buildMoodPalette(style mood, opts moodOptions, light bool) Palette {
	if opts.pastel {
		style.chroma *= .65
	}
	if opts.muted {
		style.chroma *= .52
	}

	background, foreground, muted, vivid := .185, .93, .47, .73
	if light {
		background, foreground, muted, vivid = .97, .24, .59, .50
	}
	if opts.light && light {
		background = .99
	}
	if opts.dark && !light {
		background = .14
	}
	if opts.highContrast {
		background, foreground = .10, .98
		if light {
			background, foreground = .99, .13
		}
	}
	colors := [16]string{}
	colors[0] = moodHex(background, style.chroma*.11, style.hue)
	if opts.oled && !light {
		colors[0] = "#000000"
	}
	colors[7] = moodHex(foreground, style.chroma*.10, style.hue)
	colors[8] = moodHex(muted, style.chroma*.24, style.hue)
	bright := vivid + .10
	brightForeground := math.Min(1, foreground+.06)
	if light {
		bright = vivid - .10
		brightForeground = foreground - .09
	}
	colors[15] = moodHex(brightForeground, style.chroma*.08, style.hue)
	pull, anchors := style.harmony, []float64{style.accent, style.secondary}
	if pull == 0 {
		pull = harmonyPull["full"]
	}
	if opts.monochrome {
		pull, anchors = harmonyPull["monochrome"], []float64{style.hue}
	}
	paletteHues := [...]float64{27, 144, 91, 254, 314, 198}
	for i, hue := range paletteHues {
		// Bend each ANSI hue toward the nearest mood anchor, so the whole
		// set shares the mood instead of only the accent changing.
		shift := hueDelta(anchors[0], hue)
		for _, anchor := range anchors[1:] {
			if d := hueDelta(anchor, hue); math.Abs(d) < math.Abs(shift) {
				shift = d
			}
		}
		hue += shift * pull
		colors[i+1] = moodHex(vivid, style.chroma, hue)
		colors[i+9] = moodHex(bright, style.chroma*.83, hue)
	}
	return makePalette(colors, moodHex(vivid, style.chroma, style.accent), moodHex(vivid, style.chroma, style.secondary), style.label, light)
}

// hueDelta is the signed shortest turn from hue to target, in degrees.
func hueDelta(target, hue float64) float64 {
	return math.Mod(target-hue+540, 360) - 180
}

func moodHex(lightness, chroma, hue float64) string {
	return color.GamutMappedHex(color.OKLCH{L: lightness, C: chroma, H: hue})
}

func makePalette(colors [16]string, accent, secondary, label string, light bool) Palette {
	background := colors[0]
	bg := color.HexToOKLCH(background)
	if light && bg.L < .85 {
		colors[0] = moodHex(.95, bg.C, bg.H)
	} else if !light && bg.L > .35 {
		colors[0] = moodHex(.22, bg.C, bg.H)
	}
	background = colors[0]
	for i := 1; i < len(colors); i++ {
		minimum := 4.5
		if i == 7 || i == 15 {
			minimum = 7
		} else if i == 8 {
			minimum = 3
		}
		colors[i] = color.AccessibleText(colors[i], background, minimum)
	}
	accent = color.AccessibleText(accent, background, 4.5)
	secondary = color.AccessibleText(secondary, background, 4.5)
	selectionForeground := color.AccessibleText(background, accent, 4.5)
	return Palette{Colors: colors, Name: label, ExtendedColors: map[string]string{
		"accent": accent, "accent_secondary": secondary, "cursor": colors[7],
		"selection_background": accent, "selection_foreground": selectionForeground,
	}}
}
