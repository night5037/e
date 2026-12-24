// Command rageserver runs the isolated test channel in Docker.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/night5037/e/internal/app"
)

const dataDir = "/data"

func acquire(dir string) (*os.File, error) {
	f, err := os.OpenFile(filepath.Join(dir, ".writer"), os.O_RDWR|os.O_CREATE, 0600)
	if err != nil {
		return nil, errors.New("cannot open data volume")
	}
	if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, errors.New("cannot lock data volume for exclusive use")
	}
	probe, err := os.CreateTemp(dir, ".probe-")
	if err != nil || probe.Close() != nil || os.Remove(probe.Name()) != nil {
		f.Close()
		return nil, errors.New("data volume is not writable")
	}
	return f, nil
}

func run() error {
	if len(os.Args) == 2 && os.Args[1] == "check" {
		return app.CheckRelease(dataDir)
	}
	if len(os.Args) != 1 {
		return errors.New("usage: rageserver [check]")
	}
	lock, err := acquire(dataDir)
	if err != nil {
		return err
	}
	defer lock.Close()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	fmt.Println("RageGPT local test channel | Twitch offline")
	return app.RunContainer(ctx, dataDir)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
