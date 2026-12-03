# Status report: docs, marketing and the missing skill, tiers 1 to 3 executed

**Date:** 2026-12-03 18:41 · **Repo HEAD:** `bdbe2b5` (working tree dirty: `TODO_LIST.md`,
the plan's results log, `skill_refs_test.go`, and the untracked
`.agents/skills/go-health/evals/`)

**Scope of verification.** This report describes one session: executing tiers 1% to 20% of
[the Pareto plan](../../planning/2026-12-02_06-27_from-undiscoverable-to-unmissable-docs-marketing-skill-pareto-plan.md)
(M01 to M15). Verified by commands run in this session: full `go test ./... -count=1`
(exit 0, before the last three whitespace edits to `skill_refs_test.go`),
`TestSkill*|Example` after those edits (exit 0), `go vet ./...` (exit 0), `nix run .#lint`
(exit 0 **before** the final `nix fmt` pass), `nix run .#docs-check` (exit 0, last run
18:40), `dprint check` (exit 0), `lychee --offline` over the seven changed docs (0 errors),
`nix run .#skew -- --source api --allow 999` (exit 0), `GOOS=windows go build ./...`
(fails in `checks`, see d1). **Not verified:** `nix run .#gates` (M15) was never run after
the edits stopped, so lint after the final formatter pass, `nix flake check`, test-race,
coverage, security and fuzz are all unconfirmed for the current tree; the next CI run on
master is the arbiter. No owner-tier milestone (M16 to M25) was touched. Nothing outside
this session's work was researched.

---

## a) FULLY DONE

| Milestone                | What landed                                                                                                                                                                                                                                                                                                                                                             | Proof                            |
| ------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------- |
| M01 Facts + stop table   | README "Facts" table (8 verified lines: do not required, module graph, packages, default endpoints, grading, batch timeout, platforms incl. the Windows gap, latest release) and "Is this for you?" six-row stop table, both above the fold, TOC updated                                                                                                                | `docs-check` 0, lychee 0         |
| M06 Re-lead              | Tagline in `README.md`, `doc.go:1`, `AGENTS.md:3`, `flake.nix:2` now "Kubernetes-style health-probe SDK for Go"; `doc.go` leads with the `NewChecks` Quick Start, injector section renamed "If You Use samber/do"; README Quick Start is `NewChecks` + `Start` + `DefaultRoutes`, injector example demoted to "If you use samber/do"                                    | `go vet .` 0                     |
| M07 README order         | "Which constructor should I use?" is an h2 directly under Quick Start (`NewChecks` first); Troubleshooting gains two entries and links five others into `docs/sharp-edges.md`; Key Features leads with liveness, critical-only readiness, startup latch, then "No container needed"; "What go-health is NOT" links the stop table; four new guide sections before Fleet | lychee 0                         |
| M08 Sharp edges          | `docs/sharp-edges.md`: twelve edges, each with source symbol and a three-line recipe, plus the Windows platform edge                                                                                                                                                                                                                                                    | lychee 0                         |
| M03 Skill                | `.agents/skills/go-health/SKILL.md`, router style, five sections (stop rule, bridge, constructor, wiring, review), no code, no tables, folded block-scalar description                                                                                                                                                                                                  | `TestSkill_*` green              |
| M04 Link check + fan-out | Implemented as `skill_refs_test.go` (seven tests: README anchors, guide files and fragments, exported `health.X` names only, frontmatter shape, description triggers, no code or tables, single skill in tree). Symlink `~/.config/crush/skills/go-health` resolves to the repo path                                                                                    | `readlink -f` confirmed          |
| M05 Skill eval           | Three prompts, baseline and skill arm, outputs on disk, `grading.json`: skill arm 9 of 9 assertions, baseline 8 of 9                                                                                                                                                                                                                                                    | `evals/iteration-1/`             |
| M02 Re-link              | Skill points at the new anchors and guides; eval 3 ran after the re-link and passed                                                                                                                                                                                                                                                                                     | `TestSkill_*` green              |
| M10 Migration cookbook   | `docs/replacing-your-health.md`, pinned by `ExampleNewChecks_keepHandRolledContract` (200 warn, then 503 fail)                                                                                                                                                                                                                                                          | `go test` green                  |
| M09 Ways to reach        | `docs/ways-to-reach.md`: four doors, what each passes through, verified at source in go-appkit and cqrs-htmx                                                                                                                                                                                                                                                            | lychee 0                         |
| M11 Bumping guide        | `docs/bumping.md`: lockstep table, the two breaking windows, `sort -V` recipe                                                                                                                                                                                                                                                                                           | lychee 0                         |
| M12 One fleet number     | `tools/fleet-count.sh` counts **30 repositories** with a stated rule; README Fleet and `docs/adoption-matrix.md` carry it; `.#docs-check` fails when they disagree (proved red on a forced mismatch, then green)                                                                                                                                                        | `docs-check` 0                   |
| M13 Fleet skew CI        | `tools/fleet-skew.sh` probes `gh api rate_limit`; `skew.yml` passes `--source api`; stale allow-file comment corrected. Local API-source run: 14 of 16 on v0.10.0                                                                                                                                                                                                       | skew exit 0                      |
| M14 Registration         | INDEX rows for six new artifacts, CHANGELOG `[Unreleased]` entries (Added, Changed, Fixed), one FEATURES row, TODO_LIST rows rewritten with done rows deleted, plan §9 results log filled                                                                                                                                                                               | `docs-check` 0, `dprint check` 0 |
| `ExampleNewChecks`       | Rewritten to mirror the Quick Start lifecycle (`Start`, `DefaultRoutes()`, HTTP read, version stamp) instead of a bare `Evaluate`                                                                                                                                                                                                                                       | `go test` green                  |
| Side fix                 | `docs/federation-design.md` API block now lists `Prober.HealthCheck`; this drift had the CI flake check red (run 47149598471)                                                                                                                                                                                                                                           | `docs-check` 0                   |

