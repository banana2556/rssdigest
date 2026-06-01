// Package mail builds and sends a multipart (text + HTML) email.
package mail

import (
	"fmt"
	"net/smtp"
	"strings"
)

// Header carries the envelope fields for a message.
type Header struct {
	From    string
	To      string
	Subject string
}

// SMTP holds connection settings for sending.
type SMTP struct {
	Host string
	Port string
	User string
	Pass string
}

// boundary separates the alternative MIME parts. Fixed for deterministic
// output (tests rely on it); uniqueness within one message is all that matters.
const boundary = "rssdigest-boundary-7f3a2b"

// BuildMessage returns RFC 5322 bytes with a multipart/alternative body
// containing the plain-text and HTML versions.
func BuildMessage(h Header, text, html string) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "From: %s\r\n", h.From)
	fmt.Fprintf(&b, "To: %s\r\n", h.To)
	fmt.Fprintf(&b, "Subject: %s\r\n", h.Subject)
	b.WriteString("MIME-Version: 1.0\r\n")
	fmt.Fprintf(&b, "Content-Type: multipart/alternative; boundary=\"%s\"\r\n\r\n", boundary)

	fmt.Fprintf(&b, "--%s\r\n", boundary)
	b.WriteString("Content-Type: text/plain; charset=\"utf-8\"\r\n\r\n")
	b.WriteString(text)
	b.WriteString("\r\n")

	fmt.Fprintf(&b, "--%s\r\n", boundary)
	b.WriteString("Content-Type: text/html; charset=\"utf-8\"\r\n\r\n")
	b.WriteString(html)
	b.WriteString("\r\n")

	fmt.Fprintf(&b, "--%s--\r\n", boundary)
	return []byte(b.String())
}

// Send delivers msg to the recipient using PLAIN auth over the SMTP server.
func Send(s SMTP, h Header, msg []byte) error {
	addr := s.Host + ":" + s.Port
	auth := smtp.PlainAuth("", s.User, s.Pass, s.Host)
	return smtp.SendMail(addr, auth, h.From, []string{h.To}, msg)
}
