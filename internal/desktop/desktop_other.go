//go:build !windows

package desktop

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
)

func openBrowser(url string) error {
	var program string
	switch runtime.GOOS {
	case "darwin":
		program = "open"
	case "linux":
		program = "xdg-open"
	default:
		return fmt.Errorf("browser launch unsupported on %s", runtime.GOOS)
	}
	return exec.Command(program, url).Run()
}

// Alert reports startup errors to stderr on non-Windows systems.
func Alert(message string) {
	fmt.Fprintln(os.Stderr, "RageGPT:", message)
}
