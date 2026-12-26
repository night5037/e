package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

func (a *application) refreshSource(w http.ResponseWriter, r *http.Request) {
	if r.PathValue("source") == "translation" && a.container {
		http.Error(w, "Desktop only", 403)
		return
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 80))
	if err != nil {
		http.Error(w, "Check the lookup value.", 400)
		return
	}
	a.mu.Lock()
	if a.channel == nil || a.stopping || a.settings.Paused {
		a.mu.Unlock()
		http.Error(w, "Resume the preview first.", 409)
		return
	}
	source := a.channel.SourceForRefresh(r.PathValue("source"))
	a.mu.Unlock()
	if source == nil {
		http.Error(w, "Source unavailable. Check command groups.", 409)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
	defer cancel()
	at, err := source.Refresh(ctx, strings.TrimSpace(string(raw)))
	if err != nil {
		http.Error(w, "No update. Check the input and retry later.", 502)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, "Updated %s UTC.", at.UTC().Format(time.DateTime))
}

func (a *application) historyView(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 512)
	if r.ParseForm() != nil {
		http.Error(w, "Invalid lookup.", 400)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.channel == nil || a.stopping || a.settings.Paused {
		http.Error(w, "Resume the preview.", 409)
		return
	}
	get := r.PostForm.Get
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprint(w, a.channel.HistoryView(get("view"), get("channel"), get("period"), get("user"), get("zone"), time.Now().UTC()))
}

func (a *application) musicAction(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	if r.ParseForm() != nil {
		http.Error(w, "Invalid input", 400)
		return
	}
	a.mu.Lock()
	if a.container || a.channel == nil || a.stopping || a.settings.Paused {
		a.mu.Unlock()
		http.Error(w, "Desktop preview only", 403)
		return
	}
	c := a.channel.MusicClient()
	a.mu.Unlock()
	if c == nil {
		http.Error(w, "Music disabled", 409)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 9*time.Second)
	defer cancel()
	status, link := c.Action(ctx, r.PostForm.Get("user"), r.PostForm.Get("action"), r.PostForm.Get("value"))
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(map[string]string{"status": status, "link": link})
}
