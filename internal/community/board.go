package community

import "net/http"

// Snapshots live in URL fragments. No viewer, game state or answer is sent to the site.
func boardRoutes(mux *http.ServeMux) {
	for path, mime := range map[string]string{"board": "text/html; charset=utf-8", "board.css": "text/css", "board.js": "text/javascript"} {
		file := path
		if file == "board" {
			file += ".html"
		}
		b, err := assets.ReadFile("ui/" + file)
		if err != nil {
			panic(err)
		}
		mux.HandleFunc("GET /"+path, func(w http.ResponseWriter, r *http.Request) { w.Header().Set("Content-Type", mime); w.Write(b) })
	}
}
