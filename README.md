# GoldenGate Health Observer

**A read-only health dashboard and REST API for Oracle GoldenGate change-data-capture pipelines — from Extract and Replicat through AWS S3 to Snowflake.**

[![Go CI](https://github.com/gmallepa/goldengate-health-observer/actions/workflows/ci.yml/badge.svg)](https://github.com/gmallepa/goldengate-health-observer/actions/workflows/ci.yml)
![Go 1.22+](https://img.shields.io/badge/Go-1.22%2B-00ADD8)
![Dependencies: none](https://img.shields.io/badge/external%20Go%20dependencies-none-2ea44f)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

> **Project status: working prototype on synthetic data.**
> All process names, timestamps and health values are fictional. The application is **not** connected to any live GoldenGate, AWS S3 or Snowflake environment, and no production credentials, hostnames or customer data are included. Live integrations are planned, not built — see [Built vs proposed](#built-vs-proposed).

![GoldenGate Health Observer dashboard](docs/images/dashboard.png)

## Why this exists

Checking whether a GoldenGate pipeline is healthy usually means logging in to Linux servers, running GGSCI commands, reading report files, and then separately checking S3 and Snowflake — by hand, every day. Each engineer judges "too much lag" a little differently, and a process that looks RUNNING can hide a downstream delay.

This project turns that routine into one consistent, read-only view. It is built from hands-on experience as an Oracle GoldenGate DBA in production support.

New to GoldenGate? Read the [Glossary](docs/GLOSSARY.md) first.

## What it does today

- **Rates every process** — Extract, Pump, Replicat and Manager — as **OK**, **WARNING** or **CRITICAL**, with the reason in plain English (for example: *"lag 95s ≥ warning threshold 60s"*).
- **Detects stale monitoring data.** If the snapshot stops updating, the whole dashboard turns CRITICAL instead of showing old numbers as current.
- **Parses GGSCI `INFO ALL` output** (Classic, and Microservices-style with a Type column) into a standard JSON health snapshot. It reads text; it never runs commands.
- **Serves a REST API** (`/api/summary`, `/api/assessment`, …) that any tool can consume.
- **Shows a responsive dashboard:** worst problems first, filters, auto-refresh every 30 seconds.
- **Configurable thresholds** per environment; invalid settings stop the server from starting.
- **Never changes anything:** no process restarts, no writes to source or target databases.

## Quick start

Requires [Go 1.22+](https://go.dev/dl/).

```bash
git clone https://github.com/gmallepa/goldengate-health-observer.git
cd goldengate-health-observer

# create a fresh snapshot from the sample, then start the server
go run ./cmd/collector -input sample/health.json -output /tmp/snap.json
OBSERVER_DATA_FILE=/tmp/snap.json go run ./cmd/server
```

Open **http://localhost:8080**.

Running `go run ./cmd/server` without the collector step shows **STALE DATA** — that is the stale-data alert working, because the bundled sample has a fixed timestamp.

With Docker:

```bash
docker build -t goldengate-health-observer .
docker run --rm -p 8080:8080 goldengate-health-observer
```

For a guided 5-minute tour with screenshots, see the [Demo walkthrough](docs/DEMO.md).

## How it works

```mermaid
flowchart LR
    GG["GoldenGate<br/>GGSCI INFO ALL output"] --> COL["Read-only collector"]
    COL --> SNAP["Health snapshot<br/>standard JSON"]
    SNAP --> API["Go backend<br/>validate, health rules, REST API"]
    API --> UI["Web dashboard"]
    S3["AWS S3 + Snowflake"] -.-> COL2["S3 and Snowflake collectors"] -.-> SNAP
    API -.-> ALERT["Teams / email alerts"]
    classDef built fill:#e6f4f1,stroke:#17776c,color:#0e1a2b
    classDef proposed fill:#fbf6ee,stroke:#b08443,stroke-dasharray:6 4,color:#0e1a2b
    class COL,SNAP,API,UI built
    class COL2,ALERT proposed
```

Solid = built. Dashed = proposed. Every source is converted into one standard JSON snapshot, so adding a source only means adding a collector. Full diagrams — components, data flow, incident detection, alerting, AWS and CI/CD — are in [Architecture](docs/ARCHITECTURE.md).

## Built vs proposed

| ✅ Built and tested | 🔜 Proposed (not built) |
|---|---|
| REST API: `/healthz`, `/api/health`, `/api/summary`, `/api/assessment` | Live connection to GoldenGate, S3 or Snowflake |
| Health rules with reasons; stale-data detection | Scheduled collection |
| Thresholds from environment variables, validated at startup | Microsoft Teams and email alerts with deduplication |
| Read-only GGSCI `INFO ALL` parser | History, trend charts |
| Responsive dashboard | S3 freshness and Snowflake COPY history collectors |
| Non-root Docker image | Single sign-on, audit logging, AWS deployment |
| CI: gofmt, go vet, go test -race, go build | Image scanning and automated deployment |

## Health rules at a glance

| Severity | Triggered by (defaults) |
|---|---|
| **CRITICAL** | ABENDED · lag ≥ 300 s · time since checkpoint ≥ 600 s · S3/Snowflake Failed, Missing or Error · snapshot older than 600 s |
| **WARNING** | STOPPED or unknown status · lag ≥ 60 s · time since checkpoint ≥ 120 s · S3/Snowflake Delayed, Pending, Partial, Behind or unknown |
| **OK** | Everything else |

Details and examples: [Health rules](docs/HEALTH_RULES.md).

## Configuration

| Variable | Default | Purpose |
|---|---|---|
| `LISTEN_ADDR` | `:8080` | HTTP listen address |
| `OBSERVER_DATA_FILE` | `sample/health.json` | Snapshot file to serve |
| `OBSERVER_API_TOKEN` | unset | Optional bearer token for `/api/*` (see [Security](docs/SECURITY.md) for the current dashboard limitation) |
| `OBSERVER_LAG_WARN_SECONDS` / `OBSERVER_LAG_CRITICAL_SECONDS` | `60` / `300` | Lag at checkpoint thresholds |
| `OBSERVER_CHECKPOINT_WARN_SECONDS` / `OBSERVER_CHECKPOINT_CRITICAL_SECONDS` | `120` / `600` | Time since checkpoint thresholds |
| `OBSERVER_STALE_AFTER_SECONDS` | `600` | Snapshot age that counts as stale; `0` disables |

All variables are listed in [`.env.example`](.env.example).

## Documentation

| Document | For | What's inside |
|---|---|---|
| [Overview](docs/OVERVIEW.md) | Everyone | Business problem, solution, benefits, risks, built vs proposed |
| [Glossary](docs/GLOSSARY.md) | Non-GoldenGate readers | Plain-English definitions of every term |
| [Demo walkthrough](docs/DEMO.md) | Evaluators | Step-by-step tour with screenshots |
| [Architecture](docs/ARCHITECTURE.md) | Architects, engineers | High- and low-level diagrams, data flow, workflows, AWS, CI/CD, design decisions |
| [Health rules](docs/HEALTH_RULES.md) | DBAs, operations | Every rule, threshold and worked example |
| [API](docs/API.md) | Integrators | Endpoints, real example responses, errors, authentication |
| [Collector](docs/COLLECTOR.md) | DBAs, engineers | Parsing GGSCI output, flags, safe use on a real server |
| [Security](docs/SECURITY.md) | Security reviewers | Controls in place and known gaps |
| [Roadmap](docs/ROADMAP.md) | Stakeholders | Phases, status and acceptance criteria |
| [FAQ](docs/FAQ.md) | Everyone | Common questions with direct answers |
| [Code walkthrough](docs/CODE_WALKTHROUGH.md) | Developers | What every file does and how they connect |

## Project layout

```text
cmd/server/            Web server entry point (configuration, startup)
cmd/collector/         Read-only collector: JSON fixture or GGSCI INFO ALL parsing
internal/observer/     Data model, validation, health rules, REST API, tests
internal/ggsci/        GGSCI INFO ALL parser and tests
web/                   Dashboard (HTML, CSS, JavaScript), embedded into the binary
sample/                Synthetic snapshot and synthetic GGSCI output
docs/                  Documentation and screenshots
.github/workflows/     GitHub Actions CI
```

## Development

```bash
gofmt -l ./cmd ./internal ./web   # must print nothing
go vet ./...
go test -race -cover ./...
go build ./...
```

The same checks run in GitHub Actions on every push and pull request.

## About

Built by **Gowtham Mallepally** ([@gmallepa](https://github.com/gmallepa)), Oracle GoldenGate DBA, as a portfolio project that turns day-to-day GoldenGate production-support experience into an observability tool. It is an independent, educational project and is not affiliated with Oracle, Amazon Web Services or Snowflake.

## License

MIT — see [LICENSE](LICENSE).
