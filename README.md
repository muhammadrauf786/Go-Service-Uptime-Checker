# Go Service Uptime Checker: Concurrent Health Polling in Go

A small Go library that polls a list of service URLs concurrently on a ticker and serves an aggregated JSON health report. A service is up when its GET returns 200 to 399. The handler returns HTTP 200 when every service is up and 503 when any is down.

Full write-up: https://muhammadrauf.com/go-uptime-checker-health-endpoint/

## Features

- Concurrent polling: one goroutine per URL, rounds joined with sync.WaitGroup
- Background ticker loop with an immediate first check on Start
- Shared http.Client timeout so a hung service cannot block a round forever, when a non-zero timeout is set
- Aggregated JSON: system_up plus per-service name, url, is_up, latency_ms, last_check
- Correct status codes: 200 all up, 503 any down, for load balancers and monitors
- Status map guarded by sync.RWMutex
- Standard library only: net/http, sync, time, encoding/json

## Installation

Requires Go 1.20 or newer. There is no main package and the module path is the local name uptime_checker, so this is a library to embed, not a daemon to run or go get.

```bash
git clone https://github.com/muhammadrauf786/Go-Service-Uptime-Checker.git
cd Go-Service-Uptime-Checker
go test ./health/... -v
```

Copy the health package into your project, or use a replace directive pointing at your clone.

## Usage

```go
package main

import (
    "log"
    "net/http"
    "time"

    "uptime_checker/health"
)

func main() {
    checker := health.NewChecker([]string{
        "https://api.openai.com/v1/models",
        "https://status.example.com/health",
    }, 2*time.Second)

    checker.Start(30 * time.Second)
    defer checker.Stop()

    http.Handle("/health", checker)
    log.Fatal(http.ListenAndServe(":8080", nil))
}
```

Start blocks for the first full check, then polls in the background. Call Stop exactly once. Then:

```bash
curl -i http://localhost:8080/health
```

Example response when one service is down, HTTP 503:

```json
{
  "system_up": false,
  "services": [
    {"name": "https://status.example.com/health", "url": "https://status.example.com/health", "is_up": false, "latency_ms": 2001.07, "last_check": "2026-12-27T08:30:00Z"}
  ]
}
```

## Configuration

No environment variables. Settings are constructor and Start arguments: the URL list, one shared client timeout, and one polling interval for every service. There are no per-service headers, expected statuses, or intervals.

## Testing

```bash
go test ./health/... -v
```

Two tests: a 200 plus 500 pair must aggregate to 503 with system_up false and two services, and a server sleeping 200ms against a 50ms timeout must be marked down. Tests were read but not run in the checking environment on 2026-12-27 because Go was unavailable there.

## Limitations

- No history, uptime percentage, alerting, retries, or flap damping. It reports reachable or not, right now.
- No error detail: timeout, DNS, TLS, and 500 all collapse into is_up false, and the status code is not stored.
- 401, 403, and 429 count as down. There is no way to send auth headers.
- An empty URL list reports system_up true with HTTP 200. Checking nothing looks perfectly healthy.
- Duplicate URLs collapse into one report entry because the map key is the URL.
- Stop twice panics. Zero or negative interval panics in time.NewTicker. Zero timeout means no client timeout.
- Response bodies are closed without draining, so keep-alive connections are not reused.
- The health handler has no authentication and exposes dependency URLs. Report order varies because Go map iteration is random.
- Name is the URL copied twice. There is no friendly service name.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

MIT. See [LICENSE](LICENSE). Copyright holder as stated in the LICENSE file.

Maintainer: Muhammad Rauf. Related work: https://muhammadrauf.com/ai-solutions/
