package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/night5037/e/internal/eventsub"
	"github.com/night5037/e/internal/live"
	"github.com/night5037/e/internal/preview"
	"github.com/night5037/e/internal/twitchauth"
)

//go:embed chat.html
var chatPage []byte

//go:embed chat.js
var chatScript []byte

type startChat func(context.Context, string, *live.Chat) error
type chatPanel struct {
	mu             sync.Mutex
	ctx            context.Context
	host           string
	done           chan struct{}
	setup          http.Handler
	run            startChat
	login, running bool
	stop           context.CancelFunc
	chat           *live.Chat
	target, result string
	heartbeat      time.Time
}

func (p *chatPanel) expire(now time.Time) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.login {
		return false
	}
	if p.running && now.Sub(p.heartbeat) > 100*time.Second {
		p.stop()
	}
	return !p.running && now.Sub(p.heartbeat) > 10*time.Minute
}

func (p *chatPanel) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; connect-src 'self'; style-src 'unsafe-inline'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'")
	if r.Host != p.host || r.URL.RawQuery != "" {
		http.Error(w, "Local access only", 403)
		return
	}
	if r.Method == "GET" {
		switch r.URL.Path {
		case "/":
			p.setup.ServeHTTP(w, r)
			return
		case "/chat":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(chatPage)
			return
		case "/chat.js":
			w.Header().Set("Content-Type", "text/javascript")
			w.Write(chatScript)
			return
		}
	}
	if r.Method != "POST" || r.Header.Get("Origin") != "http://"+p.host {
		http.Error(w, "Local controls only", 403)
		return
	}
	p.mu.Lock()
	if r.URL.Path == "/login" {
		if p.running || p.login {
			p.mu.Unlock()
			http.Error(w, "Stop chat first", 409)
			return
		}
		p.login = true
		p.mu.Unlock()
		defer func() { p.mu.Lock(); p.login = false; p.mu.Unlock() }()
		p.setup.ServeHTTP(w, r)
		return
	}
	defer p.mu.Unlock()
	if p.login || p.ctx.Err() != nil {
		http.Error(w, "Unavailable", 409)
		return
	}
	switch r.URL.Path {
	case "/quit":
		if p.running || p.done == nil {
			http.Error(w, "Stop chat first", 409)
			return
		}
		p.login = true
		close(p.done)
		w.WriteHeader(204)
		return
	case "/start":
		if p.running {
			http.Error(w, "Already running", 409)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 512)
		if r.ParseForm() != nil || !clientID.MatchString(r.PostForm.Get("client")) || r.PostForm.Get("confirm") != "yes" {
			http.Error(w, "Check the public Client ID and confirm sending.", 400)
			return
		}
		target := r.PostForm.Get("channel")
		id := eventsub.BotID
		if target == preview.Channel && r.PostForm.Get("verify") == preview.Channel {
			id = preview.BroadcasterID
		} else if target != "ragegpt" {
			http.Error(w, "Confirm the selected channel.", 400)
			return
		}
		c, err := live.New(id)
		if err != nil {
			http.Error(w, "Invalid channel", 400)
			return
		}
		ctx, cancel := context.WithCancel(p.ctx)
		p.chat, p.target, p.result, p.running, p.stop = c, target, "", true, cancel
		go p.connect(ctx, r.PostForm.Get("client"), c)
	case "/stop":
		if p.running {
			p.stop()
			p.result = "Stopping"
		}
	case "/status":
	default:
		http.NotFound(w, r)
		return
	}
	p.heartbeat = time.Now()
	status := live.Status{State: "Stopped"}
	if p.chat != nil {
		status = p.chat.Status()
	}
	if p.result != "" {
		status.State = p.result
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(struct {
		live.Status
		Channel string
		Running bool
	}{status, p.target, p.running})
}
func (p *chatPanel) connect(ctx context.Context, client string, c *live.Chat) {
	err := p.run(ctx, client, c)
	p.mu.Lock()
	defer p.mu.Unlock()
	p.stop()
	p.running = false
	switch {
	case errors.Is(err, context.Canceled):
		p.result = "Stopped"
	case errors.Is(err, eventsub.ErrAuth), errors.Is(err, eventsub.ErrRevoked), errors.Is(err, live.ErrSendAuth):
		p.result = "Authorization failed. Sign in again as RageGPT with the same Client ID."
	case errors.Is(err, eventsub.ErrRejected):
		p.result = "Twitch rejected the chat subscription. Check account access."
	case err != nil:
		p.result = twitchauth.PublicError(err)
	default:
		p.result = "Stopped"
	}
}
