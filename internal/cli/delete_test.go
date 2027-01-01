package cli

import (
	"strings"
	"testing"
)

func TestDeleteAsksAndDeletesOnYes(t *testing.T) {
	h := newHarness(t)
	h.seed(1, "Task A", "Task B", "Task C")
	h.stdin = "y\n"
	out := h.mustRun("delete", "2", "3")

	for _, want := range []string{"Task B", "Task C", "Delete 2 tasks? [y/N]", "Deleted: Task B"} {
		if !strings.Contains(out, want) {
			t.Fatalf("output missing %q:\n%s", want, out)
		}
	}

	h.wantList("● FOCUS  1/3\n  1  Task A\n")
	h.wantTitles("backlog")
}

func TestDeleteAbortsOnOtherAnswer(t *testing.T) {
	h := newHarness(t)
	h.seed(0, "Task A")
	h.stdin = "n\n"

	if out := h.mustRun("delete", "1"); !strings.HasSuffix(out, "Aborted.\n") {
		t.Fatalf("got %q", out)
	}

	h.wantList("○ BACKLOG  1\n  1  Task A\n")
}

func TestDeleteForceSkipsConfirmation(t *testing.T) {
	h := newHarness(t)
	h.seed(0, "Task A", "Task B")
	h.stdinIsTTY = false
	out := h.mustRun("delete", "-f", "2")

	if strings.Contains(out, "[y/N]") {
		t.Fatalf("asked for confirmation:\n%s", out)
	}

	h.wantList("○ BACKLOG  1\n  1  Task A\n")
}

func TestDeleteWithoutTerminalRequiresForce(t *testing.T) {
	h := newHarness(t)
	h.seed(0, "Task A")
	h.stdinIsTTY = false
	h.stdin = "y\n"
	h.wantErr("confirmation required: use -f", "delete", "1")
	h.wantList("○ BACKLOG  1\n  1  Task A\n")
}

func TestDeleteAcrossBothSections(t *testing.T) {
	h := newHarness(t)
	h.seed(1, "Task A", "Task B", "Task C")
	h.mustRun("delete", "-f", "3", "1")
	h.wantList("○ BACKLOG  1\n  1  Task B\n")
}

func TestRmIsNotACommand(t *testing.T) {
	h := newHarness(t)
	h.seed(0, "A")

	if _, err := h.run("rm", "-f", "1"); err == nil {
		t.Fatal("rm ran; want unknown command")
	}
}

func TestDeleteFollowsATaskPromotedDuringConfirmation(t *testing.T) {
	h := newHarness(t)
	h.seed(0, "Task A", "Task B")
	h.stdin = "y\n"
	h.whileConfirming = func() { h.mustRun("promote", "1") }
	h.mustRun("delete", "1")
	h.wantList("○ BACKLOG  1\n  1  Task B\n")
}

func TestDeleteFailsWhenATaskIsGoneAfterConfirmation(t *testing.T) {
	h := newHarness(t)
	h.seed(0, "Task A", "Task B")
	h.stdin = "y\n"
	h.whileConfirming = func() { h.mustRun("delete", "-f", "1") }
	h.wantErr("no longer open: Task A", "delete", "1", "2")
	h.wantList("○ BACKLOG  1\n  1  Task B\n")
}
