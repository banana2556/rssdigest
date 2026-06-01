package mail

import (
	"strings"
	"testing"
)

func TestBuildMessage_headersAndParts(t *testing.T) {
	h := Header{From: "me@x.com", To: "you@y.com", Subject: "Digest"}
	msg := string(BuildMessage(h, "plain body", "<p>html body</p>"))

	for _, want := range []string{
		"From: me@x.com\r\n",
		"To: you@y.com\r\n",
		"Subject: Digest\r\n",
		"MIME-Version: 1.0\r\n",
		"multipart/alternative; boundary=\"" + boundary + "\"",
		"Content-Type: text/plain; charset=\"utf-8\"",
		"plain body",
		"Content-Type: text/html; charset=\"utf-8\"",
		"<p>html body</p>",
		"--" + boundary + "--\r\n", // closing boundary
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("message missing %q\n---\n%s", want, msg)
		}
	}
}

func TestBuildMessage_boundaryAppearsThrice(t *testing.T) {
	msg := string(BuildMessage(Header{}, "t", "h"))
	// two opening boundaries + one closing = three "--boundary" occurrences
	if n := strings.Count(msg, "--"+boundary); n != 3 {
		t.Errorf("expected 3 boundary markers, got %d", n)
	}
}
