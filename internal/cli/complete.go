package cli

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"
	"gorm.io/gorm"

	"github.com/hrkmtsmt/surukoto/internal/model"
	"github.com/hrkmtsmt/surukoto/internal/view"
)

func newCompleteCmd(env Env) *cobra.Command {
	return &cobra.Command{
		Use:   "complete <number>...",
		Short: "Complete tasks in FOCUS",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(_ *cobra.Command, numbers []string) error {
			return withDB(env, func(db *gorm.DB) error { return runComplete(env, db, numbers) })
		},
	}
}

func runComplete(env Env, db *gorm.DB, numbers []string) error {
	var done []model.Done

	err := db.Transaction(func(tx *gorm.DB) error {
		open, err := openTasks(tx)

		if err != nil {
			return err
		}

		removed, added, err := complete(open, numbers, env.Now().UTC(), newID)

		if err != nil {
			return err
		}

		if err := tx.Delete(&removed).Error; err != nil {
			return err
		}

		done = added
		return tx.Create(&added).Error
	})

	if err != nil {
		return err
	}

	if env.StdoutIsTTY {
		env.Celebrate(env.Stdout)
	}

	fmt.Fprint(env.Stdout, view.Completed(done))
	return nil
}

func complete(open Open, numbers []string, at time.Time, newID func() string) (removed []model.Focus, added []model.Done, err error) {
	focus, err := open.pickFocus(numbers)

	if err != nil {
		return nil, nil, err
	}

	done := make([]model.Done, len(focus))

	for i, f := range focus {
		done[i] = model.Done{ID: newID(), Title: f.Title, CreatedAt: f.CreatedAt, CompletedAt: at}
	}

	return focus, done, nil
}
