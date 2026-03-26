// HTTP API server and handlers
package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/hadyandev/fortress-bridge/pkg/security"
	"github.com/hadyandev/fortress-bridge/pkg/ssh"
)

type ServerConfig struct {
	Port              string
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	ShutdownTimeout   time.Duration
	APIKey            string
	RateLimitRequests int
	RateLimitWindow   time.Duration
	SSHClient         *ssh.Client
	Logger            *slog.Logger
}

type Server struct {
	httpServer *http.Server
	sshClient  *ssh.Client
	logger     *slog.Logger
	security   *security.Middleware
}

func NewServer(cfg *ServerConfig) *Server {
	sec := security.NewMiddleware(cfg.APIKey, cfg.RateLimitRequests, cfg.RateLimitWindow)
	
	mux := http.NewServeMux()
	s := &Server{
		sshClient: cfg.SSHClient,
		logger:    cfg.Logger,
		security:  sec,
	}
	
	// Register handlers
	s.registerRoutes(mux)
	
	// Apply middleware chain
	var handler http.Handler = mux
	handler = sec.AuthMiddleware(handler)
	handler = sec.RateLimitMiddleware(handler)
	handler = sec.LoggingMiddleware(handler)
	handler = corsMiddleware(handler)
	handler = jsonMiddleware(handler)
	
	s.httpServer = &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      handler,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	}
	
	return s
}

func (s *Server) registerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/v1/execute", s.handleExecute)
	mux.HandleFunc("/v1/execute/stream", s.handleExecuteStream)
	mux.HandleFunc("/v1/health", s.handleHealth)
	mux.HandleFunc("/v1/version", s.handleVersion)
	
	// Default handler
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		s.writeJSON(w, http.StatusOK, map[string]interface{}{
			"service": "fortress-bridge",
			"version": "1.0.0",
			"endpoints": []string{
				"POST /v1/execute",
				"POST /v1/execute/stream",
				"GET  /v1/health",
				"GET  /v1/version",
			},
		})
	})
}

func (s *Server) Start() error {
	return s.httpServer.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

// Handlers

type ExecuteRequest struct {
	Command string            `json:"command"`
	Timeout string            `json:"timeout,omitempty"`
	Env     map[string]string `json:"env,omitempty"`
}

type ExecuteResponse struct {
	Command   string `json:"command"`
	ExitCode  int    `json:"exit_code"`
	Stdout    string `json:"stdout"`
	Stderr    string `json:"stderr"`
	Error     string `json:"error,omitempty"`
	Duration  string `json:"duration"`
	Timestamp string `json:"timestamp"`
}

func (s *Server) handleExecute(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error": "method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}
	
	var req ExecuteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	
	if req.Command == "" {
		s.writeError(w, http.StatusBadRequest, "command is required")
		return
	}
	
	// Parse timeout
	timeout := 30 * time.Second
	if req.Timeout != "" {
		if d, err := time.ParseDuration(req.Timeout); err == nil {
			timeout = d
		}
	}
	
	start := time.Now()
	
	// Execute command
	result, err := s.sshClient.Execute(&ssh.ExecContext{
		Command: req.Command,
		Timeout: timeout,
	})
	
	resp := ExecuteResponse{
		Command:   req.Command,
		ExitCode:  result.ExitCode,
		Stdout:    result.Stdout,
		Stderr:    result.Stderr,
		Duration:  time.Since(start).String(),
		Timestamp: time.Now().Format(time.RFC3339),
	}
	
	if err != nil {
		resp.Error = result.Error
		s.logger.Error("command execution failed", "command", req.Command, "error", err)
		// Still return 200 with error details in body for API consistency
		s.writeJSON(w, http.StatusOK, resp)
		return
	}
	
	s.logger.Info("command executed", "command", req.Command, "duration", resp.Duration)
	s.writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleExecuteStream(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement streaming with WebSocket or SSE
	s.writeError(w, http.StatusNotImplemented, "streaming not yet implemented")
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	s.writeJSON(w, http.StatusOK, map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

func (s *Server) handleVersion(w http.ResponseWriter, r *http.Request) {
	s.writeJSON(w, http.StatusOK, map[string]interface{}{
		"version":   "1.0.0",
		"commit":    "HEAD",
		"build":     time.Now().Format("2006-01-02"),
	})
}

// Helpers
func (s *Server) writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (s *Server) writeError(w http.ResponseWriter, status int, message string) {
	s.writeJSON(w, status, map[string]string{
		"error": message,
	})
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-API-Key, X-Timestamp, X-Signature")
		
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		
		next.ServeHTTP(w, r)
	})
}

func jsonMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		next.ServeHTTP(w, r)
	})
}
