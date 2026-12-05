package observer

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestHealthAndAuth(t *testing.T) {
	f := filepath.Join(t.TempDir(), "snapshot.json")
	if err := os.WriteFile(f, []byte(`{"environment":"DEMO","updated_at":"2026-12-04T00:00:00Z","processes":[{"name":"demo","status":"RUNNING","lag_seconds":0,"checkpoint_age_seconds":1}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	h := NewHandler(f, "secret")
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("got %d, want 401", w.Code)
	}
	req.Header.Set("Authorization", "Bearer secret")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"DEMO"`) {
		t.Fatalf("unexpected response: %d %s", w.Code, w.Body.String())
	}
}
func TestMissingData(t *testing.T) {
	h := NewHandler("/this/file/does/not/exist.json", "")
	req := httptest.NewRequest(http.MethodGet, "/api/summary", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("got %d, want 503", w.Code)
	}
}

func TestAssessmentAndSummaryEndpoints(t *testing.T) {
	f := filepath.Join(t.TempDir(), "snapshot.json")
	body := `{"environment":"DEMO","updated_at":"2026-12-04T00:00:00Z","processes":[` +
		`{"name":"ROK","type":"REPLICAT","status":"RUNNING","lag_seconds":0,"checkpoint_age_seconds":1},` +
		`{"name":"RBAD","type":"REPLICAT","status":"ABENDED","lag_seconds":0,"checkpoint_age_seconds":1}]}`
	if err := os.WriteFile(f, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	fixed := func() time.Time { return time.Date(2026, 12, 4, 0, 1, 0, 0, time.UTC) }
	h := NewHandlerWithConfig(Config{DataFile: f, Now: fixed})

	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/assessment", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("assessment: %d %s", w.Code, w.Body.String())
	}
	var a struct {
		Overall   string `json:"overall"`
		Stale     bool   `json:"stale"`
		Processes []struct {
			Name     string   `json:"name"`
			Severity string   `json:"severity"`
			Reasons  []string `json:"reasons"`
		} `json:"processes"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &a); err != nil {
		t.Fatal(err)
	}
	if a.Overall != "CRITICAL" || a.Stale || a.Processes[0].Name != "RBAD" || a.Processes[0].Severity != "CRITICAL" || len(a.Processes[0].Reasons) == 0 {
		t.Fatalf("unexpected assessment: %+v", a)
	}

	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/summary", nil))
	for _, field := range []string{`"total":2`, `"running":1`, `"unhealthy":1`, `"max_lag_seconds":0`, `"last_update"`, `"critical":1`, `"ok":1`, `"overall":"CRITICAL"`, `"snapshot_age_seconds":60`} {
		if !strings.Contains(w.Body.String(), field) {
			t.Fatalf("summary missing %s: %s", field, w.Body.String())
		}
	}
	if got := w.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q", got)
	}
}

func TestAssessmentRequiresTokenWhenConfigured(t *testing.T) {
	h := NewHandler("/does/not/matter.json", "secret")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/assessment", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("got %d, want 401", w.Code)
	}
}
