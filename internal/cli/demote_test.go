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
	want := []model.Backlog{{ID: "f1", Title: "A", CreatedAt: created}}

	if got := demote(sample.Focus); !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
