package main

import (
	"context"
	"crypto/rand"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"

	"github.com/night5037/e/internal/desktop"
	"github.com/night5037/e/internal/diagnostics"
	"github.com/night5037/e/internal/live"
	"github.com/night5037/e/internal/preview"
	"github.com/night5037/e/internal/twitchauth"
)

type blob struct {
	Size  uint32
	Bytes *byte
}

var keyError = errors.New("Windows could not protect or unlock the login key. Use the same Windows account and PC.")

// DPAPI defaults to the current user. Forbid UI and never set LOCAL_MACHINE.
func protect(input []byte, decrypt bool) ([]byte, error) {
	if len(input) == 0 || len(input) > 65536 {
		return nil, keyError
	}
	name := "CryptProtectData"
	if decrypt {
		name = "CryptUnprotectData"
	}
	proc := syscall.NewLazyDLL("crypt32.dll").NewProc(name)
	in := blob{uint32(len(input)), &input[0]}
	var out blob
	ok, _, _ := proc.Call(uintptr(unsafe.Pointer(&in)), 0, 0, 0, 0, 1, uintptr(unsafe.Pointer(&out)))
	if ok == 0 || out.Bytes == nil {
		return nil, keyError
	}
	defer syscall.LocalFree(syscall.Handle(unsafe.Pointer(out.Bytes)))
	raw := unsafe.Slice(out.Bytes, out.Size)
	defer clear(raw)
	return append([]byte(nil), raw...), nil
}

func windowsKey(dir string) ([]byte, error) {
	path := filepath.Join(dir, "windows.key")
	data, err := os.ReadFile(path)
	if err == nil {
		key, err := protect(data, true)
		if err != nil || len(key) != 32 {
			return nil, keyError
		}
		return key, nil
	}
	if !errors.Is(err, os.ErrNotExist) || os.MkdirAll(dir, 0700) != nil {
		return nil, keyError
	}
	if _, err := os.Stat(filepath.Join(dir, "windows.vault")); !errors.Is(err, os.ErrNotExist) {
		return nil, keyError
	}
	key := make([]byte, 32)
	rand.Read(key)
	data, err = protect(key, false)
	if err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return nil, keyError
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if f.Close() != nil || err != nil {
		os.Remove(path)
		return nil, keyError
	}
	return key, nil
}

func run() error {
	root, err := os.UserConfigDir()
	if err != nil {
		return keyError
	}
	dir := filepath.Join(root, "RageGPT")
	ln, err := net.Listen("tcp4", "127.0.0.1:37991")
	if err != nil {
		return errors.New("Close the other RageGPT sign-in window or free port 37991.")
	}
	defer ln.Close()
	key, err := windowsKey(dir)
	if err != nil {
		return err
	}
	defer clear(key)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	host := ln.Addr().String()
	login := setup(host, func(client string) error {
		s, err := twitchauth.New(client, botID, filepath.Join(dir, "windows.vault"), key)
		if err != nil {
			return err
		}
		return s.Authorize(ctx, desktop.OpenConsent)
	}, done, func(client string) error {
		s, err := twitchauth.New(client, botID, filepath.Join(dir, "windows.vault"), key)
		if err != nil {
			return err
		}
		if err := s.RefreshChannel(ctx, filepath.Join(dir, preview.SnapshotFile)); err != nil {
			return err
		}
		_ = s.RefreshEmotes(ctx, filepath.Join(dir, preview.TwitchEmotesFile))
		return nil
	})
	panel := &chatPanel{done: done, ctx: ctx, host: host, setup: login, heartbeat: time.Now(), run: func(ctx context.Context, client string, c *live.Chat) error {
		s, err := twitchauth.New(client, botID, filepath.Join(dir, "windows.vault"), key)
		if err != nil {
			return err
		}
		return c.Run(ctx, s)
	}}
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case now := <-ticker.C:
				if panel.expire(now) {
					cancel()
					return
				}
			}
		}
	}()
	server := http.Server{ErrorLog: diagnostics.HTTPLog(), Handler: diagnostics.Protect(panel), ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Minute, IdleTimeout: 10 * time.Second, MaxHeaderBytes: 8192}
	defer server.Close()
	stopped := make(chan struct{})
	go func() { defer close(stopped); _ = server.Serve(ln) }()
	if desktop.Open("http://"+host+"/") != nil {
		return errors.New("Unable to launch your default browser.")
	}
	select {
	case <-done:
		drain, stop := context.WithTimeout(context.Background(), 3*time.Second)
		defer stop()
		return server.Shutdown(drain)
	case <-stopped:
		return errors.New("Sign-in page stopped unexpectedly.")
	case <-ctx.Done():
		return nil
	}
}
func main() {
	if err := run(); err != nil {
		desktop.Alert(err.Error())
	}
}
