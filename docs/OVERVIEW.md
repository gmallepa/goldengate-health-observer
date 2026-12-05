# Project Overview

> **Status:** working prototype on **synthetic data**. Not connected to any live GoldenGate, AWS S3 or Snowflake environment. See [what is built and what is proposed](#built-vs-proposed).

New to GoldenGate terms such as *Extract*, *Replicat* or *lag*? Start with the [Glossary](GLOSSARY.md).

## Executive summary

GoldenGate Health Observer gives one read-only view of the health of an Oracle GoldenGate change-data-capture (CDC) pipeline. A collector turns GoldenGate status output into a standard health snapshot. A Go service applies written health rules and rates every process **OK**, **WARNING** or **CRITICAL**, with the reason in plain English. A web dashboard and a REST API show the result, worst problems first.

It is built on the principle that monitoring must never change what it monitors: it does not start, stop or restart GoldenGate processes, and it never writes to a source or target database.

## Business problem

In a typical GoldenGate production environment, confirming that a pipeline is healthy means checking five places by hand:

| Where | What is checked |
|---|---|
| Linux edge node | Log in to the server that runs GoldenGate |
| GGSCI | Process status, lag at checkpoint, time since checkpoint |
| GoldenGate report files | Why a process ABENDED or STOPPED |
| AWS S3 | Whether output files arrived on time |
| Snowflake | Whether Snowpipe loaded those files (COPY history) |

This creates three problems:

- **Slow to see.** An ABENDED Replicat or growing lag is only noticed when someone runs the next check.
- **Hard to compare.** Each engineer applies their own judgment on what lag or checkpoint age is "too much".
- **Easy to miss downstream.** GoldenGate can show RUNNING while files stop landing in S3 or Snowpipe falls behind.

## Today's manual process, and what this project covers

| # | Manual step | Current build |
|---|---|---|
| 1 | Log in to the Linux edge node | Still manual |
| 2 | Run `GGSCI> INFO ALL` | **Parsed** from saved output |
| 3 | Check lag and time since checkpoint | **Automated** with thresholds |
| 4 | Investigate ABENDED or STOPPED processes | **Flagged** with a reason; investigation stays with the DBA |
| 5 | Check trail file timestamps | Roadmap |
| 6 | Validate S3 file delivery | Roadmap |
| 7 | Check Snowpipe and COPY history | Roadmap |
| 8 | Write the daily health report | Roadmap |

## Proposed solution

```mermaid
flowchart LR
    A["Collect<br/>read-only"] --> B["Standardize<br/>JSON snapshot"] --> C["Evaluate<br/>health rules"] --> D["Present<br/>API + dashboard"] --> E["Alert<br/>Teams / email"]
    classDef built fill:#e6f4f1,stroke:#17776c,color:#0e1a2b
    classDef proposed fill:#fbf6ee,stroke:#b08443,stroke-dasharray:6 4,color:#0e1a2b
    class A,B,C,D built
    class E proposed
```

Solid = built. Dashed = proposed.

**Design principles**

- Read-only monitoring, least-privilege access
- No automatic restarts; no changes to source or target databases
- Configuration from environment variables; no hard-coded credentials
- No confidential data, real hostnames or bucket names in the repository

## Built vs proposed

| Built and tested | Proposed |
|---|---|
| Go REST API: `/healthz`, `/api/health`, `/api/summary`, `/api/assessment` | Live connection to any GoldenGate, S3 or Snowflake system |
| Health rules: OK / WARNING / CRITICAL with reasons | Scheduled collection (cron or systemd timer) |
| Stale-snapshot detection | Microsoft Teams and email alerts with deduplication |
| Thresholds from environment variables, validated at startup | History, lag charts, `/api/history` |
| Read-only GGSCI `INFO ALL` parser (Classic and Microservices-style output) | S3 freshness and Snowflake COPY history collectors |
| Responsive dashboard: worst first, filters, 30-second refresh | Single sign-on, strict token parsing, audit logs |
| Dockerfile with non-root container | AWS deployment (ECS Fargate, load balancer, Secrets Manager) |
| GitHub Actions: gofmt, go vet, go test -race, go build | Docker build, vulnerability scanning, automated deployment |

## Expected benefits

These are expected, not measured. They should be confirmed in a non-production pilot.

**Business**
- One view of CDC health, from GoldenGate to Snowflake
- Consistent, written rules instead of individual judgment
- Earlier sight of delays that affect downstream reporting
- A read-only design that is easy to approve and audit

**Operational**
- Problems sorted worst first, each with its reason
- A stopped collector is detected automatically (stale data)
- Thresholds tuned per environment without code changes
- A standard JSON format that alerting and history can build on

**What a pilot would measure:** time to detect an ABENDED process; minutes spent on the daily health check; issues found by the dashboard before users report them.

## Risks and limitations

**Current limitations**
- Synthetic data only; no live connections
- The collector runs on demand; there is no scheduler yet
- Reads `INFO ALL` only: no report-file, discard-file or trail-file checks
- Microservices output format has not been verified on a real deployment
- No history: the dashboard shows the latest snapshot only

**Rollout risks and mitigations**

| Risk | Mitigation |
|---|---|
| Access approval for GGSCI on edge nodes | Dedicated least-privilege OS account, read-only commands only |
| Alert fatigue | Tune thresholds per environment during the pilot |
| Collector failure | Already detected by the stale-data rule |
| Sensitive names in snapshots | Sanitize; keep data inside the client network |

## Future scope

See the [Roadmap](ROADMAP.md): security hardening, CI image scanning, history and alerting, S3 and Snowflake collectors, then GoldenGate Microservices REST API support, multiple deployments, DEV / QA / PROD views and role-based access.
