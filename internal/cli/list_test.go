package cli

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestListNumbersFocusThenBacklog(t *testing.T) {
	h := newHarness(t)
	h.seed(2, "Task A", "Task B", "Task C", "Task D", "Task E")
	h.wantList("● FOCUS  2/3\n  1  Task A\n  2  Task B\n\n○ BACKLOG  3\n  3  Task C\n  4  Task D\n  5  Task E\n")
}

func TestListEmpty(t *testing.T) {
	h := newHarness(t)
	h.wantList("No tasks.\n")
}

func completeN(h *harness, n int) []time.Time {
	var times []time.Time

	for i := 0; i < n; i++ {
		title := fmt.Sprintf("Task %02d", i)
		h.mustRun("add", title)
		h.mustRun("promote", "1")
		h.mustRun("complete", "1")
		times = append(times, h.clock)
	}

	return times
}

func taskLines(out string) []string {
	var lines []string

	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "  ") {
			lines = append(lines, line)
		}
	}

	return lines
}

func TestListDoneShowsTwentyNewest(t *testing.T) {
	h := newHarness(t)
	times := completeN(h, 25)
	lines := taskLines(h.mustRun("list", "--done"))

	if len(lines) != 20 {
		t.Fatalf("got %d task lines, want 20:\n%s", len(lines), strings.Join(lines, "\n"))
	}

	if want := "  " + times[24].Local().Format("2006-01-02 15:04") + "  Task 24"; lines[0] != want {
		t.Fatalf("first line %q, want %q", lines[0], want)
	}

	if !strings.HasSuffix(lines[19], "  Task 05") {
		t.Fatalf("last line %q, want Task 05", lines[19])
	}
}

func TestListDoneWithCount(t *testing.T) {
	h := newHarness(t)
	completeN(h, 25)

	if lines := taskLines(h.mustRun("list", "--done", "-n", "5")); len(lines) != 5 {
		t.Fatalf("got %d task lines, want 5", len(lines))
	}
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

	if out := h.mustRun("list"); !strings.Contains(out, "\x1b[1m\x1b[36m┌ FOCUS\x1b[0m\x1b[0m") {
		t.Fatalf("FOCUS heading not bold and cyan: %q", out)
	}
}

func TestListCountRequiresDone(t *testing.T) {
	h := newHarness(t)
	h.wantErr("-n requires --done", "list", "-n", "5")
}
