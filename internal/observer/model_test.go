package observer

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSummarize(t *testing.T) {
	s := Snapshot{UpdatedAt: time.Now(), Processes: []Process{{Name: "a", Status: "RUNNING", LagSeconds: 3}, {Name: "b", Status: "ABENDED", LagSeconds: 15}, {Name: "c", Status: "STOPPED", LagSeconds: 1}}}
	got := Summarize(s)
	if got.Total != 3 || got.Running != 1 || got.Unhealthy != 2 || got.MaxLagSeconds != 15 {
		t.Fatalf("unexpected summary: %+v", got)
	}
}
func TestLoadInvalid(t *testing.T) {
	f := filepath.Join(t.TempDir(), "snapshot.json")
	if err := os.WriteFile(f, []byte(`{"environment":"demo","updated_at":"2026-12-04T00:00:00Z","processes":[{"name":"p","status":"RUNNING","lag_seconds":-1}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(f); err == nil {
		t.Fatal("expected validation error")
	}
}
