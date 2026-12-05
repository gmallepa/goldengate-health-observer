package observer

import (
	"crypto/subtle"
	"encoding/json"
	"io/fs"
	"net/http"
	"strings"

	"github.com/gmallepa/goldengate-health-observer/web"
)

type Handler struct{ path, token string }

func NewHandler(path, token string) http.Handler {
	h := &Handler{path: path, token: token}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", h.health)
	mux.HandleFunc("GET /api/summary", h.summary)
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
func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	if s, ok := h.read(w, r); ok {
		writeJSON(w, http.StatusOK, s)
	}
}
func (h *Handler) summary(w http.ResponseWriter, r *http.Request) {
	if s, ok := h.read(w, r); ok {
		writeJSON(w, http.StatusOK, Summarize(s))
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
		if r.URL.Path == "/api/health" || r.URL.Path == "/api/summary" {
			w.Header().Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(w, r)
	})
}
