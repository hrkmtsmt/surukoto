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
	return db.Transaction(func(tx *gorm.DB) error {
		open, err := openTasks(tx)

		if err != nil {
			return err
		}

		removed, added, err := demote(open, numbers, newID)

		if err != nil {
			return err
		}

		if err := tx.Delete(&removed).Error; err != nil {
			return err
		}

		return tx.Create(&added).Error
	})
}

func demote(open Open, numbers []string, newID func() string) (removed []model.Focus, added []model.Backlog, err error) {
	focus, err := open.pickFocus(numbers)

	if err != nil {
		return nil, nil, err
	}

	backlog := make([]model.Backlog, len(focus))

	for i, f := range focus {
		backlog[i] = model.Backlog{ID: newID(), Title: f.Title, CreatedAt: f.CreatedAt}
	}

	return focus, backlog, nil
}
