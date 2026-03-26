// Package config manages the ui-audit CLI configuration file (~/.ui-audit/config)
// and provides API key resolution with env var override support.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/term"
)

const configDir = ".ui-audit"
const configFile = "config"

// Config represents the ui-audit configuration file structure.
type Config struct {
	APIKey string `json:"api_key"`
}

// ResolveAPIKey returns the Anthropic API key from env var or config file.
// Priority: ANTHROPIC_API_KEY env var > config file > interactive prompt (TTY only).
// Returns error if no key is available and stdin is not a terminal.
func ResolveAPIKey() (string, error) {
	// CLI-03: env var always wins
	if key := os.Getenv("ANTHROPIC_API_KEY"); key != "" {
		return key, nil
	}

	// Try config file
	cfg, err := load()
	if err == nil && cfg.APIKey != "" {
		return cfg.APIKey, nil
	}

	// CLI-02: interactive prompt only when stdin is a terminal
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return "", fmt.Errorf("ANTHROPIC_API_KEY not set and no config file found; set the env var or run ui-audit config set")
	}

	fmt.Print("Enter Anthropic API key: ")
	raw, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return "", fmt.Errorf("reading API key: %w", err)
	}
	key := string(raw)
	if err := Save(key); err != nil {
		return "", fmt.Errorf("saving API key: %w", err)
	}
	return key, nil
}

// Save writes the API key to ~/.ui-audit/config with 0600 permissions.
// It explicitly calls os.Chmod after writing to enforce permissions even on existing files.
func Save(apiKey string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("getting home directory: %w", err)
	}
	dir := filepath.Join(home, configDir)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("creating config directory: %w", err)
	}
	cfg := Config{APIKey: apiKey}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling config: %w", err)
	}
	path := filepath.Join(dir, configFile)
	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("writing config file: %w", err)
	}
	// Explicitly enforce 0600 permissions even if file already existed (Pitfall 4)
	if err := os.Chmod(path, 0600); err != nil {
		return fmt.Errorf("setting config file permissions: %w", err)
	}
	return nil
}

// load reads and parses the config file from ~/.ui-audit/config.
func load() (Config, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Config{}, fmt.Errorf("getting home directory: %w", err)
	}
	path := filepath.Join(home, configDir, configFile)
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parsing config file: %w", err)
	}
	return cfg, nil
}

// MaskKey formats an API key for display, masking most characters.
// Returns "(not set)" for empty keys, "****" for keys too short to show tail,
// and "****...XXXX" showing the last 4 characters for normal keys.
func MaskKey(key string) string {
	if key == "" {
		return "(not set)"
	}
	if len(key) < 5 {
		return "****"
	}
	return "****..." + key[len(key)-4:]
}
