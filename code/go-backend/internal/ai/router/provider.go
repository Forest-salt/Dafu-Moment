// Package router adapts provider protocols without exposing upstream diagnostics.
package router

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

func str(v interface{}) string { s, _ := v.(string); return s }

type Config struct {
	Provider string
	Protocol string
	BaseURL  string
	APIKey   string
	Model    string
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func Call(ctx context.Context, timeout time.Duration, cfg Config, messages []Message) (string, error) {
	base := strings.TrimRight(cfg.BaseURL, "/")
	isAnthropic := cfg.Protocol == "anthropic"
	url := base + "/chat/completions"
	if isAnthropic {
		url = base + "/messages"
	}
	var system *Message
	convo := make([]Message, 0, len(messages))
	for _, m := range messages {
		if m.Role == "system" && system == nil {
			mm := m
			system = &mm
			continue
		}
		convo = append(convo, m)
	}
	var body interface{}
	headers := map[string]string{"Content-Type": "application/json"}
	if isAnthropic {
		headers["x-api-key"] = cfg.APIKey
		headers["anthropic-version"] = "2023-06-01"
		payload := map[string]interface{}{
			"model": cfg.Model, "messages": convo, "temperature": 0.7, "max_tokens": 600,
		}
		if system != nil {
			payload["system"] = system.Content
		}
		body = payload
	} else {
		headers["Authorization"] = "Bearer " + cfg.APIKey
		body = map[string]interface{}{
			"model": cfg.Model, "messages": messages, "temperature": 0.7, "max_tokens": 600,
		}
	}
	// Only ranking requests may expose a constrained selection tool.
	useTool := len(messages) > 0 && messages[0].Role == "system" && strings.HasPrefix(messages[0].Content, "[rank-v2]")
	if useTool {
		schema := map[string]any{"type": "object", "properties": map[string]any{"picks": map[string]any{"type": "array", "items": map[string]any{"type": "integer", "minimum": 1}, "minItems": 1, "maxItems": 3, "uniqueItems": true}}, "required": []string{"picks"}, "additionalProperties": false}
		p := body.(map[string]interface{})
		if isAnthropic {
			p["tools"] = []any{map[string]any{"name": "select_candidates", "description": "选择检索结果序号", "input_schema": schema}}
			p["tool_choice"] = map[string]any{"type": "tool", "name": "select_candidates"}
		} else {
			p["tools"] = []any{map[string]any{"type": "function", "function": map[string]any{"name": "select_candidates", "description": "选择检索结果序号", "parameters": schema}}}
			p["tool_choice"] = map[string]any{"type": "function", "function": map[string]any{"name": "select_candidates"}}
		}
	}
	buf, _ := json.Marshal(body)
	client := &http.Client{Timeout: timeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(buf))
	if err != nil {
		return "", fmt.Errorf("接口地址无效")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if e, ok := err.(interface{ Timeout() bool }); ok && e.Timeout() {
			return "", context.DeadlineExceeded
		}
		return "", fmt.Errorf("fetch failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if useTool && (resp.StatusCode == 400 || resp.StatusCode == 422) {
			legacy := append([]Message(nil), messages...)
			legacy[0].Content = strings.TrimPrefix(legacy[0].Content, "[rank-v2]")
			return Call(ctx, timeout, cfg, legacy)
		}
		return "", Status(resp.StatusCode)
	}
	const maxBody = 1 << 20
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil || len(respBody) > maxBody {
		return "", fmt.Errorf("模型响应读取失败或过大")
	}
	var data map[string]interface{}
	if err := json.Unmarshal(respBody, &data); err != nil {
		return "", fmt.Errorf("模型响应格式无效")
	}
	if useTool {
		if isAnthropic {
			blocks, _ := data["content"].([]any)
			for _, b := range blocks {
				block, _ := b.(map[string]any)
				if block["type"] == "tool_use" && block["name"] == "select_candidates" {
					raw, _ := json.Marshal(block["input"])
					return string(raw), nil
				}
			}
		} else if choices, _ := data["choices"].([]any); len(choices) > 0 {
			choice, _ := choices[0].(map[string]any)
			msg, _ := choice["message"].(map[string]any)
			if calls, _ := msg["tool_calls"].([]any); len(calls) == 1 {
				call, _ := calls[0].(map[string]any)
				fn, _ := call["function"].(map[string]any)
				if fn["name"] == "select_candidates" {
					return str(fn["arguments"]), nil
				}
			}
		}
	}
	text := ""
	if isAnthropic {
		blocks, _ := data["content"].([]interface{})
		var chosen map[string]interface{}
		for _, b := range blocks {
			if m, ok := b.(map[string]interface{}); ok && m["type"] == "text" && str(m["text"]) != "" {
				chosen = m
				break
			}
		}
		if chosen == nil && len(blocks) > 0 {
			chosen, _ = blocks[0].(map[string]interface{})
		}
		if chosen != nil {
			text = strings.TrimSpace(str(chosen["text"]))
		}
	} else {
		if choices, ok := data["choices"].([]interface{}); ok && len(choices) > 0 {
			if c0, ok := choices[0].(map[string]interface{}); ok {
				if msg, ok := c0["message"].(map[string]interface{}); ok {
					text = strings.TrimSpace(str(msg["content"]))
				}
			}
		}
	}
	if text == "" {
		return "", fmt.Errorf("LLM 返回为空")
	}
	return text, nil
}
