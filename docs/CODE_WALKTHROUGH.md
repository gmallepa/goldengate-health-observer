# Code Walkthrough

Every file in the repository: why it exists, what goes in and comes out, and how it relates to GoldenGate operations.

## Programs

### `cmd/server/main.go`
- **Why:** entry point for the web service.
- **In → out:** environment variables (`LISTEN_ADDR`, `OBSERVER_DATA_FILE`, `OBSERVER_API_TOKEN`, `OBSERVER_*` thresholds) → a running HTTP server.
- **How:** loads thresholds with `observer.ThresholdsFromEnv`, exits if they are invalid, builds the handler with `observer.NewHandlerWithConfig`, and starts `http.Server` with a 5-second read-header timeout.

### `cmd/collector/main.go`
- **Why:** produces the health snapshot, the read-only replacement for "run GGSCI and copy results into a report".
- **In → out:** a JSON fixture (mode 1) or `INFO ALL` text from a file or standard input (mode 2) → snapshot JSON on standard output or in a file.
- **How:** `run()` parses flags, calls `ggsci.ParseInfoAll` in mode 2, stamps `updated_at`, and writes with `writeAtomic` (temp file, `0600`, rename). Logic lives in `run()` so it can be tested. See [COLLECTOR.md](COLLECTOR.md).

### `cmd/collector/main_test.go`
Tests both modes, standard input, file permissions and error cases, and checks that collector output passes the server's own `observer.Load` validation.

## Packages

### `internal/ggsci/infoall.go`
- **Why:** turns GGSCI / Admin Client `INFO ALL` text into structured records.
- **In → out:** text → `[]observer.Process` (Manager, Extract, Pump, Replicat).
- **How:** splits each line into fields; keeps `MANAGER`, `EXTRACT`, `REPLICAT`; skips banners, prompts, headers and support services; reads the last two fields as `HH:MM:SS` lag and time since checkpoint; labels groups listed in `Options.Pumps` as `PUMP`. Unknown statuses and malformed times are errors.

### `internal/ggsci/infoall_test.go`
Parses the Classic and Microservices-style fixtures, checks every field, rejects malformed input, and runs parsed output through the health rules.

### `internal/observer/model.go`
- **Why:** defines the data and validates it.
- **Types:** `Process` (name, type, status, lag, checkpoint age, trail, S3 and Snowflake status), `Snapshot` (environment, timestamp, processes), `Summary` (counts and maxima).
- **`Load(path)`:** reads and validates a snapshot (required fields, non-negative numbers, known type, unique names).
- **`Summarize(s)`:** counts RUNNING versus not RUNNING and finds the maximum lag.

### `internal/observer/rules.go`
- **Why:** the health rules — the core of the project. See [HEALTH_RULES.md](HEALTH_RULES.md).
- **Types:** `Severity` (OK, WARNING, CRITICAL; serialized as text), `Thresholds`, `ProcessHealth`, `Assessment`.
- **`ThresholdsFromEnv`:** reads and validates the five threshold variables.
- **`EvaluateProcess`:** applies status, lag, checkpoint and downstream rules to one process.
- **`Assess(snapshot, thresholds, now)`:** evaluates every process, counts severities, checks staleness and clock skew, and sorts worst first. Time is passed in, so tests are deterministic.

### `internal/observer/http.go`
- **Why:** the REST API and dashboard host. See [API.md](API.md).
- **Routes:** `GET /healthz`, `/api/health`, `/api/summary`, `/api/assessment`, and `/` for the embedded web files.
- **How:** each API call loads the snapshot fresh from disk, checks the optional bearer token, and writes JSON. A middleware adds security headers to every response.

### `internal/observer/*_test.go`
- `model_test.go` — summary counts, invalid data, bad type, duplicate names, and that `sample/health.json` stays valid.
- `rules_test.go` — every rule at its boundary, staleness, clock skew, sorting, threshold parsing and JSON output.
- `http_test.go` — authentication, missing data (503), `/api/assessment` and `/api/summary` content, cache headers.

## Web dashboard (`web/`)

| File | Role |
|---|---|
| `index.html` | Layout: sidebar, freshness badge, five KPI cards, process table, filters, pipeline diagram |
| `style.css` | Dark, responsive design (desktop, tablet, phone) |
| `app.js` | Fetches `/api/assessment` every 30 seconds; renders KPIs, badge and table; filters by name, health and status; keeps the last good data if a refresh fails. It does no health math of its own. |
| `embed.go` | `//go:embed` places the three files inside the Go binary |

## Data

| File | Content |
|---|---|
| `sample/health.json` | 12 fictional processes: 2 Extracts, 2 Pumps, 8 Replicats (one ABENDED, one STOPPED, one lagging) |
| `sample/ggsci/info_all_classic.txt` | Synthetic Classic GGSCI `INFO ALL` session |
| `sample/ggsci/info_all_microservices.txt` | Synthetic Admin Client output with a Type column |

## Build and delivery

| File | Role |
|---|---|
| `.github/workflows/ci.yml` | GitHub Actions: checkout, `gofmt` check, `go vet`, `go test -race`, `go build` |
| `Dockerfile` | Multi-stage build to a small Alpine image running as non-root user 10001 |
| `.dockerignore` | Keeps Git data, docs-only files, logs and `.env` out of the image build |
| `.env.example` | Every configuration variable with its default |
| `.gitignore` | Excludes `.env`, logs, build output and archives |
| `go.mod` | Module definition; Go 1.22; no external dependencies |
| `LICENSE` | MIT |

## Running the checks locally

```bash
gofmt -l ./cmd ./internal ./web   # prints nothing when formatted
go vet ./...
go test -race -cover ./...
go build ./...
```
