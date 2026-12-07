# `github.com/impulsehosting/impulsemail-go` (Go 1.21+)

Zero-dependency Go 1.21+ SDK for the ImpulseMail HTTP API and signed webhooks (stdlib only).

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
	client, err := impulsemail.NewClient(
		os.Getenv("IMPULSEMAIL_API_KEY"),
		"https://mail.example.com",
	)
	if err != nil {
		log.Fatal(err)
	}

	res, err := client.Emails.Send(context.Background(), impulsemail.SendEmailRequest{
		From:           "Acme <hello@example.com>",
		To:             []string{"user@example.org"},
		Subject:        "Welcome aboard",
		HTML:           "<h1>Hello!</h1>",
		Text:           "Hello!",
		TagMap:         map[string]string{"campaign": "onboarding"},
		IdempotencyKey: "welcome-user-42",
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
