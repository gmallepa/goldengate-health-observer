# Security

This project is a portfolio prototype that runs on synthetic data. It is not hardened for production yet. This page lists, openly, what is in place and what is still missing.

## Principles

- **Read-only.** The API accepts only `GET`. The collector reads existing text and never executes GoldenGate commands.
- **No remediation.** The tool never starts, stops or restarts GoldenGate processes and never writes to source or target databases.
- **Least privilege.** Any future collector uses the narrowest access possible (list-only S3, read-only Snowflake role, read-only GGSCI account).
- **No secrets or real infrastructure in Git.** All data in this repository is synthetic; process names are generic; configuration comes from environment variables.

## In place today

| Control | Where |
|---|---|
| GET-only routes; other methods return 405 | `internal/observer/http.go` |
| Optional bearer token, constant-time comparison | `internal/observer/http.go` |
| `Content-Security-Policy` (self only, no inline script), `X-Frame-Options: DENY`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer` | `internal/observer/http.go` |
| `Cache-Control: no-store` on API responses | `internal/observer/http.go` |
| Dashboard writes text with `textContent`, never `innerHTML` (no script injection from data) | `web/app.js` |
| Input validation of every snapshot; invalid data returns 503 | `internal/observer/model.go` |
| Invalid alert thresholds stop startup | `cmd/server/main.go` |
| Snapshot files written atomically with `0600` permissions | `cmd/collector/main.go` |
| Container runs as a non-root user (uid 10001); static binary | `Dockerfile` |
| `.env` files, logs and archives excluded from Git | `.gitignore` |
| No external Go dependencies (smaller supply-chain surface) | `go.mod` |

## Known gaps (Phase 3 — security hardening)

| Gap | Planned fix |
|---|---|
| The dashboard cannot send the API token, so enabling the token blocks the dashboard | Single sign-on in front of the app (load balancer or reverse proxy with OIDC) |
| Token parsing accepts a header without the `Bearer ` prefix | Require the exact `Bearer` scheme |
| No TLS in the application | Terminate TLS at the load balancer or proxy |
| No request or audit logging | Structured logs (`log/slog`) with user, route and result |
| Only a read-header timeout; no write/idle timeouts or graceful shutdown | Full server timeouts and graceful shutdown |
| No vulnerability scanning | `govulncheck` and container image scanning in CI |

Do not expose the current build to the internet without a protecting proxy.

## Handling real data

If you adapt this project to a real environment:

- Keep snapshots inside your network; do not commit them.
- Review process names, hostnames and paths in snapshots before sharing screenshots.
- Store tokens and keys in a secrets manager, never in `.env` files on shared machines.

## Reporting a vulnerability

Please use GitHub's **Security → Report a vulnerability** (private vulnerability reporting) on this repository, or open an issue without sensitive details and ask for a private channel.
