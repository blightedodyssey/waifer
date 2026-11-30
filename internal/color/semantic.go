package color

import "math"

// Semantic defines surface, text, accent, and selection roles in sRGB hex.
type Semantic struct {
	Darker, Dark, Base, Lighter string
	Muted, Foreground, Bright   string
	Accent, Secondary           string
	Selection, SelectionText    string
}

// GamutMappedHex reduces OKLCH chroma while preserving hue and lightness.
func GamutMappedHex(lch OKLCH) string {
	lch.L = clamp01(lch.L)
	lch.C = math.Max(0, lch.C)
	if inSRGB(lch) {
		return OKLCHToHex(lch)
	}
	low, high := 0.0, lch.C
	for range 16 {
		lch.C = (low + high) * 0.5
		if inSRGB(lch) {
			low = lch.C
		} else {
			high = lch.C
		}
	}
	lch.C = low
	return OKLCHToHex(lch)
}

func inSRGB(lch OKLCH) bool {
	rgb := oklabToLinearRGB(OKLCHToOKLab(lch))
	const tolerance = 0.0000002
	return rgb.R >= -tolerance && rgb.R <= 1+tolerance &&
		rgb.G >= -tolerance && rgb.G <= 1+tolerance &&
		rgb.B >= -tolerance && rgb.B <= 1+tolerance
}

// AccessibleText preserves the supplied color when possible, or shifts its
// lightness toward the nearest endpoint capable of meeting the contrast ratio.
// If neither endpoint can meet the ratio, it returns the higher-contrast one.
func AccessibleText(foreground, background string, minimum float64) string {
	if ContrastRatio(foreground, background) >= minimum {
		return foreground
	}
	source := HexToOKLCH(foreground)
	blackRatio := ContrastRatio("#000000", background)
	whiteRatio := ContrastRatio("#ffffff", background)
	end := 0.0
	if whiteRatio >= minimum && (blackRatio < minimum || source.L >= 0.5) {
		end = 1
	} else if blackRatio < minimum && whiteRatio > blackRatio {
		end = 1
	}
	candidate := source
	candidate.L = end
	best := GamutMappedHex(candidate)
	low, high := 0.0, 1.0
	for range 16 {
		mid := (low + high) * 0.5
		candidate.L = source.L + (end-source.L)*mid
		hex := GamutMappedHex(candidate)
		if ContrastRatio(hex, background) >= minimum {
			best, high = hex, mid
		} else {
			low = mid
		}
	}
	return best
}

// NewSemantic derives accessible roles for a given mode. When an input
// background cannot support AAA text, the base moves toward the mode's pole.
func NewSemantic(background, foreground, accent, secondary string, light bool) Semantic {
	pole, ink, direction := "#000000", "#ffffff", 1.0
	if light {
		pole, ink, direction = ink, pole, -1
	}
	base := HexToOKLCH(background)
	background = GamutMappedHex(base)
	if ContrastRatio(ink, background) < 7 {
		original := base
		low, high := 0.0, 1.0
		background = pole
		for range 16 {
			mid := (low + high) * 0.5
			base.L = original.L + (HexToOKLCH(pole).L-original.L)*mid
			candidate := GamutMappedHex(base)
			if ContrastRatio(ink, candidate) >= 7 {
				background, high = candidate, mid
			} else {
				low = mid
			}
		}
	}
	base = HexToOKLCH(background)
	surface := func(offset float64) string {
		tone := base
		tone.L += direction * offset
		return GamutMappedHex(tone)
	}
	text := AccessibleText(foreground, background, 7)
	muted := HexToOKLCH(text)
	muted.L += (base.L - muted.L) * 0.35
	if secondary == "" {
		rotated := HexToOKLCH(accent)
		rotated.H += 38
		secondary = GamutMappedHex(rotated)
	}
	selection := HexToOKLCH(accent)
	selection.L = base.L + direction*0.12
	selection.C *= 0.54
	selectionHex := GamutMappedHex(selection)
	selectionHex = AccessibleText(selectionHex, ink, 7)
	return Semantic{
		Darker: surface(-0.055), Dark: surface(-0.025), Base: background,
		Lighter: surface(0.055), Muted: AccessibleText(GamutMappedHex(muted), background, 4.5),
		Foreground: text, Bright: ink,
		Accent:    AccessibleText(accent, background, 4.5),
		Secondary: AccessibleText(secondary, background, 4.5),
		Selection: selectionHex, SelectionText: ink,
	}
}
