package view

import "fmt"

type Palette struct {
	bold  func(string) string
	faint func(string) string
	green func(string) string
	red   func(string) string
}

type Output struct {
	IsTerminal bool
	NoColor    bool
}

var (
	Plain   = Palette{bold: unstyled, faint: unstyled, green: unstyled, red: unstyled}
	Styled  = Palette{bold: sgr(1), faint: sgr(2), green: unstyled, red: unstyled}
	Colored = Palette{bold: sgr(1), faint: sgr(2), green: sgr(32), red: sgr(31)}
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

func unstyled(text string) string { return text }

func sgr(code int) func(string) string {
	return func(text string) string { return fmt.Sprintf("\x1b[%dm%s\x1b[0m", code, text) }
}
