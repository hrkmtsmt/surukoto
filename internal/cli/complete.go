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
	done, err := completeTasks(env, db, func(open Open) ([]model.Focus, error) { return open.pickFocus(numbers) })

	if err != nil {
		return err
	}

	if env.StdoutIsTTY {
		env.Celebrate(env.Stdout)
	}

	fmt.Fprint(env.Stdout, view.Completed(done, env.palette()))
	return nil
}

func completeTasks(env Env, db *gorm.DB, find func(open Open) ([]model.Focus, error)) ([]model.Done, error) {
	var done []model.Done

	err := db.Transaction(func(tx *gorm.DB) error {
		open, err := openTasks(tx)

		if err != nil {
			return err
		}

		picked, err := find(open)

		if err != nil {
			return err
		}

		if err := tx.Delete(&picked).Error; err != nil {
			return err
		}

		done = complete(picked, env.Now().UTC())
		return tx.Create(&done).Error
	})

	return done, err
}

func complete(picked []model.Focus, at time.Time) []model.Done {
	done := make([]model.Done, len(picked))

	for i, f := range picked {
		done[i] = model.Done{ID: f.ID, Title: f.Title, CreatedAt: f.CreatedAt, CompletedAt: at}
	}

	return done
}
