package config

import (
	"fmt"
	"strconv"
)

const FocusLimit = "focus.limit"

type Key struct {
	Name     string
	Help     string
	validate func(value string) error
}

var Keys = []Key{
	{
		Name:     FocusLimit,
		Help:     "maximum number of tasks in FOCUS (positive integer; unset means no limit)",
		validate: positiveInt(FocusLimit),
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
		return 0, nil
	}

	n, err := strconv.Atoi(*value)

	if err != nil {
		return 0, fmt.Errorf("stored %s is invalid: %q", FocusLimit, *value)
	}

	return n, nil
}

func positiveInt(name string) func(string) error {
	return func(v string) error {
		if n, err := strconv.Atoi(v); err != nil || n < 1 {
			return fmt.Errorf("invalid value for %s: %s (must be a positive integer)", name, v)
		}

		return nil
	}
}
