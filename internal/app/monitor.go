package app

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/night5037/e/internal/preview"
)

type monitor struct {
	Service, Twitch      string
	Paused, BackupFailed bool
	Queue                preview.QueueStats
}

// Caller holds a.mu. Twitch transport is absent in the preview binary.
// A paused session or a delivery backlog must not trigger a restart.
func (a *application) monitor(now time.Time) monitor {
	m := monitor{Service: "Ready", Twitch: "Disabled", Paused: a.settings.Paused, BackupFailed: a.backupFailed}
	if a.channel == nil || a.stopping {
		m.Service = "Unavailable"
		return m
	}
	m.Queue = a.channel.Stats(now)
	if a.path == "" {
		m.Service = "Recovery"
	} else if m.BackupFailed {
		m.Service = "Backup error"
	}
	return m
}

func (a *application) ready(w http.ResponseWriter, _ *http.Request) {
	a.mu.Lock()
	ok := a.channel != nil && !a.stopping
	a.mu.Unlock()
	if !ok {
		http.Error(w, "unavailable", 503)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (m monitor) String() string {
	q := m.Queue
	return fmt.Sprintf("Service=%s Twitch=%s Paused=%t Scheduled=%d Due=%d Overdue=%d OldestDueSeconds=%d Unconfirmed=%d SlowReceipts=%d", m.Service, m.Twitch, m.Paused, q.Scheduled, q.Due, q.Overdue, q.OldestDueSeconds, q.Unconfirmed, q.SlowReceipts)
}

func (a *application) watch(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	var previous monitor
	var last time.Time
	for {
		now := time.Now()
		a.mu.Lock()
		m := a.monitor(now)
		a.mu.Unlock()
		key := m
		key.Queue.OldestDueSeconds = 0
		if key != previous || now.Sub(last) >= time.Hour {
			fmt.Println(m)
			previous, last = key, now
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
