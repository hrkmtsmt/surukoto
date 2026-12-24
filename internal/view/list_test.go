package view

import (
	"fmt"
	"strings"
	"testing"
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

func TestOpenTasksStyled(t *testing.T) {
	want := "\x1b[1m● FOCUS  1\x1b[0m\n  \x1b[2m1\x1b[0m  A\n\n○ BACKLOG  2\n  \x1b[2m2\x1b[0m  B\n  \x1b[2m3\x1b[0m  C\n"

	if got := OpenTasks(focus, backlog, 0, Colored); got != want {
		t.Fatalf("got %q\nwant %q", got, want)
	}
}
