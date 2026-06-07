# Go Service Uptime Checker (Custom Health Checker)

![License](https://img.shields.io/badge/license-MIT-blue.svg)

This repository implements a **Custom Service Uptime Checker** in Go. Distributed AI architectures rely heavily on third-party APIs (LLM providers, vector databases). This microservice tool runs a background polling daemon to continuously verify the availability of configured endpoints and exposes a `/health` HTTP endpoint that aggregates the system's global state.

> **White-Hat Educational Disclaimer:** This tool is for educational backend engineering purposes to learn about concurrent polling and service monitoring. It complies fully with GitHub's Terms of Service and Community Guidelines. 

## Features
- **Concurrent Polling:** Spawns lightweight goroutines to ping multiple endpoints simultaneously.
- **Strict Timeouts:** Defends against hanging HTTP connections using configured timeouts.
- **Aggregated Health JSON:** Returns a comprehensive JSON response indicating `system_up` status and individual service latencies.
- **Concurrency Safe:** Secures in-memory maps with `sync.RWMutex` to serve high-traffic health checks.

## Setup & Testing
This project requires Go 1.20+.

```bash
# Run tests
go test ./health/... -v
```

## License
MIT License. See the `LICENSE` file for details.
