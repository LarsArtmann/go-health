// Package health provides a Kubernetes-style health-probe SDK for Go. Bring
// a map of check functions ([NewChecks]) or a samber/do v2 injector ([New]);
// the library takes either, and samber/do is not required. It turns the
// three-probe Kubernetes pattern (liveness, readiness, startup) into a
// single [Probe] type with sensible defaults.
//
// The package separates three distinct concerns that are often wrongly
// conflated into a single /health endpoint:
//
//   - Liveness: "Is the process alive?" — trivially fast, dependency-free.
//   - Readiness: "Can I serve traffic?" — checks all services, gates on critical.
//   - Startup: "Am I done booting?" — latches once all critical services pass.
//
// # Quick Start
//
// No container needed: [NewChecks] builds the probe from a named-check map,
// one [CheckFunc] per dependency. The three probes then share ONE set of
// check functions, so liveness, readiness, and startup can never disagree
// about the world:
//
//	probe := health.NewChecks(map[string]health.CheckFunc{
//	    "database": func(ctx context.Context) error { return db.PingContext(ctx) },
//	    "blob-dir": func(_ context.Context) error { return probeBlobDir() },
//	},
//	    health.WithCriticalServices("database", "blob-dir"),
//	    health.WithRefreshInterval(0), // evaluate live; no background loop
//	)
//
//	mux.Handle("GET /livez", probe.LivenessHandler())
//	mux.Handle("GET /startupz", probe.StartupHandler())
//
// Checks run concurrently per batch, panics are recovered into that check's
// error, and a check that ignores its context is abandoned at the batch
// deadline with a fail-closed error naming it. With
// [WithRefreshInterval] zero there is no background loop and no [Probe.Start]
// ceremony — construct and route. (A readiness handler over the same probe is
// the continuous gate; /startupz latches 503 until the checks first pass.)
//
// The README Quick Start adds [WithVersion], [Probe.Start] and
// [DefaultRoutes]; DefaultRoutes mounts GET /version and panics at
// registration on a probe without a stamp.
//
// # If You Use samber/do
//
//	injector := do.New()
//
//	// ... register and invoke services ...
//
//	probe := health.New(injector,
//	    health.WithCriticalServices("database", "redis"),
//	    health.WithVersion("1.0.0"),
//	)
//
//	if err := probe.Start(ctx); err != nil {
//	    log.Fatal(err)
//	}
//	defer probe.Shutdown()
//
//	mux := http.NewServeMux()
//	probe.RegisterRoutes(mux, health.DefaultRoutes())
//
// # Configured-Off Checks (Intentional Absence)
//
// An optional dependency that is deliberately not configured (a disabled
// analytics database, an off-by-default integration) is a visible row, not
// a fault: return [Off] from any check executor and the check renders
// `"status":"off"` with the enable recipe in its error field. Off never
// fails readiness, never blocks the startup latch, and never warns the
// roll-up — an all-off instance reports pass. See
// docs/configured-off-design.md.
//
//	probe := health.NewChecks(map[string]health.CheckFunc{
//	    "database": func(_ context.Context) error {
//	        if dbURL == "" {
//	            return health.Off("not configured: set database.url to enable analytics")
//	        }
//	        return db.PingContext(ctx)
//	    },
//	})
//
// # Audit Integration (Optional)
//
// When a [HealthRecorder] is provided via [WithHealthRecorder], every
// health-check batch is delegated to the recorder instead of the raw injector.
// This allows an external system to observe health checks.
//
// [github.com/larsartmann/samber-do-auditlog].Plugin satisfies
// [HealthRecorder] implicitly — pass it directly:
//
//	plugin, _ := auditlog.New(auditlog.Config{Enabled: true})
//	injector := do.NewWithOpts(plugin.Opts())
//
//	probe := health.New(injector, health.WithHealthRecorder(plugin))
//
// # Programmatic Health API
//
// Not every consumer speaks HTTP. [Probe.Status], [Probe.Alive], and
// [Probe.Ready] read the cached view without triggering dependency checks;
// [Probe.AwaitReady] blocks until the instance can serve or the context is
// done; [Probe.Healthz] combines the startup latch, readiness roll-up, and
// shutdown state into one 200/503 handler for deployments that expose a
// single endpoint.
//
// No samber/do injector? Build a probe from any batch function:
//
//	probe := health.NewWithHealthCheck(func(ctx context.Context) map[string]error {
//	    return map[string]error{"database": db.PingContext(ctx)}
//	}, health.WithCriticalServices("database"))
//
// The probe is also a first-class samber/do citizen: [Probe.HealthCheck]
// satisfies do.HealthcheckerWithContext (register the probe in its own
// injector) and [Probe.AsShutdowner] adapts it to do.ShutdownerWithError.
//
// # Per-Check Metadata
//
// Every check reports StatusSince — when the probe first observed its current
// status ("failing since 14:02"), carried forward while the status holds and
// restarted on every change. Checks whose executor reports timing (via
// [NewWithDetailedCheck] or a [DetailedHealthRecorder]) also carry
// DurationNanos. Both are omitted from JSON when unknown.
// See docs/check-metadata-design.md for the semantics and their limits.
//
// # Observability
//
// [WithEvaluationHook] registers a synchronous callback invoked with every
// classified response — the seam for metrics and alerting. Prometheus
// exposition and OpenTelemetry compose on top without new dependencies.
// The hook receives a defensive copy (its own Checks map), and a panicking
// hook is recovered: the response degrades to a visible non-critical
// "evaluation-hook" warn row instead of crashing the refresh loop.
//
// # Live Evaluation and Throttling
//
// [WithRefreshInterval] with zero disables the background cache: readiness
// evaluates live per request until a snapshot is published. Start publishes
// the boot-time batch even at interval zero, so a started live-mode probe
// serves that snapshot until a throttled live evaluation replaces it: pair
// the mode with [WithLiveThrottle] to get freshness without a background
// loop, and to coalesce request floods into one batch per window.
//
// # Method-Set Guard
//
// [WithAllowedMethods] restricts the HTTP methods the handlers accept;
// rejected requests get 405 with a sorted Allow header (GET is always
// allowed).
//
// # Instance Identity
//
// [WithInstanceID] stamps every response with a replica identifier
// (instance_id) so dashboards can attribute responses to the pod that
// produced them behind a shared load balancer. Identifiers are the strong
// [InstanceID] type — wrap raw text with [NewInstanceID]; the zero value
// leaves instance_id unset (omitted from JSON).
//
// # Build Version
//
// [VersionHandler] serves the binary's build stamp — the ldflags/VCS
// pattern — as {"version":"..."} on its own endpoint. It is identity, not
// health: no checks, always 200, unaffected by shutdown. Stamp the probe
// and [DefaultRoutes] mounts it at GET /version automatically; the mount
// panics at registration when the probe is unstamped, because an empty
// version would lie about the build:
//
//	health.New(injector, health.WithVersion(buildVersion))
//
// # Why Three Probes?
//
// A single /health endpoint conflates "process alive" with "dependencies
// reachable." When a dependency blips, the endpoint returns 503, the kubelet
// restarts the pod, and a restart cascade follows — even though the process
// itself is fine. Splitting probes breaks this coupling:
//
//   - /healthz (liveness) never checks dependencies. Only a deadlocked or
//     crashed process fails.
//   - /readyz (readiness) checks dependencies but only returns 503 for
//     critical failures. Non-critical failures (e.g. metrics exporter) are
//     surfaced in the response body without removing the pod from rotation.
//   - /startupz (startup) lets slow-booting apps use a generous kubelet
//     failureThreshold without affecting liveness/readiness sensitivity.
//
// # Background Caching
//
// Kubelet and load balancers poll health endpoints frequently (often every
// second). Without caching, each readiness check calls Ping() on every
// dependency, hammering downstream systems. The Probe runs health checks on a
// bounded background loop (default: every 1 second) and serves cached results
// so the HTTP endpoint is always O(1).
//
// Disable caching for low-traffic or development scenarios:
//
//	probe := health.New(injector, health.WithRefreshInterval(0))
//
// # Shutdown Awareness
//
// Call [Probe.Shutdown] (or [Probe.MarkShuttingDown] for two-phase graceful
// shutdown) during your server's graceful-drain path. Readiness immediately
// returns 503 so load balancers stop sending traffic before connections close.
// Liveness stays 200 because the process is still alive.
//
// # Timeouts
//
// [WithTimeout] sets a batch-level deadline: all services in one evaluation
// share the same context. A slow dependency can starve faster ones of their
// time budget. For per-service isolation, configure samber/do's native option
// at injector creation time:
//
//	injector := do.NewWithOpts(do.WithHealthCheckTimeout(2 * time.Second))
//
// This library does not override that setting; it only controls the outer batch
// deadline (default: 5 seconds).
package health
