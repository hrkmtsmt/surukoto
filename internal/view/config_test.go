package view

import (
	"testing"

	"github.com/hrkmtsmt/surukoto/internal/config"
)

func TestSettings(t *testing.T) {
	three := "3"
	settings := []Setting{{Name: "focus.limit", Value: &three, Default: "5"}, {Name: "other", Default: "5"}}

	if got, want := Settings(settings), "focus.limit = 3\nother = 5 (default)\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestSettingValue(t *testing.T) {
	three := "3"

	if got := SettingValue(Setting{Value: &three, Default: "5"}); got != "3\n" {
		t.Fatalf("set: got %q", got)
	}

	if got := SettingValue(Setting{Default: "5"}); got != "5\n" {
		t.Fatalf("unset: got %q", got)
	}
}

func TestConfigKeys(t *testing.T) {
	keys := []config.Key{{Name: "a.b", Help: "first"}, {Name: "focus.limit", Help: "second"}}

	if got, want := ConfigKeys(keys), "  a.b          first\n  focus.limit  second\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
