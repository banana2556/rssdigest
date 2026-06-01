package digest

import (
	"strings"
	"testing"
	"time"

	"github.com/banana2556/rssdigest/internal/feeds"
)

func mkItems(now time.Time) []feeds.Item {
	return []feeds.Item{
		{Title: "Fresh", Link: "https://x/fresh", Published: now.Add(-2 * time.Hour)},
		{Title: "Old", Link: "https://x/old", Published: now.Add(-48 * time.Hour)},
		{Title: "Newest", Link: "https://x/new", Published: now.Add(-30 * time.Minute)},
		{Title: "NoDate", Link: "https://x/nodate"}, // zero time
	}
}

func TestSelect_windowAndOrder(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	got := Select(mkItems(now), now, 24*time.Hour)
	if len(got) != 2 {
		t.Fatalf("expected 2 recent items, got %d (%v)", len(got), got)
	}
	if got[0].Title != "Newest" || got[1].Title != "Fresh" {
		t.Errorf("expected newest-first [Newest, Fresh], got [%s, %s]", got[0].Title, got[1].Title)
	}
}

func TestSelect_dropsZeroTime(t *testing.T) {
	now := time.Now()
	for _, it := range Select(mkItems(now), now, 100*24*time.Hour) {
		if it.Title == "NoDate" {
			t.Error("zero-time item should be dropped")
		}
	}
}

func TestRenderText_containsTitlesLinksSummary(t *testing.T) {
	d := Digest{
		Date:    "2026-06-01",
		Summary: "Two things happened.",
		Items: []feeds.Item{
			{Title: "Alpha", Link: "https://a"},
			{Title: "Beta", Link: "https://b"},
		},
	}
	out := RenderText(d)
	for _, want := range []string{"2026-06-01", "Two things happened.", "Alpha", "https://a", "Beta", "https://b"} {
		if !strings.Contains(out, want) {
			t.Errorf("text output missing %q\n%s", want, out)
		}
	}
}

func TestRenderHTML_escapesAndLinks(t *testing.T) {
	d := Digest{
		Date:  "2026-06-01",
		Items: []feeds.Item{{Title: "A & B <x>", Link: "https://a?q=1&z=2"}},
	}
	out := RenderHTML(d)
	if !strings.Contains(out, "A &amp; B &lt;x&gt;") {
		t.Errorf("title not escaped: %s", out)
	}
	if !strings.Contains(out, `href="https://a?q=1&amp;z=2"`) {
		t.Errorf("link not escaped/linked: %s", out)
	}
}

func TestRender_emptyWindow(t *testing.T) {
	if !strings.Contains(RenderText(Digest{Date: "d"}), "No new items") {
		t.Error("empty text digest should say no new items")
	}
	if !strings.Contains(RenderHTML(Digest{Date: "d"}), "No new items") {
		t.Error("empty html digest should say no new items")
	}
}
