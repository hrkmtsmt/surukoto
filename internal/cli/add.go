package cli

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"
	"gorm.io/gorm"

	"github.com/hrkmtsmt/surukoto/internal/model"
	"github.com/hrkmtsmt/surukoto/internal/view"
)

func newAddCmd(env Env) *cobra.Command {
	return &cobra.Command{
		Use:   `add ["title"]`,
		Short: "Add a task to BACKLOG",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if len(args) == 1 {
				return withDB(env, func(db *gorm.DB) error { return runAdd(env, db, args[0]) })
			}

			return withDB(env, func(db *gorm.DB) error { return runAddInEditor(env, db) })
		},
	}
}

func runAdd(env Env, db *gorm.DB, title string) error {
	_, err := insertTasks(env, db, []string{title})
	return err
}

func runAddInEditor(env Env, db *gorm.DB) error {
	text, err := env.Editor(addTemplate)

	if err != nil {
		return err
	}

	titles := parseLines(text)

	if len(titles) == 0 {
		fmt.Fprint(env.Stdout, view.AddAborted)
		return nil
	}

	_, err = insertTasks(env, db, titles)
	return err
}

func insertTasks(env Env, db *gorm.DB, titles []string) ([]model.Backlog, error) {
	var added []model.Backlog

	err := db.Transaction(func(tx *gorm.DB) error {
		open, err := openTasks(tx)

		if err != nil {
			return err
		}

		added, err = add(open, titles, env.Now().UTC(), newID)

		if err != nil {
			return err
		}

		return tx.Create(&added).Error
	})

	return added, err
}

func add(open Open, titles []string, at time.Time, newID func() string) ([]model.Backlog, error) {
	normalized := make([]string, len(titles))

	for i, title := range titles {
		n, err := normalizeTitle(title)

		if err != nil {
			return nil, err
		}

		normalized[i] = n
	}

	if err := checkNewTitles(normalized, open); err != nil {
		return nil, err
	}

	added := make([]model.Backlog, len(normalized))

	for i, title := range normalized {
		added[i] = model.Backlog{ID: newID(), Title: title, CreatedAt: at}
	}

	return added, nil
}

func checkNewTitles(titles []string, open Open) error {
	taken := map[string]bool{}

	for _, title := range open.titles() {
		taken[title] = true
	}

	for _, title := range titles {
		if taken[title] {
			return alreadyExists(title)
		}

		taken[title] = true
	}

	return nil
}
