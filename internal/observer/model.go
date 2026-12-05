package observer

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

type Process struct {
	Name                 string `json:"name"`
	Type                 string `json:"type"`
	Status               string `json:"status"`
	LagSeconds           int64  `json:"lag_seconds"`
	CheckpointAgeSeconds int64  `json:"checkpoint_age_seconds"`
	Trail                string `json:"trail,omitempty"`
	S3Delivery           string `json:"s3_delivery,omitempty"`
	SnowflakeIngest      string `json:"snowflake_ingest,omitempty"`
}
type Snapshot struct {
	Environment string    `json:"environment"`
	UpdatedAt   time.Time `json:"updated_at"`
	Processes   []Process `json:"processes"`
}
type Summary struct {
	Total         int       `json:"total"`
	Running       int       `json:"running"`
	Unhealthy     int       `json:"unhealthy"`
	MaxLagSeconds int64     `json:"max_lag_seconds"`
	LastUpdate    time.Time `json:"last_update"`

	// Filled in by Assess (rules.go); zero when only Summarize is used.
	OK                      int   `json:"ok"`
	Warning                 int   `json:"warning"`
	Critical                int   `json:"critical"`
	MaxCheckpointAgeSeconds int64 `json:"max_checkpoint_age_seconds"`
}

// validTypes are the GoldenGate program types the observer understands.
// An empty type is accepted for backward compatibility with older snapshots.
var validTypes = map[string]bool{"": true, "EXTRACT": true, "PUMP": true, "REPLICAT": true, "MANAGER": true}

func Load(path string) (Snapshot, error) {
	var s Snapshot
	b, err := os.ReadFile(path)
	if err != nil {
		return s, fmt.Errorf("read snapshot: %w", err)
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return s, fmt.Errorf("decode snapshot: %w", err)
	}
	if s.UpdatedAt.IsZero() {
		return s, errors.New("updated_at is required")
	}
	if s.Environment == "" {
		return s, errors.New("environment is required")
	}
	if s.Processes == nil {
		return s, errors.New("processes is required")
	}
	seen := make(map[string]bool, len(s.Processes))
	for i, p := range s.Processes {
		if p.Name == "" || p.Status == "" || p.LagSeconds < 0 || p.CheckpointAgeSeconds < 0 {
			return s, fmt.Errorf("invalid process at index %d", i)
		}
		if !validTypes[strings.ToUpper(p.Type)] {
			return s, fmt.Errorf("process %q has unsupported type %q", p.Name, p.Type)
		}
		key := strings.ToUpper(p.Name)
		if seen[key] {
			return s, fmt.Errorf("duplicate process name %q", p.Name)
		}
		seen[key] = true
	}
	return s, nil
}
func Summarize(s Snapshot) Summary {
	out := Summary{Total: len(s.Processes), LastUpdate: s.UpdatedAt}
	for _, p := range s.Processes {
		if strings.EqualFold(p.Status, "RUNNING") {
			out.Running++
		} else {
			out.Unhealthy++
		}
		if p.LagSeconds > out.MaxLagSeconds {
			out.MaxLagSeconds = p.LagSeconds
		}
	}
	return out
}
