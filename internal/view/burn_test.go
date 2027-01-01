package view

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

var full = HandsFullError{InFocus: 3, Limit: 3}

const fullMessage = "Your hands are full! FOCUS is 3/3. Complete or demote one first."

func TestFlameFramesFitOnOneLine(t *testing.T) {
	for _, width := range append([]int{1, 5, 10}, widths...) {
		for i, f := range flameFrames(width, full, Colored) {
			if strings.ContainsAny(f.text, "\r\n") {
				t.Fatalf("width %d: frame %d spans more than one line: %q", width, i, f.text)
			}

			if w := utf8.RuneCountInString(plain(f.text)); w > width {
				t.Fatalf("width %d: frame %d is %d columns wide", width, i, w)
			}
		}
	}
}

func TestFlameLastsTheSameAtAnyWidth(t *testing.T) {
	want := duration(flameFrames(80, full, Colored))

	if want < time.Second || want > 1500*time.Millisecond {
		t.Fatalf("lasts %v, want one to one and a half seconds", want)
	}

	for _, width := range widths {
		if got := duration(flameFrames(width, full, Colored)); got != want {
			t.Fatalf("width %d: lasts %v, want %v", width, got, want)
		}
	}
}

func TestFlameSpreadsFromRightToLeft(t *testing.T) {
	for _, width := range widths {
		previous := width

		for i, f := range flameFrames(width, full, Colored)[:igniteFrames] {
			text := plain(f.text)
			front := utf8.RuneCountInString(text[:strings.IndexAny(text, flameLevels)])

			if front > previous {
				t.Fatalf("width %d: frame %d goes back from column %d to %d", width, i, previous, front)
			}

			previous = front
		}

		if previous != 0 {
			t.Fatalf("width %d: the flame stops at column %d", width, previous)
		}
	}
}

func TestSmokeUncoversTheMessageFromLeftToRight(t *testing.T) {
	previous := 0

	for i, f := range flameFrames(80, full, Colored)[igniteFrames:] {
		text := plain(f.text)
		smoke := strings.IndexAny(text, "▓▒░"+flameLevels)

		if smoke < 0 {
			smoke = len(text)
		}

		if !strings.HasPrefix(fullMessage, strings.TrimRight(text[:smoke], " ")) {
			t.Fatalf("frame %d shows %q", i, text[:smoke])
		}

		previous = max(previous, smoke)
	}

	if previous < len(fullMessage) {
		t.Fatalf("uncovers %d of %d letters", previous, len(fullMessage))
	}
}

func TestFlameEndsWithAsMuchOfTheMessageAsFits(t *testing.T) {
	for _, width := range widths {
		frames := flameFrames(width, full, Colored)
		want := strings.TrimRight(fullMessage[:min(width, len(fullMessage))], " ")

		if got := plain(frames[len(frames)-1].text); got != want {
			t.Fatalf("width %d: got %q, want %q", width, got, want)
		}
	}
}

func TestFlameDropsColorWithNoColor(t *testing.T) {
	for i, f := range flameFrames(80, full, Styled) {
		if strings.Contains(f.text, "\x1b[3") {
			t.Fatalf("frame %d has color: %q", i, f.text)
		}
	}
}

func TestBurnLeavesAnEmptyLineForTheMessage(t *testing.T) {
	var b strings.Builder
	Burn(&b, 80, full, Colored, func(time.Duration) {})

	if out := b.String(); !strings.HasSuffix(out, "\r\x1b[2K\x1b[?25h") || strings.Contains(out, "\n") {
		t.Fatalf("got %q", out[max(0, len(out)-40):])
	}
}
