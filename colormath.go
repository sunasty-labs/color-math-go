package colormath

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// RGB represents an 8-bit red, green, blue color tuple in sRGB space.
type RGB struct {
	R uint8
	G uint8
	B uint8
}

// OKLCH represents a cylindrical OKLCH color (Lightness, Chroma, Hue).
type OKLCH struct {
	L float64 // Lightness [0.0, 1.0]
	C float64 // Chroma [0.0, ~0.4]
	H float64 // Hue in degrees [0.0, 360.0)
}

// WCAGConformance evaluates conformance against WCAG 2.1 AA and AAA criteria.
type WCAGConformance struct {
	Ratio     float64 `json:"ratio"`
	AANormal  bool    `json:"aa_normal"`
	AALarge   bool    `json:"aa_large"`
	AAANormal bool    `json:"aaa_normal"`
	AAALarge  bool    `json:"aaa_large"`
}

// ParseHex parses a 3 or 6-digit hex color string with or without leading '#'.
func ParseHex(hexStr string) (RGB, error) {
	clean := strings.TrimPrefix(strings.TrimSpace(hexStr), "#")
	if len(clean) == 3 {
		clean = fmt.Sprintf("%c%c%c%c%c%c", clean[0], clean[0], clean[1], clean[1], clean[2], clean[2])
	}
	if len(clean) != 6 {
		return RGB{}, fmt.Errorf("invalid hex color string: %s", hexStr)
	}
	val, err := strconv.ParseUint(clean, 16, 32)
	if err != nil {
		return RGB{}, err
	}
	return RGB{
		R: uint8((val >> 16) & 0xFF),
		G: uint8((val >> 8) & 0xFF),
		B: uint8(val & 0xFF),
	}, nil
}

// ToHex formats the RGB color as a lowercase 6-digit hex string with '#'.
func (c RGB) ToHex() string {
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}

// Linearize converts an 8-bit sRGB channel to linear light.
func Linearize(val uint8) float64 {
	v := float64(val) / 255.0
	if v <= 0.04045 {
		return v / 12.92
	}
	return math.Pow((v+0.055)/1.055, 2.4)
}

// Delinearize converts a linear light intensity [0.0, 1.0] back to an 8-bit sRGB channel.
func Delinearize(lin float64) uint8 {
	v := math.Max(0.0, math.Min(1.0, lin))
	var srgb float64
	if v <= 0.0031308 {
		srgb = 12.92 * v
	} else {
		srgb = 1.055*math.Pow(v, 1.0/2.4) - 0.055
	}
	rounded := math.Round(srgb * 255.0)
	if rounded < 0 {
		return 0
	}
	if rounded > 255 {
		return 255
	}
	return uint8(rounded)
}

// RelativeLuminance computes the WCAG 2.1 relative luminance for an sRGB color.
func RelativeLuminance(c RGB) float64 {
	return 0.2126*Linearize(c.R) + 0.7152*Linearize(c.G) + 0.0722*Linearize(c.B)
}

// ContrastRatio computes the floored 2-decimal WCAG 2.1 contrast ratio between two colors (1.0 to 21.0).
func ContrastRatio(a, b RGB) float64 {
	l1 := RelativeLuminance(a)
	l2 := RelativeLuminance(b)
	lighter := math.Max(l1, l2)
	darker := math.Min(l1, l2)
	ratio := (lighter + 0.05) / (darker + 0.05)
	return math.Floor(ratio*100) / 100
}

// CheckWCAG returns a structured WCAGConformance evaluation for a contrast ratio.
func CheckWCAG(ratio float64) WCAGConformance {
	return WCAGConformance{
		Ratio:     ratio,
		AANormal:  ratio >= 4.5,
		AALarge:   ratio >= 3.0,
		AAANormal: ratio >= 7.0,
		AAALarge:  ratio >= 4.5,
	}
}

// RGBToOKLCH converts an sRGB color to cylindrical OKLCH perceptual coordinates.
func RGBToOKLCH(c RGB) OKLCH {
	lr := Linearize(c.R)
	lg := Linearize(c.G)
	lb := Linearize(c.B)

	l := math.Cbrt(0.4122214708*lr + 0.5363325363*lg + 0.0514459929*lb)
	m := math.Cbrt(0.2119034982*lr + 0.6806995451*lg + 0.1073969566*lb)
	s := math.Cbrt(0.0883024619*lr + 0.2817188376*lg + 0.6299787005*lb)

	okL := 0.2104542553*l + 0.7936177850*m - 0.0040720468*s
	okA := 1.9779984951*l - 2.4285922050*m + 0.4505937099*s
	okB := 0.0259040371*l + 0.7827717662*m - 0.8086757660*s

	chroma := math.Hypot(okA, okB)
	hDeg := math.Mod(math.Atan2(okB, okA)*180.0/math.Pi, 360.0)
	if hDeg < 0 {
		hDeg += 360.0
	}

	return OKLCH{
		L: math.Round(okL*10000) / 10000,
		C: math.Round(chroma*10000) / 10000,
		H: math.Round(hDeg*100) / 100,
	}
}

// OKLCHToRGB converts cylindrical OKLCH coordinates back into an sRGB color, clamping out-of-gamut channels.
func OKLCHToRGB(c OKLCH) RGB {
	hRad := c.H * math.Pi / 180.0
	okA := c.C * math.Cos(hRad)
	okB := c.C * math.Sin(hRad)

	l := c.L + 0.3963377774*okA + 0.2158037573*okB
	m := c.L - 0.1055613458*okA - 0.0638541728*okB
	s := c.L - 0.0894841775*okA - 1.2914855480*okB

	l3 := l * l * l
	m3 := m * m * m
	s3 := s * s * s

	lr := 4.0767416621*l3 - 3.3077115913*m3 + 0.2309699292*s3
	lg := -1.2684380046*l3 + 2.6097574011*m3 - 0.3413193965*s3
	lb := -0.0041960863*l3 - 0.7034186147*m3 + 1.7076147010*s3

	return RGB{
		R: Delinearize(lr),
		G: Delinearize(lg),
		B: Delinearize(lb),
	}
}
