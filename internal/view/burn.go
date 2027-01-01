package view

import (
	"fmt"
	"io"
	"math"
	"strings"
	"time"
)

const (
	igniteFrames = 16
	smokeFrames  = 16
	clearFrames  = 5
	flameRise    = 4
	smokeLife    = 4
	flameDelay   = 38 * time.Millisecond
	flameLevels  = "▁▂▃▄▅▆▇█"
)

// Burn leaves its line empty, and Error fills it with the message the smoke uncovered.
func Burn(w io.Writer, width int, full HandsFullError, p Palette, sleep func(time.Duration)) {
	fmt.Fprint(w, "\x1b[?25l")
	defer fmt.Fprint(w, "\r\x1b[2K\x1b[?25h")

	for _, f := range flameFrames(width, full, p) {
		fmt.Fprint(w, "\r\x1b[2K"+f.text)
		sleep(f.delay)
	}
}

func flameFrames(width int, full HandsFullError, p Palette) []frame {
	message := full.cells(width, p)
	out := make([]frame, igniteFrames+smokeFrames+clearFrames)

	for step := range out {
		var b strings.Builder

		for column := range width {
			b.WriteString(burningCell(step, column, width, message, p))
		}

		out[step] = frame{strings.TrimRight(b.String(), " "), flameDelay}
	}

	return out
}

func burningCell(step, column, width int, message []string, p Palette) string {
	smoking := float64(step-igniteFrames) - float64(column*smokeFrames)/float64(width)

	if smoking < 0 {
		return flame(step, column, width, p)
	}

	thickness := 1 - smoking/smokeLife + (flicker(column, step)-0.5)*0.35

	switch {
	case thickness > 0.75:
		return p.faint("▓")
	case thickness > 0.45:
		return p.faint("▒")
	case thickness > 0.2:
		return p.faint("░")
	default:
		return message[column]
	}
}

func flame(step, column, width int, p Palette) string {
	spread := igniteFrames - flameRise + 1
	burning := float64(step) - float64((width-1-column)*spread)/float64(width)

	if burning < 0 {
		return ember(burning, flicker(column, step), p)
	}

	height := min(1, (burning+1)/flameRise) * min(1, max(0.1, 0.25+sway(column, step)*0.95))
	levels := []rune(flameLevels)
	level := string(levels[min(len(levels)-1, int(height*float64(len(levels))))])

	if height > 0.62 {
		return p.yellow(level)
	}

	return p.red(level)
}

func ember(burning, chance float64, p Palette) string {
	if burning > -1.5 && chance > 0.6 {
		return p.yellow("·")
	}

	return " "
}

func sway(column, step int) float64 {
	x, t := float64(column), float64(step)
	return 0.5 + 0.24*math.Sin(x*0.9+t*0.9) + 0.16*math.Sin(x*0.37-t*0.7) + 0.3*(flicker(column, step)-0.5)
}

// Not math/rand: a frame must look the same every time to be tested.
func flicker(column, step int) float64 {
	v := math.Sin(float64(column)*127.1+float64(step)*311.7) * 43758.5
	return v - math.Floor(v)
}
