package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"gorm.io/gorm"

	"github.com/hrkmtsmt/surukoto/internal/view"
)

func newListCmd(env Env, db *gorm.DB) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "Show FOCUS and BACKLOG tasks",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			return runList(env, db)
		},
	}
}

func runList(env Env, db *gorm.DB) error {
	open, err := openTasks(db)

	if err != nil {
		return err
	}

	limit, err := focusLimit(db)

	if err != nil {
		return err
	}

	titles := open.titles()
	split := len(open.Focus)
	palette := view.PaletteFor(view.Output{IsTerminal: env.StdoutIsTTY, NoColor: env.NoColor})
	fmt.Fprint(env.Stdout, view.OpenTasks(titles[:split], titles[split:], limit, palette))
	return nil
}
