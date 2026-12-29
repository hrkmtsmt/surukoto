package cli

import (
	"os"
	"time"
)

func Probe() (func() time.Time, string) {
	clock := time.Now
	home := os.Getenv("HOME")
	return clock, home
}
