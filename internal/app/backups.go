package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/night5037/e/internal/config"
	"github.com/night5037/e/internal/preview"
)

func (a *application) startBackups(ctx context.Context) func() {
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	run := func() {
		err := a.backup(time.Now())
		a.mu.Lock()
		a.backupFailed = err != nil
		a.mu.Unlock()
		if err != nil {
			fmt.Println("Backup failed. Check volume permissions and free space. Retrying in one hour.")
		}
	}
	run()
	go func() {
		defer close(done)
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				run()
			}
		}
	}()
	return func() { cancel(); <-done }
}

func (a *application) backup(now time.Time) error {
	now = now.UTC()
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	monday := day.AddDate(0, 0, -(int(day.Weekday())+6)%7)
	root := filepath.Join(filepath.Dir(a.path), "backups")
	if err := os.MkdirAll(root, 0700); err != nil {
		return err
	}
	return errors.Join(a.rotate(root, "daily-", day, 1, 7), a.rotate(root, "weekly-", monday, 7, 4))
}

const settingsName = "config.local.json"
const channelName = "channel.local.json"

// A complete pair becomes visible in a single rename. Never overwrite an
// earlier recovery point in the same period, including after a restart.
func (a *application) rotate(root, prefix string, start time.Time, days, keep int) error {
	name := prefix + start.Format(time.DateOnly)
	if err := a.ensureSnapshot(root, name); err != nil {
		return err
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return err
	}
	cutoff := start.AddDate(0, 0, -(keep-1)*days)
	for _, entry := range entries {
		if !entry.IsDir() || !strings.HasPrefix(entry.Name(), prefix) {
			continue
		}
		date, err := time.Parse(time.DateOnly, strings.TrimPrefix(entry.Name(), prefix))
		if err != nil || !date.Before(cutoff) {
			continue
		}
		path := filepath.Join(root, entry.Name())
		files, err := os.ReadDir(path)
		if err != nil {
			return err
		}
		if len(files) != 2 || files[0].Name() != channelName || files[1].Name() != settingsName {
			continue
		}
		if !files[0].Type().IsRegular() || !files[1].Type().IsRegular() {
			continue
		}
		if err = os.RemoveAll(path); err != nil {
			return err
		}
	}
	return nil
}

func (a *application) writePair(dir string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := config.Save(filepath.Join(dir, settingsName), a.settings); err != nil {
		return err
	}
	return a.channel.SaveSnapshot(filepath.Join(dir, channelName))
}

func checkPair(dir string) error {
	for _, name := range []string{settingsName, channelName} {
		info, err := os.Lstat(filepath.Join(dir, name))
		if err != nil || !info.Mode().IsRegular() {
			return errors.New("incomplete backup")
		}
	}
	cfg, err := config.Load(filepath.Join(dir, settingsName))
	if err != nil || cfg.Port != 37989 {
		return ErrSettings
	}
	_, err = preview.OpenSession(filepath.Join(dir, channelName))
	return err
}

func (a *application) ensureSnapshot(root, name string) error {
	dest := filepath.Join(root, name)
	if info, err := os.Lstat(dest); os.IsNotExist(err) {
		tmp, err := os.MkdirTemp(root, ".writing-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(tmp)
		if err = a.writePair(tmp); err != nil {
			return err
		}
		if err = checkPair(tmp); err != nil {
			return err
		}
		if err = os.Rename(tmp, dest); err != nil {
			return err
		}
		fmt.Println("Backup saved and verified:", name)
	} else if err != nil {
		return err
	} else if !info.IsDir() {
		return errors.New("invalid snapshot directory")
	} else if err = checkPair(dest); err != nil {
		return err
	}

	return nil
}
