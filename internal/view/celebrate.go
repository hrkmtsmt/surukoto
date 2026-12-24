package view

import (
	"fmt"
	"io"
	"strings"
	"time"
)

const (
	celebrationMessage = "Congratulations!"
	burstSteps         = 24
	sparkFrames        = 2
	burstDelay         = 25 * time.Millisecond
	typeDelay          = 40 * time.Millisecond
	ansiReset          = "\x1b[0m"
)

var (
	rainbowColors = []string{
		"\x1b[38;5;210m", "\x1b[38;5;216m", "\x1b[38;5;222m",
		"\x1b[38;5;114m", "\x1b[38;5;111m", "\x1b[38;5;177m",
	}

	burstSparks = []rune{'*', '+', '.'}
)

type frame struct {
	text  string
	delay time.Duration
}

// Celebrate leaves its line open, and Completed finishes it with the tasks.
func Celebrate(w io.Writer, width int, sleep func(time.Duration)) {
	fmt.Fprint(w, "\x1b[?25l")
	defer fmt.Fprint(w, "\x1b[?25h")

	for _, f := range frames(width) {
		fmt.Fprint(w, "\r\x1b[2K"+f.text)
		sleep(f.delay)
	}
}

func frames(width int) []frame {
	var out []frame

	for step := 0; step < burstSteps+len(burstSparks)*sparkFrames-1; step++ {
		out = append(out, frame{burst(step, width), burstDelay})
	}

	for n := 1; n <= len(celebrationMessage); n++ {
		out = append(out, frame{rainbow(n), typeDelay})
	}

	return out
}

func burst(step, width int) string {
	var b strings.Builder

	for column := 0; column < width; column++ {
		age := step - column*burstSteps/width

		if column%2 == 1 || age < 0 || age >= len(burstSparks)*sparkFrames {
			b.WriteString(" ")
			continue
		}

		color := rainbowColors[column*len(rainbowColors)/width]
		b.WriteString(color + string(burstSparks[age/sparkFrames]) + ansiReset)
	}

	return strings.TrimRight(b.String(), " ")
}

func rainbow(typed int) string {
	var b strings.Builder

	for i, letter := range celebrationMessage[:typed] {
		color := rainbowColors[i*len(rainbowColors)/len(celebrationMessage)]
		b.WriteString(color + string(letter) + ansiReset)
	}

	return b.String()
}
