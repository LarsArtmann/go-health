# Replacing a hand-rolled health endpoint

> **Status:** living cookbook, first cut 2026-12-02. Source of the demand: 13
> of 39 consumer reviews ([report](research/2026-12-02_consumer-review-docs-marketing-skills.html))
> were a genuine fit and shipped their own `/health` handler anyway.

A hand-rolled handler usually looks like this: one path, one JSON shape,
200 or 503. You can keep all three and get the probe semantics underneath.
The example below runs as `ExampleNewChecks_KeepHandRolledContract`
(`go test ./...`).

## Before

```go
mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
	if db.Ping() != nil || cache.Ping() != nil {
		http.Error(w, `{"status":"error"}`, http.StatusServiceUnavailable)
		return
	}
	w.Write([]byte(`{"status":"ok"}`)) //nolint:errcheck // probe body
})
```

Problems the reviews named: every dependency fails the endpoint (a cache blip
restarts pods), there is no startup latch, there is no liveness that ignores
dependencies, and nothing says which failure was which.

## After: keep the path and the status code, gain the body

Fifteen lines. The path stays `/health`; callers that only read the status
code see the same 200/503 and now get a per-check body for free.

```go
probe := health.NewChecks(map[string]health.CheckFunc{
	"database": db.PingContext, // critical: its failure is 503
	"cache":    cache.PingContext, // non-critical: its failure is warn, HTTP 200
}, health.WithCriticalServices("database"))

if err := probe.Start(ctx); err != nil {
	return fmt.Errorf("start health probe: %w", err)
}

mux := http.NewServeMux()
probe.RegisterRoutes(mux, health.Routes{
	Liveness:  "GET /healthz", // new: dependency-blind, for the kubelet
	Readiness: "GET /health",  // kept: your existing contract
	Startup:   "GET /startupz",
})
```

What changed for callers: a dependency failure of the non-critical kind now
returns 200 with `"status":"warn"` instead of 503. If a caller must see 503
for **every** check, name all of them in `WithCriticalServices`.

## After: keep the JSON keys too

If callers parse `{"status":"ok"}`, translate the cached roll-up instead of
serving the probe body. This reads the 1s cache; it never triggers a check.

```go
mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
	status := "ok"
	if !probe.Ready() {
		status = "error"
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": status}) //nolint:errcheck // client gone
})
```

Do not use `probe.ReadinessHandler()` output as the source for this: the
probe body is a richer document (`status`, `checks`, `since`, `duration_ns`),
and translating it back to one key throws that away. Serve the probe body on
`/readyz` for dashboards and the one-key shape on `/health` for old callers.

## Keep the drain line

The hand-rolled handler had no shutdown story. The probe does:

```go
probe.MarkShuttingDown() // readiness (and /health via Ready()) is 503 from here
```

Call it before `srv.Shutdown(ctx)`; call `probe.Shutdown()` last. See
[Sharp Edges §10](sharp-edges.md#10-drain-order-mark-close-then-stop).

## Per deployment target

- **Kubernetes:** drop the custom `Routes`; `DefaultRoutes()` plus the
  manifest in the [README](../README.md#kubernetes-wiring) is the whole job.
- **systemd watchdog / `Type=notify-reload`:** point `ExecStartPost` and
  `WatchdogSec` polling at `GET /readyz` (readiness) and keep `/healthz`
  for liveness-only supervision.
- **NixOS (`systemd.services.<name>.serviceConfig`):** a curl-based
  `ExecStartPost` against `http://127.0.0.1:8080/readyz` with a retry loop
  is enough; the probe latches startup for you.
- **Cloud Run:** the platform sends traffic only after startup passes. Point
  the deploy's startup probe at `/startupz`; `/readyz` is the traffic gate.
- **Plain load balancer with one URL:** `probe.Healthz()` answers "should
  traffic be routed here?" (503 while booting, failing, or draining).

## Verified example

The code above is pinned by `ExampleNewChecks_KeepHandRolledContract` in
[`example_migration_test.go`](../example_migration_test.go): it mounts a
custom `Routes` value on `/health`, fails the cache, and asserts 200 with
`warn`; then fails the database and asserts 503.
