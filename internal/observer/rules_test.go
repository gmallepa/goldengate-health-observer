package observer

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestEvaluateProcess(t *testing.T) {
	th := DefaultThresholds() // lag 60/300, checkpoint 120/600
	cases := []struct {
		name       string
		p          Process
		want       Severity
		wantReason string
	}{
		{"healthy running", Process{Name: "R1", Status: "RUNNING", LagSeconds: 5, CheckpointAgeSeconds: 10, S3Delivery: "Healthy", SnowflakeIngest: "Current"}, SeverityOK, ""},
		{"lowercase running is fine", Process{Name: "R1", Status: "running"}, SeverityOK, ""},
		{"abended is critical", Process{Name: "R1", Status: "ABENDED"}, SeverityCritical, "ABENDED"},
		{"stopped is warning", Process{Name: "R1", Status: "STOPPED"}, SeverityWarning, "STOPPED"},
		{"unknown status is warning", Process{Name: "R1", Status: "STARTING"}, SeverityWarning, "unrecognized status"},
		{"lag at warning boundary", Process{Name: "R1", Status: "RUNNING", LagSeconds: 60}, SeverityWarning, "lag 60s"},
		{"lag just below warning", Process{Name: "R1", Status: "RUNNING", LagSeconds: 59}, SeverityOK, ""},
		{"lag critical", Process{Name: "R1", Status: "RUNNING", LagSeconds: 300}, SeverityCritical, "critical threshold"},
		{"checkpoint warning", Process{Name: "R1", Status: "RUNNING", CheckpointAgeSeconds: 120}, SeverityWarning, "time since checkpoint"},
		{"checkpoint critical", Process{Name: "R1", Status: "RUNNING", CheckpointAgeSeconds: 601}, SeverityCritical, "time since checkpoint"},
		{"s3 delayed", Process{Name: "R1", Status: "RUNNING", S3Delivery: "Delayed"}, SeverityWarning, "S3 delivery delayed"},
		{"s3 missing", Process{Name: "R1", Status: "RUNNING", S3Delivery: "missing"}, SeverityCritical, "S3 delivery missing"},
		{"snowflake failed", Process{Name: "R1", Status: "RUNNING", SnowflakeIngest: "FAILED"}, SeverityCritical, "Snowflake ingestion failed"},
		{"unknown downstream value is never silently OK", Process{Name: "R1", Status: "RUNNING", SnowflakeIngest: "Weird"}, SeverityWarning, "unrecognized value"},
		{"N/A downstream ignored", Process{Name: "E1", Status: "RUNNING", S3Delivery: "N/A"}, SeverityOK, ""},
		{"worst rule wins", Process{Name: "R1", Status: "STOPPED", LagSeconds: 400}, SeverityCritical, "lag 400s"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := EvaluateProcess(tc.p, th)
			if got.Severity != tc.want {
				t.Fatalf("severity = %v, want %v (reasons %v)", got.Severity, tc.want, got.Reasons)
			}
			if tc.wantReason == "" && len(got.Reasons) != 0 {
				t.Fatalf("expected no reasons, got %v", got.Reasons)
			}
			if tc.wantReason != "" && !strings.Contains(strings.Join(got.Reasons, "|"), tc.wantReason) {
				t.Fatalf("reasons %v do not mention %q", got.Reasons, tc.wantReason)
			}
		})
	}
}

