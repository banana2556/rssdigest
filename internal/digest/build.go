// Package digest selects recent feed items and renders them as an email body.
package digest

import (
	"fmt"
	"html"
	"sort"
	"strings"
	"time"

	"github.com/banana2556/rssdigest/internal/feeds"
)

// Digest is the rendered model for one email.
type Digest struct {
	Date    string
	Summary string // optional LLM-written overview
	Items   []feeds.Item
}

// Select keeps items published strictly after now-since, newest first.
// Items with a zero Published time are treated as not recent and dropped.
func Select(items []feeds.Item, now time.Time, since time.Duration) []feeds.Item {
	cutoff := now.Add(-since)
	var recent []feeds.Item
	for _, it := range items {
		if !it.Published.IsZero() && it.Published.After(cutoff) {
			recent = append(recent, it)
		}
	}
	sort.Slice(recent, func(i, j int) bool {
		return recent[i].Published.After(recent[j].Published)
	})
	return recent
}

// RenderText renders a plain-text email body.
func RenderText(d Digest) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Your feed digest — %s\n", d.Date)
	b.WriteString(strings.Repeat("=", 40) + "\n\n")
	if d.Summary != "" {
		b.WriteString(d.Summary)
		b.WriteString("\n\n" + strings.Repeat("-", 40) + "\n\n")
	}
	if len(d.Items) == 0 {
		b.WriteString("No new items in this window.\n")
		return b.String()
	}
	for _, it := range d.Items {
		fmt.Fprintf(&b, "• %s\n  %s\n", it.Title, it.Link)
	}
	return b.String()
}

// RenderHTML renders an HTML email body. All dynamic text is escaped.
func RenderHTML(d Digest) string {
	var b strings.Builder
	fmt.Fprintf(&b, "<h1>Your feed digest — %s</h1>\n", html.EscapeString(d.Date))
	if d.Summary != "" {
		fmt.Fprintf(&b, "<p>%s</p>\n<hr>\n", html.EscapeString(d.Summary))
	}
	if len(d.Items) == 0 {
		b.WriteString("<p>No new items in this window.</p>\n")
		return b.String()
	}
	b.WriteString("<ul>\n")
	for _, it := range d.Items {
		fmt.Fprintf(&b, "  <li><a href=\"%s\">%s</a></li>\n",
			html.EscapeString(it.Link), html.EscapeString(it.Title))
	}
	b.WriteString("</ul>\n")
	return b.String()
}
