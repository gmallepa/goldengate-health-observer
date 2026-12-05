# REST API

All endpoints are read-only `GET` requests that return JSON. Any other method returns `405`; unknown paths return `404`.

| Endpoint | Returns | Typical consumer |
|---|---|---|
| `GET /healthz` | `ok` (plain text) — the server process is alive | Container or load-balancer health probe |
| `GET /api/health` | The raw snapshot exactly as collected | Integrations, debugging |
| `GET /api/summary` | Counts, maximum lag, overall verdict, stale flag | Monitoring tools, status pages |
| `GET /api/assessment` | Every process with severity, reasons and thresholds | The dashboard |

## Authentication

If `OBSERVER_API_TOKEN` is set, every `/api/` route requires:

```
Authorization: Bearer <token>
```

The token is compared in constant time. `/healthz` and the dashboard files are not protected.

> **Known limitation:** the bundled dashboard does not send a token, so setting `OBSERVER_API_TOKEN` stops the dashboard from loading data. For a real deployment, put single sign-on in front (load balancer or reverse proxy). This is planned for Phase 3 — see [SECURITY.md](SECURITY.md).

## Response headers

Every response carries `Content-Security-Policy`, `X-Frame-Options: DENY`, `X-Content-Type-Options: nosniff` and `Referrer-Policy: no-referrer`. API responses add `Cache-Control: no-store`.

## Errors

| Code | Body | When |
|---|---|---|
| 401 | `{"error":"unauthorized"}` | Token configured and missing or wrong |
| 503 | `{"error":"snapshot unavailable"}` | Snapshot file missing, unreadable or invalid |

## `GET /api/summary`

Real output from the bundled sample data:

```json
{
  "total": 12,
  "running": 10,
  "unhealthy": 2,
  "max_lag_seconds": 95,
  "last_update": "2026-12-05T03:19:08.468515821Z",
  "ok": 9,
  "warning": 2,
  "critical": 1,
  "max_checkpoint_age_seconds": 4320,
  "overall": "CRITICAL",
  "stale": false,
  "snapshot_age_seconds": 5
}
```

| Field | Meaning |
|---|---|
| `total`, `running`, `unhealthy` | Process counts; `unhealthy` = status is not RUNNING |
| `max_lag_seconds` | Highest lag at checkpoint across all processes |
| `last_update` | Snapshot timestamp |
| `ok`, `warning`, `critical` | Process counts by health-rule severity |
| `max_checkpoint_age_seconds` | Longest time since checkpoint |
| `overall` | Worst severity, including the stale-data check |
| `stale`, `snapshot_age_seconds` | Whether the snapshot is older than the limit, and its age |

The first five fields are the original API; the rest were added without changing them, so existing consumers keep working.

## `GET /api/assessment`

Real output, shortened to the first two processes:

```json
{
  "environment": "DEMO",
  "updated_at": "2026-12-05T03:19:08.468515821Z",
  "evaluated_at": "2026-12-05T03:19:13.570058912Z",
  "snapshot_age_seconds": 5,
  "stale": false,
  "overall": "CRITICAL",
  "overall_reasons": ["1 process(es) critical", "2 process(es) need attention"],
  "summary": { "total": 12, "running": 10, "unhealthy": 2, "max_lag_seconds": 95, "ok": 9, "warning": 2, "critical": 1, "max_checkpoint_age_seconds": 4320 },
  "thresholds": {
    "lag_warn_seconds": 60,
    "lag_critical_seconds": 300,
    "checkpoint_warn_seconds": 120,
    "checkpoint_critical_seconds": 600,
    "stale_after_seconds": 600
  },
  "processes": [
    {
      "name": "RPAYMNT",
      "type": "REPLICAT",
      "status": "ABENDED",
      "lag_seconds": 0,
      "checkpoint_age_seconds": 4320,
      "trail": "./dirdat/p2",
      "s3_delivery": "Missing",
      "snowflake_ingest": "Failed",
      "severity": "CRITICAL",
      "reasons": [
        "process ABENDED — review the report file (VIEW REPORT) and discard file",
        "time since checkpoint 4320s ≥ critical threshold 600s",
        "S3 delivery missing",
        "Snowflake ingestion failed"
      ]
    },
    {
      "name": "RINVNTY",
      "type": "REPLICAT",
      "status": "RUNNING",
      "lag_seconds": 95,
      "checkpoint_age_seconds": 40,
      "trail": "./dirdat/p1",
      "s3_delivery": "Healthy",
      "snowflake_ingest": "Delayed",
      "severity": "WARNING",
      "reasons": ["lag 95s ≥ warning threshold 60s", "Snowflake ingestion delayed"]
    }
  ]
}
```

Processes are sorted worst first, then by name.

## `GET /api/health`

Returns the snapshot file as collected. Format:

```json
{
  "environment": "DEMO",
  "updated_at": "2026-12-04T18:00:00Z",
  "processes": [
    {
      "name": "EXTSRC1",
      "type": "EXTRACT",
      "status": "RUNNING",
      "lag_seconds": 1,
      "checkpoint_age_seconds": 4,
      "trail": "./dirdat/e1"
    }
  ]
}
```

### Snapshot validation rules

A snapshot is rejected (HTTP 503) if:

- `environment` or `updated_at` is missing, or `processes` is absent
- a process has no `name` or `status`, or a negative `lag_seconds` / `checkpoint_age_seconds`
- `type` is not one of `EXTRACT`, `PUMP`, `REPLICAT`, `MANAGER` (empty is allowed)
- two processes share a name (case-insensitive)

## Try it

```bash
curl -s http://localhost:8080/api/summary
curl -s http://localhost:8080/api/assessment
curl -s -H "Authorization: Bearer $OBSERVER_API_TOKEN" http://localhost:8080/api/summary
```
