# Roadmap

Each phase is proven before the next starts. Security comes before new data sources on purpose: nothing should touch a real environment until access and logging are right.

| Phase | Goal | Status |
|---|---|---|
| 0 | Repository cleanup; generic synthetic data with Extracts, Pumps, ABENDED and lagging examples | **Done** |
| 1 | Health rules (OK / WARNING / CRITICAL with reasons), configurable thresholds, stale-data detection, `/api/assessment` | **Done** |
| 2 | Read-only GGSCI `INFO ALL` parser; collector modes; atomic writes | **Done** |
| 3 | Security hardening: SSO in front of the dashboard, strict bearer parsing, server timeouts, graceful shutdown, structured audit logging | Next |
| 4 | DevOps: Docker build and `govulncheck` in CI, container `HEALTHCHECK`, Docker Compose | Planned |
| 5 | History store, lag charts, `/api/history`, Microsoft Teams and email alerts with deduplication, scheduled collection | Planned |
| 6 | S3 object freshness and missing-file detection; Snowflake COPY history and Snowpipe status — against non-production accounts | Planned |
| Later | GoldenGate Microservices REST API, multiple deployments, DEV / QA / PROD selector, role-based access, report-file analysis, trail-file monitoring, Prometheus metrics, AWS deployment with Terraform | Future scope |

Phases 0–2 were implemented in [pull request #2](https://github.com/gmallepa/goldengate-health-observer/pull/2).

## Deliberately deferred

Terraform, Prometheus, Grafana and role-based access control are useful, but they add complexity without visible value until there is a deployed service to manage. They follow the first working deployment.

## Acceptance criteria for the next phase (Phase 3)

- Requests without valid authentication cannot read `/api/*`; the dashboard still works through single sign-on.
- `Authorization` values without the `Bearer ` scheme are rejected (test included).
- Every API request is logged with time, route, status and caller identity.
- The server shuts down gracefully and has read, write and idle timeouts.
- All existing tests still pass; CI stays green.
