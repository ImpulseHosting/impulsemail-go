# `github.com/impulsehosting/impulsemail-go` (Go 1.26+)

Official **zero-dependency** Go 1.21+ SDK (`v0.3.0`) for the full [ImpulseMail](https://impulsemail.io) 73-endpoint REST API (sending, scheduling, Domain Shield / Hosted MTA-STS / TLS-RPT, AI Deliverability Advisor & Google Postmaster / Microsoft SNDS, Pre-Send Validation & Placement Testing, Master Layouts / MJML Compiler / Preference Center, domains & BIMI, webhooks & delivery replay, events, suppressions, DMARC, tracking settings, reports, credentials, inbound routes, team RBAC, and health) plus constant-time HMAC-SHA256 webhook verification — built strictly on Go's standard library (`net/http`, `crypto/hmac`, `context`) with closure-backed API key redaction.

- **Website & Pricing:** [impulsemail.io](https://impulsemail.io) · [Compare vs. Postmark / SendGrid / Mailgun](https://impulsemail.io/compare)
- **Integration Guide:** [Go (Golang) Transactional Email Guide](https://impulsemail.io/integrations/go)
- **IaC & AI Tooling:** [HashiCorp Terraform Provider](https://impulsemail.io/features/ai-agents-mcp) · [37-Tool MCP Server](https://www.npmjs.com/package/@impulsemail/mcp)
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

- **Emails:** `Emails.Send`, `Emails.Batch`, `Emails.Get`, `Emails.Cancel`, `Emails.Resend`, `Emails.ListScheduled`
- **Templates:** `Templates.List`, `Templates.Get`, `Templates.Save`, `Templates.Delete`
- **Domains & BIMI:** `Domains.List`, `Domains.Create`, `Domains.Get`, `Domains.Update`, `Domains.Delete`, `Domains.Verify`, `Domains.Audit`, `Domains.BimiGet`, `Domains.BimiDelete`
- **Webhooks:** `Webhooks.List`, `Webhooks.Create`, `Webhooks.Get`, `Webhooks.Update`, `Webhooks.Delete`, `Webhooks.Test`, `Webhooks.ListDeliveries`, `Webhooks.ReplayDelivery`, `Webhooks.ReplayEvent`, `Webhooks.Verify`, `Webhooks.VerifyAt`, `Webhooks.VerifyHeaders`, `Webhooks.Sign`
- **Events:** `Events.List(ctx, &EventsListParams{...})`
- **Suppressions:** `Suppressions.List`, `Suppressions.Add`, `Suppressions.Remove`
- **DMARC:** `DMARC.Reports(ctx, &DMARCReportsParams{...})`
- **Settings:** `Settings.GetTracking`, `Settings.UpdateTracking`
- **Reports:** `Reports.Summary`, `Reports.Charts`
- **Testing:** `Testing.Audit`
- **Credentials:** `Credentials.List`, `Credentials.Create`, `Credentials.Revoke`
- **Inbound:** `Inbound.List`, `Inbound.Set`, `Inbound.Delete`
- **Team:** `Team.List`, `Team.Invite`, `Team.UpdateRole`, `Team.Remove`
- **Health:** `client.Health(ctx)` (`GET /healthz`)

## Tests

```bash
go test -count=1 -v ./... && go vet ./...
```