## b) PARTIALLY DONE

| Item                                   | Done                                                              | Missing                                                                                                                                                                                                                   |
| -------------------------------------- | ----------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| M04 link check as a flake output       | Go tests run in `.#test`                                          | No `checks.skill-links` and no `skill-links` app; deliberate deviation, recorded in the plan §9. 04.5 (`check-skill-fanout.sh`) ran: go-health's link is clean, one pre-existing dangling link elsewhere (d2)             |
| M13 CI proof                           | Script and workflow fixed, local API run green                    | 13.5: the next weekly run (or a `workflow_dispatch`) has not been watched. It will be honestly red: KeyHolderAI and nsfw-classifier pin v0.8.1                                                                            |
| M05 eval                               | Skill arm 3 of 3                                                  | 05.4 asked for grades in the plan §9: they are in `grading.json`, the plan names the result only. Baseline arm read the already-rewritten README, so it does not measure the pre-plan state; no pre-plan baseline was run |
| M15 gates                              | Individual gates as listed in the scope line                      | `nix run .#gates` never run on the final tree; the formatter and linter disagree on one file (d3)                                                                                                                         |
| M10.1 per-repo wire-contract inventory | Two contract shapes written generically                           | No five-row table of the fit-not-adopted repos' actual endpoint names and JSON keys                                                                                                                                       |
| M09.5 `NoDashboard` panic              | Retired by reading source: current appkit zeroes `Routes.Version` | Not reproduced in a sandbox; source reading only                                                                                                                                                                          |

## c) NOT STARTED

All owner-tier milestones, by plan design: M16 (cross-links from the httputil, cqrs-htmx,
samber-do skills), M17 (five hand-off drafts), M18 (stability promise or v1.0 date),
M19 (do-free module or documented exclusion), M20 (go-appkit `HealthOptions` passthrough
issue), M21 (evals as a regression suite in `checks.`), M22 (pkg.go.dev render check,
website listing), M23 (severity override go/no-go), M24 (re-run five consumer reviews
with the skill), M25 (announcement draft). Also not started: 06.5 (fleet grep for other
live copies of the old tagline) and 10.5 beyond four short notes.

