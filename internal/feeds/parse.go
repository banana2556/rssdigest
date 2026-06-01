// Package feeds parses RSS 2.0 and Atom feeds into a common Item type.
package feeds

import (
	"encoding/xml"
	"fmt"
	"strings"
	"time"
)

// Item is a single feed entry, normalized across RSS and Atom.
type Item struct {
	Title     string
	Link      string
	Summary   string
	Published time.Time
}

// Parse detects RSS vs Atom from the document root and returns its items.
// Unparseable dates become the zero time; malformed XML returns an error.
func Parse(data []byte) ([]Item, error) {
	// Try RSS first.
	var rss rssDoc
	if err := xml.Unmarshal(data, &rss); err == nil && strings.EqualFold(rss.XMLName.Local, "rss") {
		return rss.items(), nil
	}
	// Then Atom.
	var atom atomDoc
	if err := xml.Unmarshal(data, &atom); err == nil && strings.EqualFold(atom.XMLName.Local, "feed") {
		return atom.items(), nil
	}
	return nil, fmt.Errorf("not a recognized RSS or Atom feed")
}

// ---- RSS 2.0 ----

type rssDoc struct {
	XMLName xml.Name `xml:"rss"`
	Channel struct {
		Items []struct {
			Title   string `xml:"title"`
			Link    string `xml:"link"`
			Desc    string `xml:"description"`
			PubDate string `xml:"pubDate"`
		} `xml:"item"`
	} `xml:"channel"`
}

func (d rssDoc) items() []Item {
	out := make([]Item, 0, len(d.Channel.Items))
	for _, it := range d.Channel.Items {
		out = append(out, Item{
			Title:     strings.TrimSpace(it.Title),
			Link:      strings.TrimSpace(it.Link),
			Summary:   strings.TrimSpace(it.Desc),
			Published: parseTime(it.PubDate),
		})
	}
	return out
}

// ---- Atom ----

type atomDoc struct {
	XMLName xml.Name `xml:"feed"`
	Entries []struct {
		Title   string `xml:"title"`
		Links   []struct {
			Href string `xml:"href,attr"`
			Rel  string `xml:"rel,attr"`
		} `xml:"link"`
		Summary   string `xml:"summary"`
		Content   string `xml:"content"`
		Updated   string `xml:"updated"`
		Published string `xml:"published"`
	} `xml:"entry"`
}

func (d atomDoc) items() []Item {
	out := make([]Item, 0, len(d.Entries))
	for _, e := range d.Entries {
		summary := e.Summary
		if summary == "" {
			summary = e.Content
		}
		date := e.Published
		if date == "" {
			date = e.Updated
		}
		out = append(out, Item{
			Title:     strings.TrimSpace(e.Title),
			Link:      atomLink(e.Links),
			Summary:   strings.TrimSpace(summary),
			Published: parseTime(date),
		})
	}
	return out
}

// atomLink prefers rel="alternate" (or empty rel), falling back to the first.
func atomLink(links []struct {
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr"`
}) string {
	for _, l := range links {
		if l.Rel == "" || l.Rel == "alternate" {
			return strings.TrimSpace(l.Href)
		}
	}
	if len(links) > 0 {
		return strings.TrimSpace(links[0].Href)
	}
	return ""
}

// parseTime tries the common feed date layouts; returns zero time on failure.
func parseTime(s string) time.Time {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}
	}
	layouts := []string{
		time.RFC1123Z, // RSS: Mon, 02 Jan 2006 15:04:05 -0700
		time.RFC1123,  // RSS with zone name
		time.RFC3339,  // Atom
		"2006-01-02T15:04:05Z07:00",
		"Mon, 2 Jan 2006 15:04:05 -0700",
	}
	for _, l := range layouts {
		if t, err := time.Parse(l, s); err == nil {
			return t
		}
	}
	return time.Time{}
}
