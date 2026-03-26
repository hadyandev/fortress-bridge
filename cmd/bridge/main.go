// Fortress Bridge - HTTP API Gateway to Tailscale SSH
// Main entry point
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hadyandev/fortress-bridge/pkg/api"
	"github.com/hadyandev/fortress-bridge/pkg/config"
	"github.com/hadyandev/fortress-bridge/pkg/ssh"
)

const (
	Version = "1.0.0"
	AppName = "fortress-bridge"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	slog.Info("starting", "app", AppName, "version", Version)

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	// Initialize SSH client using tailscale
	sshClient, err := ssh.NewClient(&ssh.Config{
		TargetHost:       cfg.SSH.Host,
		TargetUser:       cfg.SSH.User,
		Timeout:          cfg.SSH.Timeout,
		MaxSessions:      cfg.SSH.MaxSessions,
		SecurityMode:     cfg.Security.Mode,
		AllowedCommands:  cfg.Security.AllowedCommands,
		BlockedCommands:  cfg.Security.BlockedCommands,
	})
	if err != nil {
		logger.Error("failed to initialize ssh client", "error", err)
		os.Exit(1)
	}
	defer sshClient.Close()

	// Initialize HTTP server with all middleware
	server := api.NewServer(&api.ServerConfig{
		Port:              cfg.Server.Port,
		ReadTimeout:       cfg.Server.ReadTimeout,
		WriteTimeout:      cfg.Server.WriteTimeout,
		ShutdownTimeout:   cfg.Server.ShutdownTimeout,
		APIKey:            cfg.Security.APIKey,
		RateLimitRequests: cfg.RateLimit.Requests,
		RateLimitWindow:   cfg.RateLimit.Window,
		SSHClient:         sshClient,
		Logger:            logger,
	})

	// Setup graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Start server in goroutine
	go func() {
		if err := server.Start(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error", "error", err)
		}
	}()

	slog.Info("server started", "port", cfg.Server.Port, "target", cfg.SSH.Host)
	fmt.Printf("🚀 Fortress Bridge v%s started on :%s\n", Version, cfg.Server.Port)
	fmt.Printf("🔗 Bridging to: tailscale ssh %s@%s\n", cfg.SSH.User, cfg.SSH.Host)

	// Wait for interrupt signal
	<-ctx.Done()

	slog.Info("shutdown signal received")
	stop()

	// Graceful shutdown with timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("forced shutdown", "error", err)
		os.Exit(1)
	}

	slog.Info("server shutdown complete")
}
