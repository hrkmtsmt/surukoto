package view

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	FocusSection   = "FOCUS"
	BacklogSection = "BACKLOG"
)

func OpenTasks(focus, backlog []string, limit int, p Palette) string {
	total := len(focus) + len(backlog)

	if total == 0 {
		return "No tasks.\n"
	}

	width := len(strconv.Itoa(total))
	var sections []string

	if len(focus) > 0 {
		heading := p.bold(fmt.Sprintf("● %s  %s", FocusSection, focusCount(len(focus), limit)))
		sections = append(sections, heading+"\n"+items(focus, 1, width, p))
	}

	if len(backlog) > 0 {
		heading := fmt.Sprintf("○ %s  %d", BacklogSection, len(backlog))
		sections = append(sections, heading+"\n"+items(backlog, len(focus)+1, width, p))
	}

	return strings.Join(sections, "\n")
}

func focusCount(count, limit int) string {
	if limit == 0 {
		return strconv.Itoa(count)
	}

	return fmt.Sprintf("%d/%d", count, limit)
}

func items(titles []string, firstNumber, width int, p Palette) string {
	var b strings.Builder

	for i, title := range titles {
		fmt.Fprintf(&b, "  %s  %s\n", p.faint(fmt.Sprintf("%*d", width, firstNumber+i)), title)
	}

	return b.String()
}
