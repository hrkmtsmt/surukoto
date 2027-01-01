package cli

import (
	"slices"
	"testing"

	"github.com/hrkmtsmt/surukoto/internal/model"
)

func TestPromoteMovesToEndOfFocus(t *testing.T) {
	h := newHarness(t)
	h.seed(2, "Task A", "Task B", "Task C", "Task D")
	h.mustRun("promote", "4")
	h.wantList("● FOCUS  3/3\n  1  Task A\n  2  Task B\n  3  Task D\n\n○ BACKLOG  1\n  4  Task C\n")

	h.wantTitles("backlog", "Task C")
}

func TestMovingKeepsTheID(t *testing.T) {
	h := newHarness(t)
	h.seed(0, "Task A")
	before := h.id("backlog", "Task A")
	h.mustRun("promote", "1")

	if after := h.id("focus", "Task A"); after != before {
		t.Fatalf("promote: id %q -> %q, want it kept", before, after)
	}

	h.mustRun("demote", "1")

	if after := h.id("backlog", "Task A"); after != before {
		t.Fatalf("demote: id %q -> %q, want it kept", before, after)
	}

	h.mustRun("promote", "1")
	h.mustRun("complete", "1")

	if after := h.id("done", "Task A"); after != before {
		t.Fatalf("complete: id %q -> %q, want it kept", before, after)
	}
}

func TestPromoteKeepsListOrderWhateverTheArgumentOrder(t *testing.T) {
	h := newHarness(t)
	h.seed(0, "Task A", "Task B")
	h.mustRun("promote", "2", "1")
	h.wantList("● FOCUS  2/3\n  1  Task A\n  2  Task B\n")
}

func TestPromoteMultiple(t *testing.T) {
	h := newHarness(t)
	h.seed(1, "Task A", "Task B", "Task C", "Task D")
	h.mustRun("promote", "2", "3")
	h.wantList("● FOCUS  3/3\n  1  Task A\n  2  Task B\n  3  Task C\n\n○ BACKLOG  1\n  4  Task D\n")
}

func TestPromoteTopMovesToTheStartOfFocus(t *testing.T) {
	h := newHarness(t)
	h.seed(2, "Task A", "Task B", "Task C")
	h.mustRun("promote", "--top", "3")
	h.wantList("● FOCUS  3/3\n  1  Task C\n  2  Task A\n  3  Task B\n")
}

func TestPromoteTopAgainGoesAboveTheEarlierOne(t *testing.T) {
	h := newHarness(t)
	h.seed(1, "Task A", "Task B", "Task C")
	h.mustRun("promote", "-t", "2")
	h.mustRun("promote", "-t", "3")
	h.wantList("● FOCUS  3/3\n  1  Task C\n  2  Task B\n  3  Task A\n")
}

func TestPromoteGoesToTheEndAfterTop(t *testing.T) {
	h := newHarness(t)
	h.seed(1, "Task A", "Task B", "Task C")
	h.mustRun("promote", "--top", "2")
	h.mustRun("promote", "3")
	h.wantList("● FOCUS  3/3\n  1  Task B\n  2  Task A\n  3  Task C\n")
}

func TestPromoteGoesBelowTheOnlyTaskLeftFromTop(t *testing.T) {
	h := newHarness(t)
	h.seed(1, "Task A", "Task B", "Task C")
	h.mustRun("promote", "--top", "2")
	h.mustRun("demote", "2")
	h.mustRun("promote", "3")
	h.wantList("● FOCUS  2/3\n  1  Task B\n  2  Task C\n\n○ BACKLOG  1\n  3  Task A\n")
}

func TestPromoteTopKeepsListOrderWhateverTheArgumentOrder(t *testing.T) {
	h := newHarness(t)
	h.seed(1, "Task A", "Task B", "Task C")
	h.mustRun("promote", "--top", "3", "2")
	h.wantList("● FOCUS  3/3\n  1  Task B\n  2  Task C\n  3  Task A\n")
}

func TestPromoteTopIntoAnEmptyFocus(t *testing.T) {
	h := newHarness(t)
	h.seed(0, "Task A")
	h.mustRun("promote", "--top", "1")
	h.wantList("● FOCUS  1/3\n  1  Task A\n")
}

func TestPromoteTopAtLimitMovesNothing(t *testing.T) {
	h := newHarness(t)
	h.seed(3, "Task A", "Task B", "Task C", "Task D")
	h.wantErr("Your hands are full! FOCUS is 3/3.", "promote", "--top", "4")
	h.wantList("● FOCUS  3/3\n  1  Task A\n  2  Task B\n  3  Task C\n\n○ BACKLOG  1\n  4  Task D\n")
}

func TestPromoteTopRejectsFocusTask(t *testing.T) {
	h := newHarness(t)
	h.seed(2, "Task A", "Task B")
	h.wantErr("not in BACKLOG: 2", "promote", "--top", "2")
}

