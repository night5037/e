package main

import (
	"context"
	"encoding/hex"
	"github.com/night5037/e/internal/command"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	_ "time/tzdata"

	"github.com/night5037/e/internal/aiworker"
	"github.com/night5037/e/internal/cloudlogin"
	"github.com/night5037/e/internal/community"
	"github.com/night5037/e/internal/eventsub"
	"github.com/night5037/e/internal/lastfm"
	"github.com/night5037/e/internal/live"
	"github.com/night5037/e/internal/preview"
	"github.com/night5037/e/internal/twitchauth"
)

// Only the public site and a key-gated Twitch consent flow share this port.
func website(ctx context.Context, cfg community.Config, dir string, wg *sync.WaitGroup) http.Handler {
	// Exercise all three movie routes once at startup using a single cached title.
	// Status reads never trigger external traffic or expose provider bodies.
	cfg.Inbox = community.NewLoreInbox(filepath.Join(dir, "lore-inbox.json"))
	if aiworker.CloudStatus() == "Configured" {
		wg.Add(1)
		go func() { defer wg.Done(); aiworker.CheckAccess(ctx) }()
	}
	if os.Getenv("RAGEGPT_LASTFM_KEY") != "" {
		var music atomic.Value
		music.Store("Checking")
		cfg.MusicStatus = func() string { return music.Load().(string) }
		wg.Add(1)
		go func() { defer wg.Done(); music.Store(lastfm.CheckCharts(ctx)) }()
	}
	if os.Getenv("RAGEGPT_OMDB_API_KEY") != "" {
		var status atomic.Value
		status.Store("Checking")
		cfg.MovieStatus = func() string { return status.Load().(string) }
		wg.Add(1)
		go func() {
			defer wg.Done()
			lookup := preview.NewPublicLookup(preview.Channel)
			for _, tc := range [][2]string{{"?movie", "148 min"}, {"?cast", "DiCaprio"}, {"?director", "Nolan"}} {
				req, e := command.LiveParse(command.Input{Text: tc[0] + " Inception 2010"})
				if e != nil {
					status.Store("Parser unavailable")
					return
				}
				got, e := lookup(ctx, req)
				if e != nil || !strings.Contains(got, tc[1]) {
					status.Store("Unavailable")
					if strings.Contains(got, "rejected") {
						status.Store("Key rejected")
					}
					if strings.Contains(got, "limit") {
						status.Store("Rate limited")
					}
					return
				}
			}
			status.Store("Passed")
		}()
	}
	if os.Getenv("RAGEGPT_CHAT_CHANNEL") != preview.Channel {
		return community.Handler(cfg)
	}
	client, secret := os.Getenv("RAGEGPT_BOT_CLIENT_ID"), os.Getenv("RAGEGPT_BOT_CONNECT_KEY")
	key, err := hex.DecodeString(os.Getenv("RAGEGPT_BOT_VAULT_KEY"))
	path := filepath.Join(dir, "bot.vault")
	auth, e := twitchauth.New(client, eventsub.BotID, path, key)
	if err != nil || e != nil || !auth.CloudConfigured(cfg.Origin, client) || !regexp.MustCompile("^[A-Za-z0-9_-]{32,128}$").MatchString(secret) {
		return community.Handler(cfg)
	}
	var mu sync.Mutex
	var running *live.Chat
	state := "Awaiting authorization"
	linkState := "Waiting"
	cfg.LinkStatus = func() string { mu.Lock(); defer mu.Unlock(); return linkState }
	cfg.ChatStatus = func() string {
		mu.Lock()
		defer mu.Unlock()
		if running != nil {
			return running.Status().State
		}
		return state
	}
	requests := make(chan *live.Chat, 1)
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case c := <-requests:
				_ = c.Run(ctx, auth)
				mu.Lock()
				running = nil
				state = "Stopped · check authorization"
				mu.Unlock()
			}
		}
	}()
	start := func() {
		mu.Lock()
		defer mu.Unlock()
		if running != nil || ctx.Err() != nil {
			return
		}
		c, err := live.New(preview.BroadcasterID)
		if err != nil {
			return
		}
		if c.LoadCookies(filepath.Join(dir, "chat-cookies.json")) != nil {
			state = "Cookie storage unavailable"
			return
		}
		if c.LoadMusic(filepath.Join(dir, "lastfm-links.json")) != nil {
			linkState = "Unavailable"
		} else {
			linkState = "Loaded"
		}
		c.SubmitLore = cfg.Inbox.SubmitChat
		running = c
		requests <- c
	}
	mux := http.NewServeMux()
	login := http.NewServeMux()
	cloudlogin.Register(login, cfg.Origin, secret, client, auth, start)
	mux.HandleFunc("/bot/", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		busy := running != nil
		mu.Unlock()
		if busy {
			http.Error(w, "Chat already started.", http.StatusConflict)
			return
		}
		login.ServeHTTP(w, r)
	})
	mux.Handle("/", community.Handler(cfg))
	if info, err := os.Lstat(path); err == nil && info.Mode().IsRegular() {
		start()
	}
	return mux
}
