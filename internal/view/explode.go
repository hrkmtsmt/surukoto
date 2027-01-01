package view

import (
	"fmt"
	"io"
	"strings"
	"time"
)

const (
	swellSteps  = 18
	shakeSteps  = 6
	blastSpread = 20
	blastSteps  = blastSpread + 3*sparkFrames - 1
	gaugeStart  = 3
	gaugeFull   = 36
	swellDelay  = 25 * time.Millisecond
	shakeDelay  = 30 * time.Millisecond
)

var gaugeLevels = []rune{'▂', '▃', '▄', '▅', '▆', '▇', '█'}

// Explode leaves its line empty, and Error fills it with the message.
func Explode(w io.Writer, width int, p Palette, sleep func(time.Duration)) {
	fmt.Fprint(w, "\x1b[?25l")
	defer fmt.Fprint(w, "\r\x1b[2K\x1b[?25h")

	for _, f := range explosionFrames(width, p) {
		fmt.Fprint(w, "\r\x1b[2K"+f.text)
		sleep(f.delay)
	}
}

func explosionFrames(width int, p Palette) []frame {
	var out []frame

	for step := range swellSteps {
		out = append(out, frame{swollen(step, width, p), swellDelay})
	}

	for step := range shakeSteps {
		out = append(out, frame{shaken(step, width, p), shakeDelay})
	}

	for step := range blastSteps {
		out = append(out, frame{blast(step, width, p), burstDelay})
	}

	return out
}

func swollen(step, width int, p Palette) string {
	full := fullCells(width)
	start := min(gaugeStart, full)
	last := swellSteps - 1
	cells := start + (full-start)*step*step/(last*last)
	level := gaugeLevels[step*len(gaugeLevels)/swellSteps]
	heat := []func(string) string{p.cyan, p.yellow, p.red}
	return heat[step*len(heat)/swellSteps](strings.Repeat(string(level), cells))
}

func shaken(step, width int, p Palette) string {
	gauge := swollen(swellSteps-1, width, p)

	if step%2 == 1 || fullCells(width) == width {
		return gauge
	}

	return " " + gauge
}

func blast(step, width int, p Palette) string {
	var b strings.Builder
	center := fullCells(width) / 2
	farthest := max(center, width-1-center, 1)
	heat := []func(string) string{p.yellow, p.yellow, p.red}

	for column := range width {
		distance := max(column-center, center-column)
		age := step - distance*blastSpread/farthest

		if column%2 == 1 || age < 0 || age >= len(burstSparks)*sparkFrames {
			b.WriteString(" ")
			continue
		}

		spark := age / sparkFrames
		b.WriteString(heat[spark](string(burstSparks[spark])))
	}

	return strings.TrimRight(b.String(), " ")
}

func fullCells(width int) int { return max(1, min(width-1, gaugeFull)) }
