# trace-summarizer

Trace summarizer for newline-delimited JSON request records. It reports count, mean, maximum, and nearest-rank p50/p90/p99 latency for each route.

Records use `route`, `method`, `status`, and `duration_ms`. Grouping can be switched with `--group route|method|status`; output is a JSON array sorted by group.

```sh
go run . traces.jsonl --group route
```

Requires Go 1.22 or newer.
