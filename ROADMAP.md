# Roadmap

> Long-term direction and raw ideas. Items here are NOT actionable tasks.
> When an idea is refined into bounded work, it moves to TODO_LIST.md.
>
> Re-curated 2026-09-04 evening (docs-health run): ideas shipped through v0.1.2
> moved to FEATURES.md/CHANGELOG.md; decided-against ideas live in the Non-goals
> section and theme notes with design-note links; unharvested report ideas
> routed into the theme raw-idea lists below.

## Themes

### 1. Programmatic Health API — core shipped in v0.1.0

`Status()`, `Alive()`, `Ready()`, `AwaitReady(ctx)`, `Healthz()`,
`NewWithHealthCheck(fn, opts...)`, and `Probe.HealthCheck` conformance all
shipped. Godoc examples: seven programmatic-API examples shipped in v0.1.2;
the shutdown-grace, AsShutdowner, and aggregate examples landed right after
(sit in `[Unreleased]`). Remaining raw ideas:

- `AwaitReady` with a cache-aware poll interval (respect the source's
  refresh interval instead of a fixed 50ms poll) — rule sketched in
  [docs/awaitready-poll-design.md](docs/awaitready-poll-design.md);
  implementation stays demand-gated
- ~~Aggregate `Healthz` parity~~ shipped in v0.4.0 (`Aggregate.Healthz()`,
  docs/aggregate-healthz-design.md)

### 2. Observability & Diagnostics

The library deliberately has zero logging coupling and no metrics export.
`WithEvaluationHook` (shipped) is the observability seam; formats are a
composition concern (see [prometheus-exposition-design.md](docs/prometheus-exposition-design.md)).

Raw ideas:

- OpenTelemetry spans on Evaluate/checks (same seam: hook + trace context).
  The 2026-09-15 SystemNix integration assessment sharpened this into the
  top verified gap (`docs/status/archived/2026-09-15_08-55_*`): OTEL spike
  in a separate example module verified against a real OTLP collector
  (`localhost:4318`), a non-blocking hook adapter (channel + drain goroutine —
  `WithEvaluationHook` must not block, but an OTLP exporter is a network
  client), and hook-stream vs served-response divergence (the shutdown
  overlay appears in HTTP/cache reads but not in the hook stream)
- Integration recipes from the same assessment (SystemNix consumes go-health
  via Gatus over `cv.nix`): `docs/gatus-integration.md` (the proven cv
  pattern incl. readiness + JSON-body assertion), a node_exporter
  textfile-collector snippet next to the Prometheus example, and one
  `docs/integrations.md` index so Prometheus/Gatus/OTEL/textfile do not
  fragment into orphan files
- `Response.TotalLatencyMs` as `float64` for sub-millisecond precision
- `Probe.Snapshot()`-style accessor for structured-logging consumers
  (only with a concrete consumer need)
- ~~Per-service latency in `Check`~~ — infeasible in core, `samber/do` owns
  the batch; see [classification-2.0-design.md](docs/classification-2.0-design.md) §4

### 3. Operational Hardening

Shipped: `WithLiveThrottle` (request-flood coalescing) and
`WithShutdownGracePeriod` (two-phase shutdown timing).

Decided against (see [classification-2.0-design.md](docs/classification-2.0-design.md)):
circuit-breaker in core, `WithMaxConcurrentChecks`, per-service result
caching. Escape hatch for all three: a custom `HealthRecorder` owns batch
execution.

### 4. Container & Ecosystem Integration

Shipped: `Probe.HealthCheck` (do.HealthcheckerWithContext self-registration),
`AsShutdowner` / `ProbeShutdowner` (do.ShutdownerWithError).

Raw ideas:

- Remove `do.Injector` from the `HealthRecorder` interface signature —
  deferred: ADR-004 froze the interface for v0.x; revisit at v1.0

Decided against (see [multi-tenant-design.md](docs/multi-tenant-design.md)):
`WithCriticalService` runtime toggle, child-scope isolation (N probes +
aggregate), `WithProbeName` (aggregate namespacing + `WithInstanceID` cover it).

### 5. Protocol & Format Flexibility

Shipped: `Response.InstanceID` + `WithInstanceID`, static OpenAPI spec
([docs/openapi.yaml](docs/openapi.yaml)), Prometheus exposition via composition
([docs/prometheus-exposition-design.md](docs/prometheus-exposition-design.md)).

Decided against (see [etag-rejection-design.md](docs/etag-rejection-design.md)):
ETag/`If-None-Match` caching headers on health endpoints (status-truth must
never come from a cache; dependency load is already bounded by the background
cache).

Decided against (see [starting-status-design.md](docs/starting-status-design.md)):
"starting" Status, Status validation (no injection boundary exists).

### 6. Testability & Internal Architecture — core shipped in v0.1.0

