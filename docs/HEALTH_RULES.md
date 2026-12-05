# Health Rules

The rules turn a GoldenGate DBA's daily judgment into code, so every environment is judged the same way. They live in [`internal/observer/rules.go`](../internal/observer/rules.go) and are covered by table-driven tests in [`rules_test.go`](../internal/observer/rules_test.go).

## Severity per process

| Severity | Any of these |
|---|---|
| **CRITICAL** | Status `ABENDED` · lag at checkpoint ≥ critical threshold · time since checkpoint ≥ critical threshold · S3 or Snowflake status `Failed`, `Missing` or `Error` |
| **WARNING** | Status `STOPPED` (may be planned) or any unrecognized status such as `STARTING` · lag ≥ warning threshold · time since checkpoint ≥ warning threshold · S3 or Snowflake status `Delayed`, `Pending`, `Partial`, `Behind` or any unrecognized value |
| **OK** | None of the above |

- The **worst matching rule wins**, and **every** matching rule is listed as a reason.
- Status and downstream values are compared case-insensitively. Empty or `N/A` downstream values are ignored (Extracts and Pumps have no S3 or Snowflake step).
- An unrecognized value is never silently OK.

## Overall verdict

The overall verdict is the worst process severity, with two extra checks on the snapshot itself:

| Check | Result |
|---|---|
| Snapshot older than `OBSERVER_STALE_AFTER_SECONDS` | Overall **CRITICAL**, `stale: true`, reason states the age and the limit |
| Snapshot timestamp more than 1 minute in the future | Overall at least **WARNING**: check the collector's clock |

Why stale data is critical: if the collector stops, every number on the screen may be wrong. A monitor that silently shows old data is worse than no monitor.

## Thresholds

| Variable | Default | Meaning |
|---|---|---|
| `OBSERVER_LAG_WARN_SECONDS` | `60` | Lag at checkpoint for WARNING |
| `OBSERVER_LAG_CRITICAL_SECONDS` | `300` | Lag at checkpoint for CRITICAL |
| `OBSERVER_CHECKPOINT_WARN_SECONDS` | `120` | Time since checkpoint for WARNING |
| `OBSERVER_CHECKPOINT_CRITICAL_SECONDS` | `600` | Time since checkpoint for CRITICAL |
| `OBSERVER_STALE_AFTER_SECONDS` | `600` | Snapshot age for STALE (CRITICAL); `0` turns the check off |

The defaults are conservative starting points, not recommendations for any specific environment. Tune them per environment.

The server **refuses to start** if a value is not a whole number, is negative, if a warning threshold is zero, or if a warning threshold is greater than its critical threshold:

```text
$ OBSERVER_LAG_WARN_SECONDS=900 go run ./cmd/server
invalid threshold configuration: lag warning threshold (900) exceeds critical threshold (300)
```

## Worked examples (from the bundled sample)

| Process | Data | Severity | Reasons |
|---|---|---|---|
| RPAYMNT | ABENDED, checkpoint 4320 s, S3 Missing, Snowflake Failed | CRITICAL | ABENDED; checkpoint ≥ 600 s; S3 missing; Snowflake failed |
| RINVNTY | RUNNING, lag 95 s, Snowflake Delayed | WARNING | lag ≥ 60 s; Snowflake delayed |
| RRETURN | STOPPED, checkpoint 190 s, S3 and Snowflake Delayed | WARNING | STOPPED; checkpoint ≥ 120 s; S3 delayed; Snowflake delayed |
| RORDERS | RUNNING, lag 0 s, checkpoint 7 s, Healthy / Current | OK | — |

## Why STOPPED is only a warning

A STOPPED process may be planned maintenance; an ABENDED process never is. If a stopped process is left too long, its time since checkpoint crosses the critical threshold and it becomes CRITICAL automatically.
