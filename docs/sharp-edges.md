# Sharp edges

> **Status:** living document, first cut 2026-12-02 from 39 consumer reviews
> ([report](research/2026-12-02_consumer-review-docs-marketing-skills.html)).
> Every edge below cost at least one reviewer a detour into the source or the
> CHANGELOG. Each row names the behavior, where it lives in the code, and the
> three-line recipe. Verify a row against the cited symbol before quoting it.
> The README's [Troubleshooting](../README.md#troubleshooting) entries link here.

The contract behind all of them: go-health **fails at boot, not silently**. A
misconfiguration panics at registration or fails `Start()`; a dependency
failure is a visible status, never a hang. The edges are where that principle
surprises someone who expected the lenient behavior.

## The edges

| #  | Edge                                                                                            | Source                                                            |
| -- | ----------------------------------------------------------------------------------------------- | ----------------------------------------------------------------- |
| 1  | `DefaultRoutes()` mounts `/version`; an unstamped probe **panics**                              | `handlers.go` `RegisterRoutes`                                    |
| 2  | Default route patterns are method-qualified (`GET /healthz`)                                    | `handlers.go` `DefaultRoutes`                                     |
| 3  | samber/do reports a never-invoked lazy service as healthy                                       | `samber/do` `HealthCheckWithContext`; `Start` critical-name check |
| 4  | A non-critical failure is `warn`: **HTTP 200**                                                  | `classifier.go` `classify`                                        |
| 5  | Critical vs non-critical is a name list, nothing else                                           | `WithCriticalServices`                                            |
| 6  | `health.Off(detail)` is a visible row that never fails anything                                 | `types.go` `Off`, `classifier.go` `isOff`                         |
| 7  | `NewChecks`/`NewWithHealthCheck` ignore `WithHealthRecorder`                                    | `new_with_recorder.go`, `ErrRecorderNotApplicable`                |
| 8  | `WithTimeout` is one deadline for the whole batch                                               | `WithTimeout`                                                     |
| 9  | `since` resets on every status change and on process restart                                    | `tracker.go` `transitionTracker`                                  |
| 10 | Drain order: `MarkShuttingDown` before closing the listener; `Shutdown` last, and it is one-way | `lifecycle.go` `Shutdown`, `MarkShuttingDown`                     |
| 11 | A custom `Routes` value may carry any pattern, including conflicting ones                       | `handlers.go` `Routes`, `RegisterRoutes`                          |
| 12 | Prometheus exposition is composition, not a feature                                             | `WithEvaluationHook`, `prometheus_example_test.go`                |

## 1. `DefaultRoutes()` mounts `/version`; an unstamped probe panics

`DefaultRoutes()` returns `Version: "GET /version"`. `RegisterRoutes` panics
on that mount when the probe has no `WithVersion` stamp, because an endpoint
answering `{"version":""}` would lie about the build. The panic happens at
registration, before the first request.

```go
probe := health.NewChecks(checks, health.WithVersion(version)) // stamp it
// or keep /version unmounted:
routes := health.DefaultRoutes()
routes.Version = ""
```

