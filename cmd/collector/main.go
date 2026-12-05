package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gmallepa/goldengate-health-observer/internal/ggsci"
	"github.com/gmallepa/goldengate-health-observer/internal/observer"
)

// The collector is read-only. It has two modes:
//
//  1. Fixture mode (default): re-date a JSON snapshot for demonstrations.
//  2. GGSCI mode (-ggsci-file): parse saved INFO ALL output into a snapshot.
//
// It never runs GGSCI, never starts/stops processes, and never connects to
// a database, S3 or Snowflake.
func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, time.Now); err != nil {
		fmt.Fprintln(os.Stderr, "collector:", err)
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout io.Writer, now func() time.Time) error {
	fs := flag.NewFlagSet("collector", flag.ContinueOnError)
	source := fs.String("input", "sample/health.json", "fixture mode: JSON snapshot to re-date")
	ggsciFile := fs.String("ggsci-file", "", "GGSCI mode: saved INFO ALL output to parse ('-' reads stdin)")
	environment := fs.String("environment", "DEMO", "GGSCI mode: environment label, e.g. DEV, QA, PROD")
	pumps := fs.String("pumps", "", "GGSCI mode: comma-separated EXTRACT groups that are Data Pumps")
	target := fs.String("output", "", "output JSON path (defaults to stdout)")
	if err := fs.Parse(args); err != nil {
		return err
	}

	var s observer.Snapshot
	if *ggsciFile != "" {
		procs, err := parseGGSCI(*ggsciFile, stdin, *pumps)
		if err != nil {
			return err
		}
		if strings.TrimSpace(*environment) == "" {
			return errors.New("-environment must not be empty")
		}
		s = observer.Snapshot{Environment: strings.ToUpper(*environment), Processes: procs}
	} else {
		var err error
		if s, err = observer.Load(*source); err != nil {
			return err
		}
	}
	s.UpdatedAt = now().UTC()

	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	if *target == "" {
		_, err = stdout.Write(b)
		return err
	}
	return writeAtomic(*target, b)
}

func parseGGSCI(path string, stdin io.Reader, pumps string) ([]observer.Process, error) {
	r := stdin
	if path != "-" {
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		r = f
	}
	var list []string
	if pumps != "" {
		list = strings.Split(pumps, ",")
	}
	return ggsci.ParseInfoAll(r, ggsci.Options{Pumps: list})
}

// writeAtomic writes to a temporary file in the same directory and renames it,
// so the server never reads a half-written snapshot.
func writeAtomic(path string, b []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".snapshot-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op after a successful rename
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0600); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
