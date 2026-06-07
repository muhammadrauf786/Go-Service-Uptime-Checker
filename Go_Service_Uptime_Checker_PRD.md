# Product Requirements Document (PRD)

**Project Title:** Go Custom Health Checker (Go Service Uptime Checker)
**Category:** Python & Go - Advanced AI & Custom Engines
**Target Audience:** SREs, Backend Engineers.

## 1. Executive Summary & Objective
AI pipelines rely on external APIs (e.g., OpenAI, Anthropic, or vector databases). This project builds a lightweight Go daemon that periodically polls a list of configured endpoints to determine their uptime and latency. It exposes an aggregated `/health` endpoint reflecting the overall system status.

## 2. Core Features & Capabilities
- **Background Polling:** Uses a goroutine and a `time.Ticker` to ping external services.
- **Latency Tracking:** Measures response time of the external endpoints.
- **Aggregated Status:** Maintains an in-memory map of service health (up/down).
- **HTTP Handler:** Exposes a JSON payload summarizing which services are healthy and the system's global health.

## 3. Technical Specifications & Architecture
- **Language:** Go 1.20+
- **Key Packages:** `net/http`, `time`, `sync`, `encoding/json`

### 3.1 Required Directory Structure
```text
Go_Service_Uptime_Checker/
├── Go_Service_Uptime_Checker_PRD.md
├── README.md
├── go.mod
├── .gitignore
├── LICENSE
├── health/
│   └── checker.go
└── health/
    └── checker_test.go
```

## 4. Organic Git & Anti-Bot Strategy
- **README Style:** Go Systems Monitoring.
- **Commit Strategy:** 
  - `init go service uptime checker project`
  - `implement background poller and mutex state`
  - `add http handler for json status report`

## 5. Security & Edge Cases
- **Timeouts:** Applies strict `http.Client` timeouts to prevent hanging goroutines if an external service goes dark.
- **Race Conditions:** Protects the status map using `sync.RWMutex` to ensure safe concurrent reads from the HTTP handler.
