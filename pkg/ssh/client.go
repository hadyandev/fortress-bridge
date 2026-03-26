// SSH client wrapper for executing commands via tailscale
package ssh

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// Config holds SSH client configuration
type Config struct {
	TargetHost       string
	TargetUser       string
	Timeout          time.Duration
	MaxSessions      int
	SecurityMode     string
	AllowedCommands  []string
	BlockedCommands  []string
}

type Client struct {
	config    *Config
	sem       chan struct{} // Rate limiting through connection pool
	mu        sync.RWMutex
	connected bool
}

func NewClient(cfg *Config) (*Client, error) {
	client := &Client{
		config: cfg,
		sem:    make(chan struct{}, cfg.MaxSessions),
	}
	
	// Quick test connection
	if err := client.testConnection(); err != nil {
		return nil, fmt.Errorf("SSH connection test failed: %w", err)
	}
	
	client.connected = true
	return client, nil
}

func (c *Client) testConnection() error {
	ctx := &ExecContext{
		Command: "echo 'fortress-bridge: connection test'",
		Timeout: 10 * time.Second,
	}
	_, err := c.Execute(ctx)
	return err
}

// Execute runs a command on the remote host via tailscale ssh
func (c *Client) Execute(ctx *ExecContext) (*ExecResult, error) {
	if ctx.Command == "" {
		return nil, fmt.Errorf("command cannot be empty")
	}
	
	// Security validation
	if err := c.validateCommand(ctx.Command); err != nil {
		return nil, err
	}
	
	// Acquire semaphore slot
	c.sem <- struct{}{}
	defer func() { <-c.sem }()
	
	timeout := ctx.Timeout
	if timeout == 0 {
		timeout = c.config.Timeout
	}
	
	// Build tailscale ssh command
	// Format: tailscale ssh <user>@<host> <command>
	sshAddr := fmt.Sprintf("%s@%s", c.config.TargetUser, c.config.TargetHost)
	
	// Prepare command
	cmd := exec.Command("tailscale", "ssh", sshAddr, ctx.Command)
	cmd.Env = []string{
		"PATH=/usr/local/bin:/usr/bin:/bin:/root/go/bin:/home/hadyan/go/bin",
	}
	
	if timeout > 0 {
		// Set an overall timeout context
		// Note: exec.Command doesn't support context directly in older Go versions
		// We'll use a simple workaround below
	}
	
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	
	// Execute with timeout
	done := make(chan error, 1)
	go func() {
		done <- cmd.Run()
	}()
	
	var err error
	select {
	case err = <-done:
	case <-time.After(timeout):
		_ = cmd.Process.Kill()
		err = fmt.Errorf("command timed out after %v", timeout)
	}
	
	result := &ExecResult{
		Command:   ctx.Command,
		StartTime: time.Now().Add(-timeout),
		EndTime:   time.Now(),
	}
	
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			result.ExitCode = exitError.ExitCode()
		} else {
			result.ExitCode = -1
		}
		result.Stdout = stdout.String()
		result.Stderr = stderr.String()
		result.Error = err.Error()
		return result, fmt.Errorf("command failed: %w", err)
	}
	
	result.ExitCode = 0
	result.Stdout = stdout.String()
	result.Stderr = stderr.String()
	
	return result, nil
}

func (c *Client) validateCommand(command string) error {
	// Normalize command
	cmdParts := strings.Fields(command)
	if len(cmdParts) == 0 {
		return fmt.Errorf("empty command")
	}
	baseCmd := cmdParts[0]
	
	switch c.config.SecurityMode {
	case "sandbox":
		// In sandbox mode, only allow commands from whitelist
		if !contains(c.config.AllowedCommands, baseCmd) {
			return fmt.Errorf("command '%s' not in whitelist (sandbox mode)", baseCmd)
		}
		// Also check for dangerous subcommands
		for _, part := range cmdParts {
			if contains(c.config.BlockedCommands,part) || contains(c.config.BlockedCommands, command) {
				return fmt.Errorf("dangerous command/argument detected: %s", part)
			}
		}
		
	case "whitelist":
		// Whitelist mode: allow only configured safe commands
		if !contains(c.config.AllowedCommands, baseCmd) {
			return fmt.Errorf("command '%s' not in whitelist", baseCmd)
		}
		// Check full command against blocked list
		for _, blocked := range c.config.BlockedCommands {
			if strings.Contains(command, blocked) {
				return fmt.Errorf("blocked pattern detected: %s", blocked)
			}
		}
		
	case "full-trust":
		// Still check for obviously dangerous commands
		for _, blocked := range c.config.BlockedCommands {
			if strings.Contains(command, blocked) {
				return fmt.Errorf("blocked pattern detected: %s", blocked)
			}
		}
	}
	
	return nil
}

func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.connected = false
	return nil
}

// ExecContext holds execution parameters
type ExecContext struct {
	Command string
	Timeout time.Duration
}

// ExecResult holds the result of command execution
type ExecResult struct {
	Command   string
	ExitCode  int
	Stdout    string
	Stderr    string
	Error     string
	StartTime time.Time
	EndTime   time.Time
}

// Helper
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
