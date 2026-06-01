package config

import "testing"

func envFrom(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestLoad_portDefault(t *testing.T) {
	c := Load(envFrom(map[string]string{"SMTP_HOST": "smtp.x.com"}))
	if c.SMTPPort != "587" {
		t.Errorf("port = %q, want default 587", c.SMTPPort)
	}
	if c.SMTPHost != "smtp.x.com" {
		t.Errorf("host = %q", c.SMTPHost)
	}
}

func TestLoad_portOverride(t *testing.T) {
	c := Load(envFrom(map[string]string{"SMTP_PORT": "25"}))
	if c.SMTPPort != "25" {
		t.Errorf("port = %q, want 25", c.SMTPPort)
	}
}

func TestValidate_reportsMissing(t *testing.T) {
	c := Load(envFrom(map[string]string{}))
	if err := c.Validate(); err == nil {
		t.Error("expected validation error when fields are missing")
	}
}

func TestValidate_complete(t *testing.T) {
	c := Load(envFrom(map[string]string{
		"SMTP_HOST": "h", "SMTP_USER": "u", "SMTP_PASS": "p",
		"DIGEST_FROM": "f@x", "DIGEST_TO": "t@x",
	}))
	if err := c.Validate(); err != nil {
		t.Errorf("expected complete config to validate, got %v", err)
	}
}
