package view

import "fmt"

type Palette struct {
	bold      func(string) string
	faint     func(string) string
	cyan      func(string) string
	green     func(string) string
	red       func(string) string
	yellow    func(string) string
	decorated bool
}

type Output struct {
	IsTerminal bool
	NoColor    bool
}

var (
	Plain = Palette{
		bold: unstyled, faint: unstyled, cyan: unstyled, green: unstyled, red: unstyled, yellow: unstyled,
	}

	Styled = Palette{
		bold: sgr(1), faint: sgr(2), cyan: unstyled, green: unstyled, red: unstyled, yellow: unstyled, decorated: true,
	}

	Colored = Palette{
		bold: sgr(1), faint: sgr(2), cyan: sgr(36), green: sgr(32), red: sgr(31), yellow: sgr(33), decorated: true,
	}
)

func PaletteFor(out Output) Palette {
	if !out.IsTerminal {
		return Plain
	}

	if out.NoColor {
		return Styled
	}

	return Colored
}

// Box-drawing characters fill their cell, so on a terminal the heading joins its rail.
func (p Palette) corner(piped string) string {
	if !p.decorated {
		return piped
	}

	return "┌"
}

func (p Palette) rail(color func(string) string) string {
	if !p.decorated {
		return "  "
	}

	return color("│") + "  "
}

func (p Palette) mark(symbol string) string {
	if !p.decorated {
		return ""
	}

	return symbol + " "
}

func unstyled(text string) string { return text }

func sgr(code int) func(string) string {
	return func(text string) string { return fmt.Sprintf("\x1b[%dm%s\x1b[0m", code, text) }
}
