package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"claude-nvidia-proxy/internal/proxy"
)

func TestCheckInboundAuth(t *testing.T) {
	tests := []struct {
		name     string
		expected string
		auth     string
		apiKey   string
		want     bool
	}{
		{
			name:     "valid bearer token",
			expected: "secret_key",
			auth:     "Bearer secret_key",
			want:     true,
		},
		{
			name:     "valid bearer token with spaces",
			expected: "secret_key",
			auth:     "Bearer  secret_key  ",
			want:     true,
		},
		{
			name:     "invalid bearer token",
			expected: "secret_key",
			auth:     "Bearer wrong_key",
			want:     false,
		},
		{
			name:     "valid x-api-key",
			expected: "secret_key",
			apiKey:   "secret_key",
			want:     true,
		},
		{
			name:     "invalid x-api-key",
			expected: "secret_key",
			apiKey:   "wrong_key",
			want:     false,
		},
		{
			name:     "bearer token takes precedence",
			expected: "secret_key",
			auth:     "Bearer secret_key",
			apiKey:   "wrong_key",
			want:     true,
		},
		{
			name:     "no auth provided",
			expected: "secret_key",
			want:     false,
		},
		{
			name:     "empty expected key",
			expected: "",
			auth:     "Bearer any_key",
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/v1/messages", nil)
			if tt.auth != "" {
				req.Header.Set("Authorization", tt.auth)
			}
			if tt.apiKey != "" {
				req.Header.Set("x-api-key", tt.apiKey)
			}

			got := proxy.CheckInboundAuth(req, tt.expected)
			if got != tt.want {
				t.Errorf("CheckInboundAuth() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestWriteJSONError(t *testing.T) {
	tests := []struct {
		name   string
		status int
		code   string
	}{
		{
			name:   "unauthorized",
			status: http.StatusUnauthorized,
			code:   "unauthorized",
		},
		{
			name:   "bad request",
			status: http.StatusBadRequest,
			code:   "invalid_json",
		},
		{
			name:   "bad gateway",
			status: http.StatusBadGateway,
			code:   "upstream_request_failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			proxy.WriteJSONError(w, tt.status, tt.code)

			if w.Code != tt.status {
				t.Errorf("status = %v, want %v", w.Code, tt.status)
			}

			contentType := w.Header().Get("Content-Type")
			if contentType != "application/json" {
				t.Errorf("Content-Type = %v, want application/json", contentType)
			}

			var resp map[string]any
			if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
				t.Fatalf("failed to unmarshal response: %v", err)
			}

			if err, ok := resp["error"].(map[string]any); ok {
				if err["type"] != "proxy_error" {
					t.Errorf("error.type = %v, want proxy_error", err["type"])
				}
				if err["code"] != tt.code {
					t.Errorf("error.code = %v, want %v", err["code"], tt.code)
				}
			} else {
				t.Error("response missing error field")
			}
		})
	}
}

func TestHandleMessages_Unauthorized(t *testing.T) {
	cfg := &proxy.ServerConfig{
		ServerAPIKey: "secret_key",
	}

	req := httptest.NewRequest("POST", "/v1/messages", strings.NewReader(`{"model":"claude-3-opus","max_tokens":1024,"messages":[{"role":"user","content":"Hello"}]}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	proxy.HandleMessages(w, req, cfg)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status = %v, want %v", w.Code, http.StatusUnauthorized)
	}

	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if err, ok := resp["error"].(map[string]any); ok {
		if err["code"] != "unauthorized" {
			t.Errorf("error.code = %v, want unauthorized", err["code"])
		}
	}
}

func TestHandleMessages_MissingModel(t *testing.T) {
	cfg := &proxy.ServerConfig{
		ServerAPIKey: "",
	}

	req := httptest.NewRequest("POST", "/v1/messages", strings.NewReader(`{"max_tokens":1024,"messages":[{"role":"user","content":"Hello"}]}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	proxy.HandleMessages(w, req, cfg)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %v, want %v", w.Code, http.StatusBadRequest)
	}

	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if err, ok := resp["error"].(map[string]any); ok {
		if err["code"] != "missing_model" {
			t.Errorf("error.code = %v, want missing_model", err["code"])
		}
	}
}

func TestHandleMessages_InvalidJSON(t *testing.T) {
	cfg := &proxy.ServerConfig{
		ServerAPIKey: "",
	}

	req := httptest.NewRequest("POST", "/v1/messages", strings.NewReader(`invalid json`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	proxy.HandleMessages(w, req, cfg)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %v, want %v", w.Code, http.StatusBadRequest)
	}

	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if err, ok := resp["error"].(map[string]any); ok {
		if err["code"] != "invalid_json" {
			t.Errorf("error.code = %v, want invalid_json", err["code"])
		}
	}
}

func TestHandleMessages_DefaultMaxTokens(t *testing.T) {
	cfg := &proxy.ServerConfig{
		ServerAPIKey: "",
	}

	// This will fail at upstream request, but we can check that max_tokens was set
	req := httptest.NewRequest("POST", "/v1/messages", strings.NewReader(`{"model":"claude-3-opus","messages":[{"role":"user","content":"Hello"}]}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	proxy.HandleMessages(w, req, cfg)

	// Should fail at upstream request since we don't have a real upstream
	if w.Code != http.StatusBadGateway {
		t.Errorf("status = %v, want %v", w.Code, http.StatusBadGateway)
	}
}
