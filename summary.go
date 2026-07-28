package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"strings"
)

// Trace is one request observation in the input stream.
type Trace struct {
	Route      string  `json:"route"`
	Method     string  `json:"method"`
	Status     int     `json:"status"`
	DurationMS float64 `json:"duration_ms"`
}

// GroupSummary holds latency statistics for one grouping key.
type GroupSummary struct {
	Group string  `json:"group"`
	Count int     `json:"count"`
	Mean  float64 `json:"mean_ms"`
	P50   float64 `json:"p50_ms"`
	P90   float64 `json:"p90_ms"`
	P99   float64 `json:"p99_ms"`
	Max   float64 `json:"max_ms"`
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

// Summarize groups traces and computes nearest-rank latency percentiles.
func Summarize(traces []Trace, groupBy string) ([]GroupSummary, error) {
	if len(traces) == 0 {
		return nil, errors.New("cannot summarize an empty trace set")
	}
	buckets := make(map[string][]float64)
	for _, trace := range traces {
		key, err := groupKey(trace, groupBy)
		if err != nil {
			return nil, err
		}
		buckets[key] = append(buckets[key], trace.DurationMS)
	}
	summaries := make([]GroupSummary, 0, len(buckets))
	for key, durations := range buckets {
		sort.Float64s(durations)
		summary := GroupSummary{
			Group: key,
			Count: len(durations),
			Mean:  mean(durations),
			P50:   percentile(durations, 50),
			P90:   percentile(durations, 90),
			P99:   percentile(durations, 99),
			Max:   durations[len(durations)-1],
		}
		summaries = append(summaries, summary)
	}
	sort.Slice(summaries, func(i, j int) bool { return summaries[i].Group < summaries[j].Group })
	return summaries, nil
}

func groupKey(t Trace, groupBy string) (string, error) {
	switch groupBy {
	case "route":
		return t.Route, nil
	case "method":
		if t.Method == "" {
			return "", errors.New("method is required when grouping by method")
		}
		return strings.ToUpper(t.Method), nil
	case "status":
		return fmt.Sprintf("%d", t.Status), nil
	default:
		return "", fmt.Errorf("unsupported group %q", groupBy)
	}
}

func mean(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	var total float64
	for _, value := range values {
		total += value
	}
	return total / float64(len(values))
}

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	if p <= 0 {
		return sorted[0]
	}
	if p >= 100 {
		return sorted[len(sorted)-1]
	}
	rank := int(math.Ceil((p/100)*float64(len(sorted)))) - 1
	if rank < 0 {
		rank = 0
	}
	if rank >= len(sorted) {
		rank = len(sorted) - 1
	}
	return sorted[rank]
}
