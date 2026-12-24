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
	h.wantList("● FOCUS  3\n  1  Task A\n  2  Task B\n  3  Task D\n\n○ BACKLOG  1\n  4  Task C\n")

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
	h.wantList("● FOCUS  2\n  1  Task A\n  2  Task B\n")
}

func TestPromoteMultiple(t *testing.T) {
	h := newHarness(t)
	h.seed(2, "Task A", "Task B", "Task C", "Task D")
	h.mustRun("promote", "3", "4")
	h.wantList("● FOCUS  4\n  1  Task A\n  2  Task B\n  3  Task C\n  4  Task D\n")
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
	h.wantList("● FOCUS  2\n  1  Task A\n  2  Task B\n\n○ BACKLOG  1\n  3  Task C\n")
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
	h.mustRun("config", "focus.limit", "3")
	h.seed(3, "Task A", "Task B", "Task C", "Task D")
	h.wantErr("focus limit reached (3/3)", "promote", "4")
}

func TestPromoteBeyondLimitMovesNothing(t *testing.T) {
	h := newHarness(t)
	h.mustRun("config", "focus.limit", "3")
	h.seed(2, "Task A", "Task B", "Task C", "Task D")
	h.wantErr("focus limit exceeded: 2 in FOCUS + 2 to promote > 3", "promote", "3", "4")
	h.wantList("● FOCUS  2/3\n  1  Task A\n  2  Task B\n\n○ BACKLOG  2\n  3  Task C\n  4  Task D\n")
}

func TestPromoteWithoutLimit(t *testing.T) {
	h := newHarness(t)
	h.seed(6, "A", "B", "C", "D", "E", "F")
}

func TestPromoteBuildsFocusRows(t *testing.T) {
	removed, added, err := promote(sample, []string{"3", "2"}, 0, at)

	if err != nil {
		t.Fatal(err)
	}

	if !slices.Equal(removed, sample.Backlog) {
		t.Fatalf("removed %v, want %v", removed, sample.Backlog)
	}

	want := []model.Focus{
		{ID: "b1", Title: "B", CreatedAt: created, PromotedAt: at},
		{ID: "b2", Title: "C", CreatedAt: created, PromotedAt: at},
	}

	if !slices.Equal(added, want) {
		t.Fatalf("added %v, want %v", added, want)
	}
}

func TestPromoteChecksTheLimit(t *testing.T) {
	_, _, err := promote(sample, []string{"2", "3"}, 2, at)

	if errText(err) != "focus limit exceeded: 1 in FOCUS + 2 to promote > 2" {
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
		{"already full", 3, 1, 3, "focus limit reached (3/3)"},
		{"over after lowering", 4, 1, 3, "focus limit reached (4/3)"},
		{"too many at once", 2, 2, 3, "focus limit exceeded: 2 in FOCUS + 2 to promote > 3"},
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
