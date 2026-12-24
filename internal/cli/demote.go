package cli

import (
	"github.com/spf13/cobra"
	"gorm.io/gorm"

	"github.com/hrkmtsmt/surukoto/internal/model"
)

func newDemoteCmd(env Env) *cobra.Command {
	return &cobra.Command{
		Use:   "demote <number>...",
		Short: "Move tasks from FOCUS back to BACKLOG",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(_ *cobra.Command, numbers []string) error {
			return withDB(env, func(db *gorm.DB) error { return runDemote(db, numbers) })
		},
	}
}

func runDemote(db *gorm.DB, numbers []string) error {
	_, err := demoteTasks(db, func(open Open) ([]model.Focus, error) { return open.pickFocus(numbers) })
	return err
}

func demoteTasks(db *gorm.DB, find func(open Open) ([]model.Focus, error)) ([]model.Backlog, error) {
	var backlog []model.Backlog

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

		backlog = demote(picked)
		return tx.Create(&backlog).Error
	})

	return backlog, err
}

func demote(picked []model.Focus) []model.Backlog {
	backlog := make([]model.Backlog, len(picked))

	for i, f := range picked {
		backlog[i] = model.Backlog{ID: f.ID, Title: f.Title, CreatedAt: f.CreatedAt}
	}

	return backlog
}
