# Status 2026-12-03 22:59: docs/marketing/skill plan, close-out of tiers 1%-20%

Scope: this session only (resumed from the 18:41 report). Plan of record:
[2026-12-02_06-27_from-undiscoverable-to-unmissable-docs-marketing-skill-pareto-plan.md](../planning/2026-12-02_06-27_from-undiscoverable-to-unmissable-docs-marketing-skill-pareto-plan.md).
Head at report time: `e14bb8b`. Previous report:
[2026-12-03_18-41_docs-marketing-skill-tiers-1-to-3-executed.md](2026-12-03_18-41_docs-marketing-skill-tiers-1-to-3-executed.md).

## a) Fully done

| Item                                                                                                           | Evidence                                                                                                                                         |
| -------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------ |
| M01-M12, M14 (README, doc.go, skill + guards + eval, four guides, fleet number, INDEX/CHANGELOG/FEATURES/TODO) | Landed earlier on 2026-12-03; see the 18:41 report. Re-verified this session: `nix run .#docs-check` 0, `dprint check` 0, `go test ./...` 0.     |
| Lint on the final tree                                                                                         | `nix run .#lint` exit 0, 0 issues. The feared formatter/linter conflict in `skill_refs_test.go` did not exist.                                   |
| M15 gate sweep                                                                                                 | `nix run .#gates` exit 0 (`all gates green`, all four flake checks passed). Also `nix flake check` 0. Recorded in plan §9.                       |
| M13 script and workflow source fix                                                                             | Confirmed by a real CI run (47199113814): rows are read through the API, 5 of 5 public consumers OK on v0.10.0.                                  |
| M13 token seam                                                                                                 | `.github/workflows/skew.yml` prefers `secrets.FLEET_READ_TOKEN`; `tools/fleet-skew.sh` names the remedy in its CI failure text; CHANGELOG entry. |
| Registration                                                                                                   | `docs/INDEX.md` row for the 18:41 report; TODO skill row corrected (eval is done, not pending); M13 and M15 rows updated in TODO and plan §9.    |

## b) Partially done

| Item              | What is missing                                                                                                                                                                                                             |
| ----------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| M13 Fleet skew CI | The job is red by design: 11 private consumers are unreadable to the default `GITHUB_TOKEN` (scoped to this repository, which is public). Closes when the owner sets `FLEET_READ_TOKEN` and the two stale repos are bumped. |
| M05 skill eval    | Skill arm 9/9, baseline 8/9, but the baseline read the already-rewritten README. The pre-plan baseline (git `0f1e3fc`) was never measured.                                                                                  |
| M10 cookbook      | Per-repo wire-contract inventory folded into generic shapes; no per-repo table.                                                                                                                                             |
| M04 guard         | Go test instead of shell script + flake app (recorded deviation).                                                                                                                                                           |

## c) Not started

- Owner tier M16-M25: cross-links (M16), hand-offs (M17), decisions (M18, M19, M23), appkit `HealthOptions` issue (M20), evals as regression suite (M21), pkg.go.dev render check for the new docs (M22), re-run five reviews (M24), announcement (M25).
- 06.5 fleet grep for the old tagline.
- `nix run .#gates` after the skew.yml/script/CHANGELOG edits of this session (docs-check, dprint, flake check, tests were run after them; the full sweep was not).

## d) Went wrong

1. **The M13 fix was declared done without a CI run.** The first dispatch (47169128028) ran against the pre-fix workflow and failed on `--source local`; only the second dispatch exposed the token-scope problem. Lesson: a CI fix is done when a run proves it, not when the YAML looks right.
2. **The local `nix run .#skew -- --source api` run was read as proof the CI job would work.** My user token sees the private repos; the CI token does not. Different credentials, different result.
3. **INDEX row and TODO harvest for the 18:41 report were left undone** at the end of the previous session; closed now.
4. **A background `sleep` shell was left dangling** (045, 04A) while waiting on CI. Harmless, sloppy.
5. **An `edit` was attempted on CHANGELOG.md without a fresh view** and was rejected; redone correctly.

## e) What to improve

- Prove CI fixes with a dispatched run before recording them as done.
- State which credential a measurement used. "Skew is green locally" is not a claim about CI.
- The skew job has no green path today. Either add the token or make the job report public rows and private rows separately, so a red run says which half failed at a glance.
- Run the eval baseline on the pre-plan commit so the skill's value is measured against the real before state.
- `tools/fleet-repos.txt` still lists `LarsArtmann/CV` and `LarsArtmann/cv` as two repos; locally only `cv` exists as a checkout and it is missing a `go.mod` at root. The manifest needs a review against reality.

