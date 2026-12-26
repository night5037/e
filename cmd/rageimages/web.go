package main

import (
	"embed"
	"net/http"
)

//go:embed ui/index.html ui/app.js ui/style.css ui/paste.html ui/paste.js
var ui embed.FS

func serveUI(m *http.ServeMux) {
	for route, file := range map[string]string{"/{$}": "index.html", "/style.css": "style.css", "/app.js": "app.js", "/paste": "paste.html", "/paste.js": "paste.js"} {
		data, err := ui.ReadFile("ui/" + file)
		if err != nil {
			panic(err)
		}
		m.HandleFunc("GET "+route, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", map[string]string{"paste.html": "text/html; charset=utf-8", "paste.js": "text/javascript; charset=utf-8", "index.html": "text/html; charset=utf-8", "app.js": "text/javascript; charset=utf-8", "style.css": "text/css; charset=utf-8"}[file])
			w.Write(data)
		})
	}
}

// A link preview or GET must never trigger deletion. Do not interpolate the
// secret into page content or copy it to another origin.
func confirmDelete(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Delete local image</title><link rel="stylesheet" href="/style.css"><main><h1>Delete local image?</h1><p>This permanently removes the saved image from this computer.</p><form method="post"><button class="primary" type="submit">Delete permanently</button></form><p><a href="/">Cancel</a></p></main></html>`))
}