func TestPromoteRejectsFocusTask(t *testing.T) {
	h := newHarness(t)
	h.seed(1, "Task A", "Task B")
	h.wantErr("not in BACKLOG: 1", "promote", "1")
}

func TestPromoteWithMissingNumberChangesNothing(t *testing.T) {
	h := newHarness(t)
	h.seed(2, "Task A", "Task B", "Task C")
	h.wantErr("no such task: 9", "promote", "3", "9")
	h.wantList("● FOCUS  2/3\n  1  Task A\n  2  Task B\n\n○ BACKLOG  1\n  3  Task C\n")
}

func TestPromoteRejectsNonNumber(t *testing.T) {
	h := newHarness(t)
	h.seed(0, "Task A")
	h.wantErr("invalid number: x", "promote", "x")
}

func TestPromoteUpToLimit(t *testing.T) {
	h := newHarness(t)
	h.mustRun("config", "focus.limit", "3")
	h.seed(2, "Task A", "Task B", "Task C")
	h.mustRun("promote", "3")
	h.wantList("● FOCUS  3/3\n  1  Task A\n  2  Task B\n  3  Task C\n")
}

func TestPromoteAtLimitFails(t *testing.T) {
	h := newHarness(t)
	h.seed(3, "Task A", "Task B", "Task C", "Task D")
	h.wantErr("Your hands are full! FOCUS is 3/3.", "promote", "4")
}

func TestPromoteExplodesOnATerminalWhenHandsAreFull(t *testing.T) {
	tests := []struct {
		name    string
		tty     bool
		numbers []string
		want    int
	}{
		{"full", true, []string{"promote", "4"}, 1},
		{"piped", false, []string{"promote", "4"}, 0},
		{"another mistake", true, []string{"promote", "9"}, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newHarness(t)
			h.seed(3, "Task A", "Task B", "Task C", "Task D")
			h.stdoutIsTTY = tt.tty

			if _, err := h.run(tt.numbers...); err == nil || h.exploded != tt.want {
				t.Fatalf("err %v, exploded %d times, want %d", err, h.exploded, tt.want)
			}
		})
	}
}

func TestPromoteBeyondLimitMovesNothing(t *testing.T) {
	h := newHarness(t)
	h.mustRun("config", "focus.limit", "3")
	h.seed(2, "Task A", "Task B", "Task C", "Task D")
	h.wantErr("That is too much at once! FOCUS is 2/3, with room for 1 more.", "promote", "3", "4")
	h.wantList("● FOCUS  2/3\n  1  Task A\n  2  Task B\n\n○ BACKLOG  2\n  3  Task C\n  4  Task D\n")
}

func TestPromoteWithoutLimit(t *testing.T) {
	h := newHarness(t)
	h.mustRun("config", "focus.limit", "0")
	h.seed(6, "A", "B", "C", "D", "E", "F")
	h.wantList("● FOCUS  6\n  1  A\n  2  B\n  3  C\n  4  D\n  5  E\n  6  F\n")
}

func TestPromoteBuildsFocusRows(t *testing.T) {
	got, err := promote(sample, sample.Backlog, false, 0, at)

	if err != nil {
		t.Fatal(err)
	}

	want := []model.Focus{
		{ID: "b1", Title: "B", CreatedAt: created, PromotedAt: at},
		{ID: "b2", Title: "C", CreatedAt: created, PromotedAt: at},
	}

	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestPromoteChecksTheLimit(t *testing.T) {
	_, err := promote(sample, sample.Backlog, false, 2, at)

	if errText(err) != "That is too much at once! FOCUS is 1/2, with room for 1 more." {
		t.Fatalf("got %q", errText(err))
	}
}

func TestCheckFocusLimit(t *testing.T) {
	tests := []struct {
		name                      string
		inFocus, promoting, limit int
		wantErr                   string
	}{
		{"no limit", 10, 5, 0, ""},
		{"fits exactly", 2, 1, 3, ""},
		{"already full", 3, 1, 3, "Your hands are full! FOCUS is 3/3."},
		{"over after lowering", 4, 1, 3, "Your hands are full! FOCUS is 4/3."},
		{"too many at once", 2, 2, 3, "That is too much at once! FOCUS is 2/3, with room for 1 more."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkFocusLimit(tt.inFocus, tt.promoting, tt.limit)

			if errText(err) != tt.wantErr {
				t.Fatalf("got %q, want %q", errText(err), tt.wantErr)
			}
		})
	}
}

func TestPromotedPosition(t *testing.T) {
	focus := []model.Focus{{Position: -2}, {Position: 0}}

	for _, tt := range []struct {
		name  string
		focus []model.Focus
		top   bool
		want  int
	}{
		{"above the first", focus, true, -3},
		{"beside the last", focus, false, 0},
		{"top of an empty FOCUS", nil, true, 0},
		{"end of an empty FOCUS", nil, false, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := promotedPosition(tt.focus, tt.top); got != tt.want {
				t.Fatalf("got %d, want %d", got, tt.want)
			}
		})
	}
}
