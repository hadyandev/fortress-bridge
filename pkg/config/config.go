// Configuration management for Fortress Bridge
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Server     ServerConfig
	SSH        SSHConfig
	Security   SecurityConfig
	RateLimit  RateLimitConfig
}

type ServerConfig struct {
	Port            string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
}

type SSHConfig struct {
	Host        string
	User        string
	Timeout     time.Duration
	MaxSessions int
}

type SecurityConfig struct {
	Mode             string   // full-trust, whitelist, sandbox
	APIKey           string
	AllowedCommands  []string // for whitelist mode
	BlockedCommands  []string // for full-trust/sandbox
}

type RateLimitConfig struct {
	Requests int
	Window   time.Duration
}

func Load() (*Config, error) {
	cfg := &Config{
		Server: ServerConfig{
			Port:            getEnv("BRIDGE_PORT", "8080"),
			ReadTimeout:     getDuration("BRIDGE_READ_TIMEOUT", 30*time.Second),
			WriteTimeout:    getDuration("BRIDGE_WRITE_TIMEOUT", 120*time.Second),
			ShutdownTimeout: getDuration("BRIDGE_SHUTDOWN_TIMEOUT", 30*time.Second),
		},
		SSH: SSHConfig{
			Host:        getEnv("BRIDGE_SSH_HOST", "resembool"),
			User:        getEnv("BRIDGE_SSH_USER", "hadyan"),
			Timeout:     getDuration("BRIDGE_SSH_TIMEOUT", 30*time.Second),
			MaxSessions: getInt("BRIDGE_MAX_SESSIONS", 10),
		},
		Security: SecurityConfig{
			Mode:            getEnv("BRIDGE_SECURITY_MODE", "whitelist"),
			APIKey:          getEnvRequired("BRIDGE_API_KEY"),
			AllowedCommands: getStringSlice("BRIDGE_ALLOWED_COMMANDS", "ls,pwd,whoami,cat,head,tail,ps,df,du,find,grep,sed,awk,curl,wget,git,make,docker,docker-compose,systemctl,journalctl,neofetch,htop,btm,nvim,vim,nano,which,whereis,uname,uname-a,uptime,date,cal,echo,printf"),
			BlockedCommands: getStringSlice("BRIDGE_BLOCKED_COMMANDS", "rm -rf /,dd if=/dev/zero,>:/dev/sda,mkfs,fdisk,parted,shutdown,reboot,halt,poweroff,init 0,killall -9"),
		},
		RateLimit: RateLimitConfig{
			Requests: getInt("BRIDGE_RATE_LIMIT_REQUESTS", 100),
			Window:   getDuration("BRIDGE_RATE_LIMIT_WINDOW", time.Minute),
		},
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return cfg, nil
}

func (c *Config) Validate() error {
	if c.Security.APIKey == "" {
		return fmt.Errorf("BRIDGE_API_KEY is required")
	}
	if len(c.Security.APIKey) < 32 {
		return fmt.Errorf("BRIDGE_API_KEY must be at least 32 characters")
	}
	if c.SSH.Host == "" {
		return fmt.Errorf("BRIDGE_SSH_HOST is required")
	}
	if c.SSH.User == "" {
		return fmt.Errorf("BRIDGE_SSH_USER is required")
	}
	
	validModes := map[string]bool{
		"full-trust": true,
		"whitelist":  true,
		"sandbox":    true,
	}
	if !validModes[c.Security.Mode] {
		return fmt.Errorf("invalid BRIDGE_SECURITY_MODE: %s (valid: full-trust, whitelist, sandbox)", c.Security.Mode)
	}
	
	return nil
}

// Helper functions
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvRequired(key string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return ""
}

func getDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if d, err := time.ParseDuration(value); err == nil {
			return d
		}
	}
	return defaultValue
}

func getInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if i, err := strconv.Atoi(value); err == nil {
			return i
		}
	}
	return defaultValue
}

func getStringSlice(key, defaultValue string) []string {
	if value := os.Getenv(key); value != "" {
		return strings.Split(value, ",")
	}
	return strings.Split(defaultValue, ",")
}
