# Frequently Asked Questions

**Is this connected to a real GoldenGate, S3 or Snowflake environment?**
No. It runs on synthetic data. The collector can parse real `INFO ALL` output, but it has not been run against any live system. A non-production pilot is the proposed next step.

**Can it change or restart GoldenGate processes?**
No, by design. The API accepts only `GET` requests, and the collector never executes GGSCI; it reads text that already exists. Restarting a process stays a human decision.

**How would it get `INFO ALL` output on a real server?**
An approved read-only job on the edge node runs `echo "info all" | $OGG_HOME/ggsci` and pipes the output to the collector (`-ggsci-file -` reads standard input). It needs only an OS account allowed to run GGSCI read commands. See [COLLECTOR.md](COLLECTOR.md). Scheduling is on the roadmap.

**Does it support GoldenGate Microservices?**
The parser handles the Admin Client layout, including its extra Type column, and skips service rows such as `ADMINSRVR`. This was tested on synthetic output only and must be verified on a real Microservices deployment. Using the Microservices REST API directly is future scope.

**Why Go?**
One static binary with nothing to install at runtime, a strong standard library for HTTP and JSON, and simple concurrency for parallel collectors later. The project uses no external Go dependencies, which keeps security review small.

**Why is STOPPED a warning and not critical?**
STOPPED can be planned maintenance; ABENDED never is. If a stopped process stays down long enough, its time since checkpoint crosses the critical threshold and it becomes CRITICAL automatically.

**What happens if the collector stops?**
The stale-data rule catches it. If the snapshot is older than the limit (600 seconds by default), the overall verdict becomes CRITICAL and the dashboard shows how old the data is.

**Can the thresholds be changed?**
Yes, per environment, through five environment variables such as `OBSERVER_LAG_WARN_SECONDS`. Invalid values stop the server from starting. See [HEALTH_RULES.md](HEALTH_RULES.md).

**How is it secured?**
See [SECURITY.md](SECURITY.md) for the controls in place and the known gaps that Phase 3 addresses.

**Where would it run in AWS?**
Proposed: ECS Fargate in a private subnet, behind a load balancer with TLS and single sign-on. The edge node pushes snapshots to an encrypted S3 prefix, so AWS needs no inbound access to GoldenGate. Not deployed. See [ARCHITECTURE.md](ARCHITECTURE.md#7-aws-deployment-architecture-proposed).

**How will it check S3 and Snowflake?**
Proposed collectors: S3 object listing for freshness and missing files with a list-only IAM role, and Snowflake COPY history and Snowpipe status through a read-only role. Results fill the `s3_delivery` and `snowflake_ingest` fields that the rules already evaluate.

**How is it tested?**
GitHub Actions runs `gofmt`, `go vet`, `go test -race` and `go build` on every push and pull request. Statement coverage is about 96% for the rules and parser packages and about 82% for the collector.

**How much time does it save?**
That has not been measured, so no number is claimed. A pilot would measure time to detect an ABENDED process, time spent on the daily health check, and issues found before users report them.

**Why not just use Grafana or Oracle Enterprise Manager?**
Those are strong display and alerting tools. This project's focus is GoldenGate-specific health rules and an end-to-end view down to S3 and Snowflake. Its JSON API could feed Grafana later.

**Can I use this code?**
Yes, under the [MIT License](../LICENSE).
