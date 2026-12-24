package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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

func TestHelpAndVersionDoNotTouchTheDB(t *testing.T) {
	for _, commandLine := range [][]string{{}, {"--help"}, {"--version"}, {"add", "--help"}} {
		h := newHarness(t)
		h.mustRun(commandLine...)

		if _, err := os.Stat(filepath.Dir(h.dbPath)); !os.IsNotExist(err) {
			t.Fatalf("suru %v created the data directory", commandLine)
		}
	}
}

func TestParallelCommandsAllSucceedFromTheFirstRun(t *testing.T) {
	h := newHarness(t)
	const commands = 30
	errs := make(chan error, commands)

	for i := range commands {
		go func() {
			env := Env{DBPath: h.dbPath, Stdout: io.Discard, Now: time.Now}
			errs <- Run([]string{"add", fmt.Sprintf("Task %d", i)}, env)
		}()
	}

	for range commands {
		if err := <-errs; err != nil {
			t.Errorf("parallel add: %v", err)
		}
	}

	if got := len(h.titles("backlog")); got != commands {
		t.Fatalf("%d tasks added, want %d", got, commands)
	}
}
