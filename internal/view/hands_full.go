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
	shown := p.bold(p.red(e.headline())) + " " + e.room()

	if e.InFocus >= e.Limit {
		return shown + " Complete or demote one first.\n"
	}

	return shown + "\n"
}
