package analyzer

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatCompletionRequest struct {
	Model          string          `json:"model"`
	Messages       []chatMessage   `json:"messages"`
	Temperature    float64         `json:"temperature"`
	MaxTokens      int             `json:"max_tokens,omitempty"`
	Grammar        string          `json:"grammar,omitempty"`
	ResponseFormat *responseFormat `json:"response_format,omitempty"`
}

type responseFormat struct {
	Type string `json:"type"`
}

// maxCompletionTokens caps generation; on cpu the model runs at a few
// tokens per second, an uncapped answer can run for minutes.
const maxCompletionTokens = 512

type chatCompletionResponse struct {
	Choices []struct {
		Message      chatMessage `json:"message"`
		FinishReason string      `json:"finish_reason"`
	} `json:"choices"`
}

// chatCompletion sends one system+user exchange to the local llama-server
// over the unix socket and returns the model's answer text. When grammar is
// non-empty it constrains the output (GBNF); otherwise a plain json_object
// response format is requested.
func (a *Analyzer) chatCompletion(ctx context.Context, system, user, grammar string, t *float64, tt *int) (string, error) {
	temperature := 0.0
	if t != nil {
		temperature = *t
	}
	maxTokens := maxCompletionTokens
	if tt != nil {
		maxTokens = *tt
	}

	reqBody := chatCompletionRequest{
		Model: "qwen",
		Messages: []chatMessage{
			{Role: "system", Content: system},
			{Role: "user", Content: user},
		},
		Temperature: temperature,
		MaxTokens:   maxTokens,
	}
	if grammar != "" {
		// grammar fully constrains the output to valid JSON; a grammar and
		// response_format together are redundant, so send only the grammar
		reqBody.Grammar = grammar
	} else {
		reqBody.ResponseFormat = &responseFormat{Type: "json_object"}
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("marshal chat request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://llama/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("create chat request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := a.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("request chat completion: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", fmt.Errorf("read chat response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("chat completion returned %s: %s", resp.Status, raw)
	}

	var out chatCompletionResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", fmt.Errorf("decode chat response: %w", err)
	}
	if len(out.Choices) == 0 {
		return "", fmt.Errorf("chat completion returned no choices")
	}

	answer := out.Choices[0].Message.Content
	// with thinking disabled the template still emits an empty
	// <think></think> prefix; drop it
	if strings.HasPrefix(strings.TrimSpace(answer), "<think>") {
		if i := strings.Index(answer, "</think>"); i >= 0 {
			answer = answer[i+len("</think>"):]
		}
	}

	return strings.TrimSpace(answer), nil
}
