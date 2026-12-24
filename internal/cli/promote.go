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
	return db.Transaction(func(tx *gorm.DB) error {
		open, err := openTasks(tx)

		if err != nil {
			return err
		}

		limit, err := focusLimit(tx)

		if err != nil {
			return err
		}

		removed, added, err := promote(open, numbers, limit, env.Now().UTC(), newID)

		if err != nil {
			return err
		}

		if err := tx.Delete(&removed).Error; err != nil {
			return err
		}

		return tx.Create(&added).Error
	})
}

func promote(open Open, numbers []string, limit int, at time.Time, newID func() string) (removed []model.Backlog, added []model.Focus, err error) {
	backlog, err := open.pickBacklog(numbers)

	if err != nil {
		return nil, nil, err
	}

	if err := checkFocusLimit(len(open.Focus), len(backlog), limit); err != nil {
		return nil, nil, err
	}

	focus := make([]model.Focus, len(backlog))

	for i, b := range backlog {
		focus[i] = model.Focus{ID: newID(), Title: b.Title, CreatedAt: b.CreatedAt, PromotedAt: at}
	}

	return backlog, focus, nil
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
