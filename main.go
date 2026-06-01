// Command rssdigest fetches RSS/Atom feeds, builds a digest of recent items,
// optionally summarizes it with an LLM, and emails it over SMTP.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/banana2556/rssdigest/internal/config"
	"github.com/banana2556/rssdigest/internal/digest"
	"github.com/banana2556/rssdigest/internal/feeds"
	"github.com/banana2556/rssdigest/internal/mail"
	"github.com/banana2556/rssdigest/internal/summarize"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "rssdigest: "+err.Error())
		os.Exit(1)
	}
}

func run() error {
	feedsPath := flag.String("feeds", "feeds.txt", "path to a file of feed URLs (one per line)")
	since := flag.Duration("since", 24*time.Hour, "how far back to include items")
	dryRun := flag.Bool("dry-run", false, "print the digest instead of sending email")
	flag.Parse()

	urls, err := readFeedList(*feedsPath)
	if err != nil {
		return err
	}
	if len(urls) == 0 {
		return fmt.Errorf("no feed URLs found in %s", *feedsPath)
	}

	// Fetch + parse every feed; a failing feed is logged and skipped.
	var items []feeds.Item
	for _, u := range urls {
		fi, err := fetchFeed(u)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: %s: %v\n", u, err)
			continue
		}
		items = append(items, fi...)
	}

	now := time.Now()
	recent := digest.Select(items, now, *since)

	d := digest.Digest{Date: now.Format("Mon, 02 Jan 2006"), Items: recent}

	cfg := config.Load(os.Getenv)

	// Optional LLM summary (skipped silently if no API key or no items).
	if cfg.APIKey != "" && len(recent) > 0 {
		s := summarize.AnthropicSummarizer{APIKey: cfg.APIKey}
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		if summary, err := s.Summarize(ctx, summarize.BuildPrompt(recent)); err != nil {
			fmt.Fprintf(os.Stderr, "warning: summarization failed: %v\n", err)
		} else {
			d.Summary = summary
		}
	}

	text := digest.RenderText(d)
	htmlBody := digest.RenderHTML(d)

	if *dryRun {
		fmt.Println(text)
		return nil
	}

	if err := cfg.Validate(); err != nil {
		return err
	}
	hdr := mail.Header{
		From:    cfg.From,
		To:      cfg.To,
		Subject: fmt.Sprintf("Feed digest — %s (%d items)", d.Date, len(recent)),
	}
	msg := mail.BuildMessage(hdr, text, htmlBody)
	if err := mail.Send(mail.SMTP{Host: cfg.SMTPHost, Port: cfg.SMTPPort, User: cfg.SMTPUser, Pass: cfg.SMTPPass}, hdr, msg); err != nil {
		return fmt.Errorf("sending email: %w", err)
	}
	fmt.Printf("digest sent to %s (%d items)\n", cfg.To, len(recent))
	return nil
}

// readFeedList returns non-empty, non-comment lines from path.
func readFeedList(path string) ([]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var urls []string
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		urls = append(urls, line)
	}
	return urls, nil
}

// fetchFeed downloads and parses a single feed URL.
func fetchFeed(url string) ([]feeds.Item, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "rssdigest/1.0")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20)) // 8 MiB cap
	if err != nil {
		return nil, err
	}
	return feeds.Parse(body)
}
