package view

import (
	"fmt"
	"strings"

	"github.com/hrkmtsmt/surukoto/internal/config"
)

type Setting struct {
	Name    string
	Value   *string
	Default string
}

func Settings(settings []Setting) string {
	var b strings.Builder

	for _, s := range settings {
		fmt.Fprintf(&b, "%s = %s\n", s.Name, settingText(s))
	}

	return b.String()
}

func settingText(s Setting) string {
	if s.Value == nil {
		return s.Default + " (default)"
	}

	return *s.Value
}

func SettingValue(s Setting) string {
	if s.Value == nil {
		return s.Default + "\n"
	}

	return *s.Value + "\n"
}

func ConfigKeys(keys []config.Key) string {
	var b strings.Builder

	for _, k := range keys {
		fmt.Fprintf(&b, "  %-12s %s\n", k.Name, k.Help)
	}

	return b.String()
}
