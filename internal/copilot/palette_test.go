package copilot

import (
	"math"
	"testing"

	"aether/internal/color"
)

func TestMoodPaletteModesAndContrast(t *testing.T) {
	for _, prompt := range []string{"dracula", "nord", "gruvbox", "catppuccin", "tokyo night", "cyberpunk", "violet and gold", "pastel", "muted", "OLED high contrast", "solarized", "celtic", "forest", "monochrome", "grayscale", "synthwave"} {
		t.Run(prompt, func(t *testing.T) {
			for _, light := range []bool{false, true} {
				got, err := Generate(prompt, light)
				if err != nil {
					t.Fatal(err)
				}
				for i, hex := range got.Colors {
					if len(hex) != 7 || !color.IsHexColor(hex) {
						t.Fatalf("slot %d: invalid color %q", i, hex)
					}
				}
				bg, fg := got.Colors[0], got.Colors[7]
				if (color.HexToOKLCH(bg).L > color.HexToOKLCH(fg).L) != light {
					t.Fatalf("unexpected background %s and foreground %s for light=%t", bg, fg, light)
				}
				if ratio := color.ContrastRatio(bg, fg); ratio < 7 {
					t.Fatalf("foreground contrast %.2f", ratio)
				}
				if ratio := color.ContrastRatio(bg, got.ExtendedColors["accent"]); ratio < 4.5 {
					t.Fatalf("accent contrast %.2f", ratio)
				}
				if ratio := color.ContrastRatio(got.ExtendedColors["selection_background"], got.ExtendedColors["selection_foreground"]); ratio < 4.5 {
					t.Fatalf("selection contrast %.2f", ratio)
				}
			}
		})
	}
}

func TestNamedMoodsProduceDistinctPalettes(t *testing.T) {
	dracula, _ := Generate("dracula", false)
	nord, _ := Generate("nord", false)
	if dracula.Colors == nord.Colors || dracula.ExtendedColors["accent"] == nord.ExtendedColors["accent"] {
		t.Fatal("distinct moods produced the same colors")
	}
}

func BenchmarkMoodPalette(b *testing.B) {
	for b.Loop() {
		if _, err := Generate("muted dark violet and gold", false); err != nil {
			b.Fatal(err)
		}
	}
}

// hueSpread is the mean distance of the six ANSI hues from a target hue.
func hueSpread(p Palette, target float64) float64 {
	total := 0.0
	for i := 1; i <= 6; i++ {
		total += math.Abs(hueDelta(target, color.HexToOKLCH(p.Colors[i]).H))
	}
	return total / 6
}

func TestMoodsTintTheWholeANSISet(t *testing.T) {
	classic, _ := Generate("green", false)
	for _, prompt := range []string{"celtic", "forest", "green monochrome"} {
		got, _ := Generate(prompt, false)
		if hueSpread(got, 150) >= hueSpread(classic, 150)-15 {
			t.Errorf("%s: ANSI hues barely lean toward green (%.0f vs classic %.0f)", prompt, hueSpread(got, 150), hueSpread(classic, 150))
		}
	}
	gray, _ := Generate("grayscale", false)
	for i, hex := range gray.Colors {
		if c := color.HexToOKLCH(hex).C; c > .05 {
			t.Errorf("grayscale slot %d %s has chroma %.3f", i, hex, c)
		}
	}
}

func TestModelHarmonyBendsThePalette(t *testing.T) {
	full, err := ParseModelPalette(`{"hue":"blue","secondary":"teal","saturation":"balanced","depth":"deep","harmony":"full"}`, "stormy night", false)
	if err != nil {
		t.Fatal(err)
	}
	mono, err := ParseModelPalette(`{"hue":"blue","secondary":"teal","saturation":"balanced","depth":"deep","harmony":"monochrome"}`, "stormy night", false)
	if err != nil {
		t.Fatal(err)
	}
	if hueSpread(mono, 256) >= hueSpread(full, 256)-20 {
		t.Errorf("monochrome harmony did not pull hues: %.0f vs %.0f", hueSpread(mono, 256), hueSpread(full, 256))
	}
	if _, err := ParseModelPalette(`{"hue":"blue","secondary":"teal","saturation":"balanced","depth":"deep","harmony":"plaid"}`, "x", false); err == nil {
		t.Error("unknown harmony accepted")
	}
}
