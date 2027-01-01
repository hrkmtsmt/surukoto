package cli

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"github.com/hrkmtsmt/surukoto/internal/model"
	"github.com/hrkmtsmt/surukoto/internal/view"
)

var errNoTasks = errors.New("no tasks given")

type Open struct {
	Focus   []model.Focus
	Backlog []model.Backlog
}

func openTasks(tx *gorm.DB) (Open, error) {
	var open Open

	if err := tx.Order("position, promoted_at, id").Find(&open.Focus).Error; err != nil {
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

func (o Open) ids() []string {
	var ids []string

	for _, f := range o.Focus {
		ids = append(ids, f.ID)
	}

	for _, b := range o.Backlog {
		ids = append(ids, b.ID)
	}

	return ids
}

func (o Open) pick(numbers []string) (Open, error) {
	parsed, err := o.parse(numbers)

	if err != nil {
		return Open{}, err
	}

	var picked Open

	for _, n := range parsed {
		if n <= len(o.Focus) {
			picked.Focus = append(picked.Focus, o.Focus[n-1])
			continue
		}

		picked.Backlog = append(picked.Backlog, o.Backlog[n-1-len(o.Focus)])
	}

	return picked, nil
}

func (o Open) pickFocus(numbers []string) ([]model.Focus, error) {
	parsed, err := o.parse(numbers)

	if err != nil {
		return nil, err
	}

	var picked []model.Focus

	for _, n := range parsed {
		if n > len(o.Focus) {
			return nil, fmt.Errorf("not in %s: %d", view.FocusSection, n)
		}

		picked = append(picked, o.Focus[n-1])
	}

	return picked, nil
}

func (o Open) pickBacklog(numbers []string) ([]model.Backlog, error) {
	parsed, err := o.parse(numbers)

	if err != nil {
		return nil, err
	}

	var picked []model.Backlog

	for _, n := range parsed {
		if n <= len(o.Focus) {
			return nil, fmt.Errorf("not in %s: %d", view.BacklogSection, n)
		}

		picked = append(picked, o.Backlog[n-1-len(o.Focus)])
	}

	return picked, nil
}

// current returns the picked tasks as they are in o, wherever they moved since.
func (o Open) current(picked Open) (Open, error) {
	ids := picked.ids()
	current := o.only(ids)
	found := current.ids()

	for i, id := range ids {
		if !slices.Contains(found, id) {
			return Open{}, fmt.Errorf("no longer open: %s", picked.titles()[i])
		}
	}

	return current, nil
}

func (o Open) find(ids []string) (Open, error) {
	if len(ids) == 0 {
		return Open{}, errNoTasks
	}

	picked := o.only(ids)
	found := picked.ids()

	for _, id := range ids {
		if !slices.Contains(found, id) {
			return Open{}, fmt.Errorf("no such task: %s", id)
		}
	}

	return picked, nil
}

func (o Open) findFocus(ids []string) ([]model.Focus, error) {
	picked, err := o.find(ids)

	if err != nil {
		return nil, err
	}

	if len(picked.Backlog) > 0 {
		return nil, fmt.Errorf("not in %s: %s", view.FocusSection, picked.Backlog[0].Title)
	}

	return picked.Focus, nil
}

func (o Open) findBacklog(ids []string) ([]model.Backlog, error) {
	picked, err := o.find(ids)

	if err != nil {
		return nil, err
	}

	if len(picked.Focus) > 0 {
		return nil, fmt.Errorf("not in %s: %s", view.BacklogSection, picked.Focus[0].Title)
	}

	return picked.Backlog, nil
}

func (o Open) only(ids []string) Open {
	var only Open

	for _, f := range o.Focus {
		if slices.Contains(ids, f.ID) {
			only.Focus = append(only.Focus, f)
		}
	}

	for _, b := range o.Backlog {
		if slices.Contains(ids, b.ID) {
			only.Backlog = append(only.Backlog, b)
		}
	}

	return only
}

func (o Open) parse(numbers []string) ([]int, error) {
	count := len(o.Focus) + len(o.Backlog)
	var parsed []int

	for _, number := range numbers {
		n, err := strconv.Atoi(number)

		if err != nil {
			return nil, fmt.Errorf("invalid number: %s", number)
		}

		if n < 1 || n > count {
			return nil, fmt.Errorf("no such task: %d", n)
		}

		parsed = append(parsed, n)
	}

	slices.Sort(parsed)
	return slices.Compact(parsed), nil
}

func normalizeTitle(raw string) (string, error) {
	title := strings.TrimSpace(raw)

	if title == "" {
		return "", errors.New("title is empty")
	}

	if strings.ContainsAny(title, "\r\n") {
		return "", errors.New("title has a line break")
	}

	return title, nil
}

func alreadyExists(title string) error { return fmt.Errorf("task already exists: %s", title) }