## d) TOTALLY FUCKED UP!

1. **`nix fmt` and `wsl_v5` disagree on `skill_refs_test.go`.** Lint reached 0 issues,
   then the final `nix fmt` pass re-inserted blank lines the linter had flagged. Current
   tree state: `TestSkill*` green, `docs-check` 0, lint unverified after the formatter.
   Either the formatter (golines) is moving lines so the blank lines land in the wrong
   place, or the two tools want different things; needs one `nix run .#lint` run on the
   current tree and, if they truly conflict, a `//nolint:wsl_v5` with a reason.
2. **Fleet skew CI will stay red after the fix.** The fix makes the job read the right
   source, and that source says two repos are a minor behind. That is the correct red,
   but it is still red until KeyHolderAI and nsfw-classifier bump from v0.8.1.
3. **Pre-existing, not from this session:** `~/.config/crush/skills/go-cqrs-lite` is a
   dangling symlink into `/home/lars/.cache/gcl-trim/wt/` (retargeted 2026-12-03 16:25 by
   another session). The fan-out guard fails on it at every session start. Not touched:
   another session appears to be mid-operation on that repo.
4. **Pre-existing, surfaced by this session:** `health/checks` does not compile on Windows
   (`syscall.Statfs`), and the README said "no syscalls" for the whole module. Docs now
   tell the truth; the code is unchanged (TODO row added).
5. **Minor self-inflicted churn:** four failed edits in one hour (a godoc-invalid
   example name, an unused import, two over-engineered helper drafts in
   `example_migration_test.go`, a `SplitSeq` change applied to a loop that indexes the
   slice). All caught by tests and fixed; cost roughly 20 minutes.

## e) WHAT WE SHOULD IMPROVE!

- **Run `nix fmt` before `nix run .#lint`, never after reaching lint 0.** Order the two
  so the last pass is the linter's verdict, not the formatter's.
- **One tree, several sessions.** The auto-commit daemon committed and pushed mid-edit
  states five times during this session (README linking docs that did not exist yet).
  Nothing broke because `docs-check` only checks the federation block, but a stricter link
  gate would have flashed red. Write linked targets before the links that point at them.
- **The skill link guard duplicates httputil's `skill_refs_test.go`.** Two copies of the
  anchor slugger and the description folder now exist in two repos. Candidate for a
  shared module or a tiny tool once a third skill needs it.
- **Facts have three homes again:** README Facts, the Compatibility paragraph, and
  `docs/sharp-edges.md`'s platform edge all state the Windows gap. Acceptable for now;
  the rule "the skill carries links, never facts" holds, but README-internal repetition
  should be one table plus links.
- **The fleet number rule counts repositories, not modules.** go-appkit alone holds four
  modules that require go-health. The rule is stated, but a reader comparing against the
  research doc's "36" or the old "15 + 16" needs the sentence in the adoption matrix to
  see why the numbers differ.
- **Eval baseline is contaminated by the new README.** To measure the skill rather than
  the docs, the baseline needs the pre-plan README (`0f1e3fc`) in a worktree. Not run.

## f) Up to 50 things to do next

Ordered by impact; the first eight are small.