func TestAssessCountsSortsAndStaleness(t *testing.T) {
	updated := time.Date(2026, 12, 4, 18, 0, 0, 0, time.UTC)
	s := Snapshot{Environment: "DEMO", UpdatedAt: updated, Processes: []Process{
		{Name: "ROK", Status: "RUNNING", CheckpointAgeSeconds: 5},
		{Name: "RSTOP", Status: "STOPPED", CheckpointAgeSeconds: 50},
		{Name: "RABEND", Status: "ABENDED", CheckpointAgeSeconds: 900},
	}}

	fresh := Assess(s, DefaultThresholds(), updated.Add(30*time.Second))
	if fresh.Summary.OK != 1 || fresh.Summary.Warning != 1 || fresh.Summary.Critical != 1 {
		t.Fatalf("unexpected counts: %+v", fresh.Summary)
	}
	if fresh.Summary.Total != 3 || fresh.Summary.Running != 1 || fresh.Summary.Unhealthy != 2 {
		t.Fatalf("original summary fields changed: %+v", fresh.Summary)
	}
	if fresh.Summary.MaxCheckpointAgeSeconds != 900 {
		t.Fatalf("max checkpoint = %d", fresh.Summary.MaxCheckpointAgeSeconds)
	}
	if fresh.Stale || fresh.Overall != SeverityCritical || fresh.SnapshotAgeSeconds != 30 {
		t.Fatalf("unexpected overall: stale=%v overall=%v age=%d", fresh.Stale, fresh.Overall, fresh.SnapshotAgeSeconds)
	}
	if fresh.Processes[0].Name != "RABEND" || fresh.Processes[2].Name != "ROK" {
		t.Fatalf("processes not sorted worst-first: %s, %s, %s", fresh.Processes[0].Name, fresh.Processes[1].Name, fresh.Processes[2].Name)
	}

	allOK := Snapshot{Environment: "DEMO", UpdatedAt: updated, Processes: []Process{{Name: "ROK", Status: "RUNNING"}}}
	stale := Assess(allOK, DefaultThresholds(), updated.Add(2*time.Hour))
	if !stale.Stale || stale.Overall != SeverityCritical || !strings.Contains(stale.OverallReasons[0], "stale") {
		t.Fatalf("expected stale critical, got stale=%v overall=%v reasons=%v", stale.Stale, stale.Overall, stale.OverallReasons)
	}

	disabled := DefaultThresholds()
	disabled.StaleAfterSeconds = 0
	if a := Assess(allOK, disabled, updated.Add(2*time.Hour)); a.Stale || a.Overall != SeverityOK {
		t.Fatalf("stale check should be disabled, got stale=%v overall=%v", a.Stale, a.Overall)
	}

	future := Assess(allOK, DefaultThresholds(), updated.Add(-10*time.Minute))
	if future.Overall != SeverityWarning {
		t.Fatalf("future timestamp should warn, got %v", future.Overall)
	}
}

func TestThresholdsFromEnv(t *testing.T) {
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

	got, err := ThresholdsFromEnv(env(nil))
	if err != nil || got != DefaultThresholds() {
		t.Fatalf("defaults: %+v %v", got, err)
	}
	got, err = ThresholdsFromEnv(env(map[string]string{"OBSERVER_LAG_WARN_SECONDS": "30", "OBSERVER_STALE_AFTER_SECONDS": "0"}))
	if err != nil || got.LagWarnSeconds != 30 || got.StaleAfterSeconds != 0 {
		t.Fatalf("override: %+v %v", got, err)
	}
	for _, bad := range []map[string]string{
		{"OBSERVER_LAG_WARN_SECONDS": "abc"},
		{"OBSERVER_LAG_WARN_SECONDS": "-5"},
		{"OBSERVER_LAG_WARN_SECONDS": "0"},
		{"OBSERVER_LAG_WARN_SECONDS": "900"}, // above critical (300)
		{"OBSERVER_CHECKPOINT_WARN_SECONDS": "700"},
	} {
		if _, err := ThresholdsFromEnv(env(bad)); err == nil {
			t.Fatalf("expected error for %v", bad)
		}
	}
}

func TestSeverityJSON(t *testing.T) {
	b, err := json.Marshal(map[string]Severity{"a": SeverityOK, "b": SeverityWarning, "c": SeverityCritical})
	if err != nil || string(b) != `{"a":"OK","b":"WARNING","c":"CRITICAL"}` {
		t.Fatalf("got %s %v", b, err)
	}
}
