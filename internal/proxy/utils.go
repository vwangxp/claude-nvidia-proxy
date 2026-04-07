package proxy

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"claude-nvidia-proxy/pkg/types"
)

func logForwardedRequest(reqID string, cfg *ServerConfig, anthropicReq types.AnthropicMessageRequest, openaiReq types.OpenAIChatCompletionRequest) {
	inSummary := map[string]any{
		"model":     anthropicReq.Model,
		"max_tokens": anthropicReq.MaxTokens,
		"stream":    anthropicReq.Stream,
		"messages":  len(anthropicReq.Messages),
		"tools":     len(anthropicReq.Tools),
	}
	log.Printf("[%s] inbound summary=%s", reqID, MustJSONTrunc(inSummary, cfg.LogBodyMax))

	out := SanitizeOpenAIRequest(openaiReq)
	log.Printf("[%s] forward url=%s", reqID, cfg.UpstreamURL)
	log.Printf("[%s] forward headers=%s", reqID, MustJSONTrunc(map[string]any{
		"Content-Type": "application/json",
		"Authorization": "Bearer <<redredacted>",
	}, cfg.LogBodyMax))
	log.Printf("[%s] forward body=%s", reqID, MustJSONTrunc(out, cfg.LogBodyMax))
}

func logForwardedUpstreamBody(reqID string, cfg *ServerConfig, body []byte) {
	if cfg.LogBodyMax == 0 {
		return
	}
	s := string(body)
	if len([]rune(s)) > cfg.LogBodyMax {
		s = string([]rune(s)[:cfg.LogBodyMax]) + "...(truncated)"
	}
	log.Printf("[%s] upstream body=%s", reqID, s)
}

func MustJSONTrunc(v any, maxChars int) string {
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprintf(`{"_error":"json_marshal_failed","detail":%q}`, err.Error())
	}
	s := string(b)
	if maxChars == 0 {
		return "(disabled)"
	}
	if len([]rune(s)) > maxChars {
		return string([]rune(s)[:maxChars]) + "...(truncated)"
	}
	return s
}

func TakeFirstRunes(s string, max int) string {
	if max <= 0 || s == "" {
		return ""
	}
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max])
}

func SanitizeOpenAIRequest(req types.OpenAIChatCompletionRequest) types.OpenAIChatCompletionRequest {
	out := req
	out.Messages = SanitizeOpenAIMessages(req.Messages)
	out.Tools = SanitizeAnySlice(req.Tools)
	return out
}

func SanitizeOpenAIMessages(msgs []any) []any {
	if len(msgs) == 0 {
		return nil
	}
	out := make([]any, 0, len(msgs))
	for _, m := range msgs {
		mm, ok := m.(map[string]any)
		if !ok {
			out = append(out, m)
			continue
		}
		cp := map[string]any{}
		for k, v := range mm {
			cp[k] = v
		}
		if content, ok := cp["content"]; ok {
			cp["content"] = SanitizeMessageContent(content)
		}
		if tc, ok := cp["tool_calls"]; ok {
			cp["tool_calls"] = SanitizeAny(tc)
		}
		out = append(out, cp)
	}
	return out
}

func SanitizeMessageContent(content any) any {
	switch v := content.(type) {
	case string:
		return v
	case []any:
		parts := make([]any, 0, len(v))
		for _, p := range v {
			pm, ok := p.(map[string]any)
			if !ok {
				parts = append(parts, p)
				continue
			}
			cp := map[string]any{}
			for k, vv := range pm {
				cp[k] = vv
			}
			if cp["type"] == "image_url" {
				if iu, ok := cp["image_url"].(map[string]any); ok {
					if url, ok := iu["url"].(string); ok && strings.HasPrefix(url, "data:") {
						iu2 := map[string]any{}
						for k, vv := range iu {
							iu2[k] = vv
						}
						iu2["url"] = "data:<<redredacted>"
						cp["image_url"] = iu2
					}
				}
			}
			parts = append(parts, cp)
		}
		return parts
	default:
		return SanitizeAny(v)
	}
}

func SanitizeAnySlice(v []any) []any {
	if len(v) == 0 {
		return nil
	}
	out := make([]any, 0, len(v))
	for _, it := range v {
		out = append(out, SanitizeAny(it))
	}
	return out
}

func SanitizeAny(v any) any {
	switch t := v.(type) {
	case map[string]any:
		cp := map[string]any{}
		for k, vv := range t {
			cp[k] = SanitizeAny(vv)
		}
		return cp
	case []any:
		return SanitizeAnySlice(t)
	case string:
		return t
	default:
		return v
	}
}
