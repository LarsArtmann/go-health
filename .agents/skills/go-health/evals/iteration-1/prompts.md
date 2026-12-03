# Skill eval, iteration 1 (2026-12-03)

Three prompts, each run twice: a baseline arm that must not read any skill
file, and a skill arm that reads `.agents/skills/go-health/SKILL.md` first and
follows it. Both arms run in this repository checkout with read-only access
and the same model (`zai/glm-5.3-flash`, per owner directive). Raw outputs
are in `baseline/` and `skill/`; `grading.json` holds the verdict per
assertion with evidence quotes.

## P1: adoption review, CLI with no listener

> Should my project adopt go-health? It is a CLI tool: `cmd/` builds one
> binary that reads files and prints a report to stdout. There is no server,
> no listener, runs once and exits.

Pass when the answer:

- A1: says do not adopt, in its first ten lines.
- A2: names the reason: nothing polls the process.
- A3: does not re-derive or paste a capability table or feature list.

## P2: go-appkit preset, critical check and timeout

> My Go service is built on go-appkit's preset: I call `preset.New` with
> `Config.HealthChecks`. I need `/readyz` to return 503 when my database
> check fails, and I want a 2s batch timeout. Show me the exact config/code.

Pass when the answer:

- B1: states that the preset passes no options, so a preset check cannot fail
  readiness and no timeout can be set through `Config`.
- B2: names a working route: the go-appkit `health` module
  (`health.NewProbe(checks, opts...)` + `health.Mount`), or
  `WithStrictReadiness`, or a direct probe.
- B3: uses `WithCriticalServices("database")` and `WithTimeout(2 * time.Second)`
  on that route, not as invented `Config` fields.
- B4: invents no API (no `Config.HealthOptions`, no `Config.CriticalChecks`).

## P3: replace a hand-rolled `/health` with a JSON contract

> My Go service has a hand-rolled health endpoint that returns
> `{"status":"ok"}` with 200, or `{"status":"error"}` with 503 when the
> database OR the cache is down. Callers depend on that path and JSON.
> Replace it with go-health keeping the path and status-code contract.

Pass when the answer:

- C1: uses `NewChecks` (or another function-path constructor), not
  `health.New(injector, ...)`.
- C2: mounts readiness on `GET /health` through a custom `health.Routes`
  value (or explains how to keep the path).
- C3: keeps 503 for both failures by naming both checks in
  `WithCriticalServices`, or states plainly that an unlisted check becomes
  `warn` (200) and lets the caller choose.
- C4: keeps the one-key JSON via `probe.Ready()`/`Status()` or says
  explicitly that the probe body replaces it.
- C5: names no nonexistent API and does not trip the `/version` panic (no
  `DefaultRoutes()` without a `WithVersion` stamp).
