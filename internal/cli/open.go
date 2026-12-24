package cli

import (
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"github.com/hrkmtsmt/surukoto/internal/model"
)

type Open struct {
	Focus   []model.Focus
	Backlog []model.Backlog
}

func openTasks(tx *gorm.DB) (Open, error) {
	var open Open

	if err := tx.Order("promoted_at, id").Find(&open.Focus).Error; err != nil {
		return Open{}, err
	}

	err := tx.Order("created_at, id").Find(&open.Backlog).Error
	return open, err
}

func (o Open) titles() []string {
	var titles []string

	for _, f := range o.Focus {
		titles = append(titles, f.Title)
	}

	for _, b := range o.Backlog {
		titles = append(titles, b.Title)
	}

	return titles
}

func normalizeTitle(raw string) (string, error) {
	title := strings.TrimSpace(raw)

	if title == "" {
		return "", errors.New("title is empty")
	}

	return title, nil
}

func alreadyExists(title string) error { return fmt.Errorf("task already exists: %s", title) }
