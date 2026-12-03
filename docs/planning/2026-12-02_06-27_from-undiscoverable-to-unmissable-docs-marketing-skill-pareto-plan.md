# From undiscoverable to unmissable — docs, marketing and the missing skill (Pareto master plan)

**Date:** 2026-12-02 06:27 · **Library state:** v0.10.0 + 16 commits (HEAD `77fc771`) ·
**Evidence base:** [docs/research/2026-12-02_consumer-review-docs-marketing-skills.html](../research/2026-12-02_consumer-review-docs-marketing-skills.html)
(39 unique consumer reviews of go-health, read in full) · **Scope:** everything that
decides whether the next engineer or coding agent gets go-health right the first time.
Not in scope: library features (the supplier side is planned in
[wave 2](2026-10-27_21-12_wave2-adoption-closing-the-consumption-gap.md)).

---

## 0. Where we actually are (verified this session)

| Fact                                                                                           | Verified how                                                                                    | Source                    |
| ---------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------- | ------------------------- |
| 9 of 39 reviews use the library; scores 36 to 100                                              | per-review verdict lines                                                                        | research report, Appendix |
| 13 reviews are a genuine fit and still ship hand-rolled or fictional health endpoints          | per-review verdict lines, classified in this report                                             | research report §M2       |
| 15 reviews are out of scope by deployment shape (CLI, batch, single replica, Rust)             | same                                                                                            | research report §D2       |
| 16 reviews mention the stamp-or-panic contract; nearly all cite the CHANGELOG                  | `grep -i stamp` + `grep -i panic` over the 39 files                                             | research report §D3       |
| 21 reviews cite library source by file and line                                                | grep for `(classifier\|handlers\|checks\|…).go:[0-9]`                                           | research report §D5       |
| At least 14 reviews phrase the library as samber/do-bound after v0.8.0 shipped `NewChecks`     | grep + per-review quotes (journal, pbx-lens, profileagent, …)                                   | research report §D1       |
| One review describes a `Registry`/`NewRegistry` API that does not exist                        | read in google-domain-detector's review                                                         | research report §S1       |
| No `go-health` skill exists; httputil, samber-do, cqrs-htmx, cmdguard, go-aichat each have one | `ls ~/.config/crush/skills`, `ls .agents` (absent)                                              | this session              |
| The tagline "health-probe SDK for samber/do v2 containers" lives in four active homes          | grep: `README.md:7`, `doc.go:1`, `AGENTS.md:3`, plus historical announcement and changelog text | this session              |
| The weekly "Fleet skew" CI job has failed every run since at least 2026-11-02 (5 of 5 checked) | `gh run list --workflow skew.yml`                                                               | this session              |
| `AGENTS.md` is 219 lines under a 220-line cap                                                  | `wc -l`                                                                                         | this session              |

**What that means for "what should we really do."** Every one of the 39 reviews was written
by an agent that had the README available and still went to the source, the CHANGELOG, or its
imagination. More prose in the same places will not change that. Two things will: a skill that
routes an agent to the right ten lines before it writes code or a verdict, and those ten lines
being true, up front, and stated once. That is the whole plan. The marketing half is the same
content aimed at the reader who is deciding whether to adopt at all.

**Done means, measured on the next round of consumer reviews:** zero reviews claim samber/do is
required; zero cite the CHANGELOG as the source of the stamp contract; zero describe a
nonexistent API; source-citing reviews fall from 21 to under 5; fit-but-not-adopted falls from
13 to 8 or fewer.

---

## 1. Pareto breakdown

### 1.1 The 1% that delivers 51% — the `go-health` skill and the facts it routes to

One file, read by every future agent session that touches health in any fleet repo. It changes
the outcome of the 39-review class of work without touching the library.

