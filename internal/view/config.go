package view

import (
	"fmt"
	"strings"

	"github.com/hrkmtsmt/surukoto/internal/config"
)

type Setting struct {
	Name  string
	Value *string
}

func Settings(settings []Setting) string {
	var b strings.Builder

	for _, s := range settings {
		fmt.Fprintf(&b, "%s = %s", s.Name, SettingValue(s.Value))
	}

	return b.String()
}

func SettingValue(value *string) string {
	if value == nil {
		return "(none)\n"
	}

	return *value + "\n"
}

func ConfigKeys(keys []config.Key) string {
	var b strings.Builder

	for _, k := range keys {
		fmt.Fprintf(&b, "  %-12s %s\n", k.Name, k.Help)
	}

	return b.String()
}
