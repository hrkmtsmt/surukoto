package view

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/hrkmtsmt/surukoto/internal/model"
)

var (
	focus   = []string{"A"}
	backlog = []string{"B", "C"}
)

func TestOpenTasks(t *testing.T) {
	want := "● FOCUS  1\n  1  A\n\n○ BACKLOG  2\n  2  B\n  3  C\n"

	if got := OpenTasks(focus, backlog, 0, Plain); got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}

	if got := OpenTasks(nil, nil, 0, Plain); got != "No tasks.\n" {
		t.Fatalf("empty: %q", got)
	}
}

func TestOpenTasksWithLimit(t *testing.T) {
	if got := OpenTasks(focus, backlog, 3, Plain); !strings.HasPrefix(got, "● FOCUS  1/3\n") {
		t.Fatalf("got %q", got)
	}
}

func TestOpenTasksAlignsNumbers(t *testing.T) {
	var backlog []string

	for i := 0; i < 10; i++ {
		backlog = append(backlog, fmt.Sprint(i+1))
	}

	got := OpenTasks(nil, backlog, 0, Plain)

	if !strings.Contains(got, "\n   1  1\n") || !strings.Contains(got, "\n  10  10\n") {
		t.Fatalf("numbers not right-aligned:\n%s", got)
	}
}

func TestOpenTasksOnTerminal(t *testing.T) {
	want := "┌ FOCUS  ━── 1/3\n│  1  A\n\n┌ BACKLOG  2\n│  2  B\n│  3  C\n"

	if got := plain(OpenTasks(focus, backlog, 3, Colored)); got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}

	if got := plain(OpenTasks(focus, nil, 0, Colored)); got != "┌ FOCUS  1\n│  1  A\n" {
		t.Fatalf("no limit: %q", got)
	}
}

func TestOpenTasksColors(t *testing.T) {
	got := OpenTasks(focus, backlog, 0, Colored)

	for _, want := range []string{
		"\x1b[1m\x1b[36m┌ FOCUS\x1b[0m\x1b[0m",
		"\x1b[36m│\x1b[0m  \x1b[36m1\x1b[0m  A\n",
		"\x1b[2m┌ BACKLOG  2\x1b[0m",
		"\x1b[2m│\x1b[0m  \x1b[2m2\x1b[0m  B\n",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in %q", want, got)
		}
	}
}

func TestGauge(t *testing.T) {
	tests := []struct {
		name         string
		count, limit int
		want         string
	}{
		{"no limit", 2, 0, ""},
		{"part", 2, 3, "━━─ "},
		{"full", 3, 3, "━━━ "},
		{"over a lowered limit", 5, 3, "━━━ "},
		{"scaled", 10, 20, "━━━━━───── "},
		{"scaled, one task", 1, 100, "━───────── "},
		{"scaled, one slot left", 99, 100, "━━━━━━━━━─ "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := plain(gauge(tt.count, tt.limit, Colored)); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}

	if got := gauge(2, 3, Plain); got != "" {
		t.Fatalf("piped: %q", got)
	}
}

func TestDoneTasks(t *testing.T) {
	jst := time.FixedZone("JST", 9*60*60)
	done := []model.Done{
		{Title: "A", CompletedAt: time.Date(2026, 12, 15, 9, 4, 0, 0, time.UTC)},
		{Title: "B", CompletedAt: time.Date(2026, 12, 15, 1, 0, 0, 0, time.UTC)},
		{Title: "C", CompletedAt: time.Date(2026, 12, 14, 9, 30, 0, 0, time.UTC)},
	}
	want := "✓ DONE  2026-12-15 (Tue)\n  2026-12-15 18:04  A\n  2026-12-15 10:00  B\n\n✓ DONE  2026-12-14 (Mon)\n  2026-12-14 18:30  C\n"

	if got := DoneTasks(done, jst, Plain); got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

func TestDoneTasksStyled(t *testing.T) {
	done := []model.Done{{Title: "A", CompletedAt: time.Date(2026, 12, 15, 9, 4, 0, 0, time.UTC)}}
	want := "\x1b[1m\x1b[32m┌ DONE  2026-12-15 (Tue)\x1b[0m\x1b[0m\n\x1b[32m│\x1b[0m  \x1b[2m09:04\x1b[0m  A\n"

	if got := DoneTasks(done, time.UTC, Colored); got != want {
		t.Fatalf("got %q\nwant %q", got, want)
	}
}

func TestDoneTasksWithoutColor(t *testing.T) {
	done := []model.Done{{Title: "A", CompletedAt: time.Date(2026, 12, 15, 9, 4, 0, 0, time.UTC)}}
	got := DoneTasks(done, time.UTC, Styled)

	if strings.Contains(got, "\x1b[32m") || !strings.Contains(got, "\x1b[1m") {
		t.Fatalf("NO_COLOR should drop green but keep bold: %q", got)
	}
}
