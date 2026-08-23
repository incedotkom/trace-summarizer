package main

import (
	"strings"
	"testing"
)

func TestReadTraces(t *testing.T) {
	input := strings.NewReader("{\"route\":\"/a\",\"method\":\"GET\",\"status\":200,\"duration_ms\":12.5}\n\n{\"route\":\"/b\",\"method\":\"POST\",\"status\":201,\"duration_ms\":4}\n")
	traces, err := ReadTraces(input)
	if err != nil {
		t.Fatalf("ReadTraces() error = %v", err)
	}
	if len(traces) != 2 {
		t.Fatalf("len(traces) = %d, want 2", len(traces))
	}
	if traces[0].Route != "/a" || traces[1].Status != 201 {
		t.Fatalf("unexpected traces: %+v", traces)
	}
}

func TestReadTracesRejectsInvalidRecord(t *testing.T) {
	cases := []string{
		`{"route":"","status":200,"duration_ms":1}`,
		`{"route":"/a","status":99,"duration_ms":1}`,
		`{"route":"/a","status":200,"duration_ms":-1}`,
		`{"route":"/a","status":200,"duration_ms":1`,
	}
	for _, input := range cases {
		if _, err := ReadTraces(strings.NewReader(input)); err == nil {
			t.Fatalf("ReadTraces(%q) expected error", input)
		}
	}
}

func TestSummarize(t *testing.T) {
	traces := []Trace{
		{Route: "/a", Method: "GET", Status: 200, DurationMS: 10},
		{Route: "/a", Method: "GET", Status: 200, DurationMS: 30},
		{Route: "/b", Method: "POST", Status: 201, DurationMS: 20},
	}
	got, err := Summarize(traces, "route")
	if err != nil {
		t.Fatalf("Summarize() error = %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("len(summaries) = %d, want 2", len(got))
	}
	if got[0].Group != "/a" || got[0].Count != 2 || got[0].P50 != 10 || got[0].P90 != 30 {
		t.Fatalf("unexpected first summary: %+v", got[0])
	}
	if got[1].Group != "/b" || got[1].Max != 20 {
		t.Fatalf("unexpected second summary: %+v", got[1])
	}
}

func TestPercentile(t *testing.T) {
	sorted := []float64{5, 10, 15, 20}
	cases := []struct {
		p    float64
		want float64
	}{
		{p: 0, want: 5},
		{p: 50, want: 10},
		{p: 90, want: 20},
		{p: 100, want: 20},
	}
	for _, tc := range cases {
		if got := percentile(sorted, tc.p); got != tc.want {
			t.Fatalf("percentile(%v) = %v, want %v", tc.p, got, tc.want)
		}
	}
}

func TestParseOptions(t *testing.T) {
	opts, err := parseOptions([]string{"traces.jsonl", "--group", "method", "--pretty"})
	if err != nil {
		t.Fatalf("parseOptions() error = %v", err)
	}
	if opts.file != "traces.jsonl" || opts.group != "method" || !opts.pretty {
		t.Fatalf("unexpected options: %+v", opts)
	}
	if _, err := parseOptions([]string{"traces.jsonl", "--group", "host"}); err == nil {
		t.Fatal("expected unsupported group error")
	}
}
