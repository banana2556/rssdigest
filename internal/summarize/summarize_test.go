package summarize

import (
	"context"
	"strings"
	"testing"

	"github.com/banana2556/rssdigest/internal/feeds"
)

func TestBuildPrompt_includesTitlesAndSummaries(t *testing.T) {
	items := []feeds.Item{
		{Title: "Go 1.27 released", Summary: "New features"},
		{Title: "Security advisory", Summary: strings.Repeat("x", 400)},
	}
	p := BuildPrompt(items)
	if !strings.Contains(p, "Go 1.27 released") {
		t.Error("prompt should contain item titles")
	}
	if !strings.Contains(p, "New features") {
		t.Error("prompt should contain item summaries")
	}
	if !strings.Contains(p, "…") {
		t.Error("long summaries should be truncated with an ellipsis")
	}
}

// fakeSummarizer lets us exercise the Summarizer seam without a network call.
type fakeSummarizer struct{ reply string }

func (f fakeSummarizer) Summarize(ctx context.Context, prompt string) (string, error) {
	return f.reply, nil
}

func TestSummarizer_seam(t *testing.T) {
	var s Summarizer = fakeSummarizer{reply: "overview text"}
	got, err := s.Summarize(context.Background(), "anything")
	if err != nil {
		t.Fatal(err)
	}
	if got != "overview text" {
		t.Errorf("got %q", got)
	}
}

func TestAnthropic_noKeyErrors(t *testing.T) {
	_, err := AnthropicSummarizer{}.Summarize(context.Background(), "p")
	if err == nil {
		t.Error("expected error when API key is missing")
	}
}
