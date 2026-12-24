package cli

import (
	"fmt"
	"slices"

	"github.com/spf13/cobra"
	"gorm.io/gorm"

	"github.com/hrkmtsmt/surukoto/internal/view"
)

func newEditCmd(env Env) *cobra.Command {
	return &cobra.Command{
		Use:   `edit <number> ["new title"]`,
		Short: "Change a task's title",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(_ *cobra.Command, args []string) error {
			if len(args) == 2 {
				return withDB(env, func(db *gorm.DB) error { return runEdit(db, args[0], args[1]) })
			}

			return withDB(env, func(db *gorm.DB) error { return runEditInEditor(env, db, args[0]) })
		},
	}
}

func runEdit(db *gorm.DB, number, title string) error {
	_, err := renameTask(db, title, func(open Open) (Open, error) { return open.pick([]string{number}) })
	return err
}

func runEditInEditor(env Env, db *gorm.DB, number string) error {
	open, err := openTasks(db)

	if err != nil {
		return err
	}

	target, err := open.pick([]string{number})

	if err != nil {
		return err
	}

	text, err := env.Editor(target.titles()[0] + editTemplate)

	if err != nil {
		return err
	}

	lines := parseLines(text)

	if len(lines) == 0 {
		fmt.Fprint(env.Stdout, view.EditAborted)
		return nil
	}

	_, err = renameTask(db, lines[0], func(open Open) (Open, error) { return open.current(target) })
	return err
}

func renameTask(db *gorm.DB, title string, find func(open Open) (Open, error)) (Open, error) {
	var renamed Open

	err := db.Transaction(func(tx *gorm.DB) error {
		open, err := openTasks(tx)

		if err != nil {
			return err
		}

		target, err := find(open)

		if err != nil {
			return err
		}

		renamed, err = rename(open, target, title)

		if err != nil {
			return err
		}

		for _, f := range renamed.Focus {
			if err := tx.Save(&f).Error; err != nil {
				return err
			}
		}

		for _, b := range renamed.Backlog {
			if err := tx.Save(&b).Error; err != nil {
				return err
			}
		}

		return nil
	})

	return renamed, err
}

func rename(open, target Open, title string) (Open, error) {
	normalized, err := normalizeTitle(title)

	if err != nil {
		return Open{}, err
	}

	if err := checkRename(target.titles()[0], normalized, open); err != nil {
		return Open{}, err
	}

	for i := range target.Focus {
		target.Focus[i].Title = normalized
	}

	for i := range target.Backlog {
		target.Backlog[i].Title = normalized
	}

	return target, nil
}

func checkRename(from, to string, open Open) error {
	if from != to && slices.Contains(open.titles(), to) {
		return alreadyExists(to)
	}

	return nil
}
