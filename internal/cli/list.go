package cli

import (
	"errors"
	"fmt"
	"time"

	"github.com/spf13/cobra"
	"gorm.io/gorm"

	"github.com/hrkmtsmt/surukoto/internal/model"
	"github.com/hrkmtsmt/surukoto/internal/view"
)

const defaultDoneCount = 20

func newListCmd(env Env) *cobra.Command {
	var done bool
	var count int

	cmd := &cobra.Command{
		Use:   "list",
		Short: "Show FOCUS and BACKLOG tasks",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if cmd.Flags().Changed("count") && !done {
				return errors.New("-n requires --done")
			}

			if done {
				return withDB(env, func(db *gorm.DB) error { return runListDone(env, db, count) })
			}

			return withDB(env, func(db *gorm.DB) error { return runList(env, db) })
		},
	}

	cmd.Flags().BoolVar(&done, "done", false, "show done tasks, newest first")
	cmd.Flags().IntVarP(&count, "count", "n", defaultDoneCount, "number of done tasks to show")
	return cmd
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
	fmt.Fprint(env.Stdout, view.OpenTasks(titles[:split], titles[split:], limit, env.palette()))
	return nil
}

func runListDone(env Env, db *gorm.DB, count int) error {
	done, err := doneTasks(db, count)

	if err != nil {
		return err
	}

	fmt.Fprint(env.Stdout, view.DoneTasks(done, time.Local, env.palette()))
	return nil
}

func doneTasks(tx *gorm.DB, limit int) ([]model.Done, error) {
	if limit < 1 {
		return nil, fmt.Errorf("invalid count: %d", limit)
	}

	var done []model.Done
	// Tasks completed together share completed_at; rowid keeps the order they had in FOCUS.
	err := tx.Order("completed_at DESC, rowid DESC").Limit(limit).Find(&done).Error
	return done, err
}