## Noticed in the tree (not mine, untouched)

- `flake.lock` and `tools/fleet-count.sh` are modified in the working tree by another session. The fleet number gate reads `fleet-count.sh`; if that edit changes the count, `.#docs-check` goes red until README and adoption-matrix follow.
- Skew runs only on Mondays 06:17 UTC; `workflow_dispatch` is the way to test it.
- LSP still reports a phantom `doc.go:1:1` diagnostic; CLI gates are clean.

## f) Next items (in order)

1. Owner: create `FLEET_READ_TOKEN` (fine-grained, Contents: read on the consumer repos) as a go-health repository secret.
2. Re-dispatch Fleet skew after the secret; confirm exit 0 or an honest stale list.
3. Bump KeyHolderAI from go-health v0.8.1.
4. Bump nsfw-classifier from go-health v0.8.1 (local lineage is entangled; see TODO row).
5. Re-run `nix run .#gates` on the tree with this session's skew/CHANGELOG edits.
6. Review `tools/fleet-repos.txt`: `CV` vs `cv`, and whether every entry still consumes go-health.
7. Split the skew summary into public/private counts.
8. Decide: `health/checks` on Windows via build tags, or a stated non-goal.
9. Decide: no-break promise for 0.x minors, or a v1.0 date (M18).
10. Decide: do-free module or documented exclusion (M19).
11. Decide: per-check severity override go/no-go (M23).
12. M20: verify go-appkit preset `HealthOptions` passthrough at source, then file the issue.
13. M16: cross-link the skill from the httputil, cmdguard and go-appkit skills (owner push).
14. M17: hand-off drafts to the five fit-not-adopted repos.
15. M21: turn the three eval prompts into a regression suite under `.agents/skills/go-health/evals/`.
16. M22: check the pkg.go.dev render of the rewritten README after the next tag.
17. M24: re-run the five consumer reviews against the new docs.
18. M25: announcement draft (owner posts).
19. Measure the eval baseline on `0f1e3fc`.
20. 06.5: grep the fleet for the old "samber/do" tagline in bridges and dashboards.
21. Archive or annotate the 18:41 report now that this one supersedes its open items.
22. TODO: transfer this report's items into `TODO_LIST.md`.
23. Add an AGENTS.md gotcha: CI token scope vs local token (file is at the 220-line cap; swap something out or put it in `docs/consumer-verification.md`).
24. Add `workflow_dispatch` note to the Fleet section of README or docs so the next person knows how to test the job.
25. Check the main CI workflow after the skew.yml edit (the flake check step validates workflows only indirectly).
26. Reconcile the other session's `fleet-count.sh` edit with the README number of 30.
27. Resolve the dangling `~/.config/crush/skills/go-cqrs-lite` symlink (another session's worktree).
28. Repair or disable the golangci LSP integration (carried TODO).
29. Mirror the MIT LICENSE into `tools/doanalyzerv2` (owner sign-off).
30. Publish or retire the owed GitHub Release drafts (v0.5.1, v0.7.0, v0.8.0/v0.8.1).
31. Write the per-repo wire-contract table the cookbook folded away (if a consumer asks).
32. Consider a `skew` job badge or weekly summary comment so a red run is seen without opening Actions.
33. Delete the two dangling background shells' temp logs (`/tmp/go-health-gates.log`, `/tmp/skew-watch.log`).
34. Add the M15 "gates before recording done" rule to plan §9 as a standing checklist item.
35. Re-check `docs/sharp-edges.md` anchors after any README heading change (guarded by `TestSkill_*`).
36. go-taskqueue pass-detail decision (carried BLOCKED row).
37. company-master-data red test on clean HEAD (carried BLOCKED row).
38. BuildFlow upstream issues: full failed-step output, dprint table rewrite.
39. Disk triage: `smartctl`, offline `e2fsck`, `data=ordered` (carried BLOCKED row).
40. syserr vocabulary proposal transfer to go-error-family (carried BLOCKED row).

## g) Questions

1. Will you create `FLEET_READ_TOKEN`, or should the skew job be changed to a public-only job that ignores private consumers?
2. May I bump KeyHolderAI and nsfw-classifier to v0.10.0 in their repos?
3. `health/checks` on Windows: build-tag fix with a documented sentinel, or declared non-goal?
