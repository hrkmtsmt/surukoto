package cli

import (
	"slices"
	"strings"
	"testing"

	"github.com/hrkmtsmt/surukoto/internal/model"
)

func TestEditChangesTitleOnly(t *testing.T) {
	h := newHarness(t)
	h.seed(1, "Task A", "Task B")
	var before string
	h.db().QueryRow("SELECT id || created_at || promoted_at FROM focus WHERE title='Task A'").Scan(&before)
	h.mustRun("edit", "1", "New title")
	h.wantList("● FOCUS  1/3\n  1  New title\n\n○ BACKLOG  1\n  2  Task B\n")
	var after string
	h.db().QueryRow("SELECT id || created_at || promoted_at FROM focus WHERE title='New title'").Scan(&after)

	if before == "" || before != after {
		t.Fatalf("id or timestamps changed: %q -> %q", before, after)
	}
}

func TestEditFromEditor(t *testing.T) {
	h := newHarness(t)
	h.seed(0, "Task A", "Task B")
	h.editorOut = "# comment\nRenamed\nignored second line\n"
	h.mustRun("edit", "2")

	if len(h.editorIn) != 1 || !strings.Contains(h.editorIn[0], "Task B") {
		t.Fatalf("editor did not get current title: %q", h.editorIn)
	}

	h.wantList("○ BACKLOG  2\n  1  Task A\n  2  Renamed\n")
}

func TestEditFromEditorEmptyAborts(t *testing.T) {
	h := newHarness(t)
	h.seed(0, "Task A")
	h.editorOut = "# only a comment\n"

	if out := h.mustRun("edit", "1"); out != "Aborted: no title entered.\n" {
		t.Fatalf("got %q", out)
	}

	h.wantList("○ BACKLOG  1\n  1  Task A\n")
}

func TestEditRejectsDuplicate(t *testing.T) {
	h := newHarness(t)
	h.seed(0, "Task A", "Task B")
	h.wantErr("task already exists: Task A", "edit", "2", "Task A")
}

func TestEditKeepingSameTitle(t *testing.T) {
	h := newHarness(t)
	h.seed(0, "Task A")
	h.mustRun("edit", "1", "Task A")
}

func TestEditMissingNumber(t *testing.T) {
	h := newHarness(t)
	h.seed(0, "Task A")
	h.wantErr("no such task: 9", "edit", "9", "x")
}

func TestCheckRename(t *testing.T) {
	if err := checkRename("B", "B", sample); err != nil {
		t.Fatalf("keeping its own title: %v", err)
	}

	if err := checkRename("B", "A", sample); errText(err) != "task already exists: A" {
		t.Fatalf("got %q", errText(err))
	}
}

func mustPick(t *testing.T, number string) Open {
	t.Helper()
	picked, err := sample.pick([]string{number})

	if err != nil {
		t.Fatal(err)
	}

	return picked
}

func TestRenameKeepsEverythingButTheTitle(t *testing.T) {
	tests := []struct {
		name   string
		number string
		want   Open
	}{
		{"focus", "1", Open{Focus: []model.Focus{{ID: "f1", Title: "X", CreatedAt: created, PromotedAt: promoted}}}},
		{"backlog", "3", Open{Backlog: []model.Backlog{{ID: "b2", Title: "X", CreatedAt: created}}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := rename(sample, mustPick(t, tt.number), " X ")

			if err != nil {
				t.Fatal(err)
			}

			if !slices.Equal(got.Focus, tt.want.Focus) || !slices.Equal(got.Backlog, tt.want.Backlog) {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestRenameRejects(t *testing.T) {
	tests := []struct {
		name    string
		number  string
		title   string
		wantErr string
	}{
		{"empty title", "1", " ", "title is empty"},
		{"taken title", "1", "B", "task already exists: B"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := rename(sample, mustPick(t, tt.number), tt.title); errText(err) != tt.wantErr {
				t.Fatalf("got %q, want %q", errText(err), tt.wantErr)
			}
		})
	}
}

func TestEditFromEditorFollowsTheTaskWhenNumbersShift(t *testing.T) {
	h := newHarness(t)
	h.seed(0, "Task A", "Task B")
	h.editorOut = "Renamed\n"
	h.whileEditing = func() { h.mustRun("delete", "-f", "1") }
	h.mustRun("edit", "2")
	h.wantList("○ BACKLOG  1\n  1  Renamed\n")
}

func TestEditFromEditorFollowsAPromotedTask(t *testing.T) {
	h := newHarness(t)
	h.seed(0, "Task A", "Task B")
	h.editorOut = "Renamed\n"
	h.whileEditing = func() { h.mustRun("promote", "2") }
	h.mustRun("edit", "2")
	h.wantList("● FOCUS  1/3\n  1  Renamed\n\n○ BACKLOG  1\n  2  Task A\n")
}

func TestEditFromEditorFailsWhenTheTaskIsGone(t *testing.T) {
	h := newHarness(t)
	h.seed(0, "Task A", "Task B")
	h.editorOut = "Renamed\n"
	h.whileEditing = func() { h.mustRun("delete", "-f", "1") }
	h.wantErr("no longer open: Task A", "edit", "1")
	h.wantList("○ BACKLOG  1\n  1  Task B\n")
}

func TestEditFromEditorKeepsATitleStartingWithHash(t *testing.T) {
	h := newHarness(t)
	h.seed(0, "#123 fix")
	h.editorOut = "#123 fix login\n\n# Enter the new title on the first line.\n"
	h.mustRun("edit", "1")
	h.wantList("○ BACKLOG  1\n  1  #123 fix login\n")
}
