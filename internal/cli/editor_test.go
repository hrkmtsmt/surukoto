package cli

import (
	"slices"
	"testing"
)

func TestEditorCommandFallsBackToVim(t *testing.T) {
	if got := editorCommand(func(string) string { return "" }); got != "vim" {
		t.Fatalf("got %q, want vim", got)
	}

	if got := editorCommand(func(string) string { return "nano" }); got != "nano" {
		t.Fatalf("got %q, want nano", got)
	}
}

func TestParseLines(t *testing.T) {
	got := parseLines("Task A\n# note\n\n  Task B  \n")

	if want := []string{"Task A", "Task B"}; !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}

	if got := parseLines("# only\n\n"); len(got) != 0 {
		t.Fatalf("got %q, want none", got)
	}
}

func TestParseLinesKeepsHashWithoutSpace(t *testing.T) {
	got := parseLines("#123 fix\n#\n# note\n#tag\n")

	if want := []string{"#123 fix", "#tag"}; !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}
