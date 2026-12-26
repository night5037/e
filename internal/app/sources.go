package app

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

func (a *application) refreshSource(w http.ResponseWriter, r *http.Request) {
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
