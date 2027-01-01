package cli

import (
	"io"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/spf13/cobra"

	"github.com/hrkmtsmt/surukoto/internal/view"
)

type Env struct {
	Version     string
	DBPath      string
	Stdin       io.Reader
	Stdout      io.Writer
	StdinIsTTY  bool
	StdoutIsTTY bool
	NoColor     bool
	Now         func() time.Time
	Editor      func(initial string) (string, error)
	Celebrate   func(w io.Writer)
	Burn        func(w io.Writer, full view.HandsFullError)
}

func Run(commandLine []string, env Env) error {
	root := &cobra.Command{
		Use:           "suru",
		Short:         "A simple todo CLI",
		Version:       env.Version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.CompletionOptions.DisableDefaultCmd = true
	root.SetVersionTemplate("version {{.Version}}\n")
	root.SetArgs(commandLine)
	root.SetIn(env.Stdin)
	root.SetOut(env.Stdout)
	root.SetErr(env.Stdout)
	root.AddCommand(
		newAddCmd(env), newListCmd(env), newPromoteCmd(env), newDemoteCmd(env),
		newCompleteCmd(env), newEditCmd(env), newDeleteCmd(env), newConfigCmd(env), newMCPCmd(env),
	)

	return root.Execute()
}

func (env Env) palette() view.Palette {
	return view.PaletteFor(view.Output{IsTerminal: env.StdoutIsTTY, NoColor: env.NoColor})
}

func newID() string { return ulid.Make().String() }
