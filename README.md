# `github.com/impulsehosting/impulsemail-go` (Go 1.21+)

Official **zero-dependency** Go 1.21+ SDK for the [ImpulseMail](https://impulsemail.io) transactional email REST API (11 sending, scheduling, template, and domain endpoints) and HMAC-SHA256 signed webhooks — built strictly on Go's standard library (`net/http`, `crypto/hmac`, `context`) with closure-backed API key redaction.

- **Website & Pricing:** [impulsemail.io](https://impulsemail.io) · [Compare vs. Postmark / SendGrid / Mailgun](https://impulsemail.io/compare)
- **Integration Guide:** [Go (Golang) Transactional Email Guide](https://impulsemail.io/integrations/go)
- **IaC & AI Tooling:** [HashiCorp Terraform Provider](https://impulsemail.io/features/ai-agents-mcp) · [30-Tool MCP Server](https://www.npmjs.com/package/@impulsemail/mcp)
- **Free Deliverability Tools:** [DNS Grader](https://impulsemail.io/tools/dns-check) · [BIMI SVG Converter](https://impulsemail.io/tools/bimi-converter) · [DMARC XML Viewer](https://impulsemail.io/tools/dmarc-viewer)
- **Full Documentation:** [docs.impulsemail.io/developers/sdks](https://docs.impulsemail.io/developers/sdks)

## Install

```bash
go get github.com/impulsehosting/impulsemail-go@latest
```

## Quickstart

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	impulsemail "github.com/impulsehosting/impulsemail-go"
)

func main() {
	// Empty baseURL defaults to https://api.impulsemail.io automatically
	client, err := impulsemail.NewClient(os.Getenv("IMPULSEMAIL_API_KEY"), "")
	if err != nil {
		log.Fatal(err)
	}

	res, err := client.Emails.Send(context.Background(), impulsemail.SendEmailRequest{
		From:            "Acme <hello@example.com>",
		To:              []string{"user@example.org"}, // or "delivered@sink.test" in CI
		Subject:         "Welcome aboard",
		Stream:          "transactional",
		ListUnsubscribe: false,
		HTML:            "<h1>Hello!</h1>",
		Text:            "Hello!",
		TagMap:          map[string]string{"campaign": "onboarding"},
		IdempotencyKey:  "welcome-user-42",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(res.MessageUID)
}
```

## API

- `client.Emails.Send(ctx, req)` — `POST /v1/send`
- `client.Emails.Batch(ctx, messages, idempotencyKey)` — `POST /v1/send/batch`
- `client.Emails.Get(ctx, messageUID)` — `GET /v1/messages/{messageUid}`
- `client.Emails.Cancel(ctx, messageUID)` — `DELETE /v1/messages/{messageUid}/schedule`
- `client.Emails.Resend(ctx, messageUID)` — `POST /v1/messages/{messageUid}/resend`
- `client.Emails.ListScheduled(ctx)` — `GET /v1/scheduled`
- `client.Templates.List(ctx)` — `GET /v1/templates`
- `client.Templates.Get(ctx, slug)` — `GET /v1/templates/{slug}`
- `client.Templates.Save(ctx, slug, req)` — `POST /v1/templates`
- `client.Templates.Delete(ctx, slug)` — `DELETE /v1/templates/{slug}`
- `client.Domains.List(ctx)` — `GET /v1/domains`
- `client.Webhooks.Verify(rawBody, timestamp, signature, secret, toleranceSeconds)`

## Tests

```bash
go test -v ./...
```
