package view

import (
	"errors"
	"testing"

	"github.com/hrkmtsmt/surukoto/internal/model"
)

func TestDeletePrompt(t *testing.T) {
	if got, want := DeletePrompt([]string{"A"}), "  A\nDelete 1 task? [y/N] "; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}

	if got, want := DeletePrompt([]string{"A", "B"}), "  A\n  B\nDelete 2 tasks? [y/N] "; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestDeleted(t *testing.T) {
	if got, want := Deleted([]string{"A", "B"}), "Deleted: A\nDeleted: B\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestCompleted(t *testing.T) {
	if got, want := Completed([]model.Done{{Title: "A"}}), "Completed: A\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestError(t *testing.T) {
	err := errors.New("no such task: 9")

	if got, want := Error(err, Plain), "Error: no such task: 9\n"; got != want {
		t.Fatalf("plain: got %q, want %q", got, want)
	}

	if got, want := Error(err, Colored), "\x1b[31mError:\x1b[0m no such task: 9\n"; got != want {
		t.Fatalf("colored: got %q, want %q", got, want)
	}

	if got := Error(err, Styled); got != "Error: no such task: 9\n" {
		t.Fatalf("NO_COLOR should drop red: %q", got)
	}
}
