package view

import (
	"fmt"
	"strings"

	"github.com/hrkmtsmt/surukoto/internal/model"
)

const (
	AddAborted  = "Aborted: no tasks entered.\n"
	EditAborted = "Aborted: no title entered.\n"
)

func Completed(done []model.Done) string {
	var b strings.Builder

	for _, d := range done {
		fmt.Fprintf(&b, "Completed: %s\n", d.Title)
	}

	return b.String()
}

func Error(err error, p Palette) string {
	return fmt.Sprintf("%s %s\n", p.red("Error:"), err)
}
