package view

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/hrkmtsmt/surukoto/internal/model"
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
		name := p.bold(p.cyan(p.corner("●") + " " + FocusSection))
		count := p.bold(p.cyan(focusCount(len(focus), limit)))
		heading := name + "  " + gauge(len(focus), limit, p) + count
		sections = append(sections, heading+"\n"+items(focus, 1, width, p.cyan, p))
	}

	if len(backlog) > 0 {
		heading := p.faint(fmt.Sprintf("%s %s  %d", p.corner("○"), BacklogSection, len(backlog)))
		sections = append(sections, heading+"\n"+items(backlog, len(focus)+1, width, p.faint, p))
	}

	return strings.Join(sections, "\n")
}

func DoneTasks(done []model.Done, loc *time.Location, p Palette) string {
	var b strings.Builder
	previous := ""

	for _, d := range done {
		at := d.CompletedAt.In(loc)
		date := at.Format("2006-01-02 (Mon)")

		if previous != "" && date != previous {
			b.WriteString("\n")
		}

		if date != previous {
			b.WriteString(p.bold(p.green(p.corner("✓")+" DONE  "+date)) + "\n")
		}

		fmt.Fprintf(&b, "%s%s  %s\n", p.rail(p.green), p.faint(at.Format(doneLayout(p))), d.Title)
		previous = date
	}

	return b.String()
}

// A piped line may be read without its heading, so it carries the date itself.
func doneLayout(p Palette) string {
	if p.decorated {
		return "15:04"
	}

	return "2006-01-02 15:04"
}

func focusCount(count, limit int) string {
	if limit == 0 {
		return strconv.Itoa(count)
	}

	return fmt.Sprintf("%d/%d", count, limit)
}

func items(titles []string, firstNumber, width int, color func(string) string, p Palette) string {
	var b strings.Builder

	for i, title := range titles {
		fmt.Fprintf(&b, "%s%s  %s\n", p.rail(color), color(fmt.Sprintf("%*d", width, firstNumber+i)), title)
	}

	return b.String()
}
