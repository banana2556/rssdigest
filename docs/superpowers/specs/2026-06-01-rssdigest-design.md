# rssdigest — RSS → Daily Email Digest (Design)

**Date:** 2026-06-01
**Status:** Approved (YOLO)

## Purpose

A Go CLI that reads a list of RSS/Atom feeds, collects entries from the last N
hours, asks an LLM to write a concise digest, renders a text+HTML email, and
sends it over SMTP. Designed to run on a schedule via **GitHub Actions cron**
so there is no server to host.

## Success Criteria

- Given a feeds file and a time window, it parses both RSS 2.0 and Atom,
  selects recent items, and produces a digest.
- `--dry-run` prints the rendered digest instead of emailing (for testing and
  CI logs).
- Sends a multipart (text + HTML) email via SMTP using env-based config.
- Ships a working GitHub Actions workflow that runs it daily.

## Core Flow

```
rssdigest --feeds feeds.txt [--since 24h] [--dry-run]
  read feed URLs → fetch each → parse RSS/Atom → flatten items
  → keep items published within --since → ask LLM for a digest summary
  → render text + HTML → dry-run? print : send via SMTP
```

## Components & Boundaries

```
rssdigest/
  main.go                        // wiring, flags, fetch loop, dry-run vs send
  internal/feeds/parse.go        // Parse([]byte) ([]Item, error) for RSS + Atom
  internal/feeds/parse_test.go
  internal/digest/build.go       // Select(items, now, since), Render(Digest) (text, html)
  internal/digest/build_test.go
  internal/summarize/summarize.go// BuildPrompt(items), Summarizer interface
  internal/summarize/summarize_test.go
  internal/mail/message.go       // BuildMessage(text, html, hdr) []byte; Send(SMTP, msg)
  internal/mail/message_test.go
  internal/config/config.go      // SMTP + sender/recipient from env
  internal/config/config_test.go
  .github/workflows/digest.yml   // daily cron
  go.mod, README.md, LICENSE
```

Each unit has one job. Pure logic (parse, select, render, prompt, message
build) is unit-tested directly. Network I/O (HTTP fetch, LLM call, SMTP send)
sits behind small seams so tests never touch the network.

### feeds.Item
`{Title, Link, Summary string; Published time.Time}`. Parsing is tolerant: a
missing/unparseable date yields the zero time (which Select treats as "not
recent").

### Summarizer seam
```go
type Summarizer interface { Summarize(ctx context.Context, prompt string) (string, error) }
```
An Anthropic implementation lives in `summarize` (mirrors the gommit provider).
`BuildPrompt` turns items into one prompt → one LLM call (cheap, no per-item
fan-out). If no API key is configured, summarization is skipped and the digest
is just the item list.

### Mail seam
`BuildMessage` produces RFC 5322 bytes with a `multipart/alternative` body
(plain + HTML). `Send` wraps `net/smtp`. Tests cover `BuildMessage` only.

## Configuration (env)

| Variable             | Purpose                                |
| -------------------- | -------------------------------------- |
| `SMTP_HOST`          | SMTP server host                       |
| `SMTP_PORT`          | SMTP port (default 587)                |
| `SMTP_USER`          | SMTP username                          |
| `SMTP_PASS`          | SMTP password                          |
| `DIGEST_FROM`        | From address                           |
| `DIGEST_TO`          | Recipient address                      |
| `ANTHROPIC_API_KEY`  | Optional; enables LLM summary          |

Flags: `--feeds` (path, default `feeds.txt`), `--since` (duration, default
`24h`), `--dry-run`.

## Time Handling

The program uses `time.Now()` at runtime. `digest.Select` takes `now` as a
parameter so tests are deterministic (no reliance on the wall clock).

## GitHub Actions

`.github/workflows/digest.yml`: `schedule: cron` daily; checks out, sets up Go,
`go run .` with secrets mapped to the env vars above. A `workflow_dispatch`
trigger allows manual runs.

## Testing Strategy

- `feeds`: parse a sample RSS 2.0 doc and a sample Atom doc → correct titles,
  links, dates; malformed XML returns an error.
- `digest`: Select keeps only items newer than `now-since`; Render output
  contains every selected title and link, and the summary when present.
- `summarize`: BuildPrompt includes item titles; the Anthropic client is not
  network-tested (covered structurally).
- `mail`: BuildMessage has correct From/To/Subject headers and contains both
  the plain and HTML parts with a MIME boundary.
- `config`: env parsing with the port default.

## Out of Scope (YAGNI)

- Persistent "already seen" state / dedup across runs (the time window handles
  daily cadence).
- OPML import, per-feed auth, podcast/enclosure handling.
- Retry/backoff on feed fetch (a failing feed is logged and skipped).
