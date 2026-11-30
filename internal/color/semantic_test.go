package color

import (
	"math"
	"testing"
)

func TestGamutMappedHexPreservesLightnessAndHue(t *testing.T) {
	want := OKLCH{L: 0.65, C: 0.42, H: 280}
	got := HexToOKLCH(GamutMappedHex(want))
	if math.Abs(got.L-want.L) > 0.005 || math.Abs(got.H-want.H) > 2 || got.C >= want.C {
		t.Fatalf("in-gamut color = %+v, source = %+v", got, want)
	}
}

func TestSemanticContrast(t *testing.T) {
	for _, light := range []bool{false, true} {
		for _, base := range []string{"#101018", "#818181", "#f4f4f8"} {
			s := NewSemantic(base, base, "#8267f3", "#e5a93b", light)
			for _, pair := range []struct {
				text, background string
				ratio            float64
			}{
				{s.Foreground, s.Base, 7},
				{s.Muted, s.Base, 4.5},
				{s.Accent, s.Base, 4.5},
				{s.SelectionText, s.Selection, 7},
			} {
				if ratio := ContrastRatio(pair.text, pair.background); ratio < pair.ratio {
					t.Errorf("light=%v, %s on %s = %.2f, want %.1f", light, pair.text, pair.background, ratio, pair.ratio)
				}
			}
		}
	}
}
