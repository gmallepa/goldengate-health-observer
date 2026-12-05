# GoldenGate Health Observer

A portfolio-ready **Go observability dashboard** for Oracle GoldenGate CDC pipelines, Amazon S3 delivery and Snowflake ingestion using **fictional demonstration data**.

> This is an educational, standalone portfolio demonstration—not a production deployment or export of customer infrastructure. No production credentials, endpoints or reports are provided. Actual GoldenGate, S3 and Snowflake integrations are architectural extension points, not implemented live connectors.

## Features

- **Rule-based health assessment**: every Extract, Pump and Replicat is rated OK / WARNING / CRITICAL with plain-English reasons (ABENDED, STOPPED, lag at checkpoint, time since checkpoint, S3 delivery, Snowflake ingestion).
- **Stale-data detection**: if the snapshot stops updating, the whole dashboard turns CRITICAL instead of showing old numbers as current.
- **Read-only GGSCI parser**: converts saved `INFO ALL` output (Classic, and Microservices-style with a Type column) into a health snapshot.
- Configurable thresholds through environment variables, validated at startup.
- Responsive dark-mode dashboard: worst-first table, health/status/name filters, manual and 30-second refresh.
- Go standard-library API, Dockerfile, unit tests and GitHub Actions CI. No external Go dependencies.

## Architecture

```mermaid
flowchart LR
    A[Source Database] --> B[Oracle GoldenGate CDC]
    B --> C[Trail / Replicat]
    C --> D[Amazon S3]
    D --> E[Snowpipe / Snowflake]
    C -. Synthetic snapshot .-> F[Go Observer API]
    F --> G[Browser Dashboard]
```

The demo reads a JSON fixture. **It does not connect to the external services shown above.**

## Run locally

Install **Go 1.22+** and run:

```bash
git clone https://github.com/gmallepa/goldengate-health-observer.git
cd goldengate-health-observer
go run ./cmd/server
```

Open **http://localhost:8080** in your browser.

Or use Docker:

```bash
docker build -t goldengate-health-observer .
docker run --rm -p 8080:8080 goldengate-health-observer
```

> The bundled `sample/health.json` has a fixed timestamp, so the dashboard will (correctly) report **STALE DATA**. That is the stale-data alert working. For a "fresh" demo, use one of the collector modes below.

### Collector mode 1 — re-date the JSON fixture

```bash
go run ./cmd/collector -input sample/health.json -output /tmp/observer-snapshot.json
OBSERVER_DATA_FILE=/tmp/observer-snapshot.json go run ./cmd/server
```

### Collector mode 2 — parse saved GGSCI `INFO ALL` output

```bash
go run ./cmd/collector \
  -ggsci-file sample/ggsci/info_all_classic.txt \
  -environment QA -pumps PMPSRC1 \
  -output /tmp/observer-snapshot.json
OBSERVER_DATA_FILE=/tmp/observer-snapshot.json go run ./cmd/server
```

`INFO ALL` lists Data Pumps as `EXTRACT`, so pump group names are passed with `-pumps`. `-ggsci-file -` reads from stdin. `JAGENT` and Microservices service rows (`ADMINSRVR`, `PMSRVR`, …) are ignored.

The collector **never executes GGSCI** and never starts, stops or changes anything. On an approved non-production host, an operator could produce the input with a read-only command such as `echo "info all" | $OGG_HOME/ggsci`. The files under `sample/ggsci/` are synthetic.

## API

| Route | Description |
|---|---|
| `GET /healthz` | Server liveness |
| `GET /api/health` | Raw snapshot exactly as collected |
| `GET /api/summary` | Counts and max lag (original fields) plus `ok`, `warning`, `critical`, `overall`, `stale`, `snapshot_age_seconds` |
| `GET /api/assessment` | Every process with `severity` and `reasons`, worst first, plus thresholds — used by the dashboard |

Try `curl http://localhost:8080/api/summary`.

## Configuration

| Environment variable | Default | Purpose |
|---|---|---|
| `LISTEN_ADDR` | `:8080` | HTTP listen interface |
| `OBSERVER_DATA_FILE` | `sample/health.json` | File containing snapshot JSON |
| `OBSERVER_API_TOKEN` | unset | Optional bearer-token protection for API endpoints |
| `OBSERVER_LAG_WARN_SECONDS` / `OBSERVER_LAG_CRITICAL_SECONDS` | `60` / `300` | Lag at checkpoint thresholds |
| `OBSERVER_CHECKPOINT_WARN_SECONDS` / `OBSERVER_CHECKPOINT_CRITICAL_SECONDS` | `120` / `600` | Time since checkpoint thresholds |
| `OBSERVER_STALE_AFTER_SECONDS` | `600` | Snapshot age that triggers STALE (CRITICAL); `0` disables |

### Health rules

| Condition | Severity |
|---|---|
| Status `ABENDED`; lag or time since checkpoint ≥ critical; S3/Snowflake `Failed`, `Missing`, `Error`; snapshot stale | CRITICAL |
| Status `STOPPED` (may be planned) or unrecognized; lag or checkpoint ≥ warning; S3/Snowflake `Delayed`, `Pending`, `Partial`, `Behind` or an unrecognized value | WARNING |
| Everything else | OK |

The worst matching rule wins, and every matching rule is listed as a reason.

**Security note:** The bundled browser dashboard does not attach bearer tokens. If `OBSERVER_API_TOKEN` is set, API requests from the unmodified browser client will be rejected. For non-demo deployments, use an authenticated reverse proxy or adapt the frontend and require TLS. Never publish real customer telemetry or secrets.

## Development and tests

```bash
gofmt -w ./cmd ./internal ./web
go test -race ./...
go vet ./...
go build ./...
```

## Next steps (not yet implemented)

1. Security hardening: strict bearer parsing, dashboard authentication, server timeouts, graceful shutdown, structured audit logging.
2. DevOps: Docker build and `govulncheck` in CI, container `HEALTHCHECK`, docker-compose.
3. Historical metrics, lag charts, and alert delivery (email / Microsoft Teams) with deduplication.
4. S3 object freshness and Snowflake COPY history / Snowpipe status collectors against non-production accounts.

## Project layout

```text
cmd/server/           Go API and embedded dashboard
cmd/collector/        Read-only collector: fixture re-date or GGSCI INFO ALL parsing
internal/observer/    JSON model, validation, health rules, HTTP routes and tests
internal/ggsci/       INFO ALL text parser and tests
web/                  Responsive HTML, CSS and JavaScript UI
sample/               Fictional snapshot and synthetic GGSCI output
.github/workflows/    Automated checks
```

## License

MIT — see [LICENSE](LICENSE).