`health.VersionHandler(stamp)` is the manual form; GET-only, never 503. The
stamp recipe (`-ldflags "-X main.version=..."` or `debug.ReadBuildInfo`) is in
the README under [Version stamping recipe](../README.md#version-stamping-recipe).

## 2. Default route patterns are method-qualified

`DefaultRoutes()` returns `"GET /healthz"`, not `"/healthz"`. A bare pattern
conflicts with common `ServeMux` shapes such as `"GET /{slug}"` and panics at
registration. Keep the method prefix unless you have a reason to drop it.

```go
probe.RegisterRoutes(mux, health.DefaultRoutes()) // "GET /healthz", ...
mux.HandleFunc("GET /livez", probe.LivenessHandler()) // your own path: keep "GET "
```

## 3. samber/do reports a never-invoked lazy service as healthy

On the `health.New(injector, ...)` path, do's `HealthCheckWithContext`
returns a nil error for a service whose constructor never ran. The startup
probe then latches on a check that checked nothing.

```go
do.MustInvokeNamed[*Database](injector, "database") // force every critical service
if err := probe.Start(ctx); err != nil {             // Start fails on an unknown critical name
	log.Fatal(err)
}
```

`Start` validates that every `WithCriticalServices` name ran in the first
batch and fails with `ErrUnknownCriticalService` otherwise. That catches a
typo'd name; it cannot catch a lazy service that do reports as healthy, so
the invoke is still yours to do. `NewChecks` does not have this edge: the
map keys are the checks.

## 4. A non-critical failure is `warn`: HTTP 200

Only a failed **critical** check (or shutdown) makes `/readyz` return 503.
Every other failure sets the roll-up to `warn` and the response stays 200.
A load balancer that reads only the status code will keep routing to an
instance whose cache is down.

```go
// want 503? name it:
health.WithCriticalServices("database", "cache")
```

Dashboards read `status` and the per-check rows; load balancers read the
status code. Decide per dependency which one should see the failure.

## 5. Critical vs non-critical is a name list, nothing else

There is no per-check severity option, no tag on the error, no annotation.
A check is critical exactly when its name appears in `WithCriticalServices`
(or via `WithCriticalService[T]()` on the do path). The batteries in
`health/checks` are warn by default for that reason: listing a battery's
name is the escalation.

```go
health.WithCriticalServices("db", "disk") // both now 503 on failure
```

## 6. `health.Off(detail)` is a visible row that never fails anything

An optional dependency that is deliberately unconfigured should not grade as
a failure. Return `health.Off("not configured: set X to enable")` from a
check: the row renders `"status":"off"` with your recipe as its error text, it
is excluded from the roll-up, and it satisfies the startup latch even when
its name is critical.

```go
if dbURL == "" {
	return health.Off("not configured: set database.url to enable analytics")
}
```

An all-off instance reports `pass`. Design: [configured-off-design.md](configured-off-design.md).

## 7. `NewChecks` and `NewWithHealthCheck` reject `WithHealthRecorder`

The explicit check function owns batch execution on the standalone
constructors, so there is nothing for a recorder to intercept. Rather than
drop the observer silently, `Validate()` and `Start()` fail with
`ErrRecorderNotApplicable`. Use `NewWithRecorder(r, opts...)` when the
recorder is the source of truth.

```go
probe := health.NewWithRecorder(auditPlugin, health.WithCriticalServices("db"))
```

## 8. `WithTimeout` is one deadline for the whole batch

The default 5s is shared by every check in one evaluation. A dependency that
hangs steals time from every other check; they all report
`context deadline exceeded` together. Per-service timeouts exist only on the
samber/do path (`do.InjectorOpts.HealthCheckTimeout`, set at injector creation).

```go
health.WithTimeout(2 * time.Second) // the batch, not one check
```

`NewChecks` abandons a check that ignores its context at the deadline and
reports a fail-closed error naming it. Design: [timeout-design.md](timeout-design.md).

## 9. `since` resets on every status change and on process restart

`Check.StatusSince` is when **the probe** first observed the check's current
status. It restarts on each transition, restarts when a check disappears and
reappears, and starts over at process restart. It is not the dependency's own
notion of "failing since", and it resets on every deploy.

```go
since := resp.Checks["database"].StatusSince // probe-observed; zero when unknown
```

`duration_ns` is executor-reported and appears only with `NewChecks`,
`NewWithDetailedCheck` or a `DetailedHealthRecorder`. Design:
[check-metadata-design.md](check-metadata-design.md).

## 10. Drain order: mark, close, then stop

Readiness answers 503 from the moment `MarkShuttingDown()` flips the flag,
and the background loop keeps serving fresh 503s. Closing the listener first
means the load balancer sees connection refused instead of a clean 503.
`Shutdown()` is one-way: it also sets the flag, waits an optional
`WithShutdownGracePeriod`, and stops the loop.

```go
probe.MarkShuttingDown() // 1. readiness 503: load balancers drain
srv.Shutdown(ctx)        // 2. stop accepting, finish in-flight requests
probe.Shutdown()         // 3. stop the refresh loop; last
```

`WithShutdownGracePeriod(d)` folds the wait into `Shutdown()`. ADR:
[ADR-009](adr/ADR-009-shutdown-is-one-way.md).

## 11. A custom `Routes` value takes any pattern you give it

`Routes` fields are `ServeMux` patterns. An empty field is skipped (partial
mounting); a duplicate or conflicting pattern panics at registration, as
`ServeMux` does. Renaming a path is fine; keep the method prefix.

```go
routes := health.Routes{Liveness: "GET /livez", Readiness: "GET /ready"} // no startup, no version
probe.RegisterRoutes(mux, routes)
```

## 12. Prometheus exposition is composition, not a feature

The library ships no metrics client and imports no `client_golang`. Every
evaluation calls the `WithEvaluationHook` function with the classified
response; a gauge per check is a few lines on top of that. A complete
stdlib-only exposition writer lives in
[`prometheus_example_test.go`](../prometheus_example_test.go).

```go
health.WithEvaluationHook(func(resp health.Response) { healthGauge.Set(statusValue(resp.Status)) })
```

A hook that panics is recovered into a synthetic non-critical
`evaluation-hook` warn row; it never fails readiness and never kills the
refresh loop. Design: [prometheus-exposition-design.md](prometheus-exposition-design.md).

## Platform edge: `health/checks` does not compile on Windows

`checks.Disk` calls `syscall.Statfs`, which does not exist on Windows. The
root, `aggregate` and `federation` packages are platform-independent. If you
build for Windows, do not import `health/checks`; `checks.Memory`,
`checks.HTTP` and `checks.Database` are portable but live in the same
package.
