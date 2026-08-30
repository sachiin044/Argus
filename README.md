# Argus

**A lightweight, concurrent URL uptime & health monitor written in Go.**

Argus polls a list of endpoints on a fixed interval, checks their HTTP status and latency, detects state transitions (UP / DOWN / RECOVERED), and persists structured logs — all using native goroutines and channels for concurrent checks.

<p align="left">
  <img src="https://img.shields.io/badge/Go-1.21%2B-00ADD8?style=flat&logo=go&logoColor=white" alt="Go Version">
  <img src="https://img.shields.io/badge/status-active-brightgreen?style=flat" alt="Status">
  <img src="https://img.shields.io/badge/license-MIT-blue?style=flat" alt="License">
  <img src="https://img.shields.io/badge/concurrency-goroutines-orange?style=flat" alt="Concurrency">
</p>

---

## Overview

Argus is a minimal, dependency-free monitoring daemon. Every cycle it:

1. Reads a list of target URLs from `urls.txt`
2. Fires a concurrent `GET` request to each one (one goroutine per URL)
3. Records status code, latency, and timestamp for each check
4. Compares the result against the previous cycle to detect **UP → DOWN**, **DOWN → UP (recovered)**, or first-seen state
5. Appends each result as a JSON line to `log.json`
6. Repeats on a fixed ticker interval

It's intentionally small — a good starting point for a health-check service, an alerting pipeline, or a learning project on Go concurrency patterns (`sync.WaitGroup`, buffered channels, tickers).

## Architecture

```mermaid
flowchart LR
    A[urls.txt] --> B[runCycle]
    B --> C1[goroutine: checkURL]
    B --> C2[goroutine: checkURL]
    B --> C3[goroutine: checkURL]
    C1 --> D[results channel]
    C2 --> D
    C3 --> D
    D --> E[detectStatusChange]
    D --> F[logResult → log.json]
    E --> G[console output]
    B -.every 5s via ticker.-> B
```

## Features

- ⚡ **Concurrent checks** — all URLs are checked in parallel using goroutines and a buffered results channel
- 🔁 **Continuous monitoring** — runs on a configurable ticker interval (default: every 5 seconds)
- 📈 **Status change detection** — logs transitions between UP, DOWN, and RECOVERED states instead of just raw status codes
- 🧾 **Structured JSON logging** — every check is appended to `log.json` as a newline-delimited JSON record
- 🪶 **Zero external dependencies** — built entirely on the Go standard library

## Getting Started

### Prerequisites

- Go 1.21 or later

### Installation

```bash
git clone https://github.com/sachiin044/Argus.git
cd Argus
go build -o Argus main.go
```

### Configuration

Create a `urls.txt` file in the project root with one URL per line:

```
https://example.com
https://github.com
https://api.github.com
```

### Usage

```bash
./Argus
```

Argus will run an initial check cycle immediately, then repeat every 5 seconds. Console output looks like:

```
Status: UP -> https://example.com
URL: https://example.com
Status Code: 200
Latency: 128.4ms

------Cycle Complete------
```

Each result is also appended to `log.json`:

```json
{"index":0,"url":"https://example.com","status_code":200,"latency":128400000,"timestamp":"2026-08-30T10:15:00Z"}
```

## Project Structure

```
.
├── main.go       # Entry point — check loop, HTTP checks, logging, state tracking
├── urls.txt      # List of target URLs (one per line, user-provided)
├── log.json      # Append-only JSON log of every check (generated at runtime)
└── README.md
```

## Roadmap

- [ ] Configurable check interval via CLI flag or config file
- [ ] Alerting integrations (Slack, email, webhook) on status change
- [ ] HTTP response timeout handling
- [ ] Serialize check errors as strings in JSON output
- [ ] Optional REST API / dashboard for live status

## Contributing

Contributions, issues, and feature requests are welcome. Feel free to check the [issues page](https://github.com/sachiin044/Argus/issues) or open a pull request.

## License

Distributed under the MIT License. See `LICENSE` for more information.

## Contact

**Sachin Gupta**

<p align="left">
  <a href="https://sachiin044.github.io/"><img src="https://img.shields.io/badge/Portfolio-sachiin044.github.io-1a73e8?style=flat&logo=googlechrome&logoColor=white" alt="Portfolio"></a>
  <a href="https://github.com/sachiin044"><img src="https://img.shields.io/badge/GitHub-sachiin044-181717?style=flat&logo=github&logoColor=white" alt="GitHub"></a>
  <a href="https://linkedin.com/in/sachiin04"><img src="https://img.shields.io/badge/LinkedIn-sachiin04-0077B5?style=flat&logo=linkedin&logoColor=white" alt="LinkedIn"></a>
  <a href="mailto:royalsachingupta@gmail.com"><img src="https://img.shields.io/badge/Email-royalsachingupta%40gmail.com-D14836?style=flat&logo=gmail&logoColor=white" alt="Email"></a>
</p>

Project Link: [github.com/sachiin044/Argus](https://github.com/sachiin044/Argus)
