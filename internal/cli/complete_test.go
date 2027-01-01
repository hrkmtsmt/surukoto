package cli

import (
	"slices"
	"strings"
	"testing"

	"github.com/hrkmtsmt/surukoto/internal/model"
)

func TestCompleteMovesToDone(t *testing.T) {
	h := newHarness(t)
	h.seed(1, "Task A")
	h.mustRun("complete", "1")
	h.wantTitles("focus")
	h.wantTitles("done", "Task A")
	h.wantList("No tasks.\n")
}

func TestCompleteMultiple(t *testing.T) {
	h := newHarness(t)
	h.seed(2, "Task A", "Task B", "Task C")
	h.mustRun("complete", "1", "2")
	h.wantList("○ BACKLOG  1\n  1  Task C\n")
}

func TestCompleteRejectsBacklogTask(t *testing.T) {
	h := newHarness(t)
	h.seed(2, "Task A", "Task B", "Task C")
	h.wantErr("not in FOCUS: 3", "complete", "3")
}

func TestCompleteCelebratesOnTerminal(t *testing.T) {
	h := newHarness(t)
	h.seed(1, "Task A")
	h.stdoutIsTTY = true
	h.mustRun("complete", "1")

	if h.celebrated != 1 {
		t.Fatalf("celebration shown %d times, want 1", h.celebrated)
	}
}

func TestCompleteSkipsCelebrationOnPipe(t *testing.T) {
	h := newHarness(t)
	h.seed(1, "Task A")
	h.stdoutIsTTY = false
	h.mustRun("complete", "1")

	if h.celebrated != 0 {
		t.Fatalf("celebration shown %d times, want 0", h.celebrated)
	}
}

func TestCompleteBuildsDoneRows(t *testing.T) {
	want := []model.Done{{ID: "f1", Title: "A", CreatedAt: created, CompletedAt: at}}

	if got := complete(sample.Focus, at); !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestCompleteTogetherKeepsFocusOrderInDone(t *testing.T) {
	h := newHarness(t)
	h.seed(0, "Task A", "Task B")
	h.mustRun("promote", "2")
	h.mustRun("promote", "2")
	h.wantList("● FOCUS  2/3\n  1  Task B\n  2  Task A\n")
	h.mustRun("complete", "1", "2")
	lines := taskLines(h.mustRun("list", "--done"))

	if len(lines) != 2 || !strings.HasSuffix(lines[0], "  Task A") || !strings.HasSuffix(lines[1], "  Task B") {
		t.Fatalf("got %q, want the last in FOCUS first", lines)
	}
}
