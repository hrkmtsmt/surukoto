package view

import (
	"errors"
	"fmt"
	"strings"

	"github.com/hrkmtsmt/surukoto/internal/model"
)

const (
	DeleteAborted = "Aborted.\n"
	AddAborted    = "Aborted: no tasks entered.\n"
	EditAborted   = "Aborted: no title entered.\n"
)

func Completed(done []model.Done, p Palette) string {
	var b strings.Builder

	for i, d := range done {
		b.WriteString(completedLabel(i, p) + " " + d.Title + "\n")
	}

	return b.String()
}

func completedLabel(index int, p Palette) string {
	if !p.decorated {
		return "Completed:"
	}

	gap := "  "

	if index > 0 {
		gap += strings.Repeat(" ", len(celebrationMessage))
	}

	return gap + p.green("✓")
}

func DeletePrompt(titles []string, p Palette) string {
	var b strings.Builder

	for _, title := range titles {
		fmt.Fprintf(&b, "%s%s\n", p.rail(p.red), title)
	}

	noun := "tasks"

	if len(titles) == 1 {
		noun = "task"
	}

	fmt.Fprintf(&b, "Delete %d %s? [y/N] ", len(titles), noun)
	return b.String()
}

func Deleted(titles []string, p Palette) string {
	var b strings.Builder

	for _, title := range titles {
		fmt.Fprintf(&b, "%s %s\n", p.red(p.mark("✗")+"Deleted:"), title)
	}

	return b.String()
}

func Error(err error, p Palette) string {
	var full HandsFullError

	if errors.As(err, &full) {
		return full.text(p)
	}

	return fmt.Sprintf("%s %s\n", p.red("Error:"), err)
}
