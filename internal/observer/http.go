package observer

import (
	"crypto/subtle"
	"encoding/json"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"github.com/gmallepa/goldengate-health-observer/web"
)

// Config holds everything the HTTP handler needs. Zero values get safe defaults.
type Config struct {
	DataFile   string
	Token      string
	Thresholds Thresholds
	// Now returns the current time; tests replace it with a fixed clock.
	Now func() time.Time
}

type Handler struct {
	path, token string
	thresholds  Thresholds
	now         func() time.Time
}

// NewHandler keeps the original signature and uses default thresholds.
func NewHandler(path, token string) http.Handler {
	return NewHandlerWithConfig(Config{DataFile: path, Token: token})
}

// NewHandlerWithConfig builds the router: read-only GET routes, the embedded
// dashboard, and security headers on every response.
func NewHandlerWithConfig(c Config) http.Handler {
	if c.Thresholds == (Thresholds{}) {
		c.Thresholds = DefaultThresholds()
	}
	if c.Now == nil {
		c.Now = time.Now
	}
	h := &Handler{path: c.DataFile, token: c.Token, thresholds: c.Thresholds, now: c.Now}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", h.health)
	mux.HandleFunc("GET /api/summary", h.summary)
	mux.HandleFunc("GET /api/assessment", h.assessment)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok\n"))
	})
	static, _ := fs.Sub(web.Assets, ".")
	mux.Handle("GET /", http.FileServer(http.FS(static)))
	return withHeaders(mux)
}
func (h *Handler) authorized(r *http.Request) bool {
	if h.token == "" {
		return true
	}
	auth := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	return subtle.ConstantTimeCompare([]byte(auth), []byte(h.token)) == 1
}
func (h *Handler) read(w http.ResponseWriter, r *http.Request) (Snapshot, bool) {
	if !h.authorized(r) {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return Snapshot{}, false
	}
	s, err := Load(h.path)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "snapshot unavailable")
		return Snapshot{}, false
	}
	return s, true
}

// health returns the raw snapshot exactly as collected (unchanged behaviour).
func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	if s, ok := h.read(w, r); ok {
		writeJSON(w, http.StatusOK, s)
	}
}

// SummaryResponse is the original summary plus the rule-based verdict.
// All original fields keep their names and meaning.
type SummaryResponse struct {
	Summary
	Overall            Severity `json:"overall"`
	Stale              bool     `json:"stale"`
	SnapshotAgeSeconds int64    `json:"snapshot_age_seconds"`
}

func (h *Handler) summary(w http.ResponseWriter, r *http.Request) {
	if s, ok := h.read(w, r); ok {
		a := Assess(s, h.thresholds, h.now())
		writeJSON(w, http.StatusOK, SummaryResponse{Summary: a.Summary, Overall: a.Overall, Stale: a.Stale, SnapshotAgeSeconds: a.SnapshotAgeSeconds})
	}
}

// assessment returns every process with its severity and reasons; the
// dashboard uses only this endpoint so its numbers always match the API.
func (h *Handler) assessment(w http.ResponseWriter, r *http.Request) {
	if s, ok := h.read(w, r); ok {
		writeJSON(w, http.StatusOK, Assess(s, h.thresholds, h.now()))
	}
}
func writeJSON(w http.ResponseWriter, code int, x any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(x)
}
func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}
func withHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; connect-src 'self'; img-src 'self' data:; object-src 'none'; base-uri 'none'")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(w, r)
	})
}
