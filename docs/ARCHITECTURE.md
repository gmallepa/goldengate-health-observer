# Architecture

All diagrams below are rendered by GitHub. In every diagram, **solid boxes are built** and **dashed boxes are proposed**.

- [1. Target CDC pipeline being monitored](#1-target-cdc-pipeline-being-monitored)
- [2. High-level architecture](#2-high-level-architecture)
- [3. Low-level architecture (components)](#3-low-level-architecture-components)
- [4. Data flow and component interaction](#4-data-flow-and-component-interaction)
- [5. Monitoring and incident detection workflow](#5-monitoring-and-incident-detection-workflow)
- [6. Alerting workflow (proposed)](#6-alerting-workflow-proposed)
- [7. AWS deployment architecture (proposed)](#7-aws-deployment-architecture-proposed)
- [8. CI/CD workflow](#8-cicd-workflow)
- [9. Key design decisions](#9-key-design-decisions)

## 1. Target CDC pipeline being monitored

This is the enterprise pipeline the observer is designed for. The observer only reads from it.

```mermaid
flowchart LR
    SRC["Source database<br/>Oracle or SQL Server"] --> EXT["GoldenGate Extract"] --> PMP["Data Pump"] --> EDGE["Linux edge node<br/>trail files"] --> REP["GoldenGate Replicat"] --> S3["AWS S3<br/>Bronze"] --> PIPE["Snowpipe"] --> BR["Snowflake Bronze"] --> SV["Silver"] --> GD["Gold"]
```

## 2. High-level architecture

```mermaid
flowchart LR
    subgraph SOURCES["Sources - read only"]
        GG["GoldenGate<br/>Extract, Pump, Replicat"]
        S3["AWS S3 Bronze"]
        SF["Snowflake<br/>Snowpipe, COPY history"]
    end
    COL["Read-only collector<br/>GGSCI INFO ALL parser"]
    COL2["S3 and Snowflake<br/>collectors"]
    SNAP["Health snapshot<br/>standard JSON"]
    API["Go backend<br/>validate, rules, REST API"]
    UI["Web dashboard"]
    ALERT["Alerts<br/>Teams, email"]
    GG --> COL --> SNAP
    S3 -.-> COL2
    SF -.-> COL2
    COL2 -.-> SNAP
    SNAP --> API --> UI
    API -.-> ALERT
    classDef built fill:#e6f4f1,stroke:#17776c,color:#0e1a2b
    classDef proposed fill:#fbf6ee,stroke:#b08443,stroke-dasharray:6 4,color:#0e1a2b
    class COL,SNAP,API,UI built
    class COL2,ALERT proposed
```

The central design choice is the **standard JSON snapshot**. Every source is turned into the same format, so a new source only needs a new collector; the rules, API and dashboard do not change.

## 3. Low-level architecture (components)

The application is one Go module with no external dependencies. It builds two programs that share only the snapshot file.

```mermaid
flowchart TB
    subgraph COLLECTOR["cmd/collector - runs next to GoldenGate"]
        CMAIN["main.go<br/>flags, modes, atomic write"]
        PARSER["internal/ggsci<br/>ParseInfoAll"]
        CMAIN --> PARSER
    end
    FILE[("snapshot.json")]
    subgraph SERVER["cmd/server - runs anywhere"]
        SMAIN["main.go<br/>env config, thresholds"]
        HTTP["observer/http.go<br/>routes, auth, headers"]
        LOAD["observer/model.go<br/>Load and validate"]
        RULES["observer/rules.go<br/>Assess, severity, staleness"]
        WEB["web/<br/>embedded HTML, CSS, JS"]
        SMAIN --> HTTP
        HTTP --> LOAD --> RULES
        HTTP --> WEB
    end
    CMAIN -->|"write temp file + rename"| FILE
    FILE -->|"read on each request"| LOAD
```

| Component | Responsibility | Input → output |
|---|---|---|
| `cmd/collector` | Read-only collection | INFO ALL text or JSON fixture → snapshot file |
| `internal/ggsci` | Parse GGSCI `INFO ALL` | Text → Extract, Pump, Replicat, Manager records |
| `observer.Load` | Validate the snapshot | JSON file → Snapshot, or error (HTTP 503) |
| `observer.Assess` | Health rules and freshness | Snapshot + thresholds + clock → Assessment |
| `observer` HTTP handler | REST API, auth, security headers | GET request → JSON |
| `web` (embedded) | Dashboard | `/api/assessment` → KPIs, table, filters |
| `cmd/server` | Configure and start | Environment variables → HTTP server on `:8080` |

A line-by-line explanation of every file is in [CODE_WALKTHROUGH.md](CODE_WALKTHROUGH.md).

## 4. Data flow and component interaction

```mermaid
sequenceDiagram
    autonumber
    participant OP as Operator or scheduled job
    participant GG as GGSCI on edge node
    participant C as Collector
    participant F as snapshot.json
    participant S as Go server
    participant B as Browser dashboard
    OP->>GG: info all (read-only command)
    GG-->>OP: text output
    OP->>C: collector -ggsci-file output.txt
    C->>C: parse rows, convert lag times to seconds
    C->>F: write temp file, then atomic rename
    loop every 30 seconds
        B->>S: GET /api/assessment
        S->>F: read and validate snapshot
        S->>S: apply health rules and stale check
        S-->>B: JSON with severity and reasons
    end
```

Steps 1–3 happen outside this project today: the operator produces the `INFO ALL` text. The collector never runs GGSCI itself. Scheduling this flow is proposed.

## 5. Monitoring and incident detection workflow

```mermaid
flowchart TD
    A["Snapshot received"] --> B{"Valid JSON and fields?"}
    B -->|No| E1["HTTP 503<br/>dashboard keeps last good data"]
    B -->|Yes| C{"Snapshot older than limit?"}
    C -->|Yes| CR1["Overall CRITICAL<br/>monitoring data is stale"]
    C -->|No| D["Evaluate each process"]
    CR1 --> D
    D --> F{"ABENDED, critical lag or checkpoint,<br/>downstream Failed or Missing?"}
    F -->|Yes| CR2["Process CRITICAL"]
    F -->|No| G{"STOPPED, warning lag or checkpoint,<br/>downstream Delayed, unknown value?"}
    G -->|Yes| W["Process WARNING"]
    G -->|No| OK["Process OK"]
    CR2 --> H["Sort worst first, attach reasons"]
    W --> H
    OK --> H
    H --> I["Dashboard and API"]
    I --> J["DBA investigates<br/>VIEW REPORT, ggserr.log"]
```

Full rule details are in [HEALTH_RULES.md](HEALTH_RULES.md). The last step is a human decision by design: the observer never restarts processes.

## 6. Alerting workflow (proposed)

Not built. This is the proposed design for Phase 5.

```mermaid
flowchart LR
    A["New assessment"] --> B{"Severity changed<br/>for env + process + reason?"}
    B -->|No| Z["No alert<br/>deduplicated"]
    B -->|"Yes, worse"| C["Send alert<br/>Teams or email"]
    B -->|"Yes, back to OK"| D["Send recovery notice"]
    C --> E["Record alert history"]
    D --> E
    classDef proposed fill:#fbf6ee,stroke:#b08443,stroke-dasharray:6 4,color:#0e1a2b
    class A,B,C,D,E,Z proposed
```

- Deduplication key: environment + process + reason
- Alert on change of severity, not on every 30-second refresh
- Optional re-alert interval for issues that stay CRITICAL

## 7. AWS deployment architecture (proposed)

Not deployed. Proposed target design for discussion.

```mermaid
flowchart LR
    USER["Operators<br/>browser"] --> ALB["Application Load Balancer<br/>TLS, OIDC single sign-on"]
    subgraph ONPREM["Client network"]
        EDGE["Edge node<br/>scheduled read-only collector"]
    end
    subgraph AWS["AWS account - private subnets"]
        SNAP["S3 snapshot prefix<br/>encrypted, write-only role"]
        ECS["ECS Fargate<br/>Go observer"]
        SM["Secrets Manager<br/>API token, Snowflake key"]
        CW["CloudWatch<br/>logs, metrics, alarms"]
        BRONZE["S3 Bronze bucket<br/>list-only access"]
    end
    SF["Snowflake<br/>read-only role"]
    TEAMS["Teams or email"]
    EDGE -->|"push JSON"| SNAP
    ALB --> ECS
    SNAP --> ECS
    SM --> ECS
    ECS --> CW
    ECS -->|"freshness check"| BRONZE
    ECS -->|"COPY history"| SF
    ECS --> TEAMS
    classDef proposed fill:#fbf6ee,stroke:#b08443,stroke-dasharray:6 4,color:#0e1a2b
    class USER,ALB,EDGE,SNAP,ECS,SM,CW,BRONZE,SF,TEAMS proposed
```

Why this shape:

- **Push, not pull.** The edge node sends snapshots out, so nothing in AWS needs inbound network access to GoldenGate servers.
- **Least privilege.** The collector's role can only write one S3 prefix; the observer can only read it, list the Bronze bucket and read Snowflake history.
- **No secrets in code.** Tokens and keys live in Secrets Manager and are injected at runtime.
- Reading the snapshot from S3 (instead of a local file) is a small code change that is not built yet.

## 8. CI/CD workflow

```mermaid
flowchart LR
    subgraph BUILT["Built - GitHub Actions on every push and pull request"]
        A["Checkout"] --> B["gofmt check"] --> C["go vet"] --> D["go test -race"] --> E["go build"]
    end
    subgraph PROPOSED["Proposed - delivery pipeline"]
        F["Docker build"] --> G["govulncheck +<br/>image scan"] --> H["Push to ECR"] --> I["Deploy DEV<br/>smoke test"] --> J["Manual approval"] --> K["Deploy PROD"]
    end
    E -.-> F
    classDef built fill:#e6f4f1,stroke:#17776c,color:#0e1a2b
    classDef proposed fill:#fbf6ee,stroke:#b08443,stroke-dasharray:6 4,color:#0e1a2b
    class A,B,C,D,E built
    class F,G,H,I,J,K proposed
```

Rollback strategy (proposed): redeploy the previous image tag. Infrastructure as code (Terraform) follows the first working deployment.

## 9. Key design decisions

| Decision | Reason |
|---|---|
| Go standard library only | One static binary, small attack surface, nothing extra to patch or review |
| Snapshot file between collector and server | Collector runs next to GoldenGate; server runs anywhere; either can restart independently |
| Atomic write (temp file + rename) | The server never reads a half-written snapshot |
| Rules on the server, not in the browser | Dashboard, API and future alerts always agree |
| Stale data is CRITICAL | If the collector stops, every number on screen could be wrong |
| Unknown values are WARNING, never OK | An unexpected status must not look healthy |
| Invalid thresholds stop startup | A typo must not silently weaken monitoring |
| No automatic remediation | Restarting a replication process is a DBA decision |
