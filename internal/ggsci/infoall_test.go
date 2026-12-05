package ggsci

import (
	"os"
	"strings"
	"testing"

	"github.com/gmallepa/goldengate-health-observer/internal/observer"
)

func parseFile(t *testing.T, path string, opts Options) []observer.Process {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	got, err := ParseInfoAll(f, opts)
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	return got
}

func byName(ps []observer.Process) map[string]observer.Process {
	m := map[string]observer.Process{}
	for _, p := range ps {
		m[p.Name] = p
	}
	return m
}

func TestParseClassicFixture(t *testing.T) {
	got := parseFile(t, "../../sample/ggsci/info_all_classic.txt", Options{Pumps: []string{"pmpsrc1"}})
	if len(got) != 7 { // MANAGER + 6 groups; JAGENT ignored
		t.Fatalf("got %d processes: %+v", len(got), got)
	}
	m := byName(got)
	checks := []struct {
		name, typ, status string
		lag, since        int64
	}{
		{"MANAGER", "MANAGER", "RUNNING", 0, 0},
		{"EXTSRC1", "EXTRACT", "RUNNING", 1, 4},
		{"PMPSRC1", "PUMP", "RUNNING", 0, 3},
		{"RINVNTY", "REPLICAT", "RUNNING", 95, 40},
		{"RPAYMNT", "REPLICAT", "ABENDED", 0, 4320},
		{"RRETURN", "REPLICAT", "STOPPED", 0, 190},
	}
	for _, c := range checks {
		p, ok := m[c.name]
		if !ok {
			t.Fatalf("%s missing", c.name)
		}
		if p.Type != c.typ || p.Status != c.status || p.LagSeconds != c.lag || p.CheckpointAgeSeconds != c.since {
			t.Fatalf("%s = %+v, want type=%s status=%s lag=%d since=%d", c.name, p, c.typ, c.status, c.lag, c.since)
		}
	}
	if _, ok := m["JAGENT"]; ok {
		t.Fatal("JAGENT should be ignored")
	}
}

func TestParseMicroservicesStyleFixture(t *testing.T) {
	m := byName(parseFile(t, "../../sample/ggsci/info_all_microservices.txt", Options{}))
	if len(m) != 3 {
		t.Fatalf("got %d processes: %+v", len(m), m)
	}
	// Multi-word Type column ("PARALLEL NONINTEGRATED") must not shift the lag columns.
	if p := m["RPAYMNT"]; p.Status != "ABENDED" || p.CheckpointAgeSeconds != 26*3600+15*60+3 {
		t.Fatalf("RPAYMNT = %+v", p)
	}
	if p := m["EXTSRC1"]; p.LagSeconds != 2 || p.CheckpointAgeSeconds != 5 {
		t.Fatalf("EXTSRC1 = %+v", p)
	}
}

func TestParseErrors(t *testing.T) {
	cases := map[string]string{
		"empty":            "",
		"only banner":      "GGSCI (host) 1> info all\nProgram Status Group Lag at Chkpt Time Since Chkpt\n",
		"bad lag":          "REPLICAT RUNNING R1 0:0:1 00:00:01\n",
		"bad minutes":      "REPLICAT RUNNING R1 00:61:00 00:00:01\n",
		"missing lag":      "REPLICAT RUNNING R1\n",
		"unknown status":   "REPLICAT BROKEN R1 00:00:00 00:00:01\n",
		"bad manager line": "MANAGER SLEEPING\n",
	}
	for name, in := range cases {
		if _, err := ParseInfoAll(strings.NewReader(in), Options{}); err == nil {
			t.Fatalf("%s: expected an error", name)
		}
	}
}

func TestParsedOutputPassesObserverRules(t *testing.T) {
	got := parseFile(t, "../../sample/ggsci/info_all_classic.txt", Options{Pumps: []string{"PMPSRC1"}})
	sev := map[string]observer.Severity{}
	for _, p := range got {
		sev[p.Name] = observer.EvaluateProcess(p, observer.DefaultThresholds()).Severity
	}
	if sev["RPAYMNT"] != observer.SeverityCritical || sev["RINVNTY"] != observer.SeverityWarning || sev["RORDERS"] != observer.SeverityOK {
		t.Fatalf("unexpected severities: %v", sev)
	}
}