- **M01** README "Facts" block + "Is this for you?" stop table (the skill's link targets; 45 min)
- **M03** `.agents/skills/go-health/SKILL.md`, router style, no code, no tables (60 min)
- **M04** fan-out symlink + a link-validity check so the skill cannot rot (60 min)
- **M05** eval: run the skill against three review scenarios, compare with the baseline verdicts (45 min)

### 1.2 The 4% that delivers 64% — the README stops lying by omission

- **M06** re-lead: tagline, `NewChecks` Quick Start, four homes changed together (90 min)
- **M07** README order: constructor table above the fold, Troubleshooting wired to the sharp-edges page (60 min)
- **M08** `docs/sharp-edges.md`: eleven edges, each with a three-line recipe (90 min)
- **M02** keep the skill and README in lockstep: re-link the skill to the new pages (30 min)

### 1.3 The 20% that delivers 80% — conversion and trust

- **M10** migration cookbook: replace a hand-rolled `/health` in 15 lines, wire contract kept (90 min)
- **M09** "Ways to reach go-health": direct, cqrs-htmx bridge, go-appkit preset, what each passes through (60 min)
- **M12** one fleet number with a counting rule, gated (60 min)
- **M11** "Bumping go-health": lockstep with dashboard and appkit, v0.9.0 and v0.10.0 migration table (45 min)
- **M13** fix the Fleet skew CI job (45 min)
- **M14** register everything: INDEX rows, TODO harvest, CHANGELOG, FEATURES (30 min)
- **M15** run the gates and record the exit codes (30 min)

### 1.4 The remaining 20% — decisions and cross-repo work

- **M18** owner: stability promise or v1.0 (30 min, decision)
- **M19** owner: do-free module or document the exclusion (30 min, decision)
- **M20** go-appkit: preset option passthrough and the `NoDashboard` panic, filed after source-level verification (45 min, owner push)
- **M16** cross-links from the httputil, cqrs-htmx and samber-do skills (30 min, owner push)
- **M17** hand-off drafts for the five worst fit-but-not-adopted repos (100 min, owner posts)
- **M21** skill evals as a regression suite (60 min)
- **M24** re-run five consumer reviews with the skill installed and compare against the baseline (100 min)
- **M22** pkg.go.dev render check after the next tag; website listing (45 min)
- **M23** owner: per-check severity override go/no-go, three reviews are waiting on it (30 min, decision)
- **M25** announcement draft for the docs-and-skill release (30 min, owner posts)

---

## 2. Comprehensive plan — 25 milestones (30–100 min each)

Sorted by value ÷ effort inside each tier; tiers execute in order. "Cust." is customer value:
the adopting engineer or agent. **Self** = this repo, no owner action. **Owner** = needs a
decision, a push to another repo, or a post.

| Rank | ID  | Tier | Task                                                                             | Impact | Effort | Cust. | Who   | Depends on |
| ---- | --- | ---- | -------------------------------------------------------------------------------- | ------ | ------ | ----- | ----- | ---------- |
| 1    | M01 | 1%   | README Facts block + "Is this for you?" stop table                               | High   | 45m    | High  | Self  | —          |
| 2    | M03 | 1%   | Author `.agents/skills/go-health/SKILL.md` (router style)                        | High   | 60m    | High  | Self  | M01        |
| 3    | M04 | 1%   | Fan-out symlink + `tools/skill-links-check.sh` + `checks.skill-links`            | High   | 60m    | Med   | Self  | M03        |
| 4    | M05 | 1%   | Skill eval on three scenarios; record before/after                               | High   | 45m    | Med   | Self  | M04        |
| 5    | M08 | 4%   | `docs/sharp-edges.md`, eleven edges with recipes                                 | High   | 90m    | High  | Self  | —          |
| 6    | M06 | 4%   | Re-lead: tagline (README, doc.go, AGENTS), `NewChecks` Quick Start               | High   | 90m    | High  | Self  | M01        |
| 7    | M07 | 4%   | README order: constructor table up, Troubleshooting wired to sharp edges         | High   | 60m    | High  | Self  | M06, M08   |
| 8    | M02 | 4%   | Re-link the skill to the new pages; link check green                             | Med    | 30m    | Med   | Self  | M07        |
| 9    | M10 | 20%  | Migration cookbook with a compiled example test                                  | High   | 90m    | High  | Self  | M08        |
| 10   | M09 | 20%  | `docs/ways-to-reach.md`: bridge and preset passthrough matrix                    | High   | 60m    | High  | Self  | —          |
| 11   | M12 | 20%  | One fleet number, counting rule, docs-check gate                                 | Med    | 60m    | Med   | Self  | —          |
| 12   | M13 | 20%  | Fleet skew CI: fix the source probe and pass `--source api`                      | Med    | 45m    | Low   | Self  | —          |
| 13   | M11 | 20%  | `docs/bumping.md`: lockstep and migration table                                  | Med    | 45m    | Med   | Self  | M08        |
| 14   | M14 | 20%  | INDEX rows, TODO harvest, CHANGELOG entries, FEATURES rows                       | Med    | 30m    | Low   | Self  | all above  |
| 15   | M15 | 20%  | Gates: docs-check, link check, dprint, vet, `.#gates`; record exit codes         | High   | 30m    | Low   | Self  | M14        |
| 16   | M18 | rest | Owner decision: stability promise or v1.0; write it into README:11 and ROADMAP   | High   | 30m    | High  | Owner | —          |
| 17   | M20 | rest | go-appkit: `HealthOptions` passthrough + `NoDashboard` panic, verified and filed | High   | 45m    | High  | Owner | —          |
| 18   | M17 | rest | Hand-off drafts for GmbH, ai-router, go-cqrs-lite, testing, SBTS                 | High   | 100m   | High  | Owner | M10        |
| 19   | M24 | rest | Re-run five consumer reviews with the skill; compare to baseline                 | High   | 100m   | Med   | Self  | M15        |
| 20   | M16 | rest | Cross-links from httputil, cqrs-htmx, samber-do skills                           | Med    | 30m    | Med   | Owner | M04        |
| 21   | M21 | rest | Skill evals as a regression suite in `checks.`                                   | Med    | 60m    | Med   | Self  | M05        |
| 22   | M19 | rest | Owner decision: do-free module or documented exclusion                           | Med    | 30m    | Med   | Owner | —          |
| 23   | M23 | rest | Owner decision: per-check severity override go/no-go                             | Med    | 30m    | Med   | Owner | —          |
| 24   | M25 | rest | Announcement draft for the docs-and-skill release                                | Low    | 30m    | Low   | Owner | M15        |
| 25   | M22 | rest | pkg.go.dev render check after the next tag; website skill listing                | Low    | 45m    | Low   | Owner | next tag   |

Total self-executable effort: about 16 hours. Owner-held: about 6 hours, of which 1.5 are
decisions.

---

## 3. Fine breakdown — every milestone in tasks of 12 minutes or fewer

Sorted by tier, then rank. "Out" names the artifact that proves the task done.

### Tier 1% — skill and facts (M01, M03, M04, M05)

| ID   | Task                                                                                                                                      | Min | Impact | Effort | Cust. | Out                      |
| ---- | ----------------------------------------------------------------------------------------------------------------------------------------- | --- | ------ | ------ | ----- | ------------------------ |
| 01.1 | Preflight: `git log -1`, `ls -lt README.md doc.go AGENTS.md` (concurrent sessions)                                                        | 3   | High   | XS     | —     | clean preflight recorded |
| 01.2 | Verify each Facts line at source: `go.mod` requires, `ls */go.mod`, tag date (`git log -1 v0.10.0`), Go floor                             | 10  | High   | S      | High  | five verified lines      |
| 01.3 | Verify platform limits: `checks.Disk` uses `syscall.Statfs`; `checks.Database` takes `*sql.DB`                                            | 6   | Med    | XS     | High  | two verified lines       |
| 01.4 | Write the Facts block under "Install" in README (dependencies, module layout, Go floor, platform notes)                                   | 10  | High   | S      | High  | README section           |
| 01.5 | Write "Is this for you?" stop table (adopt if / do not adopt if / already on a bridge) from report §D2                                    | 10  | High   | S      | High  | README section           |
| 01.6 | Add README TOC entries for both sections                                                                                                  | 3   | Med    | XS     | Med   | TOC updated              |
| 01.7 | Load `how-to-write-skills`; read `httputil/.agents/skills/httputil/SKILL.md` as the house shape                                           | 10  | High   | XS     | —     | conventions in hand      |
| 03.1 | Draft the frontmatter description with trigger phrases from report §04                                                                    | 10  | High   | S      | High  | frontmatter              |
| 03.2 | Write section 1 stop rule (something polled by kubelet, LB, systemd, Cloud Run)                                                           | 8   | High   | S      | High  | section 1                |
| 03.3 | Write section 2 bridge rule (go-appkit preset, go-appkit/health, cqrs-htmx/health, dashboard)                                             | 8   | High   | S      | High  | section 2                |
| 03.4 | Write section 3 constructor routing (link to README table; default `NewChecks`)                                                           | 8   | High   | S      | High  | section 3                |
| 03.5 | Write section 4 six-line wiring with the five footguns (stamp, drain order, lazy services, warn stays 200, `Shutdown` last)               | 10  | High   | S      | High  | section 4                |
| 03.6 | Write section 5 review mode (facts, `git describe --tags`, `sort -V`, read CHANGELOG "Changed" on bump, lockstep note)                    | 10  | High   | S      | Med   | section 5                |
| 03.7 | Read the skill against the description-as-trigger rule; cut every table and code block that duplicates README                             | 6   | Med    | XS     | Med   | final SKILL.md           |
| 04.1 | Write `tools/skill-links-check.sh`: every relative link and anchor in SKILL.md must resolve                                               | 12  | High   | S      | Med   | script                   |
| 04.2 | Add `checks.skill-links` and a `skill-links` app in `flake.nix`; declare every tool the script runs                                       | 10  | High   | S      | Med   | flake output             |
| 04.3 | Run `nix flake check` for the new check only; record exit code                                                                            | 6   | Med    | S      | Low   | exit 0                   |
| 04.4 | Create `~/.config/crush/skills/go-health` symlink into this repo's `.agents/skills/go-health`; verify with `readlink -f`                  | 6   | High   | XS     | Med   | symlink resolves         |
| 04.5 | Run `bash scripts/check-skill-fanout.sh` from the crush-config repo (host)                                                                | 5   | Med    | XS     | Low   | no new bad link          |
| 05.1 | Write three eval prompts in `evals/iteration-1/`: a one-shot CLI, an appkit-preset service, a hand-rolled `/health` with a JSON contract  | 12  | High   | S      | Med   | three prompts            |
| 05.2 | Run each prompt in a fresh session with the skill installed; save transcripts                                                             | 12  | High   | S      | Med   | three transcripts        |
| 05.3 | Grade against the baseline: CLI says NOT APPLICABLE in one line; appkit names the bridge; hand-rolled picks `NewChecks` + custom `Routes` | 10  | High   | XS     | Med   | grade table              |
| 05.4 | Record the grades in the plan's §9; fix any skill section that failed and re-run that prompt                                              | 11  | High   | S      | Med   | 3 of 3 pass              |

### Tier 4% — README stops lying by omission (M08, M06, M07, M02)

| ID    | Task                                                                                                                               | Min | Impact | Effort | Cust. | Out                          |
| ----- | ---------------------------------------------------------------------------------------------------------------------------------- | --- | ------ | ------ | ----- | ---------------------------- |
| 08.1  | For each of the eleven edges in report §D3, re-verify the cited symbol in source today                                             | 12  | High   | S      | High  | eleven verified citations    |
| 08.2  | `docs/sharp-edges.md` header + status line (living doc, INDEX-registered)                                                          | 4   | Med    | XS     | Low   | file exists                  |
| 08.3  | Rows 1 to 3: stamp-or-panic, method-qualified routes, lazy services; recipe each                                                   | 11  | High   | S      | High  | three rows                   |
| 08.4  | Rows 4 to 6: warn stays 200, critical-vs-warn guidance, `health.Off`; recipe each                                                  | 11  | High   | S      | High  | three rows                   |
| 08.5  | Rows 7 to 9: any-executor seam, batch-only timeout, `StatusSince` resets; recipe each                                              | 11  | Med    | S      | High  | three rows                   |
| 08.6  | Rows 10 to 11: drain order and one-way latch, custom `Routes`; recipe each                                                         | 10  | Med    | S      | Med   | two rows                     |
| 08.7  | Prometheus composition row linking `prometheus_example_test.go` and the design note                                                | 8   | Med    | XS     | Med   | one row                      |
| 08.8  | Add the page to `docs/INDEX.md`; run lychee on it                                                                                  | 6   | Med    | XS     | Low   | INDEX row, links green       |
| 08.9  | Check how doc-only changes are logged: `git log --stat -5 -- README.md`; mirror the convention                                     | 6   | Med    | XS     | Low   | convention known             |
| 06.1  | Write the new tagline and the "Bring a map of functions or a samber/do injector" sentence                                          | 8   | High   | XS     | High  | final wording                |
| 06.2  | Replace `README.md:7`; update the Stability paragraph if it repeats the do claim                                                   | 6   | High   | XS     | High  | README                       |
| 06.3  | Replace the `doc.go:1` package comment (pkg.go.dev shows this first); keep godoc rules                                             | 8   | High   | S      | High  | doc.go                       |
| 06.4  | Replace `AGENTS.md:3` in place, same line count (219 of 220 used)                                                                  | 5   | Med    | XS     | Low   | AGENTS.md                    |
| 06.5  | Grep the fleet for other live copies of the old tagline (`rg` over `~/projects/*/README.md` limited to bridges); list them for M16 | 6   | Med    | XS     | Med   | list                         |
| 06.6  | Write the `NewChecks` Quick Start: construct, `Start`, `RegisterRoutes`, `WithVersion`, drain                                      | 12  | High   | S      | High  | README block                 |
| 06.7  | Move the injector example to "If you use samber/do", trimmed, with the lazy-services caveat beside it                              | 10  | High   | S      | High  | README section               |
| 06.8  | Turn both Quick Start blocks into `example_*_test.go` examples or verify a README-compile gate exists                              | 12  | High   | S      | Med   | examples compile (`go test`) |
| 06.9  | Update "Compatibility" and "Install" wording so no sentence implies do is required                                                 | 8   | High   | XS     | High  | README                       |
| 06.10 | `nix run .#docs-check`, `nix run .#vet`; record exit codes                                                                         | 8   | High   | XS     | Low   | exit 0, 0                    |
| 07.1  | Move "Which constructor should I use?" directly under Quick Start; renumber TOC                                                    | 10  | High   | S      | High  | README order                 |
| 07.2  | Troubleshooting: keep the five entries, link each to its sharp-edges row                                                           | 10  | Med    | S      | Med   | links in place               |
| 07.3  | "What go-health is NOT": add the deployment-shape sentence and link the stop table                                                 | 6   | Med    | XS     | High  | README                       |
| 07.4  | Key Features: reorder so liveness, critical-only readiness, startup latch lead; add the honest aggregate/federation note           | 10  | Med    | S      | Med   | README                       |
| 07.5  | Read the full README top to bottom once for flow; fix only what the moves broke                                                    | 12  | Med    | XS     | Med   | read-through done            |
| 07.6  | `nix develop -c dprint fmt README.md docs/sharp-edges.md`; check tables                                                            | 6   | Med    | XS     | Low   | formatted                    |
| 02.1  | Point SKILL.md sections 2 and 4 at the new README anchors and `sharp-edges.md`                                                     | 8   | Med    | XS     | Med   | links updated                |
| 02.2  | Run `tools/skill-links-check.sh`; record exit code                                                                                 | 4   | Med    | XS     | Low   | exit 0                       |
| 02.3  | Re-run eval prompt 3 (hand-rolled `/health`) to confirm the new links land the right section                                       | 11  | Med    | S      | Med   | pass                         |

### Tier 20% — conversion and trust (M10, M09, M12, M13, M11, M14, M15)

| ID   | Task                                                                                                                                          | Min | Impact | Effort | Cust. | Out                   |
| ---- | --------------------------------------------------------------------------------------------------------------------------------------------- | --- | ------ | ------ | ----- | --------------------- |
| 10.1 | Inventory the five fit-not-adopted wire contracts from their reviews (endpoint names, JSON keys)                                              | 12  | High   | S      | High  | five-row table        |
| 10.2 | `docs/replace-your-health.md` skeleton: before, after, what stays the same                                                                    | 6   | High   | XS     | High  | file exists           |
| 10.3 | Write the 15-line `NewChecks` + custom `Routes` + `RegisterRoutes` example                                                                    | 10  | High   | S      | High  | example               |
| 10.4 | Add drain lines (`MarkShuttingDown` before listener close, `Shutdown` last)                                                                   | 6   | High   | XS     | High  | example               |
| 10.5 | Per-target notes: systemd watchdog, NixOS curl-poll, Cloud Run, Kubernetes (3 lines each)                                                     | 12  | Med    | S      | Med   | four notes            |
| 10.6 | Compile the example as an `Example` in `example_*_test.go`                                                                                    | 12  | High   | S      | Med   | example runs          |
| 10.7 | INDEX row, README link from Quick Start ("coming from a hand-rolled endpoint?")                                                               | 5   | Med    | XS     | Med   | linked                |
| 10.8 | lychee on the new page                                                                                                                        | 4   | Med    | XS     | Low   | links green           |
| 10.9 | dprint the page                                                                                                                               | 3   | Low    | XS     | Low   | formatted             |
| 09.1 | Read the three mediators at source: appkit `preset/preset.go`, appkit `health/mount.go`, cqrs-htmx `health/README.md`                         | 12  | High   | S      | High  | notes with file:line  |
| 09.2 | `docs/ways-to-reach.md`: matrix rows for direct, appkit preset, appkit/health, cqrs-htmx/health, dashboard                                    | 12  | High   | S      | High  | matrix                |
| 09.3 | Mark the known gaps: preset passes zero options (warn-only readiness); `NoDashboard` + v0.10.0 panic (unverified on current appkit, label it) | 8   | High   | S      | High  | gap rows labelled     |
| 09.4 | Link the page from the stop table's "already on a bridge" row and from SKILL.md section 2                                                     | 5   | High   | XS     | Med   | linked                |
| 09.5 | Re-verify the `NoDashboard` panic in a `/tmp` sandbox on current appkit; update the label either way                                          | 12  | Med    | S      | Med   | verified or retired   |
| 12.1 | Count direct requires with `go mod graph`/`go list -m` over `tools/fleet-repos.txt`; write the command and date                               | 12  | High   | S      | Med   | number + command      |
| 12.2 | Reconcile README "Fleet", `docs/adoption-matrix.md` ("all 14 direct consumers"), and the research doc's 36                                    | 10  | Med    | S      | Med   | one number everywhere |
| 12.3 | Extend `tools/docs-check.sh` (or its flake app) to fail when README and adoption matrix disagree                                              | 12  | Med    | S      | Low   | gate rule             |
| 12.4 | Run `nix run .#docs-check`; record exit code                                                                                                  | 5   | Med    | XS     | Low   | exit 0                |
| 13.1 | Reproduce the cause: `GH_TOKEN=<apps token> gh api user` returns 403 in CI; confirm `gh api rate_limit` succeeds                              | 10  | High   | S      | Low   | reproduction log      |
| 13.2 | `tools/fleet-skew.sh`: change the `gh_usable` probe to an endpoint apps tokens may call; keep the "source:" line                              | 10  | Med    | S      | Low   | script change         |
| 13.3 | `skew.yml`: pass `--source api` explicitly on both invocations; fix the stale comment about the allow file                                    | 8   | Med    | XS     | Low   | workflow change       |
| 13.4 | `bash -n` both files; run `nix run .#skew -- --allow 999` locally; record exit code                                                           | 8   | Med    | XS     | Low   | local run output      |
| 13.5 | After push, `gh run watch` the skew workflow; record the conclusion                                                                           | 7   | Med    | XS     | Low   | green run             |
| 11.1 | `docs/bumping.md`: which companions move together (dashboard, appkit/health, cqrs-htmx/health), verified from their go.mod                    | 12  | Med    | S      | Med   | section 1             |
| 11.2 | Migration table: v0.9.0 renames, v0.10.0 routes (method-qualified, stamp-or-panic) with before/after                                          | 12  | Med    | S      | Med   | section 2             |
| 11.3 | Verify-a-tag recipe: `git ls-remote --tags`, `sort -V`, proxy check; INDEX row                                                                | 8   | Med    | XS     | Med   | section 3             |
| 11.4 | Link from README "Compatibility"; dprint                                                                                                      | 5   | Low    | XS     | Low   | linked, formatted     |
| 14.1 | INDEX rows for the four new docs and the plan                                                                                                 | 6   | Med    | XS     | Low   | INDEX updated         |
| 14.2 | TODO_LIST: new section pointing at this plan, six rows (skill, README, cookbooks, fleet number, CI skew, owner decisions)                     | 10  | Med    | S      | Low   | TODO section          |
| 14.3 | CHANGELOG `[Unreleased]`: entries per the convention found in 08.9                                                                            | 10  | Med    | S      | Low   | CHANGELOG             |
| 14.4 | FEATURES.md: docs and skill rows under the matching status                                                                                    | 6   | Low    | XS     | Low   | FEATURES              |
| 14.5 | AGENTS.md: replace the one-liner only if the cap allows; otherwise leave                                                                      | 3   | Low    | XS     | Low   | unchanged or replaced |
| 15.1 | `GOWORK=off nix run .#docs-check`; record exit code                                                                                           | 5   | High   | XS     | Low   | exit 0                |
| 15.2 | Link check (`lychee` app); record exit code                                                                                                   | 6   | High   | XS     | Low   | exit 0                |
| 15.3 | `nix develop -c dprint fmt`; then `dprint check`                                                                                              | 8   | High   | XS     | Low   | exit 0                |
| 15.4 | `nix run .#vet` and `go test ./... -run Example`; record exit codes                                                                           | 8   | High   | XS     | Low   | exit 0                |
| 15.5 | `nix run .#gates`; record the single exit code (the only truth)                                                                               | 3   | High   | S      | Low   | exit 0                |

### Tier rest — decisions and cross-repo work (M18, M20, M17, M24, M16, M21, M19, M23, M25, M22)

| ID   | Task                                                                                                            | Min    | Impact | Effort | Cust. | Out                |
| ---- | --------------------------------------------------------------------------------------------------------------- | ------ | ------ | ------ | ----- | ------------------ |
| 18.1 | Owner answers: written no-break promise or v1.0 date                                                            | 5      | High   | XS     | High  | decision           |
| 18.2 | Write the answer into README Stability paragraph and ROADMAP v1.0 criteria                                      | 10     | High   | S      | High  | README, ROADMAP    |
| 18.3 | Add it to the skill's facts section and the next announcement                                                   | 5      | Med    | XS     | Med   | skill, draft       |
| 20.1 | Re-verify at source on current appkit: `preset.New` calls `NewProbe` with no options; `NoDashboard` path panics | 12     | High   | S      | High  | verified facts     |
| 20.2 | Draft the issue in the owner's voice (`github-voice`): `HealthOptions []health.Option` passthrough              | 12     | High   | S      | High  | draft              |
| 20.3 | Draft the `NoDashboard` + v0.10.0 panic issue with the reproduction from 09.5                                   | 10     | High   | S      | High  | draft              |
| 20.4 | Owner posts; link the issues from `docs/ways-to-reach.md` gap rows                                              | 5      | High   | XS     | High  | posted, linked     |
| 17.1 | Per repo (GmbH, ai-router, go-cqrs-lite, testing, SBTS): confirm the defect still exists on its default branch  | 5 × 10 | High   | S      | High  | five confirmations |
| 17.2 | Per repo: draft the note with the cookbook link and the exact 15-line change                                    | 5 × 8  | High   | S      | High  | five drafts        |
| 17.3 | Owner posts the five notes                                                                                      | 10     | High   | XS     | High  | posted             |
| 24.1 | Pick five reviews: two adopters, two fit-not-adopted, one out of scope                                          | 4      | High   | XS     | Med   | list               |
| 24.2 | Per review: re-run it in a fresh session with the skill; save                                                   | 5 × 12 | High   | S      | Med   | five transcripts   |
| 24.3 | Score against the "done means" table in §0; write the result into this plan's §9                                | 12     | High   | XS     | Med   | score table        |
| 16.1 | httputil skill: one row "health endpoints → go-health skill"; owner commits                                     | 10     | Med    | XS     | Med   | row added          |
| 16.2 | cqrs-htmx skill line 68: point the health bridge mention at the go-health skill                                 | 10     | Med    | XS     | Med   | row added          |
| 16.3 | samber-do skill: one row for health checks (`HealthCheck`), pointing at go-health                               | 10     | Med    | XS     | Med   | row added          |
| 21.1 | Move the three eval prompts into `evals/` with expected outputs                                                 | 10     | Med    | S      | Med   | evals committed    |
| 21.2 | Add a docs check that fails when SKILL.md and the README anchors it names diverge                               | 12     | Med    | S      | Low   | gate rule          |
| 21.3 | Run the check; record exit code                                                                                 | 4      | Med    | XS     | Low   | exit 0             |
| 19.1 | Owner answers: do-free module, or document the exclusion                                                        | 5      | Med    | XS     | Med   | decision           |
| 19.2 | Write the answer into the Facts block and ROADMAP (non-goals if excluded)                                       | 8      | Med    | XS     | Med   | README, ROADMAP    |
| 19.3 | If module: open a ROADMAP entry with the split design sketch; do not build here                                 | 10     | Low    | S      | Low   | ROADMAP entry      |
| 23.1 | Owner answers: build, defer, or close the severity-override note                                                | 5      | Med    | XS     | Med   | decision           |
| 23.2 | Update the status line of `docs/check-severity-override-design.md` accordingly                                  | 5      | Med    | XS     | Low   | status line        |
| 25.1 | Draft the announcement (`docs/announcements/`): new README, sharp edges, cookbooks, skill                       | 12     | Low    | S      | Low   | draft              |
| 25.2 | Owner posts                                                                                                     | 5      | Low    | XS     | Low   | posted             |
| 22.1 | After the next tag: `pkg.go.dev` render check (package comment, README)                                         | 6      | Low    | XS     | Low   | verified           |
| 22.2 | Website: add the skill to the project page if a site exists                                                     | 10     | Low    | S      | Low   | listed             |
| 22.3 | Record both in the status report                                                                                | 5      | Low    | XS     | Low   | status report      |

Count: 23 + 28 + 37 + 29 = 117 tasks, each 12 minutes or fewer.

---

## 4. Execution graph

```mermaid
graph TD
    subgraph T1["Tier 1 — the 1% (51%): the skill and the facts it routes to"]
        M01["M01 README Facts block + stop table<br/>45m · SELF"]
        M03["M03 author go-health SKILL.md<br/>60m · SELF"]
        M04["M04 fan-out symlink + link check<br/>60m · SELF"]
        M05["M05 skill eval on three scenarios<br/>45m · SELF"]
        M01 --> M03 --> M04 --> M05
    end

    subgraph T2["Tier 2 — the 4% (64%): README stops lying by omission"]
        M08["M08 docs/sharp-edges.md<br/>90m · SELF"]
        M06["M06 re-lead tagline + NewChecks Quick Start<br/>90m · SELF"]
        M07["M07 README order + Troubleshooting links<br/>60m · SELF"]
        M02["M02 re-link the skill<br/>30m · SELF"]
        M08 --> M07
        M06 --> M07 --> M02
    end

    subgraph T3["Tier 3 — the 20% (80%): conversion and trust"]
        M10["M10 replace-your-health cookbook<br/>90m · SELF"]
        M09["M09 ways-to-reach matrix<br/>60m · SELF"]
        M12["M12 one fleet number, gated<br/>60m · SELF"]
        M13["M13 fix Fleet skew CI<br/>45m · SELF"]
        M11["M11 bumping guide<br/>45m · SELF"]
        M14["M14 INDEX, TODO, CHANGELOG, FEATURES<br/>30m · SELF"]
        M15["M15 gates green, exit codes recorded<br/>30m · SELF"]
        M08 --> M10
        M08 --> M11
        M10 --> M14
        M09 --> M14
        M12 --> M14
        M11 --> M14
        M14 --> M15
    end

    subgraph T4["Tier 4 — the rest (to 100%): decisions and cross-repo work"]
        M18["M18 stability promise or v1.0<br/>30m · OWNER"]
        M20["M20 go-appkit passthrough + panic issues<br/>45m · OWNER"]
        M17["M17 hand-off drafts, five repos<br/>100m · OWNER posts"]
        M24["M24 re-run five reviews with the skill<br/>100m · SELF"]
        M16["M16 cross-links from three sibling skills<br/>30m · OWNER"]
        M21["M21 skill evals as regression suite<br/>60m · SELF"]
        M19["M19 do-free module or document exclusion<br/>30m · OWNER"]
        M23["M23 severity override go/no-go<br/>30m · OWNER"]
        M25["M25 announcement draft<br/>30m · OWNER"]
        M22["M22 pkg.go.dev + website after next tag<br/>45m · OWNER"]
    end

    M05 --> M24
    M07 --> M18
    M09 --> M20
    M10 --> M17
    M15 --> M24
    M15 --> M25
    M05 --> M21
    M04 --> M16
    M15 --> M22

    DONE(["Measured on the next review round:<br/>0 do-bound claims · 0 CHANGELOG-sourced panic facts<br/>0 invented APIs · source citations 21 → under 5"])
    M24 --> DONE
```

Three tracks run in parallel: the self track (T1 to T3), the owner decision track (M18, M19,
M23) and the cross-repo track (M16, M17, M20). Only M24 needs T3 finished first, because it
measures the result.

---

## 5. Verification matrix

| Change                                      | Gate                                                             | Truth source                  |
| ------------------------------------------- | ---------------------------------------------------------------- | ----------------------------- |
| README, doc.go, AGENTS, CHANGELOG, FEATURES | `nix run .#docs-check` (sync + non-empty Unreleased)             | exit code                     |
| Any new doc page and every link in it       | lychee app (`nix run .#<link check>`)                            | exit code                     |
| Markdown tables                             | `nix develop -c dprint fmt`, then `dprint check`                 | exit code                     |
| README code blocks and cookbook example     | `Example` tests under `go test`                                  | compile and run               |
| `doc.go` comment                            | `go vet`, `nix run .#lint`                                       | exit code                     |
| Skill links and anchors                     | `tools/skill-links-check.sh` via `checks.skill-links`            | exit code                     |
| Skill behaviour                             | three eval prompts, graded                                       | 3 of 3 pass                   |
| Fleet number                                | docs-check rule from M12                                         | README equals adoption matrix |
| Fleet skew CI                               | `gh run watch` on `skew.yml` after push                          | green run                     |
| Everything                                  | `nix run .#gates`; echo `EXIT=$?`                                | the single exit code          |
| Host-cache suspicion                        | any red: re-run with `GOCACHE=$(mktemp -d)` before touching code | isolated-cache result         |

---

## 6. Risks and anti-Verschlimmbesserung guards

| Risk                                                                 | Guard                                                                                                |
| -------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| The README is 709 lines with gates tied to its line-level content    | Move and add sections; do not delete any existing section in this wave                               |
| `AGENTS.md` sits at 219 of 220 lines                                 | Replace the one-liner in place; no additions                                                         |
| Facts duplicated in README, `doc.go`, FEATURES, CHANGELOG, the skill | The skill carries links, never facts; `doc.go` and README say the same sentence; FEATURES lists rows |
| A new doc page nobody maintains                                      | Every page INDEX-registered, lychee-checked, and linked from README or the skill                     |
| The skill drifts from the README                                     | link check in `checks.`; anchors named, not line numbers                                             |
| Tagline change breaks a gate that greps the old wording              | grep flake and tools for the old string before editing (06.5 covers the fleet; do the repo too)      |
| A parallel session edits the same file                               | preflight before every batch (`git log -1`, `ls -lt`); re-read before each edit                      |
| Fixing the skew job hides real drift                                 | keep `--allow-unchecked 0`; the fix changes only which source CI reads                               |
| Labeling an unverified claim as fact                                 | the `NoDashboard` panic stays labelled UNVERIFIED until 09.5 reproduces it on current appkit         |
| Over-reaching into the appkit preset from here                       | go-appkit changes are issues (M20), never commits from this repo                                     |
| "Improved" marketing that oversells                                  | every claim in the vignettes is a quote from a consumer review with the repo named                   |

---

## 7. Errata — corrections made while reading

| Item                                                                      | Correction                                                                                                                                                                                                                                                                                         |
| ------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Research report §M6: "Zero of 39 reviews use `aggregate` or `federation`" | True of the review corpus, incomplete as a fleet statement: `docs/adoption-matrix.md` records go-health-dashboard as a production-wired adopter of both (`cmd/health-hub`). The README note in M07 must say "one consumer, the dashboard's hub", not "none". The report carries a dated amendment. |
| TODO_LIST "The consumption gap" (re-measured 2026-10-28)                  | Not re-measured here. The CI job that would have kept it current has been red for four weeks (M13). Re-measure after M13 instead of trusting either number.                                                                                                                                        |
| ROADMAP "v1.0 criteria draft"                                             | Still a draft; M18 asks the owner to either date it or replace it with a written no-break promise. Three reviews name it as their trigger.                                                                                                                                                         |
| Prior plan wave 2 (2026-10-27)                                            | Its supplier steps are done; its consumption half is what this plan's Tier 3 addresses from the demand side. Nothing from it is re-dispatched here.                                                                                                                                                |
| Research report file name vs the html-report-kit category convention      | Kept under `docs/research/` beside the two existing adoption audits so the series stays together.                                                                                                                                                                                                  |

---

## 8. Carry-over — open TODO_LIST rows not part of this workstream

Already sized and ranked in [TODO_LIST.md](../../TODO_LIST.md); unchanged by this plan, listed
so "include ALL TODOs" holds by reference.

| Cluster                                              | Rows | State                     | Owner act needed |
| ---------------------------------------------------- | ---- | ------------------------- | ---------------- |
| Fleet bump to v0.9.0/v0.10.0                         | 1    | TODO                      | no               |
| go-taskqueue → `NewChecks`                           | 1    | BLOCKED on two API gaps   | ties to M23      |
| Next breaking window (typed critical names, lexicon) | 3    | BLOCKED on owner go/no-go | yes              |
| Announcements and issue comments owed                | 7    | TODO or DRAFT             | yes (posting)    |
| BuildFlow questions                                  | 4    | BLOCKED upstream          | yes              |
| `tools/doanalyzerv2` LICENSE                         | 1    | TODO, 5 min               | no               |
| gopls phantom `undefined: reflect`                   | 1    | TODO, environmental       | no               |
| golangci LSP integration                             | 1    | TODO, owner call          | yes              |
| company-master-data wording test                     | 1    | BLOCKED, other repo       | yes              |
| syserr vocabulary transfer                           | 1    | BLOCKED, other repo       | yes              |

---

## 9. Results log

Filled in as milestones land. Format: date, milestone, exit codes, deviations.

| Date       | Milestone                                                          | Result                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| ---------- | ------------------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 2026-12-03 | M01, M06, M07 (README, `doc.go`, `AGENTS.md:3`, flake description) | Tagline now "Kubernetes-style health-probe SDK for Go"; Facts block, "Is this for you?" stop table, `NewChecks` Quick Start, "If you use samber/do", constructor table directly under Quick Start, Troubleshooting linked to sharp edges. `ExampleNewChecks` rewritten to mirror the Quick Start. `docs-check` exit 0.                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| 2026-12-03 | M08 `docs/sharp-edges.md`                                          | Twelve edges plus the Windows platform edge, each with a recipe; lychee 0 errors.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| 2026-12-03 | M03, M04 skill                                                     | `.agents/skills/go-health/SKILL.md` (router). Link check implemented as `skill_refs_test.go` (README anchors, guide files and fragments, exported `health.X` names, frontmatter shape, no code/tables) instead of a shell script and flake app: it already runs in `.#test`, so no new app to declare tools for. Fan-out symlink `~/.config/crush/skills/go-health` resolves. Deviation from plan on purpose.                                                                                                                                                                                                                                                                                                                                                                                 |
| 2026-12-03 | M05 skill eval                                                     | 3 of 3 pass in the skill arm; outputs and grading under `.agents/skills/go-health/evals/iteration-1/`. Caveat: the baseline arm read the already-rewritten README, so it measures "README without the router", not the pre-plan state.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| 2026-12-03 | M02 re-link                                                        | Skill links point at the new anchors and guides; `TestSkill_*` green. 02.3 (re-run of eval 3 after the re-link) was satisfied by the eval itself, which ran after the re-link.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| 2026-12-03 | M10, M09, M11                                                      | `docs/replacing-your-health.md` (pinned by `ExampleNewChecks_keepHandRolledContract`), `docs/ways-to-reach.md`, `docs/bumping.md`. Erratum: the `NoDashboard` + v0.10.0 panic is NOT present in current go-appkit source (`probeRoutesWithoutVersion` zeroes `Routes.Version`), so 09.5 retired the claim instead of reproducing it. 10.1 (per-repo wire-contract inventory) was folded into the cookbook's two contract shapes; no per-repo table was written.                                                                                                                                                                                                                                                                                                                               |
| 2026-12-03 | M12 one fleet number                                               | `tools/fleet-count.sh`: **30 repositories** require go-health directly (28 apps and libraries plus the two bridge hosts), replacing "15 direct + 16 indirect". `.#docs-check` now fails when README and `docs/adoption-matrix.md` disagree (proved red on a forced mismatch).                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| 2026-12-03 | M13 Fleet skew CI                                                  | `tools/fleet-skew.sh` probes `gh api rate_limit`; `skew.yml` passes `--source api`. Local API-source run exit 0: 14 of 16 consumers on v0.10.0, KeyHolderAI and nsfw-classifier on v0.8.1 (real drift, the job will report it red until they bump). 13.5 closed 2026-12-03 by a `workflow_dispatch` run (47199113814): the source fix holds (rows read through the API), but the job is honestly red for a second reason: the default `GITHUB_TOKEN` is scoped to this repository, so all 11 private consumers read as unreadable (all 5 public rows OK). The workflow now prefers a `FLEET_READ_TOKEN` secret and the script names that remedy; creating that token is an owner act (cross-repo credential). Until then the private pins are measured by `nix run .#skew -- --source local`. |
| 2026-12-03 | M14 registration                                                   | INDEX rows, CHANGELOG Unreleased entries, FEATURES row, TODO_LIST harvested (done rows deleted per the file's lifecycle).                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| 2026-12-03 | M15 gate sweep                                                     | `nix run .#gates` exit 0 on the final tree (`all gates green`, all four flake checks passed), after `nix run .#lint` 0 with no formatter/linter conflict in `skill_refs_test.go`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| 2026-12-03 | Side finding                                                       | `health/checks` does not compile on Windows (`syscall.Statfs`); README previously claimed "no syscalls" for the module. Stated in Facts and Compatibility; TODO row added.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| 2026-12-03 | Side fix                                                           | `docs/federation-design.md` API block was missing `Prober.HealthCheck`, which had the CI flake check red; added, `docs-check` exit 0.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |

---

## 10. What I need from you

1. **Stability (M18):** a written no-break promise for 0.x minors, or a v1.0 date? Three
   reviews are waiting on one of the two.
2. **samber/do in the module graph (M19):** a do-free module for stdlib-only consumers, or
   document the exclusion and move on?
3. **Severity override (M23):** build it? go-taskqueue, Cyberdom and dnsblockd each name it as
   the thing that would let them adopt the engine instead of the vocabulary.

Everything in Tiers 1 to 3 is self-executable on approval; the three answers unblock the rest.
