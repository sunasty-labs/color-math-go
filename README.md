# color-math-go

Zero-dependency Go package for sRGB, OKLCH, and WCAG 2.1 accessibility contrast calculation.

Originally implemented for the [Sunasty Web Suite](https://sunasty.com/), powering the [Sunasty Color Picker](https://sunasty.com/color-picker/), [WCAG Contrast Checker](https://sunasty.com/contrast-checker/), and [Sunasty Developer Utilities](https://sunasty.com/dev/).

## Installation

```bash
go get github.com/sunasty-labs/color-math-go@v1.2.0
```

## Documentation

- **Go API Reference**: [pkg.go.dev/github.com/sunasty-labs/color-math-go](https://pkg.go.dev/github.com/sunasty-labs/color-math-go)
- **Architecture & Multi-Language Docs**: [sunasty-docs.readthedocs.io](https://sunasty-docs.readthedocs.io/en/latest/packages/go-color-math/)
- **Mathematical Deep Dive (OKLCH & WCAG)**: [bsulyan.github.io/notes/oklch-and-wcag-contrast-math/](https://bsulyan.github.io/notes/oklch-and-wcag-contrast-math/)

## Quick Start

```go
package main

import (
	"fmt"
	colormath "github.com/sunasty-labs/color-math-go"
)

func main() {
	teal, _ := colormath.ParseHex("#0F766E")
	white := colormath.RGB{R: 255, G: 255, B: 255}

	oklch := colormath.RGBToOKLCH(teal)
	ratio := colormath.ContrastRatio(teal, white)
	wcag := colormath.CheckWCAG(ratio)

	fmt.Printf("OKLCH: oklch(%.4f %.4f %.2f)\n", oklch.L, oklch.C, oklch.H)
	fmt.Printf("Contrast: %.2f:1 | Passes WCAG AA: %v\n", ratio, wcag.AANormal)
}
```

## Cross-Language Ecosystem

- **Rust**: [docs.rs/sunasty-color-math](https://docs.rs/sunasty-color-math/latest/sunasty_color_math/) · [crates.io/crates/sunasty-color-math](https://crates.io/crates/sunasty-color-math)
- **Python**: [pypi.org/project/sunasty-color-math/](https://pypi.org/project/sunasty-color-math/)
- **PHP**: [packagist.org/packages/sunasty/color-math](https://packagist.org/packages/sunasty/color-math)
- **Dart / Flutter**: [pub.dev/packages/sunasty_color_math](https://pub.dev/packages/sunasty_color_math) ([publisher: sunasty.com](https://pub.dev/publishers/sunasty.com))
- **JavaScript / TypeScript**: [npmjs.com/package/oklch-wcag](https://www.npmjs.com/package/oklch-wcag) · [jsr.io/@sunasty/color-math](https://jsr.io/@sunasty/color-math)

## License

MIT © [Bastien Sulyan](https://bsulyan.github.io/)
