package cli

import (
	"os"
	"testing"
)

func TestMissingDBIsCreatedWithTables(t *testing.T) {
	h := newHarness(t)
	h.mustRun()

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
