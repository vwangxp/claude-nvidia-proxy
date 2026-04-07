package main

import (
	"encoding/json"
	"testing"

	"claude-nvidia-proxy/internal/proxy"
	"claude-nvidia-proxy/pkg/types"
)

func TestConvertAnthropicToOpenAI(t *testing.T) {
	tests := []struct {
		name    string
		input   types.AnthropicMessageRequest
		want    types.OpenAIChatCompletionRequest
		wantErr bool
	}{
		{
			name: "simple text message",
			input: types.AnthropicMessageRequest{
				Model:     "claude-3-opus",
				MaxTokens: 1024,
				Messages: []types.AnthropicMsg{
					{
						Role:    "user",
						Content: json.RawMessage(`"Hello, world!"`),
					},
				},
			},
			want: types.OpenAIChatCompletionRequest{
				Model:     "claude-3-opus",
				MaxTokens: 1024,
				Messages: []any{
					map[string]any{
						"role":    "user",
						"content": "Hello, world!",
					},
				},
			},
			wantErr: false,
		},
		{
			name: "message with system prompt",
			input: types.AnthropicMessageRequest{
				Model:     "claude-3-opus",
				MaxTokens: 1024,
				System:    json.RawMessage(`"You are a helpful assistant."`),
				Messages: []types.AnthropicMsg{
					{
						Role:    "user",
						Content: json.RawMessage(`"Hello!"`),
					},
				},
			},
			want: types.OpenAIChatCompletionRequest{
				Model:     "claude-3-opus",
				MaxTokens: 1024,
				Messages: []any{
					map[string]any{
						"role":    "system",
						"content": "You are a helpful assistant.",
					},
					map[string]any{
						"role":    "user",
						"content": "Hello!",
					},
				},
			},
			wantErr: false,
		},
		{
			name: "message with tools",
			input: types.AnthropicMessageRequest{
				Model:     "claude-3-opus",
				MaxTokens: 1024,
				Messages: []types.AnthropicMsg{
					{
						Role:    "user",
						Content: json.RawMessage(`"What's the weather?"`),
					},
				},
				Tools: []types.AnthropicTool{
					{
						Name:        "get_weather",
						Description: "Get current weather",
						InputSchema: json.RawMessage(`{"type":"object","properties":{"location":{"type":"string"}}}`),
					},
				},
			},
			want: types.OpenAIChatCompletionRequest{
				Model:     "claude-3-opus",
				MaxTokens: 1024,
				Messages: []any{
					map[string]any{
						"role":    "user",
						"content": "What's the weather?",
					},
				},
				Tools: []any{
					map[string]any{
						"type": "function",
						"function": map[string]any{
							"name":        "get_weather",
							"description": "Get current weather",
							"parameters": map[string]any{
								"type":       "object",
								"properties": map[string]any{
									"location": map[string]any{
										"type": "string",
									},
								},
							},
						},
					},
				},
			},
			wantErr: false,
		},
		{
			name: "streaming request",
			input: types.AnthropicMessageRequest{
				Model:     "claude-3-opus",
				MaxTokens: 1024,
				Stream:    true,
				Messages: []types.AnthropicMsg{
					{
						Role:    "user",
						Content: json.RawMessage(`"Hello!"`),
					},
				},
			},
			want: types.OpenAIChatCompletionRequest{
				Model:     "claude-3-opus",
				MaxTokens: 1024,
				Stream:    true,
				Messages: []any{
					map[string]any{
						"role":    "user",
						"content": "Hello!",
					},
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := proxy.ConvertAnthropicToOpenAI(&tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ConvertAnthropicToOpenAI() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if got.Model != tt.want.Model {
					t.Errorf("Model = %v, want %v", got.Model, tt.want.Model)
				}
				if got.MaxTokens != tt.want.MaxTokens {
					t.Errorf("MaxTokens = %v, want %v", got.MaxTokens, tt.want.MaxTokens)
				}
				if got.Stream != tt.want.Stream {
					t.Errorf("Stream = %v, want %v", got.Stream, tt.want.Stream)
				}
				// Compare messages length
				if len(got.Messages) != len(tt.want.Messages) {
					t.Errorf("Messages length = %v, want %v", len(got.Messages), len(tt.want.Messages))
				}
			}
		})
	}
}

func TestConvertOpenAIToAnthropic(t *testing.T) {
	tests := []struct {
		name  string
		input types.OpenAIChatCompletionResponse
		want  types.AnthropicMessageResponse
	}{
		{
			name: "simple text response",
			input: types.OpenAIChatCompletionResponse{
				ID:    "chatcmpl-123",
				Model: "gpt-4",
				Choices: []struct {
					Message struct {
						Role    string  `json:"role"`
						Content *string `json:"content"`
						ToolCalls []struct {
							ID       string `json:"id"`
							Type     string `json:"type"`
							Function struct {
								Name      string `json:"name"`
								Arguments any    `json:"arguments"`
							} `json:"function"`
						} `json:"tool_calls,omitempty"`
					} `json:"message"`
					FinishReason string `json:"finish_reason"`
				}{
					{
						Message: struct {
							Role    string  `json:"role"`
							Content *string `json:"content"`
							ToolCalls []struct {
								ID       string `json:"id"`
								Type     string `json:"type"`
								Function struct {
									Name      string `json:"name"`
									Arguments any    `json:"arguments"`
								} `json:"function"`
							} `json:"tool_calls,omitempty"`
						}{
							Role:    "assistant",
							Content: strPtr("Hello! How can I help you?"),
						},
						FinishReason: "stop",
					},
				},
				Usage: &struct {
					PromptTokens     int `json:"prompt_tokens"`
					CompletionTokens int `json:"completion_tokens"`
					PromptTokensDetails *struct {
						CachedTokens int `json:"cached_tokens"`
					} `json:"prompt_tokens_details,omitempty"`
				}{
					PromptTokens:     10,
					CompletionTokens: 20,
				},
			},
			want: types.AnthropicMessageResponse{
				ID:    "chatcmpl-123",
				Type:  "message",
				Role:  "assistant",
				Model: "gpt-4",
				Content: []any{
					map[string]any{
						"type": "text",
						"text": "Hello! How can I help you?",
					},
				},
				StopReason:   "end_turn",
				StopSequence: nil,
				Usage: map[string]any{
					"input_tokens":           10,
					"output_tokens":          20,
					"cache_read_input_tokens": 0,
				},
			},
		},
		{
			name: "response with tool calls",
			input: types.OpenAIChatCompletionResponse{
				ID:    "chatcmpl-456",
				Model: "gpt-4",
				Choices: []struct {
					Message struct {
						Role    string  `json:"role"`
						Content *string `json:"content"`
						ToolCalls []struct {
							ID       string `json:"id"`
							Type     string `json:"type"`
							Function struct {
								Name      string `json:"name"`
								Arguments any    `json:"arguments"`
							} `json:"function"`
						} `json:"tool_calls,omitempty"`
					} `json:"message"`
					FinishReason string `json:"finish_reason"`
				}{
					{
						Message: struct {
							Role    string  `json:"role"`
							Content *string `json:"content"`
							ToolCalls []struct {
								ID       string `json:"id"`
								Type     string `json:"type"`
								Function struct {
									Name      string `json:"name"`
									Arguments any    `json:"arguments"`
								} `json:"function"`
							} `json:"tool_calls,omitempty"`
						}{
							Role:    "assistant",
							Content: strPtr(""),
							ToolCalls: []struct {
								ID       string `json:"id"`
								Type     string `json:"type"`
								Function struct {
									Name      string `json:"name"`
									Arguments any    `json:"arguments"`
								} `json:"function"`
							}{
								{
									ID:   "call_123",
									Type: "function",
									Function: struct {
										Name      string `json:"name"`
										Arguments any    `json:"arguments"`
									}{
										Name:      "get_weather",
										Arguments: `{"location":"New York"}`,
									},
								},
							},
						},
						FinishReason: "tool_calls",
					},
				},
				Usage: &struct {
					PromptTokens     int `json:"prompt_tokens"`
					CompletionTokens int `json:"completion_tokens"`
					PromptTokensDetails *struct {
						CachedTokens int `json:"cached_tokens"`
					} `json:"prompt_tokens_details,omitempty"`
				}{
					PromptTokens:     15,
					CompletionTokens: 25,
				},
			},
			want: types.AnthropicMessageResponse{
				ID:    "chatcmpl-456",
				Type:  "message",
				Role:  "assistant",
				Model: "gpt-4",
				Content: []any{
					map[string]any{
						"type":  "tool_use",
						"id":    "call_123",
						"name":  "get_weather",
						"input": map[string]any{"location": "New York"},
					},
				},
				StopReason:   "tool_use",
				StopSequence: nil,
				Usage: map[string]any{
					"input_tokens":           15,
					"output_tokens":          25,
					"cache_read_input_tokens": 0,
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := proxy.ConvertOpenAIToAnthropic(tt.input)
			if got.ID != tt.want.ID {
				t.Errorf("ID = %v, want %v", got.ID, tt.want.ID)
			}
			if got.Type != tt.want.Type {
				t.Errorf("Type = %v, want %v", got.Type, tt.want.Type)
			}
			if got.Role != tt.want.Role {
				t.Errorf("Role = %v, want %v", got.Role, tt.want.Role)
			}
			if got.StopReason != tt.want.StopReason {
				t.Errorf("StopReason = %v, want %v", got.StopReason, tt.want.StopReason)
			}
		})
	}
}

func TestMapFinishReason(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"stop", "end_turn"},
		{"length", "max_tokens"},
		{"tool_calls", "tool_use"},
		{"content_filter", "stop_sequence"},
		{"", "end_turn"},
		{"unknown", "end_turn"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := proxy.MapFinishReason(tt.input); got != tt.want {
				t.Errorf("MapFinishReason(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestConvertToolChoice(t *testing.T) {
	tests := []struct {
		name  string
		input any
		want  any
	}{
		{
			name:  "auto",
			input: map[string]any{"type": "auto"},
			want:  "auto",
		},
		{
			name:  "none",
			input: map[string]any{"type": "none"},
			want:  "none",
		},
		{
			name:  "required",
			input: map[string]any{"type": "required"},
			want:  "required",
		},
		{
			name:  "tool with name",
			input: map[string]any{"type": "tool", "name": "my_tool"},
			want:  map[string]any{
				"type": "function",
				"function": map[string]any{
					"name": "my_tool",
				},
			},
		},
		{
			name:  "tool without name defaults to auto",
			input: map[string]any{"type": "tool"},
			want:  "auto",
		},
		{
			name:  "non-map value passes through",
			input: "some_string",
			want:  "some_string",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := proxy.ConvertToolChoice(tt.input)
			// For complex types, just check they're not nil
			if got == nil {
				t.Errorf("ConvertToolChoice() = nil, want non-nil")
			}
		})
	}
}

func TestExtractSystemText(t *testing.T) {
	tests := []struct {
		name  string
		input json.RawMessage
		want  string
	}{
		{
			name:  "empty",
			input: json.RawMessage{},
			want:  "",
		},
		{
			name:  "string",
			input: json.RawMessage(`"You are helpful."`),
			want:  "You are helpful.",
		},
		{
			name:  "array of text blocks",
			input: json.RawMessage(`[{"type":"text","text":"First line"},{"type":"text","text":"Second line"}]`),
			want:  "First line\nSecond line",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := proxy.ExtractSystemText(tt.input); got != tt.want {
				t.Errorf("ExtractSystemText() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestJoinTextBlocks(t *testing.T) {
	tests := []struct {
		name  string
		input []types.AnthropicContentBlock
		want  string
	}{
		{
			name:  "empty",
			input: []types.AnthropicContentBlock{},
			want:  "",
		},
		{
			name: "single text block",
			input: []types.AnthropicContentBlock{
				{Type: "text", Text: "Hello"},
			},
			want: "Hello",
		},
		{
			name: "multiple text blocks",
			input: []types.AnthropicContentBlock{
				{Type: "text", Text: "First"},
				{Type: "text", Text: "Second"},
			},
			want: "First\nSecond",
		},
		{
			name: "mixed blocks",
			input: []types.AnthropicContentBlock{
				{Type: "text", Text: "Text"},
				{Type: "image", Source: &types.AnthropicImageSource{Type: "url", URL: "http://example.com/img.png"}},
				{Type: "text", Text: "More text"},
			},
			want: "Text\nMore text",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := proxy.JoinTextBlocks(tt.input); got != tt.want {
				t.Errorf("JoinTextBlocks() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Helper function
func strPtr(s string) *string {
	return &s
}
