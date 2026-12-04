## What this is

The federation release. A hub now reads its merged health document and every
remote's own verdict from **one** fetch pass (`Prober.ReadView()`), a
federation registered in a samber/do injector **joins the container's health
cascade** instead of counting as healthy by default (`Prober.HealthCheck`),
a started hub's startup poll **stops re-fetching every remote** on each kubelet
probe, and `WithClient(nil)` fails at construction instead of panicking on the
first read. **Nothing breaks**: the Go API only grows and the wire format is
untouched, so the three kubelet probes and the root `Probe` behave exactly as
in v0.10.0.

## One pass instead of two: `Prober.ReadView()`

A dashboard page asks two questions of a federation: "what does the merged
document look like?" and "is each remote healthy on its own?" Until now that
meant two reads, and each read is one HTTP request per remote.

```go
// before (v0.10.x): two passes, one fetch per remote each
resp := hub.CachedResponse()
statuses := hub.SourceStatuses()

// after (v0.11.0): one pass, the same two results
resp, statuses := hub.ReadView()
```

Same benchmark, 4 remotes over loopback (2026-12-02): `both` 75.0-76.5 kB and
705-708 allocs per op, `read_view` 39.2-40.1 kB and 357-358 allocs. Bytes and
allocations halve, and on a real deployment the saving is one network round
trip per remote per rendered page. `ReadView` is a latching read like
`CachedResponse` (a successful fetch advances that remote's startup latch, as
before) and it is **not** a cache: every call fetches.

## Also in this release

- **`Prober.HealthCheck(ctx)`** implements `do.HealthcheckerWithContext`.
  Register the prober as a service and the container's own
  `HealthCheckWithContext` includes it. An unreachable remote's
  `name/reachable` row or a draining hub is a `fail`, returned as an error
  wrapping `health.ErrProbeUnhealthy`; `warn` stays healthy.

  ```go
  hub, err := federation.New(remotes)
  // ...
  do.ProvideValue(injector, hub) // now part of injector.HealthCheckWithContext
  ```

- **Latched startup polls are free.** Once every remote's startup latch is
  set, `StartupHandler` answers 200 with the same body as before and issues
  no request.
- **`ErrInvalidClient`.** `federation.New(remotes, federation.WithClient(nil))`
  returns an error wrapping the new sentinel instead of letting the first read
  dereference a nil client.
- **Oversized remote bodies are named.** A response body past the 1 MiB cap
  now reports `response body exceeds the 1048576 byte cap` on the remote's
  `name/reachable` row instead of surfacing as an unrelated decode error.
- **Live-mode docs corrected.** `WithRefreshInterval(0)` does not evaluate on
  every request once a snapshot exists: `Start` publishes the boot-time batch
  even at interval zero, and readiness serves it until a throttled live
  evaluation (`WithLiveThrottle`) replaces it. No behavior changed; the godoc,
  package doc, README and FEATURES said otherwise.
- **README's per-service timeout snippet compiles now.** It called
  `do.WithHealthCheckTimeout`, which does not exist in samber/do v2.1.0. The
  real API is a field: `do.NewWithOpts(&do.InjectorOpts{HealthCheckTimeout: d})`.
  If you copied the old line, replace it with that.
- CI: the Fleet skew workflow reads pins through the GitHub API explicitly and
  prefers a `FLEET_READ_TOKEN` secret over the default `GITHUB_TOKEN`, which
  cannot see private consumers.

Gates at cut: `nix run .#pre-tag -- v0.11.0` (the full `.#gates` sweep:
test-race, vet, lint, coverage-gate, vulncheck, security, fuzz, fuzz-registry,
interop, docs-check, flake check, plus the fleet-skew check). Wire format
unchanged.
