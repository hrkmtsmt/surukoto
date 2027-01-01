package view

import (
	"errors"
	"fmt"
	"testing"

	"github.com/hrkmtsmt/surukoto/internal/model"
)

func TestDeletePrompt(t *testing.T) {
	if got, want := DeletePrompt([]string{"A"}, Plain), "  A\nDelete 1 task? [y/N] "; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}

	if got, want := DeletePrompt([]string{"A", "B"}, Plain), "  A\n  B\nDelete 2 tasks? [y/N] "; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestDeleted(t *testing.T) {
	if got, want := Deleted([]string{"A", "B"}, Plain), "Deleted: A\nDeleted: B\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestCompleted(t *testing.T) {
	if got, want := Completed([]model.Done{{Title: "A"}}, Plain), "Completed: A\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestCompletedContinuesTheCelebrationLine(t *testing.T) {
	done := []model.Done{{Title: "A"}, {Title: "B"}}
	want := "Congratulations!  ✓ A\n                  ✓ B\n"

	if got := celebrationMessage + plain(Completed(done, Colored)); got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}

	if got := Completed(done, Plain); got != "Completed: A\nCompleted: B\n" {
		t.Fatalf("piped: %q", got)
	}
}

func TestMessagesOnTerminal(t *testing.T) {
	tests := []struct{ name, got, want string }{
		{"completed", Completed([]model.Done{{Title: "A"}}, Colored), "  \x1b[32m✓\x1b[0m A\n"},
		{"deleted", Deleted([]string{"A"}, Colored), "\x1b[31m✗ Deleted:\x1b[0m A\n"},
		{"prompt", DeletePrompt([]string{"A"}, Colored), "\x1b[31m│\x1b[0m  A\nDelete 1 task? [y/N] "},
		{"NO_COLOR", Deleted([]string{"A"}, Styled), "✗ Deleted: A\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Fatalf("got %q, want %q", tt.got, tt.want)
			}
		})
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

func TestErrorWhenHandsAreFull(t *testing.T) {
	full := HandsFullError{InFocus: 3, Limit: 3}
	tooMany := HandsFullError{InFocus: 1, Limit: 3}

	tests := []struct {
		name string
		err  error
		p    Palette
		want string
	}{
		{"full", full, Plain, "Your hands are full! FOCUS is 3/3. Complete or demote one first.\n"},
		{"wrapped", fmt.Errorf("promote: %w", full), Plain, "Your hands are full! FOCUS is 3/3. Complete or demote one first.\n"},
		{"over a lowered limit", HandsFullError{InFocus: 4, Limit: 3}, Plain, "Your hands are full! FOCUS is 4/3. Complete or demote one first.\n"},
		{"too many at once", tooMany, Plain, "That is too much at once! FOCUS is 1/3, with room for 2 more.\n"},
		{"colored", full, Colored, "\x1b[1m\x1b[31mYour hands are full!\x1b[0m\x1b[0m FOCUS is 3/3. Complete or demote one first.\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Error(tt.err, tt.p); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
