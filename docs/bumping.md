# Bumping go-health

> **Status:** living guide, first cut 2026-12-02. The CHANGELOG stays the
> source for each release; this page is the order of operations and the two
> breaking windows a bumper is most likely to cross.

go-health is 0.x: **a minor can break**. Read the release's `Changed` >
`Breaking` rows before `go get`, and bump the companions in the same commit.

## 1. Verify the tag before trusting it

```sh
git ls-remote --tags https://github.com/larsartmann/go-health 'v*' | grep -v '\^{}' \
  | sed 's|.*refs/tags/||' | sort -V | tail -5
go list -m -versions github.com/larsartmann/go-health   # what the proxy serves
```

`sort -V`, never plain `sort` (v0.10.0 sorts before v0.9.0 lexically). The
module proxy serves a tag immediately; pkg.go.dev renders it with a lag of up
to about an hour.

## 2. What moves in lockstep

Three modules pin go-health themselves and are released against one minor:

| Companion               | Import path                                  | Pins today |
| ----------------------- | -------------------------------------------- | ---------- |
| go-health-dashboard     | `github.com/larsartmann/go-health-dashboard` | v0.10.0    |
| go-appkit health module | `github.com/larsartmann/go-appkit/health`    | v0.10.0    |
| cqrs-htmx health module | `github.com/larsartmann/cqrs-htmx/health`    | v0.10.0    |

Rule: if you import go-health directly **and** through a bridge, bump the
bridge first and let `go mod tidy` raise go-health; never bump go-health past
the bridge (the bridge was released against its pin, and nothing else is tested).

## 3. Breaking windows so far

| From → to          | What broke                                                                            | Migration                                                                  |
| ------------------ | ------------------------------------------------------------------------------------- | -------------------------------------------------------------------------- |
| ≤ v0.8.x → v0.9.0  | `Response.InstanceID` is `health.InstanceID`, not `string`; `WithInstanceID` takes it | `health.NewInstanceID(hostname)`; read back with `.Get()`. Wire unchanged. |
| ≤ v0.8.x → v0.9.0  | `Check.Since` renamed `Check.StatusSince`                                             | `check.Since` → `check.StatusSince`. Wire (`since`) unchanged.             |
| ≤ v0.8.x → v0.9.0  | `SanitizeResponse` deprecated (alias of `CoerceValidUTF8`)                            | Rename the call; the alias works for the rest of v0.x.                     |
| ≤ v0.9.x → v0.10.0 | `DefaultRoutes()` returns method-qualified patterns (`GET /healthz`)                  | Code that used the fields as request paths must use the literal path.      |
| ≤ v0.9.x → v0.10.0 | `RegisterRoutes` panics when `Routes.Version` is set on an unstamped probe            | Add `WithVersion`, or set `routes.Version = ""`.                           |

The full history, with every `Removed` row and its migration snippet, is in
[CHANGELOG.md](../CHANGELOG.md). Each sharp edge above has a recipe in
[Sharp Edges](sharp-edges.md).

## 4. After the bump

1. `go mod tidy && go build ./... && go test ./...` in every module you bumped.
2. Boot the service once: the two v0.10.0 breaks panic or fail at
   registration and `Start`, before the first request, so one boot finds them.
3. If a dashboard is in play, confirm it renders `since` and `instance_id`:
   those are the fields the v0.9.0 rename touched on the Go side only.
