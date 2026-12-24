package cli

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"
	"gorm.io/gorm"

	"github.com/hrkmtsmt/surukoto/internal/model"
	"github.com/hrkmtsmt/surukoto/internal/view"
)

func newPromoteCmd(env Env) *cobra.Command {
	return &cobra.Command{
		Use:   "promote <number>...",
		Short: "Move tasks from BACKLOG to FOCUS",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(_ *cobra.Command, numbers []string) error {
			return withDB(env, func(db *gorm.DB) error { return runPromote(env, db, numbers) })
		},
	}
}

func runPromote(env Env, db *gorm.DB, numbers []string) error {
	_, err := promoteTasks(env, db, func(open Open) ([]model.Backlog, error) { return open.pickBacklog(numbers) })
	return err
}

func promoteTasks(env Env, db *gorm.DB, find func(open Open) ([]model.Backlog, error)) ([]model.Focus, error) {
	var focus []model.Focus

	err := db.Transaction(func(tx *gorm.DB) error {
		open, err := openTasks(tx)

		if err != nil {
			return err
		}

		picked, err := find(open)

		if err != nil {
			return err
		}

		limit, err := focusLimit(tx)

		if err != nil {
			return err
		}

		focus, err = promote(open, picked, limit, env.Now().UTC())

		if err != nil {
			return err
		}

		if err := tx.Delete(&picked).Error; err != nil {
			return err
		}

		return tx.Create(&focus).Error
	})

	return focus, err
}

func promote(open Open, picked []model.Backlog, limit int, at time.Time) ([]model.Focus, error) {
	if err := checkFocusLimit(len(open.Focus), len(picked), limit); err != nil {
		return nil, err
	}

	focus := make([]model.Focus, len(picked))

	for i, b := range picked {
		focus[i] = model.Focus{ID: b.ID, Title: b.Title, CreatedAt: b.CreatedAt, PromotedAt: at}
	}

	return focus, nil
}

func checkFocusLimit(inFocus, promoting, limit int) error {
	if limit == 0 {
		return nil
	}

	if inFocus >= limit {
		return fmt.Errorf("focus limit reached (%d/%d)", inFocus, limit)
	}

	if inFocus+promoting > limit {
		return fmt.Errorf("focus limit exceeded: %d in %s + %d to promote > %d", inFocus, view.FocusSection, promoting, limit)
	}

	return nil
}
