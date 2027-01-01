package view

import "fmt"

type HandsFullError struct {
	InFocus int
	Limit   int
}

// An AI client reads this too, so it leaves out advice that might make one complete a task by itself.
func (e HandsFullError) Error() string { return e.headline() + " " + e.room() }

func (e HandsFullError) headline() string {
	if e.InFocus >= e.Limit {
		return "Your hands are full!"
	}

	return "That is too much at once!"
}

func (e HandsFullError) room() string {
	taken := fmt.Sprintf("%s is %d/%d", FocusSection, e.InFocus, e.Limit)

	if e.InFocus >= e.Limit {
		return taken + "."
	}

	return fmt.Sprintf("%s, with room for %d more.", taken, e.Limit-e.InFocus)
}

func (e HandsFullError) text(p Palette) string {
	return p.bold(p.red(e.headline())) + " " + e.advice() + "\n"
}

func (e HandsFullError) advice() string {
	if e.InFocus >= e.Limit {
		return e.room() + " Complete or demote one first."
	}

	return e.room()
}

func (e HandsFullError) cells(width int, p Palette) []string {
	headline := e.headline()
	line := fmt.Sprintf("%-*s", width, headline+" "+e.advice())
	cells := make([]string, width)

	for i := range cells {
		cells[i] = line[i : i+1]

		if i < len(headline) && cells[i] != " " {
			cells[i] = p.bold(p.red(cells[i]))
		}
	}

	return cells
}
