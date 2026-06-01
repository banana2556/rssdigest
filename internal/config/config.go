// Package config loads rssdigest's SMTP and addressing settings from the env.
package config

import "fmt"

// Config holds everything needed to send a digest.
type Config struct {
	SMTPHost string
	SMTPPort string
	SMTPUser string
	SMTPPass string
	From     string
	To       string
	APIKey   string // Anthropic; optional
}

// Load reads config from the given env lookup (e.g. os.Getenv). Port defaults
// to 587. APIKey is optional; the other SMTP/address fields are required only
// when actually sending (the caller checks Validate before a non-dry-run send).
func Load(getenv func(string) string) Config {
	port := getenv("SMTP_PORT")
	if port == "" {
		port = "587"
	}
	return Config{
		SMTPHost: getenv("SMTP_HOST"),
		SMTPPort: port,
		SMTPUser: getenv("SMTP_USER"),
		SMTPPass: getenv("SMTP_PASS"),
		From:     getenv("DIGEST_FROM"),
		To:       getenv("DIGEST_TO"),
		APIKey:   getenv("ANTHROPIC_API_KEY"),
	}
}

// Validate reports the first missing field required for sending email.
func (c Config) Validate() error {
	missing := ""
	switch {
	case c.SMTPHost == "":
		missing = "SMTP_HOST"
	case c.SMTPUser == "":
		missing = "SMTP_USER"
	case c.SMTPPass == "":
		missing = "SMTP_PASS"
	case c.From == "":
		missing = "DIGEST_FROM"
	case c.To == "":
		missing = "DIGEST_TO"
	}
	if missing != "" {
		return fmt.Errorf("missing required env var %s (use --dry-run to skip email)", missing)
	}
	return nil
}
