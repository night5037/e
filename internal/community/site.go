package community

import (
	"encoding/json"
	"github.com/night5037/e/internal/aiworker"
	"github.com/night5037/e/internal/lastfm"
	"github.com/night5037/e/internal/member"
	"github.com/night5037/e/internal/memberimages"
	"github.com/night5037/e/internal/webidentity"
	"github.com/night5037/e/internal/yrg"
	"net/http"
	"strings"
)

type Config struct {
	LinkStatus                         func() string
	MusicStatus                        func() string
	Origin, ClientID, OwnerID, Version string
	ChatStatus                         func() string
	MovieStatus                        func() string
	Inbox                              *LoreInbox
}

func jsonReply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func Handler(cfg Config) http.Handler {
	mux := http.NewServeMux()
	directory(mux)
	mux.Handle("/api/v1/ai-worker", &aiworker.Default)
	mux.HandleFunc("GET /m/{id}", lastfm.MusicLink)
	boardRoutes(mux)
	emotes(mux)
	mux.HandleFunc("GET /api/v1/archive", func(w http.ResponseWriter, r *http.Request) { jsonReply(w, yrg.Archive) })
	identity := webidentity.New(cfg.Origin, cfg.ClientID, cfg.OwnerID)
	identity.Register(mux)
	inbox(mux, cfg, identity.User)
	memberimages.Register(mux, cfg.Origin, identity.User)
	member.Register(mux, cfg.Origin, identity.User)
	for _, file := range []string{"index.html", "base.css", "mark.svg", "hero.svg", "site.js"} {
		path := "/" + file
		if file == "index.html" {
			path = "/{$}"
		}
		b, err := assets.ReadFile("ui/" + file)
		if err != nil {
			panic(err)
		}
		mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", map[string]string{"html": "text/html; charset=utf-8", "svg": "image/svg+xml", "css": "text/css", "js": "text/javascript"}[strings.Split(file, ".")[1]])
			w.Write(b)
		})
	}
	mux.HandleFunc("GET /api/v1/status", func(w http.ResponseWriter, r *http.Request) {
		state := "Disabled"
		if cfg.ChatStatus != nil {
			state = cfg.ChatStatus()
		}
		status := map[string]string{"version": cfg.Version, "site": "Online", "twitch": state, "prefix": "?"}
		if cfg.LinkStatus != nil {
			status["lastfmStorage"] = cfg.LinkStatus()
		}
		if cfg.MusicStatus != nil {
			status["musicCheck"] = cfg.MusicStatus()
		}
		if cfg.MovieStatus != nil {
			status["movieCheck"] = cfg.MovieStatus()
		}
		status["openai"] = aiworker.CloudStatus()
		if status["openai"] == "Configured" {
			status["openaiCheck"] = aiworker.AccessStatus()
		}
		status["aiWorker"] = aiworker.Default.Status()
		jsonReply(w, status)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' blob:; object-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		if cfg.Origin != "" && r.Host != strings.TrimPrefix(cfg.Origin, "https://") {
			http.Error(w, "Unknown host", 403)
			return
		}
		mux.ServeHTTP(w, r)
	})
}
