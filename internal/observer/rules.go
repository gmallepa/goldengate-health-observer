package observer

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Severity is the health verdict for one process or for the whole snapshot.
// Higher values are worse, so the overall verdict is simply the maximum.
type Severity int

const (
	SeverityOK Severity = iota
	SeverityWarning
	SeverityCritical
)

func (s Severity) String() string {
	switch s {
	case SeverityWarning:
		return "WARNING"
	case SeverityCritical:
		return "CRITICAL"
	default:
		return "OK"
	}
}

// MarshalText makes Severity appear as "OK", "WARNING" or "CRITICAL" in JSON.
func (s Severity) MarshalText() ([]byte, error) { return []byte(s.String()), nil }

// Thresholds are the alerting limits a GoldenGate DBA would normally keep in a
// runbook. All values are in seconds. StaleAfterSeconds = 0 disables the
// stale-snapshot check.
type Thresholds struct {
	LagWarnSeconds        int64 `json:"lag_warn_seconds"`
	LagCriticalSeconds    int64 `json:"lag_critical_seconds"`
	CheckpointWarnSeconds int64 `json:"checkpoint_warn_seconds"`
	CheckpointCritSeconds int64 `json:"checkpoint_critical_seconds"`
	StaleAfterSeconds     int64 `json:"stale_after_seconds"`
}

// DefaultThresholds are conservative starting values; every environment
// should tune them through environment variables.
func DefaultThresholds() Thresholds {
	return Thresholds{
		LagWarnSeconds:        60,
		LagCriticalSeconds:    300,
		CheckpointWarnSeconds: 120,
		CheckpointCritSeconds: 600,
		StaleAfterSeconds:     600,
	}
}

// ThresholdsFromEnv starts from DefaultThresholds and overrides any value whose
// environment variable is set. getenv is os.Getenv in production and a map
// lookup in tests.
func ThresholdsFromEnv(getenv func(string) string) (Thresholds, error) {
	t := DefaultThresholds()
	fields := []struct {
		key string
		dst *int64
	}{
		{"OBSERVER_LAG_WARN_SECONDS", &t.LagWarnSeconds},
		{"OBSERVER_LAG_CRITICAL_SECONDS", &t.LagCriticalSeconds},
		{"OBSERVER_CHECKPOINT_WARN_SECONDS", &t.CheckpointWarnSeconds},
		{"OBSERVER_CHECKPOINT_CRITICAL_SECONDS", &t.CheckpointCritSeconds},
		{"OBSERVER_STALE_AFTER_SECONDS", &t.StaleAfterSeconds},
	}
	for _, f := range fields {
		raw := strings.TrimSpace(getenv(f.key))
		if raw == "" {
			continue
		}
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v < 0 {
			return t, fmt.Errorf("%s must be a non-negative integer, got %q", f.key, raw)
		}
		*f.dst = v
	}
	return t, t.Validate()
}

// Validate rejects threshold combinations that would make the rules meaningless.
func (t Thresholds) Validate() error {
	if t.LagWarnSeconds <= 0 || t.CheckpointWarnSeconds <= 0 {
		return fmt.Errorf("warning thresholds must be greater than zero")
	}
	if t.LagWarnSeconds > t.LagCriticalSeconds {
		return fmt.Errorf("lag warning threshold (%d) exceeds critical threshold (%d)", t.LagWarnSeconds, t.LagCriticalSeconds)
	}
	if t.CheckpointWarnSeconds > t.CheckpointCritSeconds {
		return fmt.Errorf("checkpoint warning threshold (%d) exceeds critical threshold (%d)", t.CheckpointWarnSeconds, t.CheckpointCritSeconds)
	}
	return nil
}

// ProcessHealth is one process plus the verdict and the human-readable reasons.
type ProcessHealth struct {
	Process
	Severity Severity `json:"severity"`
	Reasons  []string `json:"reasons"`
}

// Assessment is the full, evaluated view returned by GET /api/assessment.
type Assessment struct {
	Environment        string          `json:"environment"`
	UpdatedAt          time.Time       `json:"updated_at"`
	EvaluatedAt        time.Time       `json:"evaluated_at"`
	SnapshotAgeSeconds int64           `json:"snapshot_age_seconds"`
	Stale              bool            `json:"stale"`
	Overall            Severity        `json:"overall"`
	OverallReasons     []string        `json:"overall_reasons"`
	Summary            Summary         `json:"summary"`
	Thresholds         Thresholds      `json:"thresholds"`
	Processes          []ProcessHealth `json:"processes"`
}

// Downstream status words, compared case-insensitively. Anything not listed
// is reported as a WARNING so an unexpected value is never silently "OK".
var (
	downstreamOK       = map[string]bool{"HEALTHY": true, "CURRENT": true, "OK": true, "DELIVERED": true, "LOADED": true}
	downstreamWarning  = map[string]bool{"DELAYED": true, "PENDING": true, "PARTIAL": true, "BEHIND": true}
	downstreamCritical = map[string]bool{"FAILED": true, "MISSING": true, "ERROR": true}
)

