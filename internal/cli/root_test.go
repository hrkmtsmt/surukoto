package cli

import (
	"os"
	"strings"
	"testing"
)

func TestMissingDBIsCreatedWithTables(t *testing.T) {
	h := newHarness(t)
	h.mustRun("list")

	if _, err := os.Stat(h.dbPath); err != nil {
		t.Fatalf("db not created: %v", err)
	}

	for _, table := range []string{"backlog", "focus", "done", "config"} {
		var name string
		err := h.db().QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&name)

		if err != nil {
			t.Fatalf("table %s not created: %v", table, err)
		}
	}
}

func TestNoArgsShowsHelp(t *testing.T) {
	h := newHarness(t)
	out := h.mustRun()

	if !strings.Contains(out, "Usage:") {
		t.Fatalf("expected help, got:\n%s", out)
	}
}

func TestVersion(t *testing.T) {
	h := newHarness(t)

	if out := h.mustRun("--version"); out != "suru version 1.2.3\n" {
		t.Fatalf("got %q", out)
	}
}
