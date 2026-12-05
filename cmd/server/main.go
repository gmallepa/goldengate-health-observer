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
	handler := observer.NewHandler(path, os.Getenv("OBSERVER_API_TOKEN"))
	server := &http.Server{Addr: addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("GoldenGate Health Observer listening on %s (data: %s)", addr, path)
	log.Fatal(server.ListenAndServe())
}
func env(key, fallback string) string {
	if s := os.Getenv(key); s != "" {
		return s
	}
	return fallback
}