// EvaluateProcess applies the rules to a single process.
func EvaluateProcess(p Process, t Thresholds) ProcessHealth {
	h := ProcessHealth{Process: p, Reasons: []string{}}
	raise := func(s Severity, reason string) {
		if s > h.Severity {
			h.Severity = s
		}
		h.Reasons = append(h.Reasons, reason)
	}

	switch strings.ToUpper(p.Status) {
	case "RUNNING":
	case "ABENDED":
		raise(SeverityCritical, "process ABENDED — review the report file (VIEW REPORT) and discard file")
	case "STOPPED":
		raise(SeverityWarning, "process STOPPED — confirm whether this is planned maintenance")
	default:
		raise(SeverityWarning, fmt.Sprintf("unrecognized status %q", p.Status))
	}

	switch {
	case p.LagSeconds >= t.LagCriticalSeconds:
		raise(SeverityCritical, fmt.Sprintf("lag %ds ≥ critical threshold %ds", p.LagSeconds, t.LagCriticalSeconds))
	case p.LagSeconds >= t.LagWarnSeconds:
		raise(SeverityWarning, fmt.Sprintf("lag %ds ≥ warning threshold %ds", p.LagSeconds, t.LagWarnSeconds))
	}

	switch {
	case p.CheckpointAgeSeconds >= t.CheckpointCritSeconds:
		raise(SeverityCritical, fmt.Sprintf("time since checkpoint %ds ≥ critical threshold %ds", p.CheckpointAgeSeconds, t.CheckpointCritSeconds))
	case p.CheckpointAgeSeconds >= t.CheckpointWarnSeconds:
		raise(SeverityWarning, fmt.Sprintf("time since checkpoint %ds ≥ warning threshold %ds", p.CheckpointAgeSeconds, t.CheckpointWarnSeconds))
	}

	checkDownstream := func(label, value string) {
		v := strings.ToUpper(strings.TrimSpace(value))
		switch {
		case v == "" || v == "N/A" || downstreamOK[v]:
		case downstreamCritical[v]:
			raise(SeverityCritical, fmt.Sprintf("%s %s", label, strings.ToLower(v)))
		case downstreamWarning[v]:
			raise(SeverityWarning, fmt.Sprintf("%s %s", label, strings.ToLower(v)))
		default:
			raise(SeverityWarning, fmt.Sprintf("%s reported unrecognized value %q", label, value))
		}
	}
	checkDownstream("S3 delivery", p.S3Delivery)
	checkDownstream("Snowflake ingestion", p.SnowflakeIngest)

	return h
}

// Assess evaluates every process and the freshness of the snapshot itself.
// now is passed in (instead of calling time.Now) so tests are deterministic.
func Assess(s Snapshot, t Thresholds, now time.Time) Assessment {
	a := Assessment{
		Environment:    s.Environment,
		UpdatedAt:      s.UpdatedAt,
		EvaluatedAt:    now.UTC(),
		Summary:        Summarize(s),
		Thresholds:     t,
		Processes:      make([]ProcessHealth, 0, len(s.Processes)),
		OverallReasons: []string{},
	}
	age := now.Sub(s.UpdatedAt)
	a.SnapshotAgeSeconds = int64(age / time.Second)

	for _, p := range s.Processes {
		h := EvaluateProcess(p, t)
		switch h.Severity {
		case SeverityCritical:
			a.Summary.Critical++
		case SeverityWarning:
			a.Summary.Warning++
		default:
			a.Summary.OK++
		}
		if p.CheckpointAgeSeconds > a.Summary.MaxCheckpointAgeSeconds {
			a.Summary.MaxCheckpointAgeSeconds = p.CheckpointAgeSeconds
		}
		if h.Severity > a.Overall {
			a.Overall = h.Severity
		}
		a.Processes = append(a.Processes, h)
	}
	if a.Summary.Critical > 0 {
		a.OverallReasons = append(a.OverallReasons, fmt.Sprintf("%d process(es) critical", a.Summary.Critical))
	}
	if a.Summary.Warning > 0 {
		a.OverallReasons = append(a.OverallReasons, fmt.Sprintf("%d process(es) need attention", a.Summary.Warning))
	}

	// A stale snapshot means the collector itself has stopped: every number on
	// the screen may be wrong, so this is always CRITICAL.
	if t.StaleAfterSeconds > 0 && a.SnapshotAgeSeconds > t.StaleAfterSeconds {
		a.Stale = true
		a.Overall = SeverityCritical
		a.OverallReasons = append([]string{fmt.Sprintf("monitoring data is stale: last snapshot %s old (limit %ds)", age.Round(time.Second), t.StaleAfterSeconds)}, a.OverallReasons...)
	}
	if age < -time.Minute {
		if a.Overall < SeverityWarning {
			a.Overall = SeverityWarning
		}
		a.OverallReasons = append(a.OverallReasons, "snapshot timestamp is in the future — check collector clock")
	}

	// Worst first, then alphabetical, so the operator reads the problems first.
	sort.SliceStable(a.Processes, func(i, j int) bool {
		if a.Processes[i].Severity != a.Processes[j].Severity {
			return a.Processes[i].Severity > a.Processes[j].Severity
		}
		return a.Processes[i].Name < a.Processes[j].Name
	})
	return a
}
