package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gmallepa/goldengate-health-observer/internal/observer"
)

var fixed = func() time.Time { return time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC) }

func TestFixtureModeRedatesSnapshot(t *testing.T) {
	out := filepath.Join(t.TempDir(), "snap.json")
	if err := run([]string{"-input", "../../sample/health.json", "-output", out}, nil, nil, fixed); err != nil {
		t.Fatal(err)
	}
	s, err := observer.Load(out)
	if err != nil {
		t.Fatal(err)
	}
	if !s.UpdatedAt.Equal(fixed()) || len(s.Processes) == 0 {
		t.Fatalf("unexpected snapshot: %+v", s)
	}
	info, _ := os.Stat(out)
	if info.Mode().Perm() != 0600 {
		t.Fatalf("permissions = %v, want 0600", info.Mode().Perm())
	}
}

func TestGGSCIModeProducesValidSnapshot(t *testing.T) {
	out := filepath.Join(t.TempDir(), "snap.json")
	args := []string{"-ggsci-file", "../../sample/ggsci/info_all_classic.txt", "-environment", "qa", "-pumps", "PMPSRC1", "-output", out}
	if err := run(args, nil, nil, fixed); err != nil {
		t.Fatal(err)
	}
	s, err := observer.Load(out) // same validation the server applies
	if err != nil {
		t.Fatalf("server would reject collector output: %v", err)
	}
	if s.Environment != "QA" || len(s.Processes) != 7 {
		t.Fatalf("unexpected snapshot: env=%s n=%d", s.Environment, len(s.Processes))
	}
	a := observer.Assess(s, observer.DefaultThresholds(), fixed())
	if a.Overall != observer.SeverityCritical || a.Stale {
		t.Fatalf("expected critical (ABENDED) and fresh, got %v stale=%v", a.Overall, a.Stale)
	}
}

func TestGGSCIModeFromStdin(t *testing.T) {
	var buf bytes.Buffer
	in := strings.NewReader("REPLICAT    RUNNING     R1     00:00:00      00:00:02\n")
	if err := run([]string{"-ggsci-file", "-"}, in, &buf, fixed); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), `"name": "R1"`) || !strings.Contains(buf.String(), `"environment": "DEMO"`) {
		t.Fatalf("unexpected output: %s", buf.String())
	}
}

func TestErrors(t *testing.T) {
	for name, args := range map[string][]string{
		"missing fixture": {"-input", "/does/not/exist.json"},
		"missing ggsci":   {"-ggsci-file", "/does/not/exist.txt"},
		"empty env":       {"-ggsci-file", "../../sample/ggsci/info_all_classic.txt", "-environment", " "},
		"bad flag":        {"-nope"},
	} {
		if err := run(args, nil, &bytes.Buffer{}, fixed); err == nil {
			t.Fatalf("%s: expected error", name)
		}
	}
}
