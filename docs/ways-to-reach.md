# Ways to reach go-health

> **Status:** living document, first cut 2026-12-02, verified against the
> bridge sources on that date (go-appkit `preset/preset.go`, `health/mount.go`,
> `health/probe.go`; cqrs-htmx `health/probe.go`, `health/README.md`). Pin
> versions are what each bridge's `go.mod` required at the time.

Four doors lead to the same `health.Probe`. Pick the one your project already
stands in; do not open a second one beside it.

| Door                                                               | You write                                                                 | What passes through to go-health                                                                                                                                                                                                                                                            | Pinned go-health                 |
| ------------------------------------------------------------------ | ------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------- |
| **Direct** (`go get github.com/larsartmann/go-health`)             | `health.NewChecks(map, opts...)` or `health.New(injector, opts...)`       | Everything: every `Option`, every `Routes` field, `DefaultRoutes()`.                                                                                                                                                                                                                        | yours                            |
| **go-appkit preset** (`preset.New`)                                | `Config.HealthChecks map[string]health.CheckFunc`                         | The checks and the version stamp only. **No other option**: no `WithCriticalServices`, no `WithTimeout`, no `WithLiveThrottle`. Probe routes `/healthz`, `/readyz`, `/startupz` (no `/version`; the spine serves that). With a dashboard: also `/health`, `/health/sse`, `/health/metrics`. | v0.10.0 (via `go-appkit/health`) |
| **go-appkit `health` module** (`health.NewProbe` + `health.Mount`) | `NewProbe(checks, opts...)`, then `Mount(mux, probe, opts...)`            | Every `Option` (`NewProbe` forwards to `NewChecks`). `Mount` options choose dashboard, probe-only routes, or a custom `WithProbeRoutes`. `WithStrictReadiness` adds a second readiness path that is 503 on **any** non-pass check.                                                          | v0.10.0                          |
| **cqrs-htmx `health` module** (`health.NewProbe(svc, opts...)`)    | A `ProjectionStatusProvider`; one check per projection is created for you | Every `Option`. Every projection check carries `duration_ns` (the recorder is a `DetailedHealthRecorder`). `WithHealthRecorder` is refused at `Start` (`ErrRecorderNotApplicable`). Optional dashboard via `NewDashboard`.                                                                  | v0.10.0                          |
| **go-health-dashboard**                                            | Nothing probe-side; the dashboard reads a probe you already have          | n/a (a consumer: uses `aggregate` and `federation` in its hub)                                                                                                                                                                                                                              | v0.10.0                          |

## Known gaps in the doors

- **go-appkit preset passes zero options.** `preset.New` calls
  `health.NewProbe(cfg.HealthChecks, gohealth.WithVersion(cfg.Version))` and
  nothing else, so no preset check is ever critical: on the preset, readiness
  can only ever be 200 (`warn` at worst). A preset service that needs a 503
  on a failed dependency must use the `health` module directly
  (`NewProbe(checks, gohealth.WithCriticalServices(...))` + `Mount`) or
  `WithStrictReadiness`. Filed as a go-appkit issue request (passthrough of a
  `HealthOptions []health.Option`).
- **Preset without dashboard does not mount `/version`** (`Version = ""` on
  the route set). The panic that an earlier review reported for
  `NoDashboard` on go-health v0.10.0 is **not present** in the current
  go-appkit source (`preset/preset.go` `probeRoutesWithoutVersion`, verified
  2026-12-02); it applies to older appkit revisions only.
- **No door is dependency-free.** Every path imports the root package, whose
  module graph carries `samber/do` v2.

## Rules

1. Already on a bridge: do not `go get` go-health to build a second probe.
   Configure the one the bridge built, or replace it with the `health`
   module's `NewProbe` + `Mount` when you need options.
2. Bridge consumers bump in lockstep: `go-health-dashboard` and the two
   bridge modules pin the same go-health minor. See [Bumping go-health](bumping.md).
3. Bumping go-health alone does not change what a bridge passes through;
   passthrough is the bridge's code.
