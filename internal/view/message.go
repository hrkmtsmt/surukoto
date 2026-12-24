package view

import "fmt"

func Error(err error, p Palette) string {
	return fmt.Sprintf("%s %s\n", p.red("Error:"), err)
}
