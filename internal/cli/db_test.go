package cli

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func databaseFiles(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob("testdata/databases/*.sql")

	if err != nil || len(files) == 0 {
		t.Fatalf("no databases in testdata: %v", err)
	}

	return files
}

func openedFrom(t *testing.T, file string) *harness {
	t.Helper()
	h := newHarness(t)
	script, err := os.ReadFile(file)

	if err != nil {
		t.Fatal(err)
	}

	if err := os.MkdirAll(filepath.Dir(h.dbPath), 0o755); err != nil {
		t.Fatal(err)
	}

	if _, err := h.db().Exec(string(script)); err != nil {
		t.Fatal(err)
	}

	return h
}

func (h *harness) schema() []string {
	h.t.Helper()
	rows, err := h.db().Query("SELECT sql FROM sqlite_master WHERE sql IS NOT NULL ORDER BY name")

	if err != nil {
		h.t.Fatal(err)
	}

	defer rows.Close()
	var statements []string

	for rows.Next() {
		var statement string

		if err := rows.Scan(&statement); err != nil {
			h.t.Fatal(err)
		}

		statements = append(statements, statement)
	}

	return statements
}

func TestEveryDatabaseFormatKeepsItsTasksAndSettings(t *testing.T) {
	for _, file := range databaseFiles(t) {
		t.Run(filepath.Base(file), func(t *testing.T) {
			h := openedFrom(t, file)
			h.wantList("● FOCUS  2/3\n  1  Focus first\n  2  Focus second\n\n○ BACKLOG  2\n  3  Backlog first\n  4  Backlog second\n")

			c := connect(t, h)
			open := c.call("list", nil)
			wantIDs(t, open.Focus, "01MB147K0EQF7F0B5V9FB2XS04", "01MB147K0EQF7F0B5V9FB2XS03")
			wantIDs(t, open.Backlog, "01MB147K0EQF7F0B5V9FB2XS02", "01MB147K0EQF7F0B5V9FB2XS01")

			done := c.call("list_done", nil).Done
			wantTasks(t, done, "Done newer", "Done older")
			wantIDs(t, done, "01MB147K0EQF7F0B5V9FB2XS05", "01MB147K0EQF7F0B5V9FB2XS06")

			if at, err := time.Parse(time.RFC3339, done[1].CompletedAt); err != nil || !at.Equal(time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC)) {
				t.Fatalf("completed_at %q, %v", done[1].CompletedAt, err)
			}

			h.mustRun("demote", "2")
			h.wantList("● FOCUS  1/3\n  1  Focus first\n\n○ BACKLOG  3\n  2  Backlog first\n  3  Focus second\n  4  Backlog second\n")
		})
	}
}

func TestNewestDatabaseFileHasTheCurrentFormat(t *testing.T) {
	files := databaseFiles(t)
	newest := openedFrom(t, files[len(files)-1]).schema()
	current := newHarness(t)
	current.mustRun("list")

	if got := current.schema(); !slices.Equal(got, newest) {
		t.Fatalf("the database format changed: add it as a new file in testdata/databases and leave the old ones alone\ngot:  %q\nfile: %q", got, newest)
	}
}

func wantIDs(t *testing.T, tasks []mcpTask, want ...string) {
	t.Helper()
	ids := make([]string, len(tasks))

	for i, task := range tasks {
		ids[i] = task.ID
	}

	if !slices.Equal(ids, want) {
		t.Fatalf("got IDs %q, want %q", ids, want)
	}
}
