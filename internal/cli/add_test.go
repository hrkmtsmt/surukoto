package cli

import (
	"slices"
	"testing"

	"github.com/hrkmtsmt/surukoto/internal/model"
)

func TestAddAppendsToBacklog(t *testing.T) {
	h := newHarness(t)
	h.mustRun("add", "Task A")
	h.mustRun("add", "Task B")
	h.wantList("○ BACKLOG  2\n  1  Task A\n  2  Task B\n")
}

func TestAddRejectsDuplicateInFocusOrBacklog(t *testing.T) {
	h := newHarness(t)
	h.seed(1, "Task A", "Task B")
	h.wantErr("task already exists: Task A", "add", "Task A")
	h.wantErr("task already exists: Task B", "add", "Task B")
	h.wantList("● FOCUS  1/3\n  1  Task A\n\n○ BACKLOG  1\n  2  Task B\n")
}

func TestAddAllowsTitleOnlyInDone(t *testing.T) {
	h := newHarness(t)
	h.seed(1, "Task A")
	h.mustRun("complete", "1")
	h.mustRun("add", "Task A")
	h.wantList("○ BACKLOG  1\n  1  Task A\n")
}

func TestAddRejectsEmptyTitle(t *testing.T) {
	h := newHarness(t)
	h.wantErr("title is empty", "add", "  ")
}

func TestAddTrimsTitle(t *testing.T) {
	h := newHarness(t)
	h.mustRun("add", "  Task A  ")
	h.wantList("○ BACKLOG  1\n  1  Task A\n")
}

func TestAddFromEditorAddsEachLine(t *testing.T) {
	h := newHarness(t)
	h.editorOut = "Task A\n# note\n\nTask B\n"
	h.mustRun("add")
	h.wantList("○ BACKLOG  2\n  1  Task A\n  2  Task B\n")
}

func TestAddFromEditorEmptyAborts(t *testing.T) {
	h := newHarness(t)
	h.editorOut = "# only a comment\n\n"

	if out := h.mustRun("add"); out != "Aborted: no tasks entered.\n" {
		t.Fatalf("got %q", out)
	}

	h.wantList("No tasks.\n")
}

func TestAddFromEditorDuplicateAddsNothing(t *testing.T) {
	h := newHarness(t)
	h.mustRun("add", "Task A")
	h.editorOut = "Task B\nTask A\n"
	h.wantErr("task already exists: Task A", "add")
	h.wantList("○ BACKLOG  1\n  1  Task A\n")
}

func TestCheckNewTitles(t *testing.T) {
	tests := []struct {
		name    string
		titles  []string
		wantErr string
	}{
		{"new", []string{"D"}, ""},
		{"taken by an sample task", []string{"D", "B"}, "task already exists: B"},
		{"repeated in the input", []string{"D", "D"}, "task already exists: D"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := checkNewTitles(tt.titles, sample); errText(err) != tt.wantErr {
				t.Fatalf("got %q, want %q", errText(err), tt.wantErr)
			}
		})
	}
}

func TestAddBuildsBacklogRows(t *testing.T) {
	added, err := add(sample, []string{"  D ", "E"}, at, ids("n1", "n2"))

	if err != nil {
		t.Fatal(err)
	}

	want := []model.Backlog{{ID: "n1", Title: "D", CreatedAt: at}, {ID: "n2", Title: "E", CreatedAt: at}}

	if !slices.Equal(added, want) {
		t.Fatalf("got %+v, want %+v", added, want)
	}
}

func TestAddRejects(t *testing.T) {
	tests := []struct {
		name    string
		titles  []string
		wantErr string
	}{
		{"empty title", []string{" "}, "title is empty"},
		{"taken title", []string{"B"}, "task already exists: B"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := add(sample, tt.titles, at, ids("n1")); errText(err) != tt.wantErr {
				t.Fatalf("got %q, want %q", errText(err), tt.wantErr)
			}
		})
	}
}
