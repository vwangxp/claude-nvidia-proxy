package proxy

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

var (
	ErrMissingUpstreamURL    = errors.New("missing nvidia_url in config.json (or UPSTREAM_URL)")
	ErrMissingProviderAPIKey = errors.New("missing nvidia_key in config.json (or PROVIDER_API_KEY)")
	ErrStreamingNotSupported = errors.New("http.Flusher not supported")
)

func ErrInvalidUpstreamTimeout(raw string) error {
	return fmt.Errorf("invalid UPSTREAM_TIMEOUT_SECONDS: %q", raw)
}

func ErrInvalidLogBodyMax(raw string) error {
	return fmt.Errorf("invalid LOG_BODY_MAX_CHARS: %q", raw)
}

func ErrInvalidLogStreamPreviewMax(raw string) error {
	return fmt.Errorf("invalid LOG_STREAM_TEXT_PREVIEW_CHARS: %q", raw)
}

func ErrReadConfig(path string, err error) error {
	return fmt.Errorf("read %s: %w", path, err)
}

func ErrParseConfig(path string, err error) error {
	return fmt.Errorf("parse %s: %w", path, err)
}

func ErrInvalidMessageContent(role string) error {
	return fmt.Errorf("invalid message content for role %q", role)
}

type fileConfig struct {
	NvidiaURL     string `json:"nvidia_url"`
	NvidiaKey     string `json:"nvidia_key"`
	ServerAPIKey  string `json:"server_api_key"`
}

type ServerConfig struct {
	Addr               string
	UpstreamURL        string
	ProviderAPIKey     string
	ServerAPIKey       string
	Timeout            time.Duration
	LogBodyMax         int
	LogStreamPreviewMax int
}

func LoadConfig() (*ServerConfig, error) {
	fc, err := loadFileConfig(strings.TrimSpace(EnvOr("CONFIG_PATH", "config.json")))
	if err != nil {
		return nil, err
	}

	addr := strings.TrimSpace(EnvOr("ADDR", ":3001"))
	upstreamURL := strings.TrimSpace(EnvOr("UPSTREAM_URL", fc.NvidiaURL))
	providerAPIKey := strings.TrimSpace(EnvOr("PROVIDER_API_KEY", fc.NvidiaKey))
	serverAPIKey := strings.TrimSpace(EnvOr("SERVER_API_KEY", fc.ServerAPIKey))
	if serverAPIKey == "" {
		serverAPIKey = "local"
	}

	timeout := 5 * time.Minute
	if raw := strings.TrimSpace(EnvOr("UPSTREAM_TIMEOUT_SECONDS", "")); raw != "" {
		seconds, err := strconv.Atoi(raw)
		if err != nil || seconds <= 0 {
			return nil, ErrInvalidUpstreamTimeout(raw)
		}
		timeout = time.Duration(seconds) * time.Second
	}

	logBodyMax := 4096
	if raw := strings.TrimSpace(EnvOr("LOG_BODY_MAX_CHARS", "")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n <  0 {
			return nil, ErrInvalidLogBodyMax(raw)
		}
		logBodyMax = n
	}

	logStreamPreviewMax := 256
	if raw := strings.TrimSpace(EnvOr("LOG_STREAM_TEXT_PREVIEW_CHARS", "")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n <  0 {
			return nil, ErrInvalidLogStreamPreviewMax(raw)
		}
		logStreamPreviewMax = n
	}

	if upstreamURL == "" {
		return nil, ErrMissingUpstreamURL
	}
	if providerAPIKey == "" {
		return nil, ErrMissingProviderAPIKey
	}
	return &ServerConfig{
		Addr:               addr,
		UpstreamURL:        upstreamURL,
		ProviderAPIKey:     providerAPIKey,
		ServerAPIKey:       serverAPIKey,
		Timeout:            timeout,
		LogBodyMax:         logBodyMax,
		LogStreamPreviewMax: logStreamPreviewMax,
	}, nil
}

func loadFileConfig(path string) (*fileConfig, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, ErrReadConfig(path, err)
	}
	var fc fileConfig
	if err := json.Unmarshal(b, &fc); err != nil {
		return nil, ErrParseConfig(path, err)
	}
	return &fc, nil
}

func EnvOr(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}
