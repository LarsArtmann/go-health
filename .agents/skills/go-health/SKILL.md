---
name: go-health
description: >-
  Use this skill when a Go project needs health endpoints or someone asks
  about liveness, readiness, startup, /health, /healthz, /readyz, /startupz,
  Kubernetes probes, a load balancer health check, "should we adopt
  go-health", "hand-rolled health handler", bumping or reviewing a repo that
  imports github.com/larsartmann/go-health or a bridge (go-appkit preset,
  go-appkit/health, cqrs-htmx/health, go-health-dashboard). Use it even when
  the library is not named. It names the right constructor (`NewChecks`
  unless there is a samber/do injector), the bridge passthrough and the five
  wiring footguns, and it stops four failures seen across 39 consumer
  reviews: claiming samber/do is required, inventing an API, learning a
  footgun from the CHANGELOG, and reviewing a CLI as if it were polled.
---

# Using go-health superbly

This skill is a router. It carries no code and no tables; every fact lives
once, in the README and its guides, and `skill_refs_test.go` in the repository
keeps the links below valid. Follow the steps in order and stop at the first
rule that applies.

## 1. Stop rule: is anything polling this process?

Look for a listener (`http.ServeMux`, `http.Server`, `ListenAndServe`), a
kubelet probe, a load balancer, a systemd watchdog, or a Cloud Run deploy.

- **Nothing polls it** (a CLI, a batch job, a one-shot worker, a library):
  write a three-line verdict, `NOT APPLICABLE: nothing polls the process`,
  the evidence (what the binary does instead), and stop. Do not restate the
  feature list, and do not propose `Ready()` as an exit-code path.
- **One replica, no orchestrator:** say so and stop; a five-line `/health` is
  enough until something routes or restarts on it.
- **Something polls it:** continue.

The full table, including "already on a bridge", is
[Is this for you?](../../../README.md#is-this-for-you).

## 2. Already on a bridge?

Check `go.mod` for `LarsArtmann/go-appkit`, `LarsArtmann/cqrs-htmx/health` or
`LarsArtmann/go-health-dashboard`.

- Do not build a second probe. Configure the one the bridge built.
- Before promising an option or a status code, read which options the bridge
  passes through: [Ways to reach go-health](../../../docs/ways-to-reach.md).
  The go-appkit preset passes none, so no preset check can fail readiness.
- Bumps go through the bridge: [Bumping go-health](../../../docs/bumping.md).

## 3. Pick the constructor by check source

Read the one table and copy the row that matches:
[Which constructor should I use?](../../../README.md#which-constructor-should-i-use).
Default to `NewChecks` with a map of named check functions; `New` is the
samber/do path and samber/do is not required. Never name an API that is not
in that table or in [Configuration Reference](../../../README.md#configuration-reference);
there is no `Registry` or `NewRegistry`.

## 4. Wire it

Start from the [Quick Start](../../../README.md#quick-start) and keep these
five, each with its recipe in [Sharp Edges](../../../docs/sharp-edges.md):

- `DefaultRoutes` mounts `/version` and panics at registration on a probe
  without `WithVersion`; stamp it or set `Routes.Version = ""`.
- Name every dependency whose failure must be 503 in `WithCriticalServices`;
  every other failure is `warn` and stays HTTP 200.
- Drain in order: `MarkShuttingDown`, close the listener, `Shutdown` last.
- On the samber/do path, invoke critical services eagerly: do reports a
  never-invoked lazy service as healthy.
- Check the error from `Start`; it fails on an unknown critical name.

Coming from a hand-rolled `/health` with a JSON contract callers depend on:
[Replacing a hand-rolled health endpoint](../../../docs/replacing-your-health.md).

## 5. Reviewing or bumping an existing consumer

1. Read the [Facts](../../../README.md#facts) block before quoting a limit;
   do not derive one from source.
2. For the pinned version run `git ls-remote --tags` and `sort -V`; never
   plain `sort`. Then read that release's `Changed` rows in the CHANGELOG.
3. Name the constructor path in use and whether its critical list can fail
   readiness at all (preset: it cannot).
4. For a symptom, start from [Troubleshooting](../../../README.md#troubleshooting),
   which links each entry to its sharp edge.

## Rules

- Never paste library code into another repo from memory; link the README
  section or the guide.
- Never cite library source by file and line in a review; cite the README,
  a guide, or the CHANGELOG row for the pinned version.
- Never add a feature to answer a review; route it to the ROADMAP.
