package view

import (
	"fmt"
	"strings"

	"github.com/hrkmtsmt/surukoto/internal/model"
)

const (
	DeleteAborted = "Aborted.\n"
	AddAborted    = "Aborted: no tasks entered.\n"
	EditAborted   = "Aborted: no title entered.\n"
)

func Completed(done []model.Done) string {
	var b strings.Builder

	for _, d := range done {
		fmt.Fprintf(&b, "Completed: %s\n", d.Title)
	}

	return b.String()
}

func DeletePrompt(titles []string) string {
	var b strings.Builder

	for _, title := range titles {
		fmt.Fprintf(&b, "  %s\n", title)
	}

	noun := "tasks"

	if len(titles) == 1 {
		noun = "task"
	}

	fmt.Fprintf(&b, "Delete %d %s? [y/N] ", len(titles), noun)
	return b.String()
}

func Deleted(titles []string) string {
	var b strings.Builder

	for _, title := range titles {
		fmt.Fprintf(&b, "Deleted: %s\n", title)
	}

	return b.String()
}

func Error(err error, p Palette) string {
	return fmt.Sprintf("%s %s\n", p.red("Error:"), err)
}
