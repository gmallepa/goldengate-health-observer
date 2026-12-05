package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gmallepa/goldengate-health-observer/internal/observer"
)

func main() {
	path := env("OBSERVER_DATA_FILE", "sample/health.json")
	addr := env("LISTEN_ADDR", ":8080")
	thresholds, err := observer.ThresholdsFromEnv(os.Getenv)
	if err != nil {
		// Fail fast: a typo in an alert threshold must not silently fall back.
		log.Fatalf("invalid threshold configuration: %v", err)
	}
	handler := observer.NewHandlerWithConfig(observer.Config{
		DataFile:   path,
		Token:      os.Getenv("OBSERVER_API_TOKEN"),
		Thresholds: thresholds,
	})
	server := &http.Server{Addr: addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("GoldenGate Health Observer listening on %s (data: %s, thresholds: %+v)", addr, path, thresholds)
	log.Fatal(server.ListenAndServe())
}
func env(key, fallback string) string {
	if s := os.Getenv(key); s != "" {
		return s
	}
	return fallback
}