1. Run `nix run .#lint` on the current tree; resolve the formatter/linter whitespace conflict in `skill_refs_test.go` (d1).
2. Run `nix run .#gates` once end to end and record the exit code in the plan §9 (M15).
3. Watch the next Fleet skew run (`gh run watch` or `workflow_dispatch`); confirm it reports 2 stale instead of "no checkout root" (closes 13.5).
4. Bump KeyHolderAI and nsfw-classifier from go-health v0.8.1 to v0.10.0 so the skew job goes green.
5. Decide `health/checks` on Windows: build-tagged `Disk` or a stated non-goal (TODO row exists).
6. Harvest this report's open items into `TODO_LIST.md` (d1, b-table).
7. Add the status report row to `docs/INDEX.md` (`docs/status/` is listed as a directory; keep the convention).
8. Re-check `~/.config/crush/skills/go-cqrs-lite` once the gcl-trim session ends; repoint or remove (owner or that session).
9. M16: add one cross-link row in the httputil skill, one in cqrs-htmx's, one in samber-do's (owner commits).
10. M20: file the go-appkit issue for `HealthOptions []health.Option` passthrough, with `preset/preset.go:113` as evidence (owner posts).
11. M21: promote the three eval prompts plus `grading.json` assertions into a repeatable check so a SKILL.md edit that flips a verdict is caught.
12. M24: re-run five consumer reviews (two adopters, two fit-not-adopted, one out of scope) with the skill installed; score against plan §0.
13. Pre-plan eval baseline: check out `0f1e3fc` in a worktree and run the three prompts there, to measure the skill's true effect.
14. M18: owner answers stability promise versus v1.0 date; write it into README Stability and ROADMAP.
15. M19: owner answers do-free module versus documented exclusion; update Facts and ROADMAP non-goals.
16. M23: owner answers per-check severity override; update the design doc's status line.
17. M17: hand-off drafts for the five fit-not-adopted repos, each linking the cookbook (owner posts).
18. M25: announcement draft for the docs-and-skill release.
19. 10.1: write the five-row wire-contract inventory from the reviews if the cookbook's two shapes prove too generic.
20. 06.5: grep bridge READMEs (`go-appkit`, `cqrs-htmx`) for remaining "for samber/do" copies of the tagline.
21. Run `nix run .#test-race` on the current tree (two new test files touch HTTP servers).
22. Add `GOOS=windows go vet ./...` or a build constraint to CI so the `checks` Windows gap is either fixed or pinned.
23. Tag the docs-and-skill release once `[Unreleased]` is judged complete; then M22's pkg.go.dev render check (`doc.go` changed first line).
24. Consider a `checks.skill-links` alias app for symmetry with `fuzz-registry` and `openapi-lockstep`, if the Go-test placement confuses anyone.
25. Cut `docs/sharp-edges.md` edge rows against a test where cheap (the stamp-or-panic and warn-200 rows are already pinned by existing tests; name them in the doc).
26. Add the skill's "never cite source by file:line" rule to `AGENTS.md` review guidance so human reviewers see it too (only if a line frees up under the 220 cap; the file is at 220).
27. Link `docs/ways-to-reach.md` from the go-appkit `health` README and the cqrs-htmx `health` README (owner commits).
28. Re-measure "the consumption gap" in TODO_LIST after the skew job is trustworthy (plan erratum row 2).
29. Remove the duplicated anchor-slug code if a third repo needs it (extract to a shared tool).
30. Add the `Is this for you?` table's reasoning to `FEATURES.md` "Deliberately NOT included" as one line ("not for unpollled processes").
31. Review the README once rendered on GitHub (tables wider than before; dprint pads them, but the Facts table has long cells).
32. Confirm `ExampleNewChecks` renders on pkg.go.dev after the next tag (it moved from a bare `Evaluate` to a lifecycle example).
33. Decide whether `tools/fleet-count.sh` should also emit the per-repo list into `docs/adoption-matrix.md` (today only the number is gated).
34. Record in `AGENTS.md` (when a line frees) that the skill link guard lives in `skill_refs_test.go`, so no one re-creates a shell variant.
35. Ask the httputil repo whether its skill should mention go-health for `/healthz`-style endpoints (M16 from the other side).

## g) Questions I can not answer myself

1. **Stability (M18):** should the README promise no breaking 0.x minors from here, or
   name a v1.0 date? Three reviews are waiting on one of the two, and the Stability
   paragraph currently says neither.
2. **Fleet skew red:** KeyHolderAI and nsfw-classifier are a minor behind on go-health.
   May I bump those two repos (pin, build, test, push), or do you want to do it?
3. **`health/checks` on Windows:** fix it with build-tagged files in this repo, or
   declare Windows unsupported for `checks` as a non-goal? No consumer is known to build
   for Windows.
