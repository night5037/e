package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/night5037/e/internal/config"
	"github.com/night5037/e/internal/preview"
)

// CheckRelease reads the target volume without starting a listener, writing a
// snapshot or modifying application files. A missing mount must not pass.
func CheckRelease(dir string) error {
	info, err := os.Stat(filepath.Join(dir, ".writer"))
	if err != nil || !info.Mode().IsRegular() {
		return errors.New("missing initialized data volume")
	}
	cfg, err := config.Load(filepath.Join(dir, settingsName))
	if err != nil || cfg.Port != 37989 {
		return ErrSettings
	}
	if _, err := preview.OpenSession(filepath.Join(dir, channelName)); err != nil {
		return errors.New("incompatible channel data")
	}
	fmt.Printf("RageGPT v%s compatible with channel schema %d\n", Version, preview.ChannelVersion)
	return nil
}

// A release may only start serving after its first-start snapshot is readable.
// Ordinary restarts reuse it so a crash never overwrites the recovery point.
func (a *application) releaseCheckpoint() error {
	root := filepath.Join(filepath.Dir(a.path), "backups")
	if err := os.MkdirAll(root, 0700); err != nil {
		return err
	}
	if err := a.ensureSnapshot(root, "before-v"+Version); err != nil {
		return fmt.Errorf("release checkpoint unavailable: %w", err)
	}
	fmt.Printf("RageGPT v%s release checkpoint verified (channel schema %d)\n", Version, preview.ChannelVersion)
	return nil
}
