package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestSaveCreatesFile verifies Save writes a JSON file at ~/.ui-audit/config
func TestSaveCreatesFile(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)

	if err := Save("sk-ant-test-key"); err != nil {
		t.Fatalf("Save: %v", err)
	}

	path := filepath.Join(tmp, ".ui-audit", "config")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if !strings.Contains(string(data), "sk-ant-test-key") {
		t.Errorf("file does not contain key; got: %s", string(data))
	}
}

// TestSavePermissions verifies saved file has 0600 permissions
func TestSavePermissions(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)

	if err := Save("sk-ant-test-key"); err != nil {
		t.Fatalf("Save: %v", err)
	}

	path := filepath.Join(tmp, ".ui-audit", "config")
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0600 {
		t.Errorf("permissions = %o, want 0600", perm)
	}
}

// TestSaveChmodOnExistingFile verifies that a second Save still yields 0600 permissions
func TestSaveChmodOnExistingFile(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)

	if err := Save("sk-ant-first-key"); err != nil {
		t.Fatalf("first Save: %v", err)
	}
	if err := Save("sk-ant-second-key"); err != nil {
		t.Fatalf("second Save: %v", err)
	}

	path := filepath.Join(tmp, ".ui-audit", "config")
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0600 {
		t.Errorf("permissions after second write = %o, want 0600", perm)
	}
}

// TestResolveAPIKeyFromFile verifies ResolveAPIKey reads from config file when env var is unset
func TestResolveAPIKeyFromFile(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("ANTHROPIC_API_KEY", "") // ensure unset

	if err := Save("sk-ant-file-key"); err != nil {
		t.Fatalf("Save: %v", err)
	}

	key, err := ResolveAPIKey()
	if err != nil {
		t.Fatalf("ResolveAPIKey: %v", err)
	}
	if key != "sk-ant-file-key" {
		t.Errorf("got %q, want sk-ant-file-key", key)
	}
}

// TestEnvVarOverride verifies ANTHROPIC_API_KEY env var takes precedence even with no config file
func TestEnvVarOverride(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "sk-env-key")

	key, err := ResolveAPIKey()
	if err != nil {
		t.Fatalf("ResolveAPIKey: %v", err)
	}
	if key != "sk-env-key" {
		t.Errorf("got %q, want sk-env-key", key)
	}
}

// TestEnvVarOverridesConfigFile verifies env var wins even when config file exists
func TestEnvVarOverridesConfigFile(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("ANTHROPIC_API_KEY", "sk-env-key")

	if err := Save("sk-ant-file-key"); err != nil {
		t.Fatalf("Save: %v", err)
	}

	key, err := ResolveAPIKey()
	if err != nil {
		t.Fatalf("ResolveAPIKey: %v", err)
	}
	if key != "sk-env-key" {
		t.Errorf("got %q, want sk-env-key", key)
	}
}

// TestNoKeyNoTTYReturnsError verifies that with no env var, no config file, and non-TTY stdin,
// ResolveAPIKey returns an error containing "ANTHROPIC_API_KEY not set"
func TestNoKeyNoTTYReturnsError(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("ANTHROPIC_API_KEY", "")

	// stdin is not a TTY in test environment, so this should return an error
	_, err := ResolveAPIKey()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "ANTHROPIC_API_KEY not set") {
		t.Errorf("error %q does not contain 'ANTHROPIC_API_KEY not set'", err.Error())
	}
}

// TestMaskKeyShort verifies MaskKey returns "****" for keys too short to show tail
func TestMaskKeyShort(t *testing.T) {
	got := MaskKey("abc")
	if got != "****" {
		t.Errorf("MaskKey(%q) = %q, want ****", "abc", got)
	}
}

// TestMaskKeyNormal verifies MaskKey returns "****...XXXX" pattern for normal keys
func TestMaskKeyNormal(t *testing.T) {
	got := MaskKey("sk-ant-api03-abcdef")
	if got != "****...cdef" {
		t.Errorf("MaskKey(%q) = %q, want ****...cdef", "sk-ant-api03-abcdef", got)
	}
}

// TestMaskKeyEmpty verifies MaskKey returns "(not set)" for empty key
func TestMaskKeyEmpty(t *testing.T) {
	got := MaskKey("")
	if got != "(not set)" {
		t.Errorf("MaskKey(%q) = %q, want (not set)", "", got)
	}
}
