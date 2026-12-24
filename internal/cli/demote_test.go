package cli

import (
	"slices"
	"testing"

	"github.com/hrkmtsmt/surukoto/internal/model"
)

func TestDemoteMovesBackToBacklog(t *testing.T) {
	h := newHarness(t)
	h.seed(1, "Task A", "Task B")
	h.mustRun("demote", "1")
	h.wantList("○ BACKLOG  2\n  1  Task A\n  2  Task B\n")
	h.wantTitles("focus")
}

func TestDemoteRejectsBacklogTask(t *testing.T) {
	h := newHarness(t)
	h.seed(2, "Task A", "Task B", "Task C")
	h.wantErr("not in FOCUS: 3", "demote", "3")
}

func TestDemoteBuildsBacklogRows(t *testing.T) {
	removed, added, err := demote(sample, []string{"1"}, ids("x"))

	if err != nil {
		t.Fatal(err)
	}

	if !slices.Equal(removed, sample.Focus) {
		t.Fatalf("removed %v, want %v", removed, sample.Focus)
	}

	if want := []model.Backlog{{ID: "x", Title: "A", CreatedAt: created}}; !slices.Equal(added, want) {
		t.Fatalf("added %v, want %v", added, want)
	}
}