`classifier` extraction, `ResetStartupLatchForTest` (test builds only; the
public latch stays one-way), `WithNowFunc` clock seam (deterministic uptime,
timestamps, and throttle windows), `WithAllowedMethods` method-set guard.
Middleware: no library concept needed — handlers are plain `http.HandlerFunc`
([middleware-design.md](docs/middleware-design.md)).

Raw ideas (quality polish, none scheduled):

- Aggregate handler (HTTP-path) benchmarks complementing the merge benchmark
- Feed golden-fixture inputs into the aggregate fuzz seed corpus
- Benchmark the throttled live path under contention (parallel load)
- Fuzz the throttle-window boundary under concurrency with a fake clock
- Combine the aggregate handler fuzz with throttle/cache modes (currently
  fuzzed only over started+cached sources)
- `-count=N` race-suite stress in CI if flakiness stays at zero

### 7. Release & Ecosystem Strategy

How the v0.x line matures.

#### Next-minor candidates (feature-driven, unscheduled)

The three candidates queued here all shipped: `errors.Join` in `aggregate.New`
and `Aggregate.SourceStatuses()` (v0.6), and `federation.Prober.Healthz()`
(v0.8.0, [docs/federation-healthz-design.md](docs/federation-healthz-design.md)).
The supplier side of the wave is therefore closed; what is open is consumption.

#### Current wave — consumption, not supply (2026-10-27)

The library's capability set is ahead of its fleet: `CachedResponseFresh`,
`EvaluateAndCache`, `CacheAge`, `Response.Clone`, `ChainRecorders`,
`ErrRecorderNotApplicable`, per-check `Since`/`DurationNanos`, `SourceStatuses`
and the federation drain all ship and are tested, and the 2026-10-27 adoption
sweep found **zero** consumer adopters for the freshness primitives and a
single deep adopter (`go-health-dashboard`) for the merge surfaces
([docs/adoption-matrix.md](docs/adoption-matrix.md)).

So the next milestone is not a feature: it is releasing the two bridge modules
(`go-appkit/health`, `cqrs-htmx/health`), re-pinning them to v0.8.1, and
compiling the fleet against the result — the plan of record is
[docs/planning/2026-10-27_21-12_wave2-adoption-closing-the-consumption-gap.md](docs/planning/2026-10-27_21-12_wave2-adoption-closing-the-consumption-gap.md).
Every one of those steps needs the owner's push authority.

#### v1.0 criteria draft

What "1.0" will mean here — none of this is promised yet:

- **API freeze:** the JSON wire format, the three-probe contract, and the
  full public surface (options, `Response`, `Probe` methods, the aggregate
  API) carry explicit backward-compatibility promises
- **Deprecation burn-down:** `WithGETOnly` is already removed (v0.7.0 — the
  deprecation policy's zero-production-adopter path made a pre-1.0 cut
  possible); the `HealthRecorder` signature revisit (ADR-004) lands here if at
  all
- **Toolchain floor:** go.mod ≥ 1.27 so json/v2 needs no experiment
- **Consumer proof:** at least the known consumer
  (go-health-dashboard) running the released module without a replace

#### Release automation — DECIDED 2026-09-04: manual tag flow adopted

Rationale: this is a pure-Go library — no binaries, archives, or checksums
to produce, which is the work GoReleaser automates. The manual flow
(CHANGELOG cut → `nix run .#pre-tag -- vX.Y.Z` → annotated tag →
`gh release create` → proxy/pkg.go.dev verify) has shipped every release
(v0.0.1 through v0.8.1). `.#pre-tag` was added after the v0.8.0 tag went red:
the gates were fine, the tagger simply did not run them. GoReleaser would add
config and CI surface for zero deliverables. Revisit triggers: shipping a CLI
binary, or a sustained cadence above ~4 releases/year.

#### Internal architecture — seam extraction rejected 2026-09-04

The root and aggregate packages each carry a ~15-line `marshalResponse` /
`writeResponse` seam. Extracting a shared internal package would couple the
two packages' evolution to deduplicate code that is duplicated on purpose:
each package stays independently readable, and the aggregate deliberately
mirrors root semantics without importing root internals. Revisit only if a
third write seam appears.

Raw ideas, none scheduled:

- Promote `erraudit` / `doanalyzerv2` from local gates to CI steps if either
  tool ever becomes public
- README install note: `GOTOOLCHAIN=auto` for hosts trailing the Go 1.27
  floor (a real consumer hit this during a release verification)
- Dependency automation: extend Dependabot/Renovate to flake inputs + pinned
  action SHAs (subsumes Go 1.27.x patch tracking; auto-merge rules are a
  separate policy decision)
- Non-nix CI matrix job (plain `go test`) to widen the honestly-tested OS/arch
  statement beyond linux/amd64; arm64 native runner evaluation if QEMU stays
  too slow for race jobs
