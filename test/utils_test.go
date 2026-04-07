package main

import (
	"testing"

	"claude-nvidia-proxy/internal/proxy"
	"claude-nvidia-proxy/pkg/types"
)

func TestTakeFirstRunes(t *testing.T) {
	tests := []struct {
		name string
		s    string
		max  int
		want string
	}{
		{
			name: "empty string",
			s:    "",
			max:  10,
			want: "",
		},
		{
			name: "max <= 0",
			s:    "hello",
			max:  0,
			want: "",
		},
		{
			name: "string shorter than max",
			s:    "hello",
			max:  10,
			want: "hello",
		},
		{
			name: "string longer than max",
			s:    "hello world",
			max:  5,
			want: "hello",
		},
		{
			name: "exact length",
			s:    "hello",
			max:  5,
			want: "hello",
		},
		{
			name: "unicode characters",
			s:    "你好世界",
			max:  2,
			want: "你好",
		},
		{
			name: "mixed unicode and ascii",
			s:    "h你好",
			max:  2,
			want: "h你",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := proxy.TakeFirstRunes(tt.s, tt.max); got != tt.want {
				t.Errorf("TakeFirstRunes() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSanitizeAny(t *testing.T) {
	tests := []struct {
		name string
		input any
	}{
		{
			name:  "string",
			input: "test string",
		},
		{
			name:  "number",
			input: 42,
		},
		{
			name:  "nil",
			input: nil,
		},
		{
			name:  "map",
			input: map[string]any{"key": "value"},
		},
		{
			name:  "slice",
			input: []any{"a", "b", "c"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := proxy.SanitizeAny(tt.input)
			if got == nil && tt.input != nil {
				t.Errorf("SanitizeAny() = nil, want non-nil")
			}
		})
	}
}

func TestSanitizeAnySlice(t *testing.T) {
	tests := []struct {
		name  string
		input []any
		want  bool // true if should return nil
	}{
		{
			name:  "empty slice",
			input: []any{},
			want:  true,
		},
		{
			name:  "nil slice",
			input: nil,
			want:  true,
		},
		{
			name:  "non-empty slice",
			input: []any{"a", "b"},
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := proxy.SanitizeAnySlice(tt.input)
			if (got == nil) != tt.want {
				t.Errorf("SanitizeAnySlice() = %v, want nil=%v", got, tt.want)
			}
		})
	}
}

func TestSanitizeMessageContent(t *testing.T) {
	tests := []struct {
		name  string
		input any
	}{
		{
			name:  "string content",
			input: "Hello, world!",
		},
		{
			name:  "array content",
			input: []any{
				map[string]any{"type": "text", "text": "Hello"},
				map[string]any{"type": "image_url", "image_url": map[string]any{"url": "http://example.com/img.png"}},
			},
		},
		{
			name:  "array with base64 image",
			input: []any{
				map[string]any{
					"type": "image_url",
					"image_url": map[string]any{
						"url": "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==",
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := proxy.SanitizeMessageContent(tt.input)
			if got == nil {
				t.Errorf("SanitizeMessageContent() = nil, want non-nil")
			}
		})
	}
}

func TestSanitizeOpenAIMessages(t *testing.T) {
	tests := []struct {
		name  string
		input []any
		want  bool // true if should return nil
	}{
		{
			name:  "empty messages",
			input: []any{},
			want:  true,
		},
		{
			name:  "nil messages",
			input: nil,
			want:  true,
		},
		{
			name: "simple message",
			input: []any{
				map[string]any{
					"role":    "user",
					"content": "Hello",
				},
			},
			want: false,
		},
		{
			name: "message with tool calls",
			input: []any{
				map[string]any{
					"role":        "assistant",
					"content":     "",
					"tool_calls":  []any{},
				},
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := proxy.SanitizeOpenAIMessages(tt.input)
			if (got == nil) != tt.want {
				t.Errorf("SanitizeOpenAIMessages() = %v, want nil=%v", got, tt.want)
			}
		})
	}
}

func TestSanitizeOpenAIRequest(t *testing.T) {
	req := types.OpenAIChatCompletionRequest{
		Model: "gpt-4",
		Messages: []any{
			map[string]any{
				"role":    "user",
				"content": "Hello",
			},
		},
		Tools: []any{
			map[string]any{
				"type": "function",
				"function": map[string]any{
					"name": "test",
				},
			},
		},
	}

	got := proxy.SanitizeOpenAIRequest(req)
	if got.Model != req.Model {
		t.Errorf("Model = %v, want %v", got.Model, req.Model)
	}
}

func TestMustJSONTrunc(t *testing.T) {
	tests := []struct {
		name     string
		input    any
		maxChars int
		want     string
	}{
		{
			name:     "disabled (max 0)",
			input:    map[string]any{"key": "value"},
			maxChars: 0,
			want:     "(disabled)",
		},
		{
			name:     "short string",
			input:    "hello",
			maxChars: 10,
			want:     `"hello"`,
		},
		{
			name:     "long string truncated",
			input:    "hello world",
			maxChars: 10,
		want:     `"hello wor...(truncated)`,
		},
		{
			name:     "map",
			input:    map[string]any{"key": "value"},
			maxChars: 100,
			want:     `{"key":"value"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := proxy.MustJSONTrunc(tt.input, tt.maxChars)
			if got != tt.want {
				t.Errorf("MustJSONTrunc() = %v, want %v", got, tt.want)
			}
		})
	}
}
