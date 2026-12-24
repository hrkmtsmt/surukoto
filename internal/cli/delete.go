package cli

import (
	"bufio"
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"gorm.io/gorm"

	"github.com/hrkmtsmt/surukoto/internal/model"
	"github.com/hrkmtsmt/surukoto/internal/view"
)

func newDeleteCmd(env Env) *cobra.Command {
	var force bool

	cmd := &cobra.Command{
		Use:   "delete [-f] <number>...",
		Short: "Delete tasks",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(_ *cobra.Command, numbers []string) error {
			if force {
				return withDB(env, func(db *gorm.DB) error { return runForceDelete(env, db, numbers) })
			}

			return withDB(env, func(db *gorm.DB) error { return runDelete(env, db, numbers) })
		},
	}

	cmd.Flags().BoolVarP(&force, "force", "f", false, "delete without confirmation")
	return cmd
}

func runDelete(env Env, db *gorm.DB, numbers []string) error {
	open, err := openTasks(db)

	if err != nil {
		return err
	}

	picked, err := open.pick(numbers)

	if err != nil {
		return err
	}

	if !env.StdinIsTTY {
		return errors.New("confirmation required: use -f")
	}

	if !confirm(env, picked.titles()) {
		fmt.Fprint(env.Stdout, view.DeleteAborted)
		return nil
	}

	err = db.Transaction(func(tx *gorm.DB) error {
		open, err := openTasks(tx)

		if err != nil {
			return err
		}

		picked, err = open.current(picked)

		if err != nil {
			return err
		}

		return deleteRows(tx, picked)
	})

	if err != nil {
		return err
	}

	fmt.Fprint(env.Stdout, view.Deleted(picked.titles(), env.palette()))
	return nil
}

func runForceDelete(env Env, db *gorm.DB, numbers []string) error {
	var picked Open

	err := db.Transaction(func(tx *gorm.DB) error {
		open, err := openTasks(tx)

		if err != nil {
			return err
		}

		picked, err = open.pick(numbers)

		if err != nil {
			return err
		}

		return deleteRows(tx, picked)
	})

	if err != nil {
		return err
	}

	fmt.Fprint(env.Stdout, view.Deleted(picked.titles(), env.palette()))
	return nil
}

func deleteRows(tx *gorm.DB, picked Open) error {
	ids := picked.ids()

	if err := tx.Delete(&model.Focus{}, "id IN ?", ids).Error; err != nil {
		return err
	}

	return tx.Delete(&model.Backlog{}, "id IN ?", ids).Error
}

func confirm(env Env, titles []string) bool {
	fmt.Fprint(env.Stdout, view.DeletePrompt(titles, env.palette()))
	answer, _ := bufio.NewReader(env.Stdin).ReadString('\n')
	return strings.ToLower(strings.TrimSpace(answer)) == "y"
}
