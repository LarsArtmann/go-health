# go-health

[![CI](https://github.com/larsartmann/go-health/actions/workflows/ci.yml/badge.svg)](https://github.com/larsartmann/go-health/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/larsartmann/go-health.svg)](https://pkg.go.dev/github.com/larsartmann/go-health)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Kubernetes-style health-probe SDK for Go. Bring a map of check functions or a [samber/do](https://github.com/samber/do) v2 injector; the library takes either, and samber/do is not required.

Turns the three-probe Kubernetes pattern (liveness, readiness, startup) into a single `Probe` type with sensible defaults, critical/non-critical check classification, background caching, and shutdown awareness.

> **Stability:** v0.11.0 alpha. The three-probe API surface is stable; internal details may change before v1.0. Two runtime dependencies sit in the module graph whether or not you call them: `samber/do` v2 (the injector-based constructor) and `go-branded-id` (the strong `InstanceID` type), plus the naming helper `samber/go-type-to-string` that do itself already requires. See [Facts](#install) for which code path touches each.

---

## Table of Contents

- [Why three probes?](#why-three-probes)
- [Install](#install)
- [Is this for you?](#is-this-for-you)
- [Compatibility](#compatibility)
- [What go-health is NOT](#what-go-health-is-not)
- [Quick Start](#quick-start)
- [Which constructor should I use?](#which-constructor-should-i-use)
- [Sample Responses](#sample-responses)
- [Three Probes](#three-probes)
- [Key Features](#key-features)
- [Configuration Reference](#configuration-reference)
- [Shutdown Awareness](#shutdown-awareness)
- [Programmatic Health API](#programmatic-health-api)
- [Metrics](#metrics)
- [Middleware](#middleware)
- [Aggregating Multiple Probes](#aggregating-multiple-probes)
- [Federating Remote Probes](#federating-remote-probes)
- [Batteries: common checks](#batteries-common-checks)
- [Audit Integration](#audit-integration)
- [Kubernetes Wiring](#kubernetes-wiring)
- [Troubleshooting](#troubleshooting)
- [Sharp Edges](#sharp-edges)
- [Replacing a hand-rolled health endpoint](#replacing-a-hand-rolled-health-endpoint)
- [Ways to reach go-health](#ways-to-reach-go-health)
- [Bumping go-health](#bumping-go-health)
- [Fleet](#fleet)
- [Contributing](#contributing)
- [Project Docs](#project-docs)
- [License](#license)

---

## Why three probes?

A single `/health` endpoint conflates "process alive" with "dependencies reachable." When a dependency blips, the endpoint returns 503, the kubelet restarts the pod, and a restart cascade follows, even though the process itself is fine.

Splitting probes breaks this coupling:

- **Liveness** never checks dependencies. Only a deadlocked or crashed process fails.
- **Readiness** checks dependencies but only returns 503 for critical failures. Non-critical failures (e.g. metrics exporter) appear in the response body without removing the pod from rotation.
- **Startup** lets slow-booting apps use a generous kubelet `failureThreshold` without affecting liveness/readiness sensitivity.

## Install

```bash
go get github.com/larsartmann/go-health
```

**Requirements:** Go 1.27+ (the library imports `encoding/json/v2`). Import path is the module path plus the package: `github.com/larsartmann/go-health`, `/checks`, `/aggregate`, `/federation`.

### Facts

Checked against the source at v0.11.0 (2026-12-04). The [go-health skill](.agents/skills/go-health/SKILL.md) routes agents here instead of restating any of it.

| Fact                            | Detail                                                                                                                                                                                                                                                                                                                                                             |
| ------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| samber/do is **not required**   | `NewChecks`, `NewWithHealthCheck`, `NewWithDetailedCheck` and `NewWithRecorder` build a probe with no injector. Only `New(injector, ...)` resolves do's health checker.                                                                                                                                                                                            |
| What lands in your module graph | `github.com/samber/do/v2` v2.1.0, `github.com/samber/go-type-to-string` (do's own naming helper), `github.com/larsartmann/go-branded-id` (the `InstanceID` type). There is no dependency-free sub-module to `go get`: the four packages ship in one module whose `go.mod` requires all three (`health/checks` itself imports nothing beyond the standard library). |
| One module, four packages       | `health` (the `Probe`, handlers, options), `health/checks` (stdlib check functions), `health/aggregate` (merge probes in one process), `health/federation` (merge probes over HTTP).                                                                                                                                                                               |
| Default endpoints               | `DefaultRoutes()` mounts `GET /healthz`, `GET /readyz`, `GET /startupz` and `GET /version`. The version mount **panics at registration** on a probe without a `WithVersion` stamp; set `Routes.Version = ""` to leave it out.                                                                                                                                      |
| Grade is per check name         | A failure is 503 only for names in `WithCriticalServices`. Every other failure is `warn`: HTTP 200, visible in the body. `Start()` fails with `ErrUnknownCriticalService` for a critical name that never ran.                                                                                                                                                      |
| Timeout is per batch            | `WithTimeout` (default 5s) is one deadline shared by every check in a batch. Per-service timeouts exist only on the samber/do path (`do.InjectorOpts.HealthCheckTimeout`, set at injector creation).                                                                                                                                                               |
| Platforms                       | CI tests linux/amd64 only. The root, `aggregate` and `federation` packages are platform-independent Go (no cgo, no syscalls). `health/checks` **does not compile on Windows** (`checks.Disk` calls `syscall.Statfs`); `checks.Database` takes a `*sql.DB`.                                                                                                         |
| Latest release                  | v0.11.0 (2026-12-04). Verify with `git ls-remote --tags https://github.com/larsartmann/go-health` sorted by `sort -V`; see [Bumping go-health](docs/bumping.md).                                                                                                                                                                                                   |

## Is this for you?

Answer the first row that matches, then stop.

| If this is your situation                                                                                                 | Verdict                                                                                                                                                                  |
| ------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Something polls your process over HTTP to decide whether to route traffic or restart it, and the process has dependencies | **Adopt.** That is the whole use case: kubelet liveness/readiness/startup probes, a load balancer health check, a Cloud Run or systemd watchdog polling a URL.           |
| You are on go-appkit or cqrs-htmx                                                                                         | **You already have go-health** through their bridge. Do not add a second probe; see [Ways to reach go-health](docs/ways-to-reach.md) for what the bridge passes through. |
| A CLI, a batch job, a one-shot worker, anything without a listener                                                        | **Do not adopt.** Nothing polls it; `Ready()`/`AwaitReady` only pay off inside a larger process. Write a one-line NOT APPLICABLE in a review and stop.                   |
| One replica, no orchestrator, no load balancer                                                                            | **Do not adopt yet.** A five-line `/health` handler is enough until something restarts or routes based on it. Adopt when the second replica or the orchestrator arrives. |
| You want a status page for humans                                                                                         | **Not here.** The probe is the unauthenticated, machine-polled half; [go-health-dashboard](https://github.com/larsartmann/go-health-dashboard) renders the human half.   |
| Not Go                                                                                                                    | **Do not adopt.**                                                                                                                                                        |

If you arrived with a hand-rolled `/health` handler and a JSON contract callers depend on, [Replacing a hand-rolled health endpoint](docs/replacing-your-health.md) keeps the contract.

## Compatibility

What CI actually tests on every push — not what merely compiles:

| Dimension | Tested                                                 |
| --------- | ------------------------------------------------------ |
| Go        | 1.27.x — CI runs go 1.27.2 (Nix-pinned) on linux/amd64 |
| OS/arch   | linux/amd64 — the only configuration CI tests          |
| samber/do | v2.1.0 (the pinned `go.mod` dependency)                |
| Aggregate | same module version, tested in the same suite          |

Other OS/arch combinations are untested. The root, `aggregate` and `federation` packages are
platform-independent Go (no cgo, no syscalls), so they are _expected_ to work on darwin,
windows and arm64, but that is not a claim — run the test suite on your target before relying
on it. `health/checks` is the exception: it does not compile on Windows, because
`checks.Disk` calls `syscall.Statfs`. A CI OS matrix is deliberately deferred: darwin can no
longer evaluate the Nix flake at all (nixpkgs 26.11 dropped x86_64-darwin; see `flake.nix`),
so those jobs would assert nothing.

Building requires Go 1.27+: the library imports `encoding/json/v2`, which is
stable stdlib there (go.mod's `go 1.27` directive excludes older toolchains).
No `GOEXPERIMENT` is needed anywhere — the flake sets up the toolchain, and
bare `go` commands just work on a 1.27+ host. Verified against go1.27.2:
the library builds and the full test suite passes with `GOEXPERIMENT` unset.
CI pins 1.27.2 because the October 2026 stdlib advisories (GO-2026-6603
through -6617, net/http and crypto/tls) are fixed only there. On an older
local toolchain, `GOTOOLCHAIN=auto` (the default) downloads what go.mod
demands — nothing to configure; a hermetic pin lives in the Nix flake.

Older Go toolchains are unsupported. Other samber/do v2.x versions are
expected to work but are not covered by CI — if you bump it, run the test
suite against your version before relying on it. go-health releases can
carry breaking changes in 0.x minors; [Bumping go-health](docs/bumping.md)
lists them and the companion modules that move in lockstep.

## What go-health is NOT

go-health is a **probe**, not a diagnostics page. It deliberately does not
expose install type, server OS, storage totals, or database engine/migration
state (the paperless-ngx `/api/status/` field set) — those belong behind
authentication in your own staff-only view or [go-health-dashboard](https://github.com/larsartmann/go-health-dashboard),
never on an unauthenticated kubelet endpoint. It also does not log, render
HTML, or own your HTTP server, and it is the wrong tool when nothing polls
the process (see [Is this for you?](#is-this-for-you)). See [docs/system-status-vs-probe.md](docs/system-status-vs-probe.md)
for the genre comparison and [docs/probe-threat-model.md](docs/probe-threat-model.md)
for the unauthenticated-probe threat model and consumer hardening checklist.

## Quick Start

No container, no framework: one map of named checks feeds all three probes.

```go
package main

import (
	"context"
	"log"
	"net/http"

	"github.com/larsartmann/go-health"
)

func main() {
	// One entry per dependency. A name listed as critical turns its failure
	// into 503 on /readyz; every other failure is "warn" (HTTP 200).
	probe := health.NewChecks(map[string]health.CheckFunc{
		"database": pingDatabase, // func(ctx context.Context) error
	}, health.WithCriticalServices("database"))

	// Validates the configuration and launches the 1s background refresh loop.
	// Fails with ErrUnknownCriticalService for a critical name that never ran.
	if err := probe.Start(context.Background()); err != nil {
		log.Fatal(err)
	}
	defer probe.Shutdown()

	mux := http.NewServeMux()
	probe.RegisterRoutes(mux, health.DefaultRoutes())
	log.Fatal(http.ListenAndServe(":8080", mux))
}
```

`DefaultRoutes()` also mounts `GET /version`, and that mount **panics on a probe without a build stamp**: add `health.WithVersion(version)` (the [Version stamping recipe](#version-stamping-recipe)) or set `Routes.Version = ""` to leave `/version` unmounted. The five mistakes that account for most first-week surprises are in [Sharp Edges](docs/sharp-edges.md).

This example runs as [`ExampleNewChecks`](https://pkg.go.dev/github.com/larsartmann/go-health#example-NewChecks). Coming from a hand-rolled `/health` handler with callers that depend on its JSON? [docs/replacing-your-health.md](docs/replacing-your-health.md) is a fifteen-line migration that keeps the contract.

### If you use samber/do

The injector constructor grades whatever do's `HealthCheckWithContext` reports:

```go
injector := do.New()
// ... register services ...

probe := health.New(injector, health.WithCriticalServices("database", "redis"))

// do reports a never-invoked lazy service as healthy. Force every critical
// service to exist before Start so its HealthCheck really runs.
do.MustInvokeNamed[*Database](injector, "database")
do.MustInvokeNamed[*Cache](injector, "redis")

if err := probe.Start(ctx); err != nil {
	log.Fatal(err)
}
defer probe.Shutdown()
```

## Which constructor should I use?

All paths share the same options, handlers, and wire format. Pick by check source:

| Your checks live in...                                       | Constructor                                               | Notes                                                                                                             |
| ------------------------------------------------------------ | --------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------- |
| plain Go functions                                           | `health.NewChecks(map[string]health.CheckFunc, opts...)`  | The default choice. Concurrent execution, per-check `duration_ns`, panic recovery, batch deadline.                |
| a samber/do injector                                         | `health.New(injector, opts...)`                           | Resolves `do.HealthcheckerWithContext` at construction; critical services must be eagerly invoked.                |
| one batch function (`func(ctx) map[string]error`)            | `health.NewWithHealthCheck(fn, opts...)`                  | You own execution and ordering: composed checks, another DI container, external endpoints.                        |
| the same, with per-check timing                              | `health.NewWithDetailedCheck(fn, opts...)`                | Reports `CheckDetail{Err, Duration}`; classification stays with the probe.                                        |
| an existing observer of batches (audit log, flight recorder) | `health.New(injector, health.WithHealthRecorder(r), ...)` | Any `RecordHealthCheckWithContext(ctx, injector) map[string]error` implementor; works over an empty injector too. |
| a recorder, but no injector                                  | `health.NewWithRecorder(r, opts...)`                      | Same seam without a do container.                                                                                 |
| the metadata-rich variant of the above                       | implement `DetailedHealthRecorder`                        | Adds `DurationNanos` to the wire without changing classification.                                                 |

`WithHealthRecorder` has no effect on the three standalone constructors and is rejected at `Start` with `ErrRecorderNotApplicable` (the explicit function owns batch execution). Design: [docs/named-checks-design.md](docs/named-checks-design.md).

## Sample Responses

**Healthy (200):**

```json
{
  "status": "pass",
  "version": "1.0.0",
  "uptime": "5m32s",
  "total_latency_ms": 12,
  "checks": {
    "database": { "status": "pass" },
    "redis": { "status": "pass" }
  }
}
```

**Degraded, non-critical failure (200):**

```json
{
  "status": "warn",
  "version": "1.0.0",
  "uptime": "5m32s",
  "total_latency_ms": 15,
  "checks": {
    "database": { "status": "pass", "since": "2026-09-15T12:04:02Z" },
    "redis": { "status": "pass", "since": "2026-09-15T12:04:02Z" },
    "metrics-exporter": {
      "status": "warn",
      "error": "connection refused",
      "since": "2026-09-15T12:19:47Z"
    }
  }
}
```

**Critical failure (503), with executor-reported duration:**

```json
{
  "status": "fail",
  "version": "1.0.0",
  "uptime": "5m32s",
  "total_latency_ms": 5004,
  "checks": {
    "database": {
      "status": "fail",
      "error": "context deadline exceeded",
      "since": "2026-09-15T12:27:33Z",
      "duration_ns": 5000000000
    },
    "redis": { "status": "pass", "since": "2026-09-15T12:04:02Z" }
  }
}
```

Every check carries `since` — when the probe first observed the current
status ("failing since 12:27") — and, when the check executor reports it,
`duration_ns`. Both are omitted (`omitzero`) when unknown; see
[docs/check-metadata-design.md](docs/check-metadata-design.md). To make
`duration_ns` appear, follow
[docs/detailed-checks-cookbook.md](docs/detailed-checks-cookbook.md) —
`NewChecks` reports it automatically, and self-timed or recorder-based
setups have one-function upgrade paths.

## Three Probes

| Endpoint    | Purpose                       | Returns 503 when...                         |
| ----------- | ----------------------------- | ------------------------------------------- |
| `/healthz`  | Liveness, process alive?      | Never (always 200 unless process is dead)   |
| `/readyz`   | Readiness, can serve traffic? | Any critical service fails or shutting down |
| `/startupz` | Startup, done booting?        | Not all critical services have passed yet   |

### Which probe should I hit?

Match the consumer to the probe. Each answers a different question, so pointing the wrong one at the wrong consumer is the most common misconfiguration in this library (a load balancer on `/healthz` never drains a broken instance; liveness on `/readyz` restarts pods over dependency blips).

| Consumer                            | Point it at            | Behavior                                                                                                                                                          |
| ----------------------------------- | ---------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| kubelet `livenessProbe`             | `/healthz`             | Always 200 while the process runs; zero dependency checks                                                                                                         |
| kubelet `readinessProbe`            | `/readyz`              | 503 on critical failure; 200 (`warn`) for non-critical failures                                                                                                   |
| kubelet `startupProbe`              | `/startupz`            | 503 until every critical service passed once, then latches to 200 forever                                                                                         |
| external load balancer / single URL | `Probe.Healthz()`      | 503 while booting, failing, or draining; 200 otherwise                                                                                                            |
| dashboard or a human debugging      | `/readyz`              | Full per-check body, including `since` and `duration_ns`                                                                                                          |
| scripts / deploy tooling            | `/version`             | Build stamp as `{"version":"..."}` — mounted by `DefaultRoutes()` (stamp via `WithVersion`, registration panics otherwise) or wired manually; GET-only, never 503 |
| in-process code, middleware, tests  | `Status()` / `Ready()` | Cached roll-up read; never triggers a dependency check                                                                                                            |

## What go-health is NOT

go-health is a **probe**, not a diagnostics page. It deliberately does not
expose install type, server OS, storage totals, or database engine/migration
state (the paperless-ngx `/api/status/` field set) — those belong behind
authentication in your own staff-only view or [go-health-dashboard](https://github.com/larsartmann/go-health-dashboard),
never on an unauthenticated kubelet endpoint. It also does not log, render
HTML, or own your HTTP server, and it is the wrong tool when nothing polls
the process (see [Is this for you?](#is-this-for-you)). See [docs/system-status-vs-probe.md](docs/system-status-vs-probe.md)
for the genre comparison and [docs/probe-threat-model.md](docs/probe-threat-model.md)
for the unauthenticated-probe threat model and consumer hardening checklist.

## Quick Start

No container, no framework: one map of named checks feeds all three probes.

```go
package main

import (
	"context"
	"log"
	"net/http"

	"github.com/larsartmann/go-health"
)

func main() {
	// One entry per dependency. A name listed as critical turns its failure
	// into 503 on /readyz; every other failure is "warn" (HTTP 200).
	probe := health.NewChecks(map[string]health.CheckFunc{
		"database": pingDatabase, // func(ctx context.Context) error
	}, health.WithCriticalServices("database"))

	// Validates the configuration and launches the 1s background refresh loop.
	// Fails with ErrUnknownCriticalService for a critical name that never ran.
	if err := probe.Start(context.Background()); err != nil {
		log.Fatal(err)
	}
	defer probe.Shutdown()

	mux := http.NewServeMux()
	probe.RegisterRoutes(mux, health.DefaultRoutes())
	log.Fatal(http.ListenAndServe(":8080", mux))
}
```

`DefaultRoutes()` also mounts `GET /version`, and that mount **panics on a probe without a build stamp**: add `health.WithVersion(version)` (the [Version stamping recipe](#version-stamping-recipe)) or set `Routes.Version = ""` to leave `/version` unmounted. The five mistakes that account for most first-week surprises are in [Sharp Edges](docs/sharp-edges.md).

This example runs as [`ExampleNewChecks`](https://pkg.go.dev/github.com/larsartmann/go-health#example-NewChecks). Coming from a hand-rolled `/health` handler with callers that depend on its JSON? [docs/replacing-your-health.md](docs/replacing-your-health.md) is a fifteen-line migration that keeps the contract.

### If you use samber/do

The injector constructor grades whatever do's `HealthCheckWithContext` reports:

```go
injector := do.New()
// ... register services ...

probe := health.New(injector, health.WithCriticalServices("database", "redis"))

// do reports a never-invoked lazy service as healthy. Force every critical
// service to exist before Start so its HealthCheck really runs.
do.MustInvokeNamed[*Database](injector, "database")
do.MustInvokeNamed[*Cache](injector, "redis")

if err := probe.Start(ctx); err != nil {
	log.Fatal(err)
}
defer probe.Shutdown()
```

## Which constructor should I use?

All paths share the same options, handlers, and wire format. Pick by check source:

| Your checks live in...                                       | Constructor                                               | Notes                                                                                                             |
| ------------------------------------------------------------ | --------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------- |
| plain Go functions                                           | `health.NewChecks(map[string]health.CheckFunc, opts...)`  | The default choice. Concurrent execution, per-check `duration_ns`, panic recovery, batch deadline.                |
| a samber/do injector                                         | `health.New(injector, opts...)`                           | Resolves `do.HealthcheckerWithContext` at construction; critical services must be eagerly invoked.                |
| one batch function (`func(ctx) map[string]error`)            | `health.NewWithHealthCheck(fn, opts...)`                  | You own execution and ordering: composed checks, another DI container, external endpoints.                        |
| the same, with per-check timing                              | `health.NewWithDetailedCheck(fn, opts...)`                | Reports `CheckDetail{Err, Duration}`; classification stays with the probe.                                        |
| an existing observer of batches (audit log, flight recorder) | `health.New(injector, health.WithHealthRecorder(r), ...)` | Any `RecordHealthCheckWithContext(ctx, injector) map[string]error` implementor; works over an empty injector too. |
| a recorder, but no injector                                  | `health.NewWithRecorder(r, opts...)`                      | Same seam without a do container.                                                                                 |
| the metadata-rich variant of the above                       | implement `DetailedHealthRecorder`                        | Adds `DurationNanos` to the wire without changing classification.                                                 |

`WithHealthRecorder` has no effect on the three standalone constructors and is rejected at `Start` with `ErrRecorderNotApplicable` (the explicit function owns batch execution). Design: [docs/named-checks-design.md](docs/named-checks-design.md).

## Sample Responses

**Healthy (200):**

```json
{
  "status": "pass",
  "version": "1.0.0",
  "uptime": "5m32s",
  "total_latency_ms": 12,
  "checks": {
    "database": { "status": "pass" },
    "redis": { "status": "pass" }
  }
}
```

**Degraded, non-critical failure (200):**

```json
{
  "status": "warn",
  "version": "1.0.0",
  "uptime": "5m32s",
  "total_latency_ms": 15,
  "checks": {
    "database": { "status": "pass", "since": "2026-09-15T12:04:02Z" },
    "redis": { "status": "pass", "since": "2026-09-15T12:04:02Z" },
    "metrics-exporter": {
      "status": "warn",
      "error": "connection refused",
      "since": "2026-09-15T12:19:47Z"
    }
  }
}
```

**Critical failure (503), with executor-reported duration:**

```json
{
  "status": "fail",
  "version": "1.0.0",
  "uptime": "5m32s",
  "total_latency_ms": 5004,
  "checks": {
    "database": {
      "status": "fail",
      "error": "context deadline exceeded",
      "since": "2026-09-15T12:27:33Z",
      "duration_ns": 5000000000
    },
    "redis": { "status": "pass", "since": "2026-09-15T12:04:02Z" }
  }
}
```

Every check carries `since` — when the probe first observed the current
status ("failing since 12:27") — and, when the check executor reports it,
`duration_ns`. Both are omitted (`omitzero`) when unknown; see
[docs/check-metadata-design.md](docs/check-metadata-design.md). To make
`duration_ns` appear, follow
[docs/detailed-checks-cookbook.md](docs/detailed-checks-cookbook.md) —
`NewChecks` reports it automatically, and self-timed or recorder-based
setups have one-function upgrade paths.

## Three Probes

| Endpoint    | Purpose                       | Returns 503 when...                         |
| ----------- | ----------------------------- | ------------------------------------------- |
| `/healthz`  | Liveness, process alive?      | Never (always 200 unless process is dead)   |
| `/readyz`   | Readiness, can serve traffic? | Any critical service fails or shutting down |
| `/startupz` | Startup, done booting?        | Not all critical services have passed yet   |

### Which probe should I hit?

Match the consumer to the probe. Each answers a different question, so pointing the wrong one at the wrong consumer is the most common misconfiguration in this library (a load balancer on `/healthz` never drains a broken instance; liveness on `/readyz` restarts pods over dependency blips).

| Consumer                            | Point it at            | Behavior                                                                                                                                                          |
| ----------------------------------- | ---------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| kubelet `livenessProbe`             | `/healthz`             | Always 200 while the process runs; zero dependency checks                                                                                                         |
| kubelet `readinessProbe`            | `/readyz`              | 503 on critical failure; 200 (`warn`) for non-critical failures                                                                                                   |
| kubelet `startupProbe`              | `/startupz`            | 503 until every critical service passed once, then latches to 200 forever                                                                                         |
| external load balancer / single URL | `Probe.Healthz()`      | 503 while booting, failing, or draining; 200 otherwise                                                                                                            |
| dashboard or a human debugging      | `/readyz`              | Full per-check body, including `since` and `duration_ns`                                                                                                          |
| scripts / deploy tooling            | `/version`             | Build stamp as `{"version":"..."}` — mounted by `DefaultRoutes()` (stamp via `WithVersion`, registration panics otherwise) or wired manually; GET-only, never 503 |
| in-process code, middleware, tests  | `Status()` / `Ready()` | Cached roll-up read; never triggers a dependency check                                                                                                            |

### Which constructor should I use?

All paths share the same options, handlers, and wire format. Pick by check source:

| Your checks live in...                                       | Constructor                                               | Notes                                                                                                             |
| ------------------------------------------------------------ | --------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------- |
| a samber/do injector (the common case)                       | `health.New(injector, opts...)`                           | Resolves `do.HealthcheckerWithContext` at construction; critical services must be eagerly invoked.                |
| any function (`func(ctx) map[string]error`)                  | `health.NewWithHealthCheck(fn, opts...)`                  | Injector-free: composed checks, other DI containers, external endpoints.                                          |
| the same, but you want per-check `duration_ns`               | `health.NewWithDetailedCheck(fn, opts...)`                | Reports `CheckDetail{Err, Duration}`; classification stays with the probe.                                        |
| a fixed, named set of Go functions                           | `health.NewChecks(map[string]health.CheckFunc, opts...)`  | Concurrent execution, per-check duration, panic recovery, batch deadline. See docs/named-checks-design.md.        |
| an existing observer of batches (audit log, flight recorder) | `health.New(injector, health.WithHealthRecorder(r), ...)` | Any `RecordHealthCheckWithContext(ctx, injector) map[string]error` implementor; works over an empty injector too. |
| the metadata-rich variant of the above                       | implement `DetailedHealthRecorder`                        | Adds `DurationNanos` to the wire without changing classification.                                                 |

`WithHealthRecorder` has no effect on the three standalone constructors (the explicit function owns batch execution).

## What go-health is NOT

go-health is a **probe**, not a diagnostics page. It deliberately does not
expose install type, server OS, storage totals, or database engine/migration
state (the paperless-ngx `/api/status/` field set) — those belong behind
authentication in your own staff-only view or [go-health-dashboard](https://github.com/larsartmann/go-health-dashboard),
never on an unauthenticated kubelet endpoint. It also does not log, render
HTML, or own your HTTP server. See [docs/system-status-vs-probe.md](docs/system-status-vs-probe.md)
for the genre comparison and [docs/probe-threat-model.md](docs/probe-threat-model.md)
for the unauthenticated-probe threat model and consumer hardening checklist.

## Key Features

- **Liveness never checks dependencies** — returns in microseconds, always 200. Prevents restart cascades.
- **Readiness gates on critical services only** — non-critical failures set status to `warn` (HTTP 200, degraded).
- **Startup latches** — once all critical services pass, always returns 200 without re-checking.
- **No container needed** — `NewChecks` builds the probe from a map of named check functions; `New(injector, ...)` is the samber/do path, not a requirement.
- **Per-check metadata** — every check reports `since` (how long it has been in its current status, probe-observed transition tracking) and `duration_ns` when its executor reports timing (`NewWithDetailedCheck`, `DetailedHealthRecorder`); both omitted when unknown.
- **Background caching** (1s default) — kubelet/LB polling doesn't hammer dependencies.
- **Shutdown-aware** — `Shutdown()` flips readiness to 503 immediately; liveness stays 200.
- **`aggregate` and `federation`** — merge probes in one process or over HTTP into one surface. Passive, no goroutines of their own; per-process scalars (`version`, `uptime`, `instance_id`) do not survive a merge. One production consumer today (the dashboard's hub).
- **Method-set enforcement** — `WithAllowedMethods(...)` rejects non-allowed methods with 405 and a sorted `Allow` header (calling it with no arguments restricts to GET).
- **Build-version endpoint** — `health.VersionHandler(stamp)` serves the binary's ldflags/VCS version as `{"version":"..."}` next to the health routes; identity, not health (no checks, always 200, unaffected by shutdown, GET-only 405 unconditionally).
- **Programmatic health API** — `Status()`, `Alive()`, `Ready()`, `AwaitReady(ctx)`, `Healthz()` — query health without spinning up HTTP; register the probe in its own injector via `HealthCheck`.
- **Observability seam** — `WithEvaluationHook(fn)` observes every classified response; Prometheus exposition and OpenTelemetry compose on top without new dependencies.
- **Panic-hardened** — panics from misbehaving recorders are recovered, reported as a failed check wrapping `health.ErrPanicDuringHealthCheck`, and roll readiness up to 503 (fail closed) instead of crashing your process or lying with a 200. (Note: a service whose own `HealthCheck` panics on the raw-injector path crashes the process — samber/do runs each check in a goroutine; keep service checks total.)
- **Read-only accessors** — `CachedResponse()` and `RefreshInterval()` let dashboards and middleware read cached health state without triggering a synchronous evaluation.
- **Flood-safe live mode** — `WithLiveThrottle(d)` coalesces live-mode request floods into one evaluation per window.
- **Deterministic tests** — `WithNowFunc(fn)` drives uptime, timestamps, and throttle freshness from an injected clock; no sleeps.
- **Config validation** — `Start()` validates configuration and returns an error on invalid settings (zero/negative timeout, negative refresh interval) and on `WithCriticalServices` names that never ran in the first batch (`ErrUnknownCriticalService` — a typo'd critical name would otherwise silently block the startup latch forever).
- **Optional recorder** — wire any `HealthRecorder` (e.g. `samber-do-auditlog.Plugin`) to observe every check batch. `ChainRecorders(...)` observes one batch through several sinks and keeps durations from detailed members; `HealthRecorderFunc` adapts a closure; `NewWithRecorder(...)` builds a probe without a samber/do injector.
- **Typed critical identity** — `WithCriticalService[T]()` marks do's type-inferred service as critical and `DoServiceName[T]()` names the same key, so a critical list cannot drift from the registration or fall out of sync with a display-name table.
- **Cache freshness is explicit** — `CacheAge()` distinguishes "never evaluated" from "fresh pass", `CachedResponseFresh(maxAge)` implements serve-cache-or-fall-through, and `EvaluateAndCache(ctx)` refreshes the served snapshot instead of answering once and leaving the cache stale. `Response.Clone()` is the sanctioned copy before projecting synthetic rows onto a cached view.
- **Partial route mounting** — `RegisterRoutes` skips an empty `Routes` field, so a service can expose only `/readyz` (or any subset) without mounting handlers it does not serve. `Routes.Version` is default-mounted via `DefaultRoutes()` and hard-fails at registration on an unstamped probe — the version endpoint must answer truthfully or not at all (aggregate/federation have no build identity and never mount it).
- **Method-qualified default routes** — `DefaultRoutes()` returns `GET /healthz`, `GET /readyz`, `GET /startupz`, `GET /version`, so registration cannot conflict with common `ServeMux` shapes such as a `GET /{slug}` page route (a bare `/healthz` panics at registration against that pattern). Custom `Routes` values still accept any pattern.

## Configuration Reference

### `WithCriticalServices(names ...string)`

Marks services as critical. If any fails its health check, readiness returns 503. Services not listed are non-critical — their failures appear in the response body but do not change the HTTP status code.

```go
health.WithCriticalServices("database", "redis")
```

### `WithCriticalService[T]()` and `DoServiceName[T]()`

The typed spelling for services samber/do registered by type: `WithCriticalService[T]()` appends `DoServiceName[T]()` (the exact key do infers and reports in the batch) to the critical set. Use it instead of reconstructing do's internal name with `go-type-to-string`; the two sides read the same helper, so a changed registration type cannot silently fall out of the critical list.

```go
probe := health.New(injector,
    health.WithCriticalService[*database.DB](),
    health.WithCriticalServices("named-cache"), // explicitly named services stay literal
)

label := health.DoServiceName[*database.DB]() // same key, for display-name tables
```

### `WithVersion(v string)`

Sets the application version string included in health responses.

### `WithTimeout(d time.Duration)`

Sets the **batch-level** context deadline shared across ALL services in a single evaluation (default: 5s). All checks run concurrently against the same deadline — a slow dependency can silently steal time from every other check.

For **per-service** timeout isolation, configure samber/do's native option at injector creation time:

```go
injector := do.NewWithOpts(&do.InjectorOpts{HealthCheckTimeout: 2 * time.Second})
```

This library does not override that setting; it only controls the outer batch deadline. See [docs/timeout-design.md](docs/timeout-design.md) for the full analysis.

### `WithRefreshInterval(d time.Duration)`

Controls background cache refresh cadence (default: 1s):

- **Greater than zero** — launches a goroutine that re-evaluates health checks on this interval. Readiness handlers serve the cached result for O(1) response time.
- **Zero** — no background goroutine. Readiness evaluates live per request until a snapshot is published. `Start` publishes the boot-time batch even at zero, so a started live-mode probe keeps serving that snapshot until a throttled live evaluation (`WithLiveThrottle`) replaces it: pair the two for freshness without a loop. Use for low-traffic or development scenarios.

```go
health.WithRefreshInterval(0) // live mode
```

### `WithBootTime(t time.Time)`

Overrides the boot timestamp used to compute uptime. Defaults to the time `New()` was called. Useful for testing.

### `WithAllowedMethods(methods ...string)`

Method-set guard for the handlers: the listed methods are accepted alongside GET (always allowed); everything else gets a 405 whose `Allow` header lists the full set, sorted. Calling it with no arguments restricts the handlers to GET alone — the canonical spelling of the retired `WithGETOnly()` (deprecated v0.1.1, removed in v0.7.0; the CHANGELOG carries the migration):

```go
health.WithAllowedMethods(http.MethodHead) // kubelet GET + LB HEAD both pass
```

### `WithInstanceID(id InstanceID)`

Sets a replica identifier echoed in every response as `instance_id`. Use it when several instances serve behind one load balancer and dashboards must attribute a response to the pod that produced it.

Replica identifiers are a strong type, not a bare string: wrap raw text with `health.NewInstanceID` so identifiers cannot be confused with other strings at compile time. The zero value (empty string) leaves `instance_id` unset.

```go
hostname, _ := os.Hostname()
health.WithInstanceID(health.NewInstanceID(hostname))
```

Read it back with `resp.InstanceID.Get()`.

### `WithEvaluationHook(fn func(Response))`

Registers a callback invoked synchronously after every evaluation with the fully classified response — the seam for metrics (e.g. a Prometheus gauge) and alerting without polling. The hook must be fast and must not mutate the response.

### `WithLiveThrottle(d time.Duration)`

Coalesces live-mode request floods: within the throttle window, requests are served the stored result of the previous evaluation instead of each starting its own batch. One evaluation per window, no matter how many requests arrive.

**Interaction with the `Start`-populated cache.** The throttle changes the readiness read path: a handler serves any stored result younger than the window — including the one the background refresh loop writes — and evaluates live only when the stored result is older than the window. Concretely: with the default cache (`WithRefreshInterval(1s)`) a window at least as large as the refresh interval means requests never trigger evaluations; the loop refreshes, requests only read. With `WithRefreshInterval(0)` (live mode) the window is what turns a request flood into one batch per window. Liveness is unaffected; startup never throttles. This paragraph is test-backed: requests against the loop-refreshed cache trigger zero batches (`TestWithLiveThrottle_StartCacheServesWithoutBatches`), a stale stored result triggers exactly one live evaluation (`TestWithLiveThrottle_StaleCacheTriggersExactlyOneEvaluation`), and live-mode freshness is deterministic under a fake clock (`TestWithLiveThrottle_FakeClockFreshnessDeterministic`).

### `WithShutdownGracePeriod(d time.Duration)`

Automatic two-phase shutdown timing: `Shutdown()` first marks the probe as draining (readiness 503) and stops the loop after the grace period, replacing the manual `MarkShuttingDown()` + sleep + `Shutdown()` sequence.

### `WithNowFunc(fn func() time.Time)`

Overrides the clock used for uptime, response timestamps, and live-throttle freshness. Defaults to `time.Now`. Inject a fixed clock in tests for fully deterministic assertions.

### `WithHealthRecorder(r HealthRecorder)`

Wires a `HealthRecorder` so every health-check batch is observable by an external system. When nil (the default), checks run against the raw injector.

### Version stamping recipe

One line wires build identity end to end — inject at build, serve at runtime:

```go
// main.go
var version = "dev" // set via -ldflags
probe := health.New(injector,
    health.WithVersion(version), // stamped into every response body
)
mux.Handle("/version", health.VersionHandler(version)) // standalone: {"version":"..."}, GET-only, never 503
// DefaultRoutes() already mounts GET /version for stamped probes — remove
// the line above (or drop Routes.Version) to avoid double registration.
```

```sh
go build -ldflags "-X main.version=$(git describe --tags --always)" ./cmd/myapp
```

Prefer VCS stamping over hand-rolled `-X` when you can: with `go build` on Go 1.24+, `runtime/debug.ReadBuildInfo()` carries `vcs.revision`/`vcs.tag`; pass the short form to `WithVersion`/`VersionHandler` and keep one source of truth. (A `WithVersionFromBuildInfo` convenience was considered and rejected for now — the two-line recipe above covers it without new API surface.)

### Response sanitization (`CoerceValidUTF8`)

Every served response body is coerced to valid UTF-8 before it reaches the wire — invalid bytes become U+FFFD — so a dependency whose error text carries broken encoding can never produce a malformed body. `CoerceValidUTF8` is also exported for hosts that post-process a `Response` themselves.

Its former name `SanitizeResponse` is **deprecated** (v0.9) and points here: the name never described the operation (nothing is removed; bytes are coerced). It keeps working unchanged for the rest of v0.x — migrate mechanically:

```go
// before
resp = health.SanitizeResponse(resp)
// after
resp = health.CoerceValidUTF8(resp)
```

## Shutdown Awareness

Call `Shutdown()` during your server's graceful-drain path. Readiness immediately returns 503 so load balancers stop sending traffic before connections close. Liveness stays 200 because the process is still alive.

For **two-phase** graceful shutdown, call `MarkShuttingDown()` first (starts draining), then `Shutdown()` after a grace period (stops the refresh loop):

```go
// Phase 1: signal load balancers to drain
probe.MarkShuttingDown()

// ... wait for connections to drain ...

// Phase 2: stop background loop
probe.Shutdown()
```

## Programmatic Health API

Not every consumer speaks HTTP. CLIs, background workers, and test harnesses can query the same cached state the handlers serve — with zero dependency checks:

```go
if probe.Ready() {
    serveTraffic()
}

// Block until the instance can serve, or give up after 30s.
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()
if err := probe.AwaitReady(ctx); err != nil {
    log.Fatal("instance never became ready: ", err)
}
```

For deployments that expose a single health endpoint (external load balancers, composition layers), `Healthz()` answers one question — "should traffic be routed here?" — combining the startup latch, readiness roll-up, and shutdown state into one 200/503 answer.

The probe is also a first-class samber/do citizen: `HealthCheck(ctx)` satisfies `do.HealthcheckerWithContext` (register the probe in its own injector; it wraps `health.ErrProbeUnhealthy` when the roll-up is fail), and `AsShutdowner()` adapts it to `do.ShutdownerWithError` for container-managed shutdown.

No samber/do injector? Build a probe from any batch function:

```go
probe := health.NewWithHealthCheck(func(ctx context.Context) map[string]error {
    return map[string]error{"database": db.PingContext(ctx)}
}, health.WithCriticalServices("database"))
```

Or from plain named checks — `NewChecks` runs them concurrently, times each check, recovers a panicking check into that check's error, and abandons a check that ignores its context at the batch deadline (fail-closed) instead of hanging the probe:

```go
probe := health.NewChecks(map[string]health.CheckFunc{
    "database": func(ctx context.Context) error { return db.PingContext(ctx) },
    "cache":    pingCache,
}, health.WithCriticalServices("database"))
```

## Metrics

The library ships no metrics client — it provides the seam instead. `WithEvaluationHook(fn)` fires synchronously after every evaluation with the fully classified response, so a few lines of composition produce a Prometheus exposition without adding a dependency:

```go
probe := health.New(injector,
    health.WithEvaluationHook(func(resp health.Response) {
        healthGauge.Set(statusValue(resp.Status))
        for name, check := range resp.Checks {
            checkGauge.WithLabelValues(name, string(check.Status)).Set(1)
        }
    }),
)
```

A complete, verified ~40-line stdlib exposition writer lives in [`prometheus_example_test.go`](prometheus_example_test.go); the design rationale is in [docs/prometheus-exposition-design.md](docs/prometheus-exposition-design.md).

## Middleware

Handlers are plain `http.HandlerFunc`, so standard middleware composes directly — no library concept needed:

```go
mux.Handle("/readyz", authMiddleware(probe.ReadinessHandler()))
```

Wrap readiness (and startup) when they need auth or rate limiting; leave liveness unwrapped — the kubelet cannot send credentials, and liveness must never fail on auth. See [docs/middleware-design.md](docs/middleware-design.md) and the verified example in [`middleware_example_test.go`](middleware_example_test.go).

Pairing with the fleet's HTTP middleware library, [github.com/larsartmann/httputil](https://github.com/larsartmann/httputil)? [docs/httputil-integration.md](docs/httputil-integration.md) owns the recipes — endpoint split, code semantics through a full chain, method-guard ordering, drain ordering with `httputil.Server`, and a Server-Timing bridge for per-check durations — each proved by the [`testdata/httputil-interop`](testdata/httputil-interop/) fixture module (`nix run .#interop`).

## Aggregating Multiple Probes

One process can embed several independently configured probes — one per logical service or tenant — and expose their combined state as a single go-health surface via the [`aggregate`](aggregate/) sub-package:

```go
import "github.com/larsartmann/go-health/aggregate"

apiProbe := health.New(apiInjector, health.WithCriticalServices("db"))
webProbe := health.New(webInjector, health.WithCriticalServices("db", "cache"))

agg, err := aggregate.New(
    aggregate.Source{Name: "api", Probe: apiProbe},
    aggregate.Source{Name: "web", Probe: webProbe},
)
if err != nil {
    log.Fatal(err)
}

agg.RegisterRoutes(mux, health.DefaultRoutes())
```

The aggregate is passive: it adds no goroutines and merges on read (one lock-free cache load per source), so freshness is bounded by the slowest source's refresh interval. Overall status is the worst of the sources; every check is namespaced `source/check`, which keeps keys collision-free and gives consumers a stable grouping axis. Source names must not contain `/` — `aggregate.New` rejects them (reporting every invalid source at once via a joined error), because the name becomes the key prefix and a slash could alias another source's namespace (check names may contain `/`; everything before the first slash is the source name). Rationale in [docs/aggregate-source-name-design.md](docs/aggregate-source-name-design.md). Per-process scalars never survive a merge: the merged body has no `version`, `instance_id`, or `uptime`, because those fields describe one process and would lie in an aggregate view. Liveness stays dependency-blind (always 200); readiness is 503 on `fail` or any source shutting down; startup latches only when every source has booted. For the per-source question a dashboard asks next, `agg.SourceStatuses()` returns one roll-up status per source name (one atomic load per source, no evaluation; the merged status is the worst of those values).

## Federating Remote Probes

`aggregate` merges probes that live **in one process**. When the probes run in
separate deployments, the [`federation`](federation/) sub-package pulls their
health documents over HTTP and merges them into the same surface — so a hub
(e.g. `health.home.lan`) can render every service's checks per remote with no
consumer-side change:

```go
import "github.com/larsartmann/go-health/federation"

fed, err := federation.New(
    []federation.Remote{
        {Name: "api", URL: "http://api.internal:8080/readyz"},
        {Name: "web", URL: "http://web.internal:8080/readyz"},
    },
    federation.WithTimeout(3*time.Second),
)
if err != nil {
    log.Fatal(err)
}

fed.RegisterRoutes(mux, health.DefaultRoutes())
```

The merge rules mirror `aggregate`: checks land namespaced `name/check`,
overall status is the worst of the remotes, per-process scalars (`version`,
`instance_id`, `uptime`) are dropped, and startup latches per remote on its
first successful fetch. What differs is trust: remote bodies are **untrusted
input**. An unreachable, non-200, undecodable, or status-invalid remote
contributes one synthetic `name/reachable` FAIL check rather than freezing or
silently reporting healthy, responses are capped at 1 MiB, and a document
missing a valid status is refused whole. Liveness is fetch-free (always 200);
readiness serves the merged verdict, and `fed.MarkShuttingDown()` flips a
one-way drain so readiness answers 503 with `shutting_down: true` while the
fetches keep running — the load balancer pulls the hub before the listener
closes during graceful shutdown. Design:
[docs/federation-design.md](docs/federation-design.md). Because it fetches
live on every read, `RefreshInterval` is always 0 — cadence is the remotes'.

Two per-remote accessors round out the hub surface: `fed.SourceStatuses()`
returns each remote's own roll-up (unreachable and draining remotes report
`fail`, no startup-latch movement) so a dashboard can badge per-remote cards
without refolding `name/*` keys, and `fed.Healthz()` is the single-endpoint
"route traffic here?" handler the probe and aggregate already expose (503
while a latch is unset, the merged roll-up is fail, or the hub drains; `warn`
stays 200).

## Batteries: common checks

`health/checks` ships zero-dependency, stdlib-only check functions for common needs:

```go
import "github.com/larsartmann/go-health/checks"

probe := health.NewChecks(map[string]health.CheckFunc{
    "disk":  checks.Disk("/var/lib/app", 1<<30), // fail below 1 GiB free
    "mem":   checks.Memory(1 << 30),             // fail above 1 GiB heap
    "api":   checks.HTTP("https://api.internal/healthz", 2*time.Second),
    "db":    checks.Database(db, 2*time.Second), // any database/sql handle
}, health.WithCriticalServices("db")) // resources stay warn: alert, don't restart
```

Resource checks (Disk, Memory) are **warn-by-default**: list a name in
`WithCriticalServices` to escalate it to 503. Thresholds are arguments, not
constants — they are policy. See [docs/batteries-ownership-decision.md](docs/batteries-ownership-decision.md).

| Failure you want to catch             | Battery                           | Default grade |
| ------------------------------------- | --------------------------------- | ------------- |
| Disk filling up                       | `checks.Disk(path, minFreeBytes)` | warn          |
| Memory / heap pressure                | `checks.Memory(maxAllocBytes)`    | warn          |
| Dependency answering but broken       | `checks.HTTP(url, timeout)`       | warn          |
| Database unreachable or query failing | `checks.Database(db, timeout)`    | warn          |

Every battery is `func(ctx) error` and carries a documented sentinel error, so
it composes with `NewChecks`, `NewWithHealthCheck`, or any recorder path — the
`checks` package is not a separate runtime, it is a set of check functions.
Recipes and DB-metric guidance: [docs/system-checks-cookbook.md](docs/system-checks-cookbook.md).

## Audit Integration

When a `HealthRecorder` is provided via `WithHealthRecorder`, every health-check batch is delegated to the recorder instead of the raw injector. [`samber-do-auditlog`](https://github.com/larsartmann/samber-do-auditlog)'s `*Plugin` satisfies the interface implicitly:

> Coming from the pre-extraction API? See [docs/migration-plugin-to-recorder.md](docs/migration-plugin-to-recorder.md) for the `WithPlugin` → `WithHealthRecorder` rename.

```go
plugin, _ := auditlog.New(auditlog.Config{Enabled: true})
injector := do.NewWithOpts(plugin.Opts())

probe := health.New(injector, health.WithHealthRecorder(plugin))
```

A second implicit implementor ships in the go-appkit module family:
[`flightrecorderhealth.Trigger`](https://pkg.go.dev/github.com/larsartmann/go-appkit/flightrecorderhealth)
intercepts every health-check batch and captures a
[flight-recorder](https://pkg.go.dev/github.com/larsartmann/go-flightrecorder)
trace snapshot when any check fails (configurable trigger function, optional
cooldown against trace flooding):

```go
rec, _ := fr.New(fr.WithSnapshotDir("/var/traces"))

probe := health.New(injector, health.WithHealthRecorder(frhealth.NewTrigger(rec)))
```

## Kubernetes Wiring

Wire the three probes in your Deployment manifest:

```yaml
spec:
  containers:
    - name: app
      ports:
        - containerPort: 8080
      livenessProbe:
        httpGet:
          path: /healthz
          port: 8080
        periodSeconds: 10
      readinessProbe:
        httpGet:
          path: /readyz
          port: 8080
        periodSeconds: 5
      startupProbe:
        httpGet:
          path: /startupz
          port: 8080
        failureThreshold: 30
        periodSeconds: 10
```

With `failureThreshold: 30` and `periodSeconds: 10`, the startup probe allows up to 5 minutes for slow-booting applications before the kubelet kills the container. Liveness and readiness probes only activate after startup succeeds.

## Troubleshooting

### Start fails with `unknown critical service`

`Start` validates that every name passed to `WithCriticalServices` actually ran in the first health-check batch. A name that never appears cannot influence readiness classification and would block the startup latch forever (this exact bug class hit real consumers as a silently never-ready pod). The error names the offending service(s):

```
health: unknown critical service: databse (no check ran under this name; fix WithCriticalServices or the check registration)
```

Fix the typo, or register/emit a check under that name before calling `Start` (with samber/do: provide the service and eagerly invoke it). See [Sharp Edges §3](docs/sharp-edges.md#3-samberdo-reports-a-never-invoked-lazy-service-as-healthy) and [docs/start-validation-design.md](docs/start-validation-design.md). Match the sentinel with `errors.Is(err, health.ErrUnknownCriticalService)`.

### Startup probe always returns 200 immediately

samber/do v2.1.0 reports never-invoked lazy services as healthy (nil error) in `HealthCheckWithContext`. Eagerly invoke critical services at boot so their `HealthCheck` methods are actually exercised:

```go
// Force instantiation so HealthCheck is called
do.MustInvokeNamed[*Database](injector, "database")
```

Recipe and the `Start` guard: [Sharp Edges §3](docs/sharp-edges.md#3-samberdo-reports-a-never-invoked-lazy-service-as-healthy).

### Readiness returns 503 but my service is fine

Check whether the failing service is marked as critical. Non-critical failures return 200 (degraded), not 503. Only critical service failures or shutdown state produce 503. Which names are critical is decided by exactly one list: [Sharp Edges §4 and §5](docs/sharp-edges.md#5-critical-vs-non-critical-is-a-name-list-nothing-else).

### Health checks timing out

The default timeout is 5 seconds shared across ALL services. If one service is slow, it steals time from every other check. Either increase the batch timeout via `WithTimeout`, or configure per-service timeouts via `do.WithHealthCheckTimeout` at injector creation time. [Sharp Edges §8](docs/sharp-edges.md#8-withtimeout-is-one-deadline-for-the-whole-batch).

### 405 Method Not Allowed with an `Allow` header

A method-set guard is active (`WithAllowedMethods`). The `Allow` header lists every accepted method, sorted. Add the missing method to the set — or remove the guard — if a caller (e.g. a load balancer sending HEAD) is legitimate.

### `RegisterRoutes` panics about `Routes.Version`

`DefaultRoutes()` mounts `GET /version`, and that mount refuses a probe without a build stamp: add `health.WithVersion(version)` or set `routes.Version = ""`. [Sharp Edges §1](docs/sharp-edges.md#1-defaultroutes-mounts-version-an-unstamped-probe-panics).

### Readiness is 200 but a check is failing

That check is not in `WithCriticalServices`, so its failure is `warn`. Name it to make it 503. [Sharp Edges §4](docs/sharp-edges.md#4-a-non-critical-failure-is-warn-http-200).

### pkg.go.dev shows old docs

pkg.go.dev picks up new versions from the module proxy with propagation lag (up to ~1h after tagging). If the latest tag is still missing, wait and re-check; the proxy itself (`go get module@version`) works immediately.

## Sharp Edges

Twelve behaviors that reviewers found by accident, each with its recipe: the
`/version` stamp-or-panic, lazy services, `warn` staying 200, `health.Off`,
the batch-only timeout, drain order and more. [docs/sharp-edges.md](docs/sharp-edges.md).

## Replacing a hand-rolled health endpoint

Keep the path and the 200/503 contract, gain per-check rows, liveness and the
startup latch, in fifteen lines: [docs/replacing-your-health.md](docs/replacing-your-health.md)
(runs as `ExampleNewChecks_keepHandRolledContract`).

## Ways to reach go-health

Direct, go-appkit preset, go-appkit `health` module, cqrs-htmx `health`
module, dashboard: what each passes through and the preset's zero-option gap.
[docs/ways-to-reach.md](docs/ways-to-reach.md).

## Bumping go-health

Lockstep with the dashboard and bridge modules, the v0.9.0 and v0.10.0
breaking windows, tag verification with `sort -V`:
[docs/bumping.md](docs/bumping.md).

## Fleet

**30 repositories** in the LarsArtmann fleet require go-health directly, counted
2026-12-03 by [`tools/fleet-count.sh`](tools/fleet-count.sh): a `go.mod` line
`github.com/larsartmann/go-health vX` without an `// indirect` marker. Of
those, 28 are applications and libraries and 2 are the bridge hosts (go-appkit,
cqrs-htmx); services that reach go-health only through a bridge are not in the
number. The counting rule is the one in
[docs/adoption-matrix.md](docs/adoption-matrix.md#fleet-size-one-number-one-rule),
which also holds the per-feature adoption matrix. Four implementation patterns
cover the fleet (injector + critical services, check-func maps, recorder
bridges, framework bridges).

## Contributing

This project uses Nix for reproducible builds. See [CONTRIBUTING.md](CONTRIBUTING.md) for development setup, code conventions, and PR process.

```bash
nix develop          # Enter dev shell
nix run .#test       # Run tests
nix run .#test-race  # Run tests with race detector
nix run .#lint       # Run golangci-lint
```

## Project Docs

- [FEATURES.md](FEATURES.md) — honest feature inventory by status
- [TODO_LIST.md](TODO_LIST.md) — current work items
- [ROADMAP.md](ROADMAP.md) — long-term direction and non-goals
- [docs/DOMAIN_LANGUAGE.md](docs/DOMAIN_LANGUAGE.md) — domain glossary
- [docs/openapi.yaml](docs/openapi.yaml) — OpenAPI 3.1 spec for the three probes

Guides: [sharp edges](docs/sharp-edges.md) · [replace a hand-rolled endpoint](docs/replacing-your-health.md) · [ways to reach go-health](docs/ways-to-reach.md) · [bumping](docs/bumping.md)

Design notes: [timeout](docs/timeout-design.md) · [panic recovery](docs/panic-recovery-design.md) · [middleware](docs/middleware-design.md) · [Prometheus exposition](docs/prometheus-exposition-design.md) · [OpenAPI](docs/openapi-design.md) · [classification 2.0](docs/classification-2.0-design.md) · [multi-tenant](docs/multi-tenant-design.md) · [starting status](docs/starting-status-design.md) · [content negotiation (rejected)](docs/content-negotiation-design.md) · [`WithPlugin` → `WithHealthRecorder` migration](docs/migration-plugin-to-recorder.md) · [ADRs](docs/adr/)

## License

MIT
