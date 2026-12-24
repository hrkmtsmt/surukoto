package view

import (
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

var ansi = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`)

func plain(s string) string { return ansi.ReplaceAllString(s, "") }

var widths = []int{20, 21, 80, 81, 200, 400}

func TestCelebrationFramesFitOnOneLine(t *testing.T) {
	for _, width := range widths {
		for i, f := range frames(width) {
			if strings.ContainsAny(f.text, "\r\n") {
				t.Fatalf("width %d: frame %d spans more than one line: %q", width, i, f.text)
			}

			if w := utf8.RuneCountInString(plain(f.text)); w > width {
				t.Fatalf("width %d: frame %d is %d columns wide", width, i, w)
			}
		}
	}
}

func TestCelebrationLastsTheSameAtAnyWidth(t *testing.T) {
	want := duration(frames(80))

	if want > 1500*time.Millisecond {
		t.Fatalf("animation lasts %v, want about one second", want)
	}

	for _, width := range widths {
		if got := duration(frames(width)); got != want {
			t.Fatalf("width %d: lasts %v, want %v", width, got, want)
		}
	}
}

func TestCelebrationBurstLastsFourTenthsOfASecond(t *testing.T) {
	for _, width := range widths {
		var burst []frame

		for _, f := range frames(width) {
			if typedPrefix(f) == "" {
				burst = append(burst, f)
			}
		}

		if got := duration(burst); got != 400*time.Millisecond {
			t.Fatalf("width %d: burst lasts %v, want 400ms", width, got)
		}
	}
}

func duration(frames []frame) time.Duration {
	var total time.Duration

	for _, f := range frames {
		total += f.delay
	}

	return total
}

func typedPrefix(f frame) string {
	p := plain(f.text)
	n := 0

	for n < len(celebrationMessage) && n < len(p) && p[n] == celebrationMessage[n] {
		n++
	}

	return celebrationMessage[:n]
}

func TestCelebrationBurstCrossesTheWholeWidth(t *testing.T) {
	for _, width := range widths {
		var heads []int

		for _, f := range frames(width) {
			if i := strings.LastIndex(plain(f.text), "*"); i >= 0 {
				heads = append(heads, i)
			}
		}

		if !slices.IsSorted(heads) {
			t.Fatalf("width %d: burst does not move left to right: %v", width, heads)
		}

		if last := heads[len(heads)-1]; last < width-2 {
			t.Fatalf("width %d: burst stops at column %d", width, last)
		}
	}
}

func TestCelebrationTypesMessageOneLetterAtATime(t *testing.T) {
	var typed []string

	for _, f := range frames(80) {
		p := typedPrefix(f)

		if p == "" {
			continue
		}

		typed = append(typed, p)
	}

	if len(typed) != len(celebrationMessage) {
		t.Fatalf("typed %d steps, want %d: %q", len(typed), len(celebrationMessage), typed)
	}

	for i, p := range typed {
		if p != celebrationMessage[:i+1] {
			t.Fatalf("step %d is %q, want %q", i, p, celebrationMessage[:i+1])
		}
	}
}

func TestRainbowRunsThroughEveryColorInOrder(t *testing.T) {
	text := rainbow(len(celebrationMessage))

	if plain(text) != celebrationMessage {
		t.Fatalf("got %q, want %q", plain(text), celebrationMessage)
	}

	previous := -1

	for _, color := range rainbowColors {
		i := strings.Index(text, color)

		if i <= previous {
			t.Fatalf("color %q is missing or out of order in %q", color, text)
		}

		previous = i
	}
}

func TestRainbowKeepsColorsWhileTyping(t *testing.T) {
	whole := rainbow(len(celebrationMessage))

	for n := 1; n <= len(celebrationMessage); n++ {
		if !strings.HasPrefix(whole, rainbow(n)) {
			t.Fatalf("letters change color after %d are typed", n)
		}
	}
}

func TestCelebrationLeavesTheLineOpenForTheTasks(t *testing.T) {
	var b strings.Builder
	Celebrate(&b, 80, func(time.Duration) {})
	out := plain(b.String())

	if strings.Contains(out, "\n") || !strings.HasSuffix(out, "\r"+celebrationMessage) {
		t.Fatalf("want the message alone on an unfinished line, got %q", out)
	}
}
