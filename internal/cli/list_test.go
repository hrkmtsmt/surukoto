package cli

import (
	"strings"
	"testing"
)

func TestListNumbersFocusThenBacklog(t *testing.T) {
	h := newHarness(t)
	h.seed(2, "Task A", "Task B", "Task C", "Task D", "Task E")
	h.wantList("● FOCUS  2\n  1  Task A\n  2  Task B\n\n○ BACKLOG  3\n  3  Task C\n  4  Task D\n  5  Task E\n")
}

func TestListEmpty(t *testing.T) {
	h := newHarness(t)
	h.wantList("No tasks.\n")
}

func TestListShowsFocusLimit(t *testing.T) {
	h := newHarness(t)
	h.mustRun("config", "focus.limit", "3")
	h.seed(1, "Task A", "Task B")
	h.wantList("● FOCUS  1/3\n  1  Task A\n\n○ BACKLOG  1\n  2  Task B\n")
}

func TestListIsPlainWhenPiped(t *testing.T) {
	h := newHarness(t)
	h.seed(1, "Task A")

	if out := h.mustRun("list"); strings.Contains(out, "\x1b[") {
		t.Fatalf("escape codes in piped output: %q", out)
	}
}

func TestListIsStyledOnTerminal(t *testing.T) {
	h := newHarness(t)
	h.seed(1, "Task A")
	h.stdoutIsTTY = true

	if out := h.mustRun("list"); !strings.Contains(out, "\x1b[1m● FOCUS  1\x1b[0m") {
		t.Fatalf("FOCUS heading not bold: %q", out)
	}
}
