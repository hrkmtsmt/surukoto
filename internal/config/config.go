package config

import (
	"fmt"
	"strconv"
)

const (
	FocusLimit        = "focus.limit"
	defaultFocusLimit = 3
)

type Key struct {
	Name     string
	Default  string
	Help     string
	validate func(value string) error
}

var Keys = []Key{
	{
		Name:     FocusLimit,
		Default:  strconv.Itoa(defaultFocusLimit),
		Help:     fmt.Sprintf("maximum number of tasks in FOCUS (default %d, 0 for no limit)", defaultFocusLimit),
		validate: zeroOrPositiveInt(FocusLimit),
	},
}

func Lookup(name string) (Key, error) {
	for _, k := range Keys {
		if k.Name == name {
			return k, nil
		}
	}

	return Key{}, fmt.Errorf("unknown config key: %s", name)
}

func (k Key) Validate(value string) error { return k.validate(value) }

func ParseFocusLimit(value *string) (int, error) {
	if value == nil {
		return defaultFocusLimit, nil
	}

	n, err := strconv.Atoi(*value)

	if err != nil {
		return 0, fmt.Errorf("stored %s is invalid: %q", FocusLimit, *value)
	}

	return n, nil
}

func zeroOrPositiveInt(name string) func(string) error {
	return func(v string) error {
		if n, err := strconv.Atoi(v); err != nil || n < 0 {
			return fmt.Errorf("invalid value for %s: %s (must be 0 or a positive integer)", name, v)
		}

		return nil
	}
}
