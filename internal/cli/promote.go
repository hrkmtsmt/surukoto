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
	var top bool

	cmd := &cobra.Command{
		Use:   "promote [-t] <number>...",
		Short: "Move tasks from BACKLOG to FOCUS",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(_ *cobra.Command, numbers []string) error {
			return withDB(env, func(db *gorm.DB) error { return runPromote(env, db, numbers, top) })
		},
	}

	cmd.Flags().BoolVarP(&top, "top", "t", false, "put them first in FOCUS instead of last")
	return cmd
}

func runPromote(env Env, db *gorm.DB, numbers []string, top bool) error {
	_, err := promoteTasks(env, db, top, func(open Open) ([]model.Backlog, error) { return open.pickBacklog(numbers) })
	return err
}

func promoteTasks(env Env, db *gorm.DB, top bool, find func(open Open) ([]model.Backlog, error)) ([]model.Focus, error) {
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

		focus, err = promote(open, picked, top, limit, env.Now().UTC())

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

func promote(open Open, picked []model.Backlog, top bool, limit int, at time.Time) ([]model.Focus, error) {
	if err := checkFocusLimit(len(open.Focus), len(picked), limit); err != nil {
		return nil, err
	}

	position := promotedPosition(open.Focus, top)
	focus := make([]model.Focus, len(picked))

	for i, b := range picked {
		focus[i] = model.Focus{ID: b.ID, Title: b.Title, CreatedAt: b.CreatedAt, PromotedAt: at, Position: position}
	}

	return focus, nil
}

// Tasks beside each other share a position, and the later promoted_at goes below.
func promotedPosition(focus []model.Focus, top bool) int {
	if len(focus) == 0 {
		return 0
	}

	if top {
		return focus[0].Position - 1
	}

	return focus[len(focus)-1].Position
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
