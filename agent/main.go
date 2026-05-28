// Package main is the entry point for the macOS agent daemon.
// It starts an HTTP/HTTPS server that accepts authenticated build commands,
// manages git workspaces, and executes swift/xcodebuild commands.
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cloudagrapher/kiro-macos-sanbox-power/agent/config"
	"github.com/cloudagrapher/kiro-macos-sanbox-power/agent/handlers"
	"github.com/cloudagrapher/kiro-macos-sanbox-power/agent/workspace"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	mgr, err := workspace.NewManager(cfg.WorkspaceDir)
	if err != nil {
		log.Fatalf("Failed to create workspace manager: %v", err)
	}

	mux := http.NewServeMux()

	// Health endpoint (no auth required)
	mux.HandleFunc("/api/v1/health", handlers.HealthHandler())

	// Build endpoints (auth required)
	auth := handlers.APIKeyAuth(cfg.APIKey)

	mux.Handle("/api/v1/swift-build", auth(handlers.SwiftBuildHandler(mgr)))
	mux.Handle("/api/v1/swift-test", auth(handlers.SwiftTestHandler(mgr)))
	mux.Handle("/api/v1/xcodebuild", auth(handlers.XcodebuildHandler(mgr)))

	// Workspace endpoints (auth required)
	mux.Handle("/api/v1/workspace/setup", auth(handlers.SetupHandler(mgr)))
	mux.Handle("/api/v1/workspace/sync", auth(handlers.SyncHandler(mgr)))
	mux.Handle("/api/v1/workspace/clean", auth(handlers.CleanHandler(mgr)))
	mux.Handle("/api/v1/workspace/list", auth(handlers.ListHandler(mgr)))

	addr := ":" + cfg.Port
	server := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 15 * time.Minute,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGTERM)

	go func() {
		if cfg.TLSConfigured() {
			fmt.Printf("Agent daemon starting on https://0.0.0.0%s\n", addr)
			if err := server.ListenAndServeTLS(cfg.TLSCert, cfg.TLSKey); err != nil && err != http.ErrServerClosed {
				log.Fatalf("HTTPS server error: %v", err)
			}
		} else {
			fmt.Printf("Agent daemon starting on http://0.0.0.0%s (no TLS)\n", addr)
			if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatalf("HTTP server error: %v", err)
			}
		}
	}()

	<-done
	fmt.Println("\nShutting down gracefully...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server shutdown error: %v", err)
	}

	fmt.Println("Server stopped.")
}
