# Demo Walkthrough

A 5-minute guided tour. Everything uses the synthetic data in this repository.

**Requirements:** Go 1.22 or newer (or Docker). Run commands from the repository root.

## 1. Start with the bundled sample — stale data on purpose

```bash
go run ./cmd/server
```

Open <http://localhost:8080>. The sample file has a fixed timestamp, so the dashboard reports **STALE DATA** and the overall verdict is **CRITICAL**. The collector has not run, so the tool refuses to present the data as current.

![Stale data detection](images/stale-data.png)

Stop the server with `Ctrl+C`.

## 2. Fresh data

```bash
go run ./cmd/collector -input sample/health.json -output /tmp/snap.json
OBSERVER_DATA_FILE=/tmp/snap.json go run ./cmd/server
```

![Dashboard with fresh data](images/dashboard.png)

What to look at:

- **Badge:** `DATA FRESH`. **Overall:** CRITICAL. **KPIs:** 12 processes — 9 healthy, 2 warning, 1 critical.
- **RPAYMNT** is listed first: ABENDED, with the reason "review the report file (VIEW REPORT) and discard file".
- **RINVNTY** is RUNNING but WARNING: lag 95 s is over the 60 s threshold, and Snowflake ingestion is delayed.
- **RRETURN** is STOPPED: a WARNING, because a stop may be planned.
- Try the **Health** and **Status** filters and the search box.

## 3. Parse GGSCI output

Leave the server running. In a second terminal:

```bash
cat sample/ggsci/info_all_classic.txt
go run ./cmd/collector -ggsci-file sample/ggsci/info_all_classic.txt \
  -environment QA -pumps PMPSRC1 -output /tmp/snap.json
```

Refresh the browser. The server reads the file on every request, so the dashboard now shows environment **QA**, the **MANAGER** process, and **PMPSRC1** as a **PUMP**.

![Dashboard built from GGSCI output](images/ggsci-mode.png)

## 4. Call the API

```bash
curl -s http://localhost:8080/api/summary
curl -s http://localhost:8080/api/assessment
```

See [API.md](API.md) for the fields.

## 5. Safe configuration

Stop the server and start it with an invalid threshold:

```bash
OBSERVER_LAG_WARN_SECONDS=900 go run ./cmd/server
```

```text
invalid threshold configuration: lag warning threshold (900) exceeds critical threshold (300)
```

A typo in an alert threshold stops the server instead of silently weakening monitoring.

## With Docker

```bash
docker build -t goldengate-health-observer .
docker run --rm -p 8080:8080 goldengate-health-observer
```

The image contains the bundled sample, so it starts in the stale-data state from step 1.

## On a phone

The dashboard is responsive; the table scrolls sideways on small screens.

<img src="images/mobile.png" alt="Dashboard on a mobile screen" width="240">
