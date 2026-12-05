# GoldenGate Health Observer

A portfolio-ready **Go observability dashboard** for Oracle GoldenGate CDC pipelines, Amazon S3 delivery and Snowflake ingestion using **fictional demonstration data**.

> This is an educational, standalone portfolio demonstration—not a production deployment or export of customer infrastructure. No production credentials, endpoints or reports are provided. Actual GoldenGate, S3 and Snowflake integrations are architectural extension points, not implemented live connectors.

## Features

- Responsive dark-mode interface displaying process statuses, replication lag, checkpoint age, and synthetic S3/Snowflake delivery indicators.
- Search and status filters, manual refresh and 30-second automatic refresh.
- Go standard-library API serving a local JSON snapshot.
- Lightweight local demo collector, Dockerfile, Go unit tests, and GitHub Actions CI.
- No external Go dependencies.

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

### Update the sample timestamp

```bash
go run ./cmd/collector -input sample/health.json -output /tmp/observer-snapshot.json
OBSERVER_DATA_FILE=/tmp/observer-snapshot.json go run ./cmd/server
```

The collector merely timestamps a fictional fixture; it has no live database, cloud or production access.

## API

| Route | Description |
|---|---|
| `GET /healthz` | Server liveness |
| `GET /api/health` | Full demonstration snapshot |
| `GET /api/summary` | Aggregate health counts and lag |

Try `curl http://localhost:8080/api/summary`.

## Configuration

| Environment variable | Default | Purpose |
|---|---|---|
| `LISTEN_ADDR` | `:8080` | HTTP listen interface |
| `OBSERVER_DATA_FILE` | `sample/health.json` | File containing snapshot JSON |
| `OBSERVER_API_TOKEN` | unset | Optional bearer-token protection for API endpoints |

**Security note:** The bundled browser dashboard does not attach bearer tokens. If `OBSERVER_API_TOKEN` is set, API requests from the unmodified browser client will be rejected. For non-demo deployments, use an authenticated reverse proxy or adapt the frontend and require TLS. Never publish real customer telemetry or secrets.

## Development and tests

```bash
gofmt -w ./cmd ./internal ./web
go test -race ./...
go vet ./...
go build ./...
```

## Next steps (not yet implemented)

1. Approved, read-only import of sanitized GoldenGate health snapshots.
2. S3 object freshness and Snowflake ingestion freshness checks.
3. Configurable lag thresholds, STOPPED/ABENDED alerting and stale-data detection.
4. Identity-based authentication, TLS, audit trails and retention controls.
5. Container deployment and integration testing with non-production services.

## Project layout

```text
cmd/server/           Go API and embedded dashboard
cmd/collector/        Local synthetic snapshot timestamp refresh
internal/observer/    JSON model, validation, HTTP routes and tests
web/                  Responsive HTML, CSS and JavaScript UI
sample/               Fictional data
.github/workflows/    Automated checks
```

## License

MIT — see [LICENSE](LICENSE).
