# Contributing

Thanks for your interest in the Go Service Uptime Checker.

## Setup

- Go 1.20 or newer
- Clone the repo and run `go test ./health/... -v`

## Process

- Open an issue first for status semantics, configuration shape, or lifecycle changes.
- Every behaviour change needs tests, including empty lists, duplicate URLs, auth statuses, double Stop, and invalid interval or timeout.
- Keep the aggregate honest: a down critical service must keep returning 503.
- Standard library only unless a dependency is clearly justified.
- One focused change per pull request, with test output in the description.
