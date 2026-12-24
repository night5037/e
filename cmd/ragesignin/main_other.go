//go:build !windows

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "The sign-in helper requires Windows. Use rageauth on this platform.")
	os.Exit(1)
}
