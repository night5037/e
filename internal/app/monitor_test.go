package app

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/night5037/e/internal/config"
)

func TestMonitor(t *testing.T) {
	const host = "127.0.0.1:37989"
	const probe = "healthcheck.railway.app"
	a := application{container: true, settings: config.Default(), path: t.TempDir() + "/config.local.json"}
	h := a.handler(host)
	request := func(method, domain, path string, want int) string {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, "http://"+domain+path, nil))
		if w.Code != want {
			t.Fatalf("%s %s%s got %d", method, domain, path, w.Code)
		}
		return w.Body.String()
	}
	if request("GET", probe, "/ready", 200) != "" {
		t.Fatal("probe disclosed state")
	}
	request("GET", probe+":37989", "/ready", 200)
	request("GET", probe, "/state", 403)
	request("GET", probe, "/diagnostics", 403)
	request("GET", "other.test", "/ready", 403)
	request("POST", probe, "/quit", 403)
	now := time.Now()
	a.channel.Try(t.Context(), "you", "~remind 5s private-note", true, true, now)
	a.settings.Paused = true
	request("GET", probe, "/ready", 200)
	if m := a.monitor(now); m.Twitch != "Disabled" || !m.Paused || m.Queue.Scheduled != 1 {
		t.Fatal(m)
	}
	if m := a.monitor(now.Add(64 * time.Second)); m.Queue.Due != 1 || m.Queue.Overdue != 0 {
		t.Fatal(m)
	}
	if m := a.monitor(now.Add(65 * time.Second)); m.Queue.Overdue != 1 || m.Queue.OldestDueSeconds != 60 {
		t.Fatal(m)
	}
	a.settings.Paused = false
	at := now.Add(70 * time.Second)
	b, err := a.channel.Notices("you", "", at)
	if err != nil || b.ID == "" {
		t.Fatal("monitor consumed reminder")
	}
	if m := a.monitor(at.Add(time.Minute)); m.Queue.Unconfirmed != 1 || m.Queue.SlowReceipts != 1 || m.Queue.Due != 0 {
		t.Fatal(m)
	}
	for _, route := range []string{"/state", "/diagnostics"} {
		body := request("GET", host, route, 200)
		if strings.Contains(body, "private-note") || strings.Contains(body, b.ID) || !strings.Contains(body, "Unconfirmed") {
			t.Fatal("unsafe or missing metrics")
		}
	}
	if _, err = a.channel.Notices("you", b.ID, at.Add(time.Minute)); err != nil || a.monitor(at).Queue.Unconfirmed != 0 {
		t.Fatal("receipt not cleared")
	}
	a.backupFailed = true
	if a.monitor(now).Service != "Backup error" {
		t.Fatal("backup failure hidden")
	}
	a.stopping = true
	request("GET", probe, "/ready", 503)
	a.container = false
	request("GET", probe, "/ready", 403)
}
