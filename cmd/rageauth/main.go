// Command rageauth exercises Twitch identity only. It cannot join or send chat.
package main

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/night5037/e/internal/desktop"
	"github.com/night5037/e/internal/twitchauth"
)

func run(ctx context.Context, args []string) error {
	if len(args) != 1 {
		return errors.New("usage: rageauth login | check | watch | revoke")
	}
	switch args[0] {
	case "login", "check", "watch", "revoke":
	default:
		return errors.New("unknown authentication action")
	}
	key, err := base64.StdEncoding.DecodeString(os.Getenv("RAGEGPT_VAULT_KEY"))
	// Never pass the encryption key to a browser subprocess.
	if os.Unsetenv("RAGEGPT_VAULT_KEY") != nil || err != nil || len(key) != 32 {
		return errors.New("set RAGEGPT_VAULT_KEY to a base64-encoded random 32-byte key")
	}
	defer clear(key)
	root, err := os.UserConfigDir()
	if err != nil {
		return errors.New("cannot locate user configuration directory")
	}
	session, err := twitchauth.New(os.Getenv("RAGEGPT_CLIENT_ID"), os.Getenv("RAGEGPT_BOT_ID"), filepath.Join(root, "RageGPT", "twitch.vault"), key)
	if err != nil {
		return errors.New("check RAGEGPT_CLIENT_ID and numeric RAGEGPT_BOT_ID")
	}
	// Prevent two command processes from rotating the same credential at once.
	lock, err := net.Listen("tcp4", "127.0.0.1:37991")
	if err != nil {
		return errors.New("another auth process is active or port 37991 is unavailable")
	}
	defer lock.Close()
	switch args[0] {
	case "login":
		return session.Authorize(ctx, desktop.OpenConsent)
	case "watch":
		return session.Watch(ctx, func() { fmt.Println("Verified RageGPT and yourragegaming. Chat disabled.") })
	case "revoke":
		return session.Disconnect(ctx)
	default:
		_, err = session.Check(ctx)
		return err
	}
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:])
	stop()
	if errors.Is(err, context.Canceled) {
		return
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if os.Args[1] == "revoke" {
		fmt.Println("Twitch access token revoked and local pair removed.")
	} else {
		fmt.Println("Verified RageGPT and yourragegaming. Chat disabled.")
	}
}
