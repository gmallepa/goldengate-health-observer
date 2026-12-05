package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/gmallepa/goldengate-health-observer/internal/observer"
)

// This synthetic collector is safe to run for portfolio demonstrations.
// It never connects to a production GoldenGate, S3, or Snowflake endpoint.
func main() {
	source := flag.String("input", "sample/health.json", "sample JSON fixture to read")
	target := flag.String("output", "", "output JSON path (defaults to stdout)")
	flag.Parse()
	s, err := observer.Load(*source)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	s.UpdatedAt = time.Now().UTC()
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	b = append(b, '\n')
	if *target == "" {
		os.Stdout.Write(b)
		return
	}
	if err := os.WriteFile(*target, b, 0600); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
