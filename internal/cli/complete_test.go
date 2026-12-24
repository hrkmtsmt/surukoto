package cli

import (
	"slices"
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

func TestCompleteBuildsDoneRows(t *testing.T) {
	removed, added, err := complete(sample, []string{"1"}, at, ids("x"))

	if err != nil {
		t.Fatal(err)
	}

	if !slices.Equal(removed, sample.Focus) {
		t.Fatalf("removed %v, want %v", removed, sample.Focus)
	}

	if want := []model.Done{{ID: "x", Title: "A", CreatedAt: created, CompletedAt: at}}; !slices.Equal(added, want) {
		t.Fatalf("added %v, want %v", added, want)
	}
}
