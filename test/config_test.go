package main

import (
	"os"
	"testing"

	"claude-nvidia-proxy/internal/proxy"
)

func TestEnvOr(t *testing.T) {
	// Test with existing env var
	os.Setenv("TEST_VAR", "test_value")
	defer os.Unsetenv("TEST_VAR")

	if got := proxy.EnvOr("TEST_VAR", "default"); got != "test_value" {
		t.Errorf("EnvOr() = %v, want %v", got, "test_value")
	}

	// Test with missing env var
	if got := proxy.EnvOr("NONEXISTENT_VAR", "default"); got != "default" {
		t.Errorf("EnvOr() = %v, want %v", got, "default")
	}
}

func TestLoadConfig(t *testing.T) {
	// Create a temporary config file
	tmpFile, err := os.CreateTemp("", "config_*.json")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())

	configContent := `{
		"nvidia_url": "https://api.example.com/v1/chat/completions",
		"nvidia_key": "test_key_123"
	}`
	if _, err := tmpFile.Write([]byte(configContent)); err != nil {
		t.Fatal(err)
	}
	tmpFile.Close()

	// Set config path
	os.Setenv("CONFIG_PATH", tmpFile.Name())
	defer os.Unsetenv("CONFIG_PATH")

	cfg, err := proxy.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	if cfg.UpstreamURL != "https://api.example.com/v1/chat/completions" {
		t.Errorf("UpstreamURL = %v, want %v", cfg.UpstreamURL, "https://api.example.com/v1/chat/completions")
	}
	if cfg.ProviderAPIKey != "test_key_123" {
		t.Errorf("ProviderAPIKey = %v, want %v", cfg.ProviderAPIKey, "test_key_123")
	}
	if cfg.Addr != ":3001" {
		t.Errorf("Addr = %v, want %v", cfg.Addr, ":3001")
	}
	if cfg.ServerAPIKey != "test_server_key" {
		t.Errorf("ServerAPIKey = %v, want %v", cfg.ServerAPIKey, "test_server_key")
	}
}

func TestLoadConfigWithEnvOverrides(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "config_*.json")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())

	configContent := `{
		"nvidia_url": "https://default.example.com/v1/chat/completions",
		"nvidia_key": "default_key"
	}`
	if _, err := tmpFile.Write([]byte(configContent)); err != nil {
		t.Fatal(err)
	}
	tmpFile.Close()

	os.Setenv("CONFIG_PATH", tmpFile.Name())
	os.Setenv("UPSTREAM_URL", "https://override.example.com/v1/chat/completions")
	os.Setenv("PROVIDER_API_KEY", "override_key")
	os.Setenv("ADDR", ":8080")
	defer func() {
		os.Unsetenv("CONFIG_PATH")
		os.Unsetenv("UPSTREAM_URL")
		os.Unsetenv("PROVIDER_API_KEY")
		os.Unsetenv("ADDR")
	}()

	cfg, err := proxy.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	if cfg.UpstreamURL != "https://override.example.com/v1/chat/completions" {
		t.Errorf("UpstreamURL = %v, want %v", cfg.UpstreamURL, "https://override.example.com/v1/chat/completions")
	}
	if cfg.ProviderAPIKey != "override_key" {
		t.Errorf("ProviderAPIKey = %v, want %v", cfg.ProviderAPIKey, "override_key")
	}
	if cfg.Addr != ":8080" {
		t.Errorf("Addr = %v, want %v", cfg.Addr, ":8080")
	}
}

func TestLoadConfigMissingUpstreamURL(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "config_*.json")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())

	configContent := `{
		"nvidia_key": "test_key"
	}`
	if _, err := tmpFile.Write([]byte(configContent)); err != nil {
		t.Fatal(err)
	}
	tmpFile.Close()

	os.Setenv("CONFIG_PATH", tmpFile.Name())
	defer os.Unsetenv("CONFIG_PATH")

	_, err = proxy.LoadConfig()
	if err == nil {
		t.Error("LoadConfig() expected error for missing upstream URL, got nil")
	}
	if err != proxy.ErrMissingUpstreamURL {
		t.Errorf("LoadConfig() error = %v, want %v", err, proxy.ErrMissingUpstreamURL)
	}
}

func TestLoadConfigMissingProviderAPIKey(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "config_*.json")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())

	configContent := `{
		"nvidia_url": "https://api.example.com/v1/chat/completions"
	}`
	if _, err := tmpFile.Write([]byte(configContent)); err != nil {
		t.Fatal(err)
	}
	tmpFile.Close()

	os.Setenv("CONFIG_PATH", tmpFile.Name())
	defer os.Unsetenv("CONFIG_PATH")

	_, err = proxy.LoadConfig()
	if err == nil {
		t.Error("LoadConfig() expected error for missing provider API key, got nil")
	}
	if err != proxy.ErrMissingProviderAPIKey {
		t.Errorf("LoadConfig() error = %v, want %v", err, proxy.ErrMissingProviderAPIKey)
	}
}

func TestLoadConfigInvalidTimeout(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "config_*.json")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())

	configContent := `{
		"nvidia_url": "https://api.example.com/v1/chat/completions",
		"nvidia_key": "test_key"
	}`
	if _, err := tmpFile.Write([]byte(configContent)); err != nil {
		t.Fatal(err)
	}
	tmpFile.Close()

	os.Setenv("CONFIG_PATH", tmpFile.Name())
	os.Setenv("UPSTREAM_TIMEOUT_SECONDS", "invalid")
	defer func() {
		os.Unsetenv("CONFIG_PATH")
		os.Unsetenv("UPSTREAM_TIMEOUT_SECONDS")
	}()

	_, err = proxy.LoadConfig()
	if err == nil {
		t.Error("LoadConfig() expected error for invalid timeout, got nil")
	}
}

func TestLoadConfigNegativeTimeout(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "config_*.json")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())

	configContent := `{
		"nvidia_url": "https://api.example.com/v1/chat/completions",
		"nvidia_key": "test_key"
	}`
	if _, err := tmpFile.Write([]byte(configContent)); err != nil {
		t.Fatal(err)
	}
	tmpFile.Close()

	os.Setenv("CONFIG_PATH", tmpFile.Name())
	os.Setenv("UPSTREAM_TIMEOUT_SECONDS", "-10")
	defer func() {
		os.Unsetenv("CONFIG_PATH")
		os.Unsetenv("UPSTREAM_TIMEOUT_SECONDS")
	}()

	_, err = proxy.LoadConfig()
	if err == nil {
		t.Error("LoadConfig() expected error for negative timeout, got nil")
	}
}
