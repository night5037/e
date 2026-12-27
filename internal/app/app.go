// Package app owns the lifecycle of the offline preview. Desktop and Compose
// publish the dashboard on host loopback only. No Twitch transport exists in this build.
package app

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"
	_ "time/tzdata"

	"github.com/night5037/e/internal/command"
	"github.com/night5037/e/internal/config"
	"github.com/night5037/e/internal/diagnostics"
	"github.com/night5037/e/internal/lurkology"
	"github.com/night5037/e/internal/preview"
)

//go:embed ui/*
var assets embed.FS

const Version = "0.0.23"
const marker = "ragegpt-local-preview/" + Version

var ErrSettings = errors.New("cannot load config.local.json")
var ErrBusy = errors.New("dashboard port is in use")

type application struct {
	mu                      sync.Mutex
	path                    string
	settings                config.Config
	started                 time.Time
	stop                    context.CancelFunc
	stopping                bool
	container, backupFailed bool
	channel                 *preview.Session
	tests, replies          uint64
}

type state struct {
	Assistant      map[string]preview.AssistantHealth
	Languages      map[string]string
	Studio         preview.Studio
	LocalControls  bool
	Version        string
	Channel        string
	ID             string
	Settings       config.Config
	Started        int64
	Commands       []string
	Directory      []string
	Recovery       bool
	Tests, Replies uint64
	Monitor        monitor
}

func (a *application) snapshot() state {
	langs := map[string]string{}
	ai := map[string]preview.AssistantHealth{}
	var studio preview.Studio
	if a.channel != nil {
		studio = a.channel.Studio()
		for _, user := range []string{"you", "guest"} {
			langs[user] = a.channel.Language(user)
			ai[user] = a.channel.AssistantStatus(user, time.Now())
		}
	}
	return state{Assistant: ai, Languages: langs, Studio: studio, LocalControls: !a.container, Monitor: a.monitor(time.Now()), Version: Version, Channel: preview.Channel, ID: preview.BroadcasterID,
		Settings: a.settings, Started: a.started.Unix(), Commands: preview.Catalog(), Directory: preview.Directory(),
		Recovery: a.path == "", Tests: a.tests, Replies: a.replies}
}

