package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"strings"
)

// Trace is one request observation in the input stream.
type Trace struct {
	Route      string  `json:"route"`
	Method     string  `json:"method"`
	Status     int     `json:"status"`
	DurationMS float64 `json:"duration_ms"`
}

// ReadTraces decodes newline-delimited JSON trace records.
func ReadTraces(r io.Reader) ([]Trace, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var traces []Trace
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var trace Trace
		if err := json.Unmarshal([]byte(line), &trace); err != nil {
			return nil, fmt.Errorf("line %d: %w", lineNo, err)
		}
		if err := validateTrace(trace); err != nil {
			return nil, fmt.Errorf("line %d: %w", lineNo, err)
		}
		traces = append(traces, trace)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read traces: %w", err)
	}
	if len(traces) == 0 {
		return nil, errors.New("no trace records found")
	}
	return traces, nil
}

func validateTrace(t Trace) error {
	if strings.TrimSpace(t.Route) == "" {
		return errors.New("route is required")
	}
	if t.Status < 100 || t.Status > 599 {
		return fmt.Errorf("status %d is outside 100..599", t.Status)
	}
	if math.IsNaN(t.DurationMS) || math.IsInf(t.DurationMS, 0) {
		return errors.New("duration_ms must be finite")
	}
	if t.DurationMS < 0 {
		return errors.New("duration_ms must not be negative")
	}
	return nil
}
