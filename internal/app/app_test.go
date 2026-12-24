package app

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/night5037/e/internal/config"
)

func TestSwitches(t *testing.T) {
	const host = "127.0.0.1:37989"
	const origin = "http://" + host
	path := filepath.Join(t.TempDir(), "config.json")
	a := application{settings: config.Default(), path: path}
	h := a.handler(host)
	check := func(route, body string, want int, change ...func(*http.Request)) {
		t.Helper()
		r := httptest.NewRequest("POST", origin+route, strings.NewReader(body))
		r.Header.Set("Origin", origin)
		r.Header.Set("X-RageGPT", "preview")
		for _, f := range change {
			f(r)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %q: got %d, want %d", route, body, w.Code, want)
		}
	}
	check("/quit", "", 403, func(r *http.Request) { r.Host = "elsewhere" })
	check("/quit", "", 403, func(r *http.Request) { r.Header.Del("X-RageGPT") })
	check("/quit", "", 403, func(r *http.Request) { r.Header.Set("Origin", "https://example.org") })
	check("/try", strings.Repeat("x", 2049), 413)
	check("/settings/help/off", "", 204)
	check("/try", "~help remind", 204)
	check("/try", "~COMMANDS", 204)
	check("/try", "~ping", 200)
	check("/settings/paused/on", "", 204)
	check("/try", "~ping", 204)
	cfg, err := config.Load(path)
	if err != nil || cfg.Help || !cfg.Paused {
		t.Fatalf("reload %v: %v", cfg, err)
	}
	a.path = filepath.Join(path, "invalid")
	check("/settings/paused/off", "", 500)
	check("/try", "~ping", 204)
}

func TestLifecycle(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	path := filepath.Join(t.TempDir(), "config.json")
	cfg := config.Default()
	cfg.Port = 0
	if err := config.Save(path, cfg); err != nil {
		t.Fatal(err)
	}
	err := Run(ctx, path, func(url string) error {
		if !existing(url) {
			return errors.New("health check failed")
		}
		r, err := http.NewRequestWithContext(ctx, "POST", url+"quit", nil)
		if err != nil {
			return err
		}
		r.Header.Set("Origin", strings.TrimSuffix(url, "/"))
		r.Header.Set("X-RageGPT", "preview")
		resp, err := http.DefaultClient.Do(r)
		if err != nil {
			return err
		}
		resp.Body.Close()
		if resp.StatusCode != 204 {
			return errors.New("quit failed")
		}
		return nil
	})
	if err != nil || ctx.Err() != nil {
		t.Fatalf("quit %v, context %v", err, ctx.Err())
	}
	failure := errors.New("launcher failed")
	if err := Run(ctx, path, func(string) error { return failure }); !errors.Is(err, failure) {
		t.Fatal(err)
	}
	if err := Run(ctx, path, func(string) error { cancel(); return nil }); err != nil {
		t.Fatal(err)
	}
}

func TestPortConflict(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	for _, body := range []string{"different app", marker} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(body)) }))
		defer server.Close()
		cfg := config.Default()
		cfg.Port = server.Listener.Addr().(*net.TCPAddr).Port
		if err := config.Save(path, cfg); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
		defer cancel()
		opened := ""
		err := Run(ctx, path, func(url string) error { opened = url; return nil })
		if body == marker {
			if err != nil || opened != server.URL+"/" {
				t.Fatalf("reopen %s: %v", opened, err)
			}
		} else if !errors.Is(err, ErrBusy) || opened != "" {
			t.Fatalf("busy %s: %v", opened, err)
		}
	}
	if err := os.WriteFile(path, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Run(t.Context(), path, nil); err == nil {
		t.Fatal("accepted broken config")
	}
}

func TestRecoveryProtectsOriginalAndReport(t *testing.T) {
	const marker = "FIXTURE-NOT-FOR-EXPORT"
	path := filepath.Join(t.TempDir(), marker+".json")
	if err := os.WriteFile(path, []byte(marker), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	err := RunPreview(ctx, path, func(url string) error {
		defer cancel()
		client := http.Client{Timeout: 2 * time.Second}
		request := func(method, route, body string) (string, error) {
			req, err := http.NewRequestWithContext(ctx, method, url+route, strings.NewReader(body))
			if err != nil {
				return "", err
			}
			req.Header.Set("Origin", strings.TrimSuffix(url, "/"))
			req.Header.Set("X-RageGPT", "preview")
			req.Header.Set("Authorization", "Bearer "+marker)
			resp, err := client.Do(req)
			if err != nil {
				return "", err
			}
			defer resp.Body.Close()
			data, err := io.ReadAll(resp.Body)
			if resp.StatusCode >= 400 || strings.Contains(string(data), marker) {
				return "", errors.New("failed or unsafe response")
			}
			if route == "diagnostics" && (!strings.Contains(resp.Header.Get("Content-Disposition"), "attachment") || resp.Header.Get("Cache-Control") != "no-store") {
				return "", errors.New("missing download headers")
			}
			return string(data), err
		}
		data, err := request("GET", "state", "")
		if err != nil || !strings.Contains(data, `"Recovery":true`) || !strings.Contains(data, `"paused":true`) {
			return errors.New("unsafe initial recovery state")
		}
		if _, err := request("POST", "settings/paused/off", ""); err != nil {
			return err
		}
		if _, err := request("POST", "try", "~remind 5m "+marker); err != nil {
			return err
		}
		report, err := request("GET", "diagnostics", "")
		if err != nil || !strings.Contains(report, "settings.recovery") {
			return errors.New("diagnostic missing or invalid")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != marker {
		t.Fatal("original settings changed")
	}
}

func TestOwnerControls(t *testing.T) {
	const host = "127.0.0.1:37989"
	const origin = "http://" + host
	for _, mode := range []string{"saved", "temporary", "failed"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "settings.json")
			if mode == "temporary" {
				path = ""
			}
			if mode == "failed" {
				path = dir
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			a := application{settings: config.Default(), path: path, stop: cancel}
			h := a.handler(host)
			post := func(route, body, source string, code int) http.Header {
				t.Helper()
				r := httptest.NewRequest("POST", origin+route, strings.NewReader(body))
				r.Header.Set("Origin", source)
				r.Header.Set("X-RageGPT", "preview")
				w := httptest.NewRecorder()
				h.ServeHTTP(w, r)
				if w.Code != code {
					t.Fatalf("%s got %d want %d", route, w.Code, code)
				}
				return w.Header()
			}
			post("/emergency", "", "https://example.org", 403)
			post("/try", "~ping", origin, 200)
			post("/try", "~remindme 20m stretch", origin, 204)
			if s := a.snapshot(); s.Tests != 2 || s.Replies != 1 {
				t.Fatal("session totals")
			}
			if got := post("/emergency", "", origin, 204).Get("X-RageGPT-Pause"); got != mode || ctx.Err() == nil {
				t.Fatalf("stop result %q", got)
			}
			post("/settings/paused/off", "", origin, 503)
			post("/try", "~ping", origin, 503)
			if mode == "saved" {
				cfg, err := config.Load(path)
				if err != nil || !cfg.Paused || !cfg.Ping {
					t.Fatal("restart must be paused with settings preserved")
				}
			}
		})
	}
}