func (a *application) handler(host string) http.Handler {
	channelPath := ""
	if a.path != "" {
		channelPath = filepath.Join(filepath.Dir(a.path), "channel.local.json")
	}
	session, err := preview.OpenSession(channelPath)
	if err != nil {
		diagnostics.Record(diagnostics.SaveFailed)
	}
	a.channel = session
	if session != nil && !a.container {
		session.EnableDesktopPolls()
	}
	_, port, _ := net.SplitHostPort(host)
	mux := http.NewServeMux()
	for _, asset := range []struct{ route, file, typ string }{
		{"/{$}", "index.html", "text/html; charset=utf-8"},
		{"/app.js", "app.js", "text/javascript; charset=utf-8"},
		{"/style.css", "style.css", "text/css; charset=utf-8"},
	} {
		mux.HandleFunc("GET "+asset.route, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", asset.typ)
			data, err := assets.ReadFile("ui/" + asset.file)
			if err != nil {
				http.Error(w, "Preview asset missing", 500)
				return
			}
			w.Write(data)
		})
	}
	mux.HandleFunc("GET /ready", a.ready)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, marker) })
	mux.HandleFunc("GET /diagnostics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Disposition", `attachment; filename="RageGPT-diagnostics.txt"`)
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintln(w, "RageGPT v"+Version+" | Offline preview")
		a.mu.Lock()
		m := a.monitor(time.Now())
		a.mu.Unlock()
		fmt.Fprintln(w, m)
		diagnostics.Write(w)
	})
	mux.HandleFunc("GET /catalog", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(command.Specs())
	})
	mux.HandleFunc("GET /state", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		s := a.snapshot()
		a.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(s)
	})
	mux.HandleFunc("POST /settings/{feature}/{value}", func(w http.ResponseWriter, r *http.Request) {
		v := r.PathValue("value")
		if v != "on" && v != "off" {
			http.Error(w, "Invalid switch", 400)
			return
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.stopping {
			http.Error(w, "Stopping", 503)
			return
		}
		next := a.settings
		switch r.PathValue("feature") {
		case "ping":
			next.Ping = v == "on"
		case "help":
			next.Help = v == "on"
		case "paused":
			next.Paused = v == "on"
		default:
			http.NotFound(w, r)
			return
		}
		if a.path != "" {
			if err := config.Save(a.path, next); err != nil {
				diagnostics.Record(diagnostics.SaveFailed)
				http.Error(w, "Unable to save. Previous settings kept.", 500)
				return
			}
			diagnostics.Record(diagnostics.Saved)
		}
		a.settings = next
		w.WriteHeader(http.StatusNoContent)
	})
	// Operator actions are confined to the local desktop dashboard. No chat
	// identity, including the two simulated profiles, can grant these privileges.
	mux.HandleFunc("POST /operator/{action}", func(w http.ResponseWriter, r *http.Request) {
		if a.container {
			http.Error(w, "Desktop only", 403)
			return
		}
		var in struct{ User, Confirmation, Action, Key, Value, Mode, Emote string }
		raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4096))
		if err != nil || json.Unmarshal(raw, &in) != nil {
			http.Error(w, "Invalid request", 400)
			return
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.stopping || a.channel == nil {
			http.Error(w, "Preview unavailable", 503)
			return
		}
		switch r.PathValue("action") {
		case "community":
			if a.settings.Paused {
				http.Error(w, "Resume first", 409)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Cache-Control", "no-store")
			json.NewEncoder(w).Encode(a.channel.Community(in.User, in.Action, in.Value, in.Key, in.Mode, in.Emote, time.Now().UTC()))
			return
		case "configure":
			err = a.channel.Configure(in.Action, in.Key, in.Value, in.Mode)
		case "forget":
			err = a.channel.Forget(in.User, in.Confirmation)
		case "export":
			var data any
			data, err = a.channel.Export(in.User)
			if err == nil {
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Content-Disposition", "attachment; filename=RageGPT-profile.json")
				json.NewEncoder(w).Encode(data)
				return
			}
		default:
			http.NotFound(w, r)
			return
		}
		if err != nil {
			http.Error(w, "Check inputs and local file permissions.", 400)
			return
		}
		w.WriteHeader(204)
	})
	mux.HandleFunc("POST /music", a.musicAction)
	mux.HandleFunc("POST /history", a.historyView)
	mux.HandleFunc("POST /sources/{source}", a.refreshSource)
	mux.HandleFunc("POST /analytics/{period}", func(w http.ResponseWriter, r *http.Request) {
		period := r.PathValue("period")
		if !lurkology.Supported(period) {
			http.Error(w, "Unsupported period.", 400)
			return
		}
		a.mu.Lock()
		session := a.channel
		disabled := a.stopping || a.settings.Paused || session == nil || !session.AnalyticsEnabled()
		a.mu.Unlock()
		if disabled {
			http.Error(w, "Resume the preview and enable Stream history.", 409)
			return
		}
		fetched, err := session.RefreshAnalytics(r.Context(), period)
		if err != nil {
			if errors.Is(err, lurkology.ErrBusy) {
				http.Error(w, lurkology.ErrBusy.Error(), 429)
			} else {
				http.Error(w, lurkology.ErrUnavailable.Error(), 502)
			}
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintf(w, "Loaded %s at %s UTC. Try -peak %s or -chatvolume %s.", period, fetched.UTC().Format("15:04"), period, period)
	})
	mux.HandleFunc("POST /try", func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 2048))
		if err != nil {
			diagnostics.Record(diagnostics.InvalidInput)
			http.Error(w, "Invalid or oversized input", 413)
			return
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.stopping {
			http.Error(w, "Stopping", 503)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		if a.settings.Paused {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		a.tests++
		user := r.Header.Get("X-RageGPT-User")
		if user == "" {
			user = "you"
		}
		if a.channel == nil {
			http.Error(w, "Local channel unavailable", 503)
			return
		}
		now := time.Now().UTC()
		if zone := r.Header.Get("X-RageGPT-Zone"); zone != "" {
			if len(zone) > 80 || zone == "Local" {
				http.Error(w, "Invalid time zone", 400)
				return
			}
			loc, err := time.LoadLocation(zone)
			if err != nil {
				http.Error(w, "Invalid time zone", 400)
				return
			}
			now = now.In(loc)
		}
		reply, diagnostic := a.channel.Try(r.Context(), user, string(b), a.settings.Ping, a.settings.Help, now)
		if diagnostic != "" {
			w.Header().Set("X-RageGPT-Preview", diagnostic)
		}
		if reply == "" {
			if a.channel.Silent(user) {
				w.Header().Set("X-RageGPT-Silent", "yes")
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		a.replies++
		io.WriteString(w, reply)
	})
	mux.HandleFunc("POST /notices", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.stopping || a.settings.Paused {
			w.WriteHeader(204)
			return
		}
		if a.channel == nil {
			http.Error(w, "Local channel unavailable", 503)
			return
		}
		batch, err := a.channel.Notices(r.Header.Get("X-RageGPT-User"), r.Header.Get("X-RageGPT-Receipt"), time.Now())
		if err != nil {
			diagnostics.Record(diagnostics.SaveFailed)
			http.Error(w, "Cannot save reminders", 500)
			return
		}
		if batch.ID == "" {
			w.WriteHeader(204)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(batch)
	})
	// Serialize shutdown with changes and tests so a queued resume cannot undo a stop.
	shutdown := func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.stopping {
			http.Error(w, "Stopping", 503)
			return
		}
		a.stopping = true
		if r.URL.Path == "/emergency" {
			a.settings.Paused = true
			result := "temporary"
			if a.path != "" {
				if err := config.Save(a.path, a.settings); err != nil {
					diagnostics.Record(diagnostics.SaveFailed)
					result = "failed"
				} else {
					diagnostics.Record(diagnostics.Saved)
					result = "saved"
				}
			}
			w.Header().Set("X-RageGPT-Pause", result)
		}
		w.WriteHeader(http.StatusNoContent)
		a.stop()
	}
	mux.HandleFunc("POST /quit", shutdown)
	mux.HandleFunc("POST /emergency", shutdown)
	return diagnostics.Protect(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'; object-src 'none'")
		if a.container && r.Method == "GET" && r.URL.Path == "/ready" && (r.Host == "healthcheck.railway.app" || r.Host == "healthcheck.railway.app:"+port) {
			a.ready(w, r)
			return
		}
		if r.Host != host || (r.Method == "POST" && (r.Header.Get("Origin") != "http://"+host || r.Header.Get("X-RageGPT") != "preview")) {
			http.Error(w, "Local preview only", 403)
			return
		}
		mux.ServeHTTP(w, r)
	}))
}

