package colormath

import (
	"math"
	"testing"
)

func TestParseHex(t *testing.T) {
	tests := []struct {
		hex      string
		expected RGB
	}{
		{"#ffffff", RGB{255, 255, 255}},
		{" #ffffff ", RGB{255, 255, 255}},
		{"000000", RGB{0, 0, 0}},
		{"#0f766e", RGB{15, 118, 110}},
		{"#fff", RGB{255, 255, 255}},
	}

	for _, tt := range tests {
		got, err := ParseHex(tt.hex)
		if err != nil {
			t.Fatalf("ParseHex(%q) unexpected error: %v", tt.hex, err)
		}
		if got != tt.expected {
			t.Errorf("ParseHex(%q) = %v; want %v", tt.hex, got, tt.expected)
		}
		if tt.hex == "#0f766e" && got.ToHex() != "#0f766e" {
			t.Errorf("ToHex() = %q; want #0f766e", got.ToHex())
		}
	}

	for _, bad := range []string{"", "#12", "#gggggg"} {
		if _, err := ParseHex(bad); err == nil {
			t.Errorf("ParseHex(%q) expected error, got nil", bad)
		}
	}
}

func TestContrastRatioAndWCAG(t *testing.T) {
	black := RGB{0, 0, 0}
	white := RGB{255, 255, 255}

	ratio := ContrastRatio(white, black)
	if ratio != 21.0 {
		t.Errorf("ContrastRatio(white, black) = %v; want 21.0", ratio)
	}

	wcag := CheckWCAG(ratio)
	if !wcag.AANormal || !wcag.AAANormal {
		t.Errorf("CheckWCAG(21.0) failed: %+v", wcag)
	}

	// Verify threshold precision: below 4.5 must not round up into AA pass
	low := CheckWCAG(4.49)
	if low.AANormal || !low.AALarge {
		t.Errorf("CheckWCAG(4.49) unexpected compliance: %+v", low)
	}
}

func TestLinearizeAndOklchRoundTrip(t *testing.T) {
	if got := Linearize(10); got <= 0 || got >= 0.01 {
		t.Errorf("Linearize(10) = %v out of expected low-intensity range", got)
	}
	if got := Linearize(255); math.Abs(got-1.0) > 1e-9 {
		t.Errorf("Linearize(255) = %v; want 1.0", got)
	}

	orig := RGB{15, 118, 110}
	oklch := RGBToOKLCH(orig)
	if math.Abs(oklch.L-0.51) > 0.02 || math.Abs(oklch.C-0.09) > 0.02 {
		t.Errorf("RGBToOKLCH(%+v) = %+v out of expected bounds", orig, oklch)
	}
	rebuilt := OKLCHToRGB(oklch)
	if rebuilt != orig {
		t.Errorf("OKLCHToRGB(%+v) = %+v; want %+v", oklch, rebuilt, orig)
	}
}
