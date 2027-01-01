package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/term"

	"github.com/hrkmtsmt/surukoto/internal/cli"
	"github.com/hrkmtsmt/surukoto/internal/view"
)

var version = "dev"

func main() {
	noColor := os.Getenv("NO_COLOR") != ""
	errorPalette := view.PaletteFor(view.Output{IsTerminal: term.IsTerminal(int(os.Stderr.Fd())), NoColor: noColor})
	outputPalette := view.PaletteFor(view.Output{IsTerminal: term.IsTerminal(int(os.Stdout.Fd())), NoColor: noColor})
	home := os.Getenv("HOME")
	dataHome := os.Getenv("XDG_DATA_HOME")

	if dataHome == "" && home == "" {
		fmt.Fprint(os.Stderr, view.Error(errors.New("HOME is not set"), errorPalette))
		os.Exit(1)
	}

	if dataHome == "" {
		dataHome = filepath.Join(home, ".local", "share")
	}

	env := cli.Env{
		Version:     version,
		DBPath:      filepath.Join(dataHome, "surukoto", "surukoto.db"),
		Stdin:       os.Stdin,
		Stdout:      os.Stdout,
		StdinIsTTY:  term.IsTerminal(int(os.Stdin.Fd())),
		StdoutIsTTY: term.IsTerminal(int(os.Stdout.Fd())),
		NoColor:     noColor,
		Now:         time.Now,
		Editor:      cli.OpenEditor,
		Celebrate:   func(w io.Writer) { view.Celebrate(w, terminalWidth(), time.Sleep) },
		Burn: func(w io.Writer, full view.HandsFullError) {
			view.Burn(w, terminalWidth(), full, outputPalette, time.Sleep)
		},
	}

	if err := cli.Run(os.Args[1:], env); err != nil {
		fmt.Fprint(os.Stderr, view.Error(err, errorPalette))
		os.Exit(1)
	}
}

func terminalWidth() int {
	width, _, err := term.GetSize(int(os.Stdout.Fd()))

	if err != nil || width == 0 {
		return 80
	}

	return width
}