// existing only checks the loopback address and never follows redirects.
func existing(url string) bool {
	c := http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := c.Get(url + "health")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 128))
	return err == nil && resp.StatusCode == 200 && string(b) == marker
}

// Run blocks until cancellation, an explicit Quit, or a server error.
// A second launch at the same port simply reopens the running dashboard.
func Run(ctx context.Context, path string, open func(string) error) error {
	cfg, err := config.Load(path)
	if err != nil {
		return ErrSettings
	}
	return serve(ctx, path, cfg, open)
}

// RunPreview falls back only on a failed settings read. An empty path makes
// all switches temporary, including subsequent changes after a file repair.
func RunPreview(ctx context.Context, path string, open func(string) error) error {
	err := Run(ctx, path, open)
	if !errors.Is(err, ErrSettings) {
		return err
	}
	cfg := config.Default()
	cfg.Port = 0
	cfg.Paused = true
	diagnostics.Record(diagnostics.Recovery)
	return serve(ctx, "", cfg, open)
}

func serve(ctx context.Context, path string, cfg config.Config, open func(string) error) error {
	addr := "127.0.0.1:" + strconv.Itoa(cfg.Port)
	ln, err := net.Listen("tcp4", addr)
	if err != nil {
		url := "http://" + addr + "/"
		if cfg.Port != 0 && existing(url) {
			return open(url)
		}
		return fmt.Errorf("%w or unavailable at %s", ErrBusy, addr)
	}
	return serveListener(ctx, path, cfg, open, ln, ln.Addr().String(), false)
}

// RunContainer is for the isolated Docker network only. The published host
// and browser Origin stay fixed even though Docker forwards over a bridge.
func RunContainer(ctx context.Context, dir string) error {
	return RunContainerReady(ctx, dir, func(string) error { return nil })
}
func RunContainerReady(ctx context.Context, dir string, ready func(string) error) error {
	path := filepath.Join(dir, "config.local.json")
	cfg, err := config.Load(path)
	if err != nil || cfg.Port != 37989 {
		return ErrSettings
	}
	port := 37989
	if raw := os.Getenv("PORT"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1024 || n > 65535 {
			return errors.New("invalid container port")
		}
		port = n
	}
	ln, err := net.Listen("tcp4", "0.0.0.0:"+strconv.Itoa(port))
	if err != nil {
		return ErrBusy
	}
	return serveListener(ctx, path, cfg, ready, ln, "127.0.0.1:"+strconv.Itoa(port), true)
}

func serveListener(ctx context.Context, path string, cfg config.Config, open func(string) error, ln net.Listener, host string, backups bool) error {
	defer ln.Close()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	a := &application{container: backups, path: path, settings: cfg, started: time.Now(), stop: cancel}
	diagnostics.Record(diagnostics.Started)
	server := &http.Server{ErrorLog: diagnostics.HTTPLog(), Handler: a.handler(host), ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, IdleTimeout: 20 * time.Second, MaxHeaderBytes: 8192}
	if a.channel == nil {
		return errors.New("cannot load channel.local.json")
	}
	if backups {
		if err := a.releaseCheckpoint(); err != nil {
			return err
		}
		stopBackups := a.startBackups(ctx)
		defer stopBackups()
		go a.watch(ctx)
	}
	done := make(chan error, 1)
	go func() { done <- server.Serve(ln) }()
	launchErr := open("http://" + host + "/")
	if launchErr == nil {
		select {
		case err := <-done:
			return err
		case <-ctx.Done():
		}
	}
	drain, stop := context.WithTimeout(context.Background(), 3*time.Second)
	defer stop()
	if err := server.Shutdown(drain); err != nil {
		server.Close()
		return err
	}
	if err := <-done; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return launchErr
}