- Raise the per-push fuzz budget above 10s/target if CI cost allows

## Raw ideas (harvested 2026-10-02, report-1 §f; extended 2026-10-04 from the 2026-09-18 report)

- Opt-in system-inventory composition on the **dashboard side**: host/OS/
  storage panels fed by consumer-side checks (never probe fields) — ADR-007
  names the dashboard as the composition point (go-health-dashboard repo).
- System inventory as a **federation remote**: a tiny authenticated exporter
  serving inventory JSON; `federation` merges it like any remote (its
  1 MiB / JSON contract already fits). Untested demand — adopt only if a
  consumer asks.
- Extensible metadata map on `Response` (free-form key/values): rejected in
  principle — scalars don't merge in aggregate/federation, so free-form
  metadata would lie in fleet views. If it ever resurfaces, it needs a
  merge rule per key first (see docs/adr/ADR-007-no-system-inventory.md).
- `WithTransitionHook` — fire only on a check status change (the
  alerting-natural shape; `Since` makes transitions derivable today, but an
  explicit hook removes per-consumer diffing bugs). Needs a design note first
  (severity mapping, overlapping batches, panic isolation). 2026-09-18 report
  §f4/§f18.
- `WithEvaluationHook` parity for `federation` — the hook surface is
  root-package-only today; a federation hub wanting metrics/alerting on the
  merged verdict composes at the dashboard instead. Revisit only with a
  concrete consumer need (drain-report 2026-10-11 §f36).
- Hub-drain orchestration helper — a tiny composer around
  `MarkShuttingDown` + grace sleep + `server.Shutdown` for hub operators,
  mirroring `WithShutdownGracePeriod`'s automation at the root (drain-report
  2026-10-11 §f40). Only if the dashboard wiring (#5 follow-through) shows
  the composition is error-prone in practice.
- Formalize aggregate's sources-only drain stance as an ADR — the decision
  (aggregate carries no own mark; drain flows through sources; federation's
  hub-side mark is the exception) is recorded in the aggregate package doc
  and federation-design §"Two-phase drain", but not yet an ADR (drain-report
  2026-10-11 §f20).
- `healthtest` consumer helper package (fake batch, recording recorder, ready
  assertions) — needs a design note + owner decision before any API surface.
  2026-09-18 report §f19.
- Extend `docs/openapi.yaml` to cover the federation endpoints (the spec
  states aggregate coverage; federation is still implicit). 2026-09-18 §f38.

## Non-goals

Things we are deliberately NOT pursuing and why:

- **Per-service timeout within this library:** samber/do already provides
  `do.InjectorOpts.HealthCheckTimeout`. This library controls only the outer batch
  deadline. See [docs/timeout-design.md](docs/timeout-design.md).
- **Direct logging:** Libraries must not make logging decisions for the host
  application. A `WithLogger` option was considered and rejected as
  anti-pattern coupling.
- **Error library adoption:** Sentinel errors via stdlib `errors.New` /
  `fmt.Errorf` are sufficient for config-validation errors matched via
  `errors.Is`. See AGENTS.md "Stdlib errors by design".
- **Non-stdlib serialization:** Responses serialize through the stdlib
  `encoding/json/v2` package. Third-party serialization stays out of scope.
- **Content negotiation / HTML rendering:** formats are a composition
  concern. See [docs/content-negotiation-design.md](docs/content-negotiation-design.md).
- **Health-check weights, in-probe circuit breakers, per-service caching,
  batch concurrency limits:** analyzed and rejected;
  see [docs/classification-2.0-design.md](docs/classification-2.0-design.md).
- **Multi-tenant primitives (child scopes, probe names, runtime criticality
  toggles):** N probes + health/aggregate composition covers the topology;
  see [docs/multi-tenant-design.md](docs/multi-tenant-design.md).
- **Fourth Status value ("starting") and Status input validation:**
  see [docs/starting-status-design.md](docs/starting-status-design.md).
- **System-inventory metadata on the probe (install type, OS, storage, DB
  engine/migrations):** go-health is a probe-genre library, not a
  diagnostics page (the paperless-ngx `/api/status/` comparison, 2026-10-02).
  Scalars do not survive aggregate/federation merges by design. Formalized
  as ADR-007; composition point is go-health-dashboard.
- **Breaking renames outside a minor window:** `SanitizeResponse` →
  `CoerceValidUTF8`, `Check.Since` → `StatusSince`, typed service identity
  (`ServiceName`), and the Probe/Prober/Source/Remote vocabulary
  reconciliation are designed (see TODO_LIST / planning plan
  2026-10-02_16-11) but ship only in a dedicated breaking-change window
  (originally staged as v0.5; v0.5.0 shipped without them, so the vehicle
  is now v0.6 — see the TODO_LIST v0.6 staging section).
