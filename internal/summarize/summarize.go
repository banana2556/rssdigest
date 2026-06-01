// Package summarize turns feed items into an LLM-written digest overview.
package summarize

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/banana2556/rssdigest/internal/feeds"
)

// Summarizer produces an overview from a prompt.
type Summarizer interface {
	Summarize(ctx context.Context, prompt string) (string, error)
}

// BuildPrompt assembles a single prompt covering all items (one LLM call).
func BuildPrompt(items []feeds.Item) string {
	var b strings.Builder
	b.WriteString("Below are today's feed items (title — summary). Write a concise digest: ")
	b.WriteString("2-4 short paragraphs grouping the most important themes. ")
	b.WriteString("Do not list every item; surface what matters. Plain text only.\n\n")
	for _, it := range items {
		fmt.Fprintf(&b, "- %s", it.Title)
		if s := strings.TrimSpace(it.Summary); s != "" {
			if len(s) > 300 {
				s = s[:300] + "…"
			}
			fmt.Fprintf(&b, " — %s", s)
		}
		b.WriteString("\n")
	}
	return b.String()
}

// AnthropicSummarizer calls the Anthropic Messages API.
type AnthropicSummarizer struct {
	APIKey  string
	Model   string // "" → default
	BaseURL string // "" → default
}

// Summarize implements Summarizer.
func (a AnthropicSummarizer) Summarize(ctx context.Context, prompt string) (string, error) {
	if a.APIKey == "" {
		return "", fmt.Errorf("ANTHROPIC_API_KEY is not set")
	}
	base := a.BaseURL
	if base == "" {
		base = "https://api.anthropic.com"
	}
	model := a.Model
	if model == "" {
		model = "claude-haiku-4-5"
	}
	body, _ := json.Marshal(map[string]any{
		"model":      model,
		"max_tokens": 1024,
		"messages":   []map[string]string{{"role": "user", "content": prompt}},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/v1/messages", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("x-api-key", a.APIKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("anthropic API %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var out struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", err
	}
	if len(out.Content) == 0 {
		return "", fmt.Errorf("anthropic: empty response")
	}
	return strings.TrimSpace(out.Content[0].Text), nil
}
