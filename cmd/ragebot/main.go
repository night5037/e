// Command ragebot runs a local-only development check.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/night5037/e/internal/app"
	"github.com/night5037/e/internal/desktop"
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

func execute() error {
	flags := flag.NewFlagSet("ragebot", flag.ContinueOnError)
	console := flags.Bool("console", false, "run the isolated Step 7 console demo without saved settings")
	noBrowser := flags.Bool("no-browser", false, "print the loopback URL instead of opening a browser")
	flags.SetOutput(io.Discard)
	if err := flags.Parse(os.Args[1:]); err != nil {
		return errors.New("Supported options are -console and -no-browser.")
	}
	if flags.NArg() != 0 {
		return errors.New("unexpected command-line argument")
	}
	if *console {
		return run(os.Stdin, os.Stdout)
	}
	root, err := os.UserConfigDir()
	if err != nil {
		return errors.New("cannot locate your settings directory")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return app.RunPreview(ctx, filepath.Join(root, "RageGPT", "config.local.json"), func(url string) error {
		if *noBrowser {
			fmt.Println(url)
			return nil
		}
		if err := desktop.Open(url); err != nil {
			return errors.New("could not open your browser. Check your default browser and reopen RageGPT.")
		}
		return nil
	})
}

func main() {
	defer func() {
		if recover() != nil {
			desktop.Alert("RageGPT stopped unexpectedly. Reopen it to start a new session.")
			os.Exit(1)
		}
	}()
	if err := execute(); err != nil {
		desktop.Alert(err.Error())
		os.Exit(1)
	}
}
