# Contributing

Thanks for helping! There are two kinds of contribution: content (no Go needed) and code.

## Your first PR: add your talk's links (no Go needed)

1. Open the file for the year you spoke, e.g. [`talks/2026.md`](talks/2026.md).
2. Click the ✏️ pencil icon (top right). GitHub makes your own copy (a fork) for you.
3. Under your event's heading, add a line:
   `- **Your talk title** by Your Name: [slides](https://…) · [code](https://…) · [video](https://…)`
4. Click **Commit changes…**, then **Propose changes**, then **Create pull request**.

An organiser will review and merge. That's an open-source contribution!

The same steps work for fixing a typo anywhere, or improving a template in [`organisers/`](organisers/).

## Code

You need Go (version in [`go.mod`](go.mod)).

```bash
go test ./...                  # run the tests
go run ./cmd/sync-meetup       # refresh data/meetups/events.json from Meetup
```

- Keep changes small and focused, one idea per PR.
- Add or update tests for code changes; CI runs `gofmt`, `go vet` and `go test`.
- Look for issues labelled [`good first issue`](../../issues?q=is%3Aopen+label%3A%22good+first+issue%22).

## Privacy

Never add personal details (emails, phone numbers, attendee lists) to this repo. Survey exports (`*.csv`) are blocked by `.gitignore` on purpose.
