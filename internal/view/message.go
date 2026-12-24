package view

import "fmt"

const (
	AddAborted = "Aborted: no tasks entered.\n"
)

func Error(err error, p Palette) string {
	return fmt.Sprintf("%s %s\n", p.red("Error:"), err)
}
