package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type ModelRequest struct {
	Mode          Mode
	SystemPrompt  string
	UserPrompt    string
	MemoryContext string
}

type ModelBackend interface {
	Generate(ctx context.Context, req ModelRequest) (string, error)
	Name() string
}

type OllamaBackend struct {
	Host       string
	Model      string
	HTTPClient *http.Client
}

type ollamaGenerateRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

type ollamaGenerateResponse struct {
	Response string `json:"response"`
	Done     bool   `json:"done"`
	Error    string `json:"error,omitempty"`
}

func newLocalBackendFromEnv() ModelBackend {
	backend := strings.ToLower(strings.TrimSpace(os.Getenv("ASSISTANT_LOCAL_BACKEND")))
	if backend == "" {
		backend = "ollama"
	}

	if backend == "mock" {
		return MockBackend{}
	}

	host := strings.TrimRight(strings.TrimSpace(os.Getenv("OLLAMA_HOST")), "/")
	if host == "" {
		host = "http://127.0.0.1:11434"
	}

	model := strings.TrimSpace(os.Getenv("OLLAMA_MODEL"))
	if model == "" {
		model = "llama3.1:8b"
	}

	return OllamaBackend{
		Host:  host,
		Model: model,
		HTTPClient: &http.Client{
			Timeout: 5 * time.Minute,
		},
	}
}

func (b OllamaBackend) Name() string {
	return fmt.Sprintf("ollama model=%s host=%s", b.Model, b.Host)
}

func (b OllamaBackend) Generate(ctx context.Context, req ModelRequest) (string, error) {
	if b.HTTPClient == nil {
		b.HTTPClient = &http.Client{Timeout: 5 * time.Minute}
	}

	prompt := renderPrompt(req)
	payload := ollamaGenerateRequest{
		Model:  b.Model,
		Prompt: prompt,
		Stream: false,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, b.Host+"/api/generate", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := b.HTTPClient.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("ollama request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("ollama returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}

	var generated ollamaGenerateResponse
	if err := json.Unmarshal(respBody, &generated); err != nil {
		return "", err
	}

	if generated.Error != "" {
		return "", errors.New(generated.Error)
	}

	answer := strings.TrimSpace(generated.Response)
	if answer == "" {
		return "", errors.New("ollama returned an empty response")
	}

	return answer, nil
}

type PerplexityBackend struct {
	APIKey     string
	BaseURL    string
	Model      string
	HTTPClient *http.Client
}

type chatCompletionRequest struct {
	Model    string        `json:"model"`
	Messages []chatMessage `json:"messages"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatCompletionResponse struct {
	Choices       []chatChoice     `json:"choices"`
	Citations     []string         `json:"citations"`
	SearchResults []searchResult   `json:"search_results"`
	Error         *perplexityError `json:"error,omitempty"`
}

type chatChoice struct {
	Message chatMessage `json:"message"`
}

type searchResult struct {
	Title string `json:"title"`
	URL   string `json:"url"`
	Date  string `json:"date,omitempty"`
}

type perplexityError struct {
	Message string `json:"message"`
	Type    string `json:"type,omitempty"`
	Code    string `json:"code,omitempty"`
}

func newWebBackendFromEnv() ModelBackend {
	backend := strings.ToLower(strings.TrimSpace(os.Getenv("ASSISTANT_WEB_BACKEND")))
	if backend == "" {
		backend = "perplexity"
	}

	if backend == "mock" {
		return MockBackend{}
	}

	apiKey := strings.TrimSpace(os.Getenv("PERPLEXITY_API_KEY"))
	model := strings.TrimSpace(os.Getenv("PERPLEXITY_MODEL"))
	if model == "" {
		model = "sonar-pro"
	}

	return PerplexityBackend{
		APIKey:  apiKey,
		BaseURL: "https://api.perplexity.ai",
		Model:   model,
		HTTPClient: &http.Client{
			Timeout: 5 * time.Minute,
		},
	}
}

func (b PerplexityBackend) Name() string {
	if b.APIKey == "" {
		return fmt.Sprintf("perplexity model=%s status=missing PERPLEXITY_API_KEY", b.Model)
	}

	return fmt.Sprintf("perplexity model=%s", b.Model)
}

func (b PerplexityBackend) Generate(ctx context.Context, req ModelRequest) (string, error) {
	if b.APIKey == "" {
		return "", errors.New("PERPLEXITY_API_KEY is not set; export it or force local mode with ':local <prompt>'")
	}

	if b.HTTPClient == nil {
		b.HTTPClient = &http.Client{Timeout: 5 * time.Minute}
	}

	baseURL := strings.TrimRight(b.BaseURL, "/")
	if baseURL == "" {
		baseURL = "https://api.perplexity.ai"
	}

	payload := chatCompletionRequest{
		Model: b.Model,
		Messages: []chatMessage{
			{Role: "system", Content: req.SystemPrompt},
			{Role: "user", Content: renderUserPrompt(req)},
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}

	httpReq.Header.Set("Authorization", "Bearer "+b.APIKey)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := b.HTTPClient.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("perplexity request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var completion chatCompletionResponse
	if err := json.Unmarshal(respBody, &completion); err != nil {
		return "", err
	}

	if completion.Error != nil {
		return "", errors.New(completion.Error.Message)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("perplexity returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}

	if len(completion.Choices) == 0 {
		return "", errors.New("perplexity returned no choices")
	}

	answer := strings.TrimSpace(completion.Choices[0].Message.Content)
	if answer == "" {
		return "", errors.New("perplexity returned an empty response")
	}

	if len(completion.Citations) > 0 {
		answer += "\n\nSources:"
		for _, citation := range completion.Citations {
			answer += "\n- " + citation
		}
	}

	return answer, nil
}

type MockBackend struct{}

func (MockBackend) Name() string {
	return "mock"
}

func (MockBackend) Generate(ctx context.Context, req ModelRequest) (string, error) {
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-time.After(700 * time.Millisecond):
	}

	return fmt.Sprintf("mode=%s prompt=%q", req.Mode, req.UserPrompt), nil
}

func renderPrompt(req ModelRequest) string {
	return req.SystemPrompt + "\n\n" + renderUserPrompt(req)
}

func renderUserPrompt(req ModelRequest) string {
	if strings.TrimSpace(req.MemoryContext) == "" {
		return req.UserPrompt
	}

	return "Local operational memory:\n" + req.MemoryContext + "\n\nUser request:\n" + req.UserPrompt
}
