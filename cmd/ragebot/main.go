// Command ragebot runs a local-only development check.
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"

	"github.com/night5037/e/internal/preview"
)

func run(in io.Reader, out io.Writer) error {
	fmt.Fprintf(out, "RageGPT  •  OFFLINE PREVIEW  •  %s (%s)\n", preview.Channel, preview.BroadcasterID)
	fmt.Fprintln(out, "Try ~ping, ~help or ~help remind. Type exit to close. No Twitch connection.")
	scanner := bufio.NewScanner(in)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "exit" {
			break
		}
		if reply := preview.Reply(line); reply != "" {
			fmt.Fprintln(out, reply)
		}
	}
	return scanner.Err()
}

func main() {
	if run(os.Stdin, os.Stdout) != nil {
		fmt.Fprintln(os.Stderr, "Unable to read preview input.")
		os.Exit(1)
	}
}
