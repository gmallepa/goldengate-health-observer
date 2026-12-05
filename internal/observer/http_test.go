package observer

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
