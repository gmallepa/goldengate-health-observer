// Package ggsci parses saved, read-only Oracle GoldenGate command output.
//
// It never executes GGSCI or the Admin Client. It only reads text that an
// operator (or an approved read-only job) has already produced, for example:
//
//	echo "info all" | $OGG_HOME/ggsci > info_all.txt
package ggsci

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"

	"github.com/gmallepa/goldengate-health-observer/internal/observer"
)

// hhmmss matches GoldenGate lag columns such as 00:00:07 or 26:15:03.
var hhmmss = regexp.MustCompile(`^(\d+):([0-5]\d):([0-5]\d)$`)

// knownStatuses are the process states GoldenGate reports in INFO ALL.
var knownStatuses = map[string]bool{"RUNNING": true, "STOPPED": true, "ABENDED": true, "STARTING": true, "STOPPING": true}

// ignoredPrograms are support services that appear in INFO ALL but are not
// part of the replication path (Classic JAGENT, Microservices servers).
var ignoredPrograms = map[string]bool{"JAGENT": true, "PMSRVR": true, "ADMINSRVR": true, "DISTSRVR": true, "RECVSRVR": true}

// Options tunes the parser. INFO ALL reports Data Pumps as EXTRACT, so the
// operator lists pump group names explicitly instead of us guessing.
type Options struct {
	Pumps []string
}

// ParseInfoAll converts INFO ALL output (Classic GGSCI, or Microservices
// Admin Client with its extra Type column) into observer.Process records.
//
//	Program     Status      Group       Lag at Chkpt  Time Since Chkpt
//	EXTRACT     RUNNING     EXTSRC1     00:00:01      00:00:04
//
// Lines that are not process rows (banners, prompts, headers) are skipped.
func ParseInfoAll(r io.Reader, opts Options) ([]observer.Process, error) {
	pumps := make(map[string]bool, len(opts.Pumps))
	for _, p := range opts.Pumps {
		if p = strings.ToUpper(strings.TrimSpace(p)); p != "" {
			pumps[p] = true
		}
	}

	var out []observer.Process
	sc := bufio.NewScanner(r)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		f := strings.Fields(sc.Text())
		if len(f) < 2 {
			continue
		}
		program, status := strings.ToUpper(f[0]), strings.ToUpper(f[1])
		if ignoredPrograms[program] {
			continue
		}
		switch program {
		case "MANAGER":
			if !knownStatuses[status] {
				return nil, fmt.Errorf("line %d: unknown MANAGER status %q", lineNo, f[1])
			}
			out = append(out, observer.Process{Name: "MANAGER", Type: "MANAGER", Status: status})
		case "EXTRACT", "REPLICAT":
			if !knownStatuses[status] {
				return nil, fmt.Errorf("line %d: unknown %s status %q", lineNo, program, f[1])
			}
			// Program Status Group [Type ...] Lag TimeSinceChkpt — the two
			// time columns are always last, so an optional multi-word Type
			// column (Microservices) is skipped naturally.
			if len(f) < 5 {
				return nil, fmt.Errorf("line %d: %s row has no lag columns: %q", lineNo, program, sc.Text())
			}
			lag, err := seconds(f[len(f)-2])
			if err != nil {
				return nil, fmt.Errorf("line %d: lag at checkpoint: %w", lineNo, err)
			}
			since, err := seconds(f[len(f)-1])
			if err != nil {
				return nil, fmt.Errorf("line %d: time since checkpoint: %w", lineNo, err)
			}
			typ := program
			if program == "EXTRACT" && pumps[strings.ToUpper(f[2])] {
				typ = "PUMP"
			}
			out = append(out, observer.Process{
				Name:                 f[2],
				Type:                 typ,
				Status:               status,
				LagSeconds:           lag,
				CheckpointAgeSeconds: since,
			})
		default:
			// Banner, prompt ("GGSCI (host) 1>"), header ("Program Status ...") or blank.
		}
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("read INFO ALL output: %w", err)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no GoldenGate processes found in INFO ALL output")
	}
	return out, nil
}

// seconds converts HH:MM:SS (hours may exceed 24) to seconds.
func seconds(v string) (int64, error) {
	m := hhmmss.FindStringSubmatch(v)
	if m == nil {
		return 0, fmt.Errorf("expected HH:MM:SS, got %q", v)
	}
	h, _ := strconv.ParseInt(m[1], 10, 64)
	mm, _ := strconv.ParseInt(m[2], 10, 64)
	s, _ := strconv.ParseInt(m[3], 10, 64)
	return h*3600 + mm*60 + s, nil
}
