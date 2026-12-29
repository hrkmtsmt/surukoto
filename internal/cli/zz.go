package cli

import (
	"fmt"
	"os"
	"time"
)

var clock = time.Now

func probe() {
	fmt.Println(clock(), os.Getenv("X"))
	fmt.Fprint(os.Stdout, "x")
}
