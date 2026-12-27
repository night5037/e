// Command ragesite runs the public pages alone on a developer machine.
package main

import (
	"github.com/night5037/e/internal/app"
	"github.com/night5037/e/internal/community"
	"log"
	"net/http"
	"time"
)

func main() {
	s := http.Server{Addr: "127.0.0.1:38090", Handler: community.Handler(community.Config{Version: app.Version}), ReadHeaderTimeout: 3 * time.Second}
	log.Fatal(s.ListenAndServe())
}
