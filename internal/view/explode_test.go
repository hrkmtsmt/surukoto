package view

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestExplosionFramesFitOnOneLine(t *testing.T) {
	for _, width := range append([]int{1, 5, 10}, widths...) {
		for i, f := range explosionFrames(width, Colored) {
			if strings.ContainsAny(f.text, "\r\n") {
				t.Fatalf("width %d: frame %d spans more than one line: %q", width, i, f.text)
			}

			if w := utf8.RuneCountInString(plain(f.text)); w > width {
				t.Fatalf("width %d: frame %d is %d columns wide", width, i, w)
			}
		}
	}
}

func TestExplosionLastsAboutASecondAtAnyWidth(t *testing.T) {
	want := duration(explosionFrames(80, Colored))

	if want < 800*time.Millisecond || want > 1200*time.Millisecond {
		t.Fatalf("lasts %v, want about one second", want)
	}

	for _, width := range widths {
		if got := duration(explosionFrames(width, Colored)); got != want {
			t.Fatalf("width %d: lasts %v, want %v", width, got, want)
		}
	}
}

func TestGaugeOnlySwellsUntilItBursts(t *testing.T) {
	previous := 0

	for step := range swellSteps {
		cells := utf8.RuneCountInString(plain(swollen(step, 80, Colored)))

		if cells < previous {
			t.Fatalf("step %d shrinks from %d to %d columns", step, previous, cells)
		}

		previous = cells
	}
}

func TestGaugeTurnsFromCyanToRed(t *testing.T) {
	first, last := swollen(0, 80, Colored), swollen(swellSteps-1, 80, Colored)

	if !strings.Contains(first, "\x1b[36m") || !strings.Contains(last, "\x1b[31m") {
		t.Fatalf("first %q, last %q", first, last)
	}
}

func TestExplosionReachesBothSides(t *testing.T) {
	for _, width := range widths {
		left, right := width, 0

		for step := range blastSteps {
			p := plain(blast(step, width, Colored))

			if i := strings.IndexAny(p, "*+."); i >= 0 {
				left, right = min(left, i), max(right, strings.LastIndexAny(p, "*+."))
			}
		}

		if left > 1 || right < width-2 {
			t.Fatalf("width %d: sparks cover columns %d to %d", width, left, right)
		}
	}
}

func TestExplosionDropsColorWithNoColor(t *testing.T) {
	for i, f := range explosionFrames(80, Styled) {
		if f.text != plain(f.text) {
			t.Fatalf("frame %d has color: %q", i, f.text)
		}
	}
}

func TestExplosionLeavesAnEmptyLineForTheMessage(t *testing.T) {
	var b strings.Builder
	Explode(&b, 80, Colored, func(time.Duration) {})

	if out := b.String(); !strings.HasSuffix(out, "\r\x1b[2K\x1b[?25h") || strings.Contains(out, "\n") {
		t.Fatalf("got %q", out[max(0, len(out)-40):])
	}
}
