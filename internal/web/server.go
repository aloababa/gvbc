// Package web serves the browser interface using embedded HTML and static assets.
package web

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"time"
)

//go:embed templates/*.html static/*
var assets embed.FS

// NewHandler parses the templates once. Each request owns its form and results;
// the handler can be shared by concurrent clients without sharing their state.
func NewHandler() (http.Handler, error) {
	templates, err := template.ParseFS(assets, "templates/*.html")
	if err != nil {
		return nil, fmt.Errorf("parse web templates: %w", err)
	}
	static, err := fs.Sub(assets, "static")
	if err != nil {
		return nil, fmt.Errorf("load web assets: %w", err)
	}
	h := &handler{templates: templates}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", h.index)
	mux.HandleFunc("POST /calculate", h.calculate)
	mux.HandleFunc("POST /preset", h.preset)
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(static)))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		mux.ServeHTTP(w, r)
	}), nil
}

// Serve listens until ctx is canceled, then allows in-flight requests to finish.
// The caller chooses the address; the CLI defaults to loopback access only.
func Serve(ctx context.Context, address string) error {
	h, err := NewHandler()
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", address, err)
	}
	server := &http.Server{
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    64 << 10,
	}
	slog.Info("Web UI ready", "url", "http://"+listener.Addr().String())
	finished := make(chan error, 1)
	go func() { finished <- server.Serve(listener) }()
	select {
	case err = <-finished:
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if shutdownErr := server.Shutdown(shutdownCtx); shutdownErr != nil {
			_ = server.Close()
			return fmt.Errorf("stop web server: %w", shutdownErr)
		}
		err = <-finished
	}
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
