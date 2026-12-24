package view

import "testing"

func TestPaletteFor(t *testing.T) {
	tests := []struct {
		name string
		out  Output
		want Palette
	}{
		{"piped", Output{IsTerminal: false}, Plain},
		{"terminal", Output{IsTerminal: true}, Colored},
		{"terminal with NO_COLOR", Output{IsTerminal: true, NoColor: true}, Styled},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := PaletteFor(tt.out)

			if got.green("x") != tt.want.green("x") || got.bold("x") != tt.want.bold("x") {
				t.Fatalf("got a different palette")
			}
		})
	}
}
