package cli

import (
	"strings"
	"testing"
)

func TestConfigListsDefaults(t *testing.T) {
	h := newHarness(t)

	if out := h.mustRun("config"); out != "focus.limit = 3 (default)\n" {
		t.Fatalf("got %q", out)
	}
}

func TestConfigSetGetUnset(t *testing.T) {
	h := newHarness(t)
	h.mustRun("config", "focus.limit", "5")
	var v string

	if err := h.db().QueryRow("SELECT value FROM config WHERE key='focus.limit'").Scan(&v); err != nil || v != "5" {
		t.Fatalf("stored %q, err %v", v, err)
	}

	if out := h.mustRun("config", "focus.limit"); out != "5\n" {
		t.Fatalf("get: %q", out)
	}

	if out := h.mustRun("config"); out != "focus.limit = 5\n" {
		t.Fatalf("list: %q", out)
	}

	h.mustRun("config", "--unset", "focus.limit")

	if out := h.mustRun("config", "focus.limit"); out != "3\n" {
		t.Fatalf("after unset: %q", out)
	}
}

func TestConfigRejectsInvalidLimit(t *testing.T) {
	h := newHarness(t)

	for _, v := range []string{"-1", "abc"} {
		h.wantErr("invalid value for focus.limit: "+v+" (must be 0 or a positive integer)", "config", "focus.limit", v)
	}
}

func TestConfigRejectsUnknownKey(t *testing.T) {
	h := newHarness(t)
	h.wantErr("unknown config key: foo", "config", "foo", "1")
	h.wantErr("unknown config key: foo", "config", "foo")
}

func TestConfigLimitBelowCurrentKeepsTasks(t *testing.T) {
	h := newHarness(t)
	h.mustRun("config", "focus.limit", "0")
	h.seed(4, "A", "B", "C", "D", "E")
	h.mustRun("config", "--unset", "focus.limit")
	h.wantList("● FOCUS  4/3\n  1  A\n  2  B\n  3  C\n  4  D\n\n○ BACKLOG  1\n  5  E\n")
	h.wantErr("Your hands are full! FOCUS is 4/3.", "promote", "5")
}

func TestConfigUsageErrors(t *testing.T) {
	h := newHarness(t)
	h.wantErr("usage: suru config --unset <key>", "config", "--unset")
	h.wantErr("usage: suru config --unset <key>", "config", "--unset", "focus.limit", "3")
	h.wantErr("usage: suru config [--unset] [<key> [<value>]]", "config", "a", "b", "c")
}

func TestConfigHelpListsKeys(t *testing.T) {
	h := newHarness(t)

	if out := h.mustRun("config", "--help"); !strings.Contains(out, "focus.limit") {
		t.Fatalf("help does not list keys:\n%s", out)
	}
}
