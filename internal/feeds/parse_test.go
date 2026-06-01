package feeds

import "testing"

const rssSample = `<?xml version="1.0"?>
<rss version="2.0">
  <channel>
    <title>Example</title>
    <item>
      <title>First Post</title>
      <link>https://example.com/1</link>
      <description>Hello world</description>
      <pubDate>Mon, 02 Jan 2006 15:04:05 -0700</pubDate>
    </item>
    <item>
      <title>Second Post</title>
      <link>https://example.com/2</link>
      <description>More text</description>
      <pubDate>Tue, 03 Jan 2006 10:00:00 -0700</pubDate>
    </item>
  </channel>
</rss>`

const atomSample = `<?xml version="1.0" encoding="utf-8"?>
<feed xmlns="http://www.w3.org/2005/Atom">
  <title>Atom Example</title>
  <entry>
    <title>Atom Post</title>
    <link rel="alternate" href="https://example.com/atom1"/>
    <summary>An atom summary</summary>
    <published>2020-05-01T12:00:00Z</published>
  </entry>
</feed>`

func TestParseRSS(t *testing.T) {
	items, err := Parse([]byte(rssSample))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if items[0].Title != "First Post" || items[0].Link != "https://example.com/1" {
		t.Errorf("unexpected first item: %+v", items[0])
	}
	if items[0].Published.IsZero() {
		t.Error("expected a parsed pubDate")
	}
}

func TestParseAtom(t *testing.T) {
	items, err := Parse([]byte(atomSample))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(items))
	}
	it := items[0]
	if it.Title != "Atom Post" {
		t.Errorf("title = %q", it.Title)
	}
	if it.Link != "https://example.com/atom1" {
		t.Errorf("link = %q", it.Link)
	}
	if it.Summary != "An atom summary" {
		t.Errorf("summary = %q", it.Summary)
	}
	if it.Published.Year() != 2020 {
		t.Errorf("published year = %d, want 2020", it.Published.Year())
	}
}

func TestParse_malformed(t *testing.T) {
	if _, err := Parse([]byte("<html><body>not a feed</body></html>")); err == nil {
		t.Error("expected error for non-feed XML")
	}
}

func TestParseTime_unparseableIsZero(t *testing.T) {
	if !parseTime("not a date").IsZero() {
		t.Error("unparseable date should be zero time")
	}
}
