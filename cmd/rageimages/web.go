package main

import (
	"embed"
	"net/http"
)

//go:embed ui/index.html ui/app.js ui/style.css
var ui embed.FS

func serveUI(m *http.ServeMux) {
	for route, file := range map[string]string{"/{$}": "index.html", "/style.css": "style.css", "/app.js": "app.js"} {
		data, err := ui.ReadFile("ui/" + file)
		if err != nil {
			panic(err)
		}
		m.HandleFunc("GET "+route, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", map[string]string{"index.html": "text/html; charset=utf-8", "app.js": "text/javascript; charset=utf-8", "style.css": "text/css; charset=utf-8"}[file])
			w.Write(data)
		})
	}
}
