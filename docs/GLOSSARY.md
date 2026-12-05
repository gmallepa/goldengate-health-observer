# Glossary

Plain-English definitions of the terms used in this project.

| Term | Meaning |
|---|---|
| **CDC (Change Data Capture)** | Copying every insert, update and delete from a source database to other systems as it happens, instead of in nightly batches. |
| **Oracle GoldenGate** | Oracle's CDC product. It reads database changes and delivers them elsewhere. |
| **Extract** | The GoldenGate process that reads changes from the source database and writes them to trail files. |
| **Data Pump** | An Extract that reads local trail files and sends them to another server. `INFO ALL` lists it as `EXTRACT`. |
| **Replicat** | The GoldenGate process that reads trail files and applies or delivers the changes to the target. |
| **Manager** | The GoldenGate parent process that starts and supervises the others. |
| **Trail file** | GoldenGate's own file format for captured changes, stored in a directory such as `./dirdat`. |
| **Edge node** | The Linux server where GoldenGate trail files land and Replicats run in this architecture. |
| **GGSCI** | GoldenGate Software Command Interface, the command line used in Classic GoldenGate. |
| **Admin Client** | The command line used in GoldenGate Microservices (replaces GGSCI). |
| **INFO ALL** | The GGSCI / Admin Client command that lists every process with its status and lag. |
| **RUNNING / STOPPED / ABENDED** | Process states. STOPPED means stopped on purpose or by an operator; ABENDED means it ended abnormally because of an error. |
| **Lag at checkpoint** | How far behind the source a process was at its last checkpoint. Large lag means delayed data. |
| **Time since checkpoint** | How long since the process last recorded progress. A large value can mean the process is stuck or not running. |
| **Report file** | GoldenGate's per-process log (`VIEW REPORT <group>`), the first place to look when a process ABENDs. |
| **Discard file** | Where GoldenGate writes records it could not apply. |
| **AWS S3** | Amazon's object storage. Here it is the landing zone (Bronze layer) for files produced from GoldenGate. |
| **Snowflake** | A cloud data warehouse. |
| **Snowpipe** | Snowflake's service that loads new files from S3 automatically. |
| **COPY history** | Snowflake's record of which files were loaded, when, and with what errors. |
| **Bronze / Silver / Gold** | Layers of a data platform: raw data, cleaned data, business-ready data. |
| **Snapshot** | In this project: one JSON document describing the health of every process at one moment. |
| **Stale snapshot** | A snapshot older than the allowed limit, meaning the collector has probably stopped. |
| **Severity** | This project's verdict per process: OK, WARNING or CRITICAL. |
| **Threshold** | A configurable limit, for example "lag of 60 seconds or more is a warning". |
