package main

import (
	"context"
	"errors"
	"github.com/night5037/e/internal/app"
	"github.com/night5037/e/internal/community"
	"net"
	"net/http"
	"os"
	"time"
)

// Only this listener may be attached to a public domain. No application
// instance, channel files, credentials or simulator handlers are passed in.
func serve(ctx context.Context) error {
	if os.Getenv("RAILWAY_SERVICE_ID") == "" && os.Getenv("RAGEGPT_SITE") != "1" {
		return app.RunContainer(ctx, dataDir)
	}
	ln, err := net.Listen("tcp4", "0.0.0.0:38090")
	if err != nil {
		return err
	}
	defer ln.Close()
	cfg := community.Config{Origin: os.Getenv("RAGEGPT_SITE_ORIGIN"), Version: app.Version, ClientID: os.Getenv("RAGEGPT_SITE_CLIENT_ID"), OwnerID: os.Getenv("RAGEGPT_SITE_OWNER_ID")}
	server := http.Server{Handler: community.Handler(cfg), ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 18 * time.Second, WriteTimeout: 25 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384}
	child, cancel := context.WithCancel(ctx)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- server.Serve(ln); cancel() }()
	err = app.RunContainer(child, dataDir)
	server.Close()
	if siteErr := <-done; !errors.Is(siteErr, http.ErrServerClosed) {
		return siteErr
	}
	return err
}
