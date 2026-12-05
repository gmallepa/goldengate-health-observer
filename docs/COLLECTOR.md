# Collector

The collector ([`cmd/collector`](../cmd/collector/main.go)) produces the JSON health snapshot that the server reads. It is **read-only**: it never runs GGSCI, never starts, stops or changes a process, and never connects to a database, S3 or Snowflake.

## Mode 1 — re-date the JSON fixture (demo)

```bash
go run ./cmd/collector -input sample/health.json -output /tmp/snap.json
```

Copies the fixture and sets `updated_at` to now, so the dashboard shows fresh data.

## Mode 2 — parse saved GGSCI `INFO ALL` output

```bash
go run ./cmd/collector \
  -ggsci-file sample/ggsci/info_all_classic.txt \
  -environment QA \
  -pumps PMPSRC1 \
  -output /tmp/snap.json
```

| Flag | Default | Purpose |
|---|---|---|
| `-input` | `sample/health.json` | Mode 1: JSON snapshot to re-date |
| `-ggsci-file` | (none) | Mode 2: file with `INFO ALL` output; `-` reads standard input |
| `-environment` | `DEMO` | Label shown on the dashboard, e.g. `DEV`, `QA`, `PROD` |
| `-pumps` | (none) | Comma-separated Extract group names that are Data Pumps |
| `-output` | standard output | Where to write the snapshot |

### What the parser reads

Input (Classic GGSCI):

```text
Program     Status      Group       Lag at Chkpt  Time Since Chkpt

MANAGER     RUNNING
JAGENT      STOPPED
EXTRACT     RUNNING     EXTSRC1     00:00:01      00:00:04
EXTRACT     RUNNING     PMPSRC1     00:00:00      00:00:03
REPLICAT    ABENDED     RPAYMNT     00:00:00      01:12:00
```

Output (one entry):

```json
{ "name": "RPAYMNT", "type": "REPLICAT", "status": "ABENDED", "lag_seconds": 0, "checkpoint_age_seconds": 4320 }
```

Rules the parser follows:

- `MANAGER`, `EXTRACT` and `REPLICAT` rows are kept. `JAGENT` and Microservices service rows (`ADMINSRVR`, `DISTSRVR`, `PMSRVR`, `RECVSRVR`) are skipped.
- Banners, prompts (`GGSCI (host) 1>`), headers and blank lines are skipped.
- The last two columns are always lag and time since checkpoint (`HH:MM:SS`; hours may exceed 24). This also handles the Microservices Admin Client's extra **Type** column, including multi-word types such as `PARALLEL NONINTEGRATED`.
- `INFO ALL` shows Data Pumps as `EXTRACT`, so pumps are named explicitly with `-pumps` rather than guessed from naming conventions.
- An unknown status, a malformed time, or a process row without lag columns is an error, not a silent skip. Output with no processes at all is an error.

> The Microservices-style fixture is synthetic. Verify the parser against real Admin Client output from your GoldenGate version, using non-production data, before relying on it.

### Safe write

With `-output`, the collector writes to a temporary file in the same folder and renames it into place, with `0600` permissions. The server therefore never reads a half-written snapshot.

## Producing the input on a real server (guidance)

On an **approved, non-production** edge node, an operator or a scheduled job with a least-privilege OS account can run a read-only command and pipe it to the collector:

```bash
echo "info all" | "$OGG_HOME/ggsci" \
  | ./collector -ggsci-file - -environment DEV -pumps PMPSRC1 -output /var/lib/observer/snapshot.json
```

This repository does not ship such a job, and nothing here has been run against a live environment. Scheduling (cron or a systemd timer) is on the [roadmap](ROADMAP.md).

## Not covered yet

Report files, discard files, trail file timestamps, `LAG` or `STATS` commands, S3 delivery and Snowflake ingestion are not collected yet. The snapshot already has `s3_delivery` and `snowflake_ingest` fields, and the health rules already evaluate them, so future collectors only need to fill them in.
