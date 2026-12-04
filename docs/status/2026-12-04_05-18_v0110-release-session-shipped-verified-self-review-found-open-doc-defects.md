# Status Report: v0.11.0 release session (shipped and verified, self-review found open doc defects), 2026-12-03 23:25 to 2026-12-04 05:18 CET

**Scope line.** This report covers one session: the owner's "Release a new
version!" (2026-12-03 23:25 CET) through the published v0.11.0 (02:36 CET) and
the post-release docs commits (02:45 CET), plus the self-review written at
05:18 CET on the owner's request. It reports only what this session did and
noticed in passing. HEAD at report time: `c5fe149` (local `master`, 2 commits
ahead of `origin/master` = `eed6519`; working tree dirty with a change that is
NOT this session's: `tools/doanalyzerv2/go.mod`, `tools/doanalyzerv2/go.sum`,
untouched). Tag under report: `v0.11.0` = `eed6519` (tag object `dcf6cc9`).

**Verified in this session** (artifact in brackets):

- `nix run .#pre-tag -- v0.11.0` exit 0 on `eed6519`, START_HEAD = END_HEAD =
  `eed6519`, 01:51:19 to 01:54:10 [`/tmp/go-health-pretag-v0.11.0.run2.log`:
  `PRETAG_EXIT=0`, "all gates green", "pre-tag: ready to tag v0.11.0"]. Gate
  results read from that log: test-race ok (5 packages), vet clean, lint
  "0 issues.", coverage-gate 100 / 100 / 100 / 99.4 (federation) / 100, total
  99.9% (floor 99.5%), vulncheck "No vulnerabilities found.", security passed,
  fuzz passed, fuzz-registry "9 targets registered in both fuzz apps",
  interop green, `docs-drift-check: OK ... in sync with v0.11.0`, flake check
  "all checks passed!". Caveat: this run used `FLEET_SKEW_TIMEOUT=120` (see
  d-8).
- CI run 47240951248 on `master` @ `eed6519`: completed/success, 5 of 5 jobs
  [`gh run view`, 02:22 and again before the tag push]. CI run 47243882470 on
  ref `v0.11.0`: completed/success, 5 of 5 jobs [`gh run view`, 02:36].
- Proxy: `https://proxy.golang.org/github.com/larsartmann/go-health/@v/v0.11.0.info`
  returns Version v0.11.0, Hash `eed6519aa13755c67337e3c3d16725e89842d927`
  [fetch tool, 02:31].
- Clean-directory consumer proof: `go get github.com/larsartmann/go-health@v0.11.0`
  exit 0, `go mod verify` "all modules verified", `go build
  github.com/larsartmann/go-health/...` exit 0, `go list -m -versions` ends
  `v0.8.1 v0.9.0 v0.10.0 v0.11.0` [`/tmp/release-verify-odDnxA`, isolated
  GOPATH/GOCACHE/GOMODCACHE, GOPRIVATE/GONOSUMDB cleared, go1.27.4; trashed].
- GitHub Release: draft=false, prerelease=false, published
  2026-12-04T01:36:55Z, https://github.com/LarsArtmann/go-health/releases/tag/v0.11.0
  [`gh release view`]. Body is the committed draft
  `docs/drafts/release-notes-v0.11.0.md`.
- pkg.go.dev root page for `@v0.11.0` renders ("Published: Dec 4, 2026",
  shows the v0.11.0 stability line and the corrected Facts rows) [fetch tool,
  02:50]. The `/fetch/...` endpoint answered 404 twice before that (about
  02:20 and 02:45).
- Fleet skew after the tag: `nix run .#skew` `SKEW_EXIT=0`, source api,
  latest tag v0.11.0, "minor-stale: 16 (allowed 16), warnings: 0, unreadable:
  0" [`/tmp/go-health-skew-report.log`, 05:19, `FLEET_SKEW_TIMEOUT=120`].
  Before the tag the same command measured 14 of 16 on v0.10.0 and
  KeyHolderAI, nsfw-classifier on v0.8.1 (exit 0).
- The samber/do identifier claim: a throwaway test with
  `do.NewWithOpts(&do.InjectorOpts{HealthCheckTimeout: 2 * time.Second})` plus
  `health.New(injector)` passed `nix run .#vet` (exit 0); the same test with
  `do.NewWithOpts(do.WithHealthCheckTimeout(...))` failed (exit 1, `undefined:
  do.WithHealthCheckTimeout`) [`/tmp/go-health-vet-snippet.log`,
  `/tmp/go-health-vet-snippet-neg.log`]. `do.InjectorOpts.HealthCheckTimeout`
  read in `/mnt/buildcache/go-mod/github.com/samber/do/v2@v2.1.0/injector.go`.
- The release-notes cascade snippet (`do.ProvideValue(injector, hub)`, then
  `injector.HealthCheckWithContext`) returned an error wrapping
  `health.ErrProbeUnhealthy` for a dark remote [throwaway test
  `TestZZTmpDoHealthCascade`, `nix run .#test-race -run`, ok]. Not pinned by
  a committed test.

**NOT verified in this session** (and why):

- The four remaining `do.WithHealthCheckTimeout` sites (d-1) are not fixed;
  they were found at 05:19 while collecting facts for this report.
- Which Go patch the gate apps used: only the dev-shell banner was seen
  (`go version go1.27.4 linux/amd64`, `nix develop -c dprint fmt`); the gate
  apps' `go version` was never printed.
- pkg.go.dev pages for `/federation`, `/aggregate`, `/checks` at v0.11.0 (only
  the root page was read).
- `buildflow --build-mode=full`, `nix run .#ci-emulation`, `nix run .#fuzz-long`,
  `erraudit ./... --type-aware`, `nix run .#recorder-audit`, the doanalyzerv2
  runner: none was run (not part of `.#pre-tag`; out of scope for the release).
- The go-release skill's `scripts/pre-release-check.sh`: deliberately not run
  (it shells out to the host `go`, which AGENTS.md marks suspect on this host;
  the project's canonical `.#pre-tag` ran instead).
- `dprint check` after the post-release TODO edit: `dprint fmt` ran
  ("Formatted 1 file"), no explicit `check`.
- CI on the two post-release commits `1f468fe`, `c5fe149`: no run exists, they
  are unpushed.
- The foreign dirty files under `tools/doanalyzerv2/`: not inspected.
- The four failed master CI runs of 2026-12-02 and the cancelled weekly fuzz
  run of 2026-11-30 (both seen in the run list at session start): not
  investigated.

---

## 0) Self-review (owner's questions: forgotten, better, still to improve)

1. **What did you forget?**
   - Four live sites of the wrong samber/do identifier (d-1): my search was
     piped through `head -6` and I took six hits for the whole set.
   - `AGENTS.md:31` still says go-branded-id v0.7.0; I corrected only the
     status line (d-3).
   - The release notes and my final summary said the do-timeout docs are
     fixed; the godoc shipped in the tag is not.
   - `docs/INDEX.md`: no row was added for this report while writing the
     release (added now).
   - Exit-code discipline: twice I "captured" a status with `${PIPESTATUS[0]}`,
     which this shell does not provide.
   - I did not check pkg.go.dev for the federation package.
2. **Something stupid we do anyway:** AGENTS.md gotchas are multi-kilobyte
   single lines that dodge a line-count cap (lines 208 to 210 are unreadable
   and I made it worse); a heuristic auto-commit daemon owns release commits;
   the release date is written into four files before a gate run that can
   cross midnight; the fleet manifest lists `CV` and `cv` as two consumers;
   a "Checked against the source" stamp was wrong in two rows one day later.
3. **What could you have done better?** Cut the release first and keep
   verification-found doc fixes for a post-tag commit (the README re-stamp
   grew into an API fix before the cut and cost about 40 minutes and the
   midnight date fix-up); read the date right before the pre-tag run; copy
   edit anchors instead of typing them from memory; keep throwaway tests out
   of the tracked tree; never truncate a find-all search; make an explicit
   `release: v0.11.0` commit.
4. **What could you still improve?** Section (e): the identifier guard, the
   docs-check exemptions and integrity rule, the pre-tag skew hardening, the
   release procedure order, the gotcha file layout.
5. **Did you lie to me?** No deliberate lie. Two statements in my final
   summary were imprecise and are corrected here: "The README and four docs
   ... now use `do.InjectorOpts.HealthCheckTimeout`" (six sites fixed, four
   live sites were missed), and "recorded ... as the top TODO row" (it is the
   first row of the adoption-wave section, not of the file).
6. **How can we be less stupid?** Gate what humans keep getting wrong: a test
   that resolves every `do.<Identifier>` in docs against the pinned module, a
   docs-check rule for released CHANGELOG sections, an explicit `--source api`
   in pre-tag.
7. **Ghost systems?** None created. Noticed: the skew script's local fallback
   is dead on this host (no `cv` checkout), and the go-release skill's
   `pre-release-check.sh` is bypassed in this repo without the skill saying
   so. The do-cascade registration path is verified knowledge that lives in
   no committed test.
8. **Scope creep trap?** Yes. Re-stamping the README Facts table turned into
   an API-identifier fix across five files inside the release cut. The
   findings were real, the timing was wrong.
9. **Did we remove something useful?** No. The only removal was my own
   throwaway test, dropped by amending the unpushed auto-commit `1255b59`
   (now `b0b53d9`; the other session's `docs/accessor-read-cost-design.md`
   change in that commit was preserved).
10. **Split brains created or fed?**
    - go-branded-id version: `AGENTS.md:5` v0.7.1 vs `AGENTS.md:31` v0.7.0
      (go.mod: v0.7.1). Created by me.
    - Toolchain patch: README "CI pins 1.27.2", AGENTS/CONTRIBUTING "the
      gate's go1.27.3", dev-shell banner go1.27.4. Pre-existing, noticed.
    - Federation coverage: AGENTS/CONTRIBUTING 99.3% vs tonight's gate output
      99.4%. Pre-existing, noticed.
    - Release date: CHANGELOG heading, README "Latest release" row, README
      Facts stamp, AGENTS status line; docs-check gates only the stability
      line and the AGENTS mention. Pre-existing pattern, fed by me.
    - Fleet backlog count: `tools/fleet-skew.allow`, its `.reason`, and the
      TODO row (three homes). Pre-existing, updated consistently tonight.
    - Release description: tag message, release-notes draft, CHANGELOG
      section (three texts). Pre-existing pattern.
11. **Tests:** no committed test was added; all changes were docs. Two
    verifications were done with throwaway tests and are therefore not pinned:
    the corrected do-timeout snippet, and the do-cascade registration path.
    `TestSkill_*` guards README anchors only; nothing compiles README or godoc
    snippets (proved by the negative control).
12. **Re-verification of inherited claims:** re-verified against source: the
    eight README Facts rows (two were false), the CHANGELOG entries against
    the v0.10.0..HEAD diff (accurate), the v0.10.0 tag and release
    conventions (`git`, `gh`), the docs-check rules (script read), the
    "daemon pushes within minutes" claim (false for 2026-12-03/04, annotated
    in AGENTS.md), the other session's "14 of 16 on v0.10.0" (confirmed by
    skew). Not re-verified: toolchain and coverage figures in README, AGENTS,
    CONTRIBUTING.

---

## a) FULLY DONE

| #  | Item                                                                                                                                                                                                                                                                                      | Evidence                                                                                                |
| -- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------- |
| 1  | Release assessment: 40 commits since v0.10.0, non-test source diff read (`federation/federation.go`, `fetch.go`, `handlers.go`, `healthz.go`, root `handlers.go`, `options.go`); the CHANGELOG `[Unreleased]` matched the diff; three new exported symbols make it a MINOR                | `git diff --stat v0.10.0..HEAD`, diff read 23:30                                                        |
| 2  | CHANGELOG cut: `## [v0.11.0] - 2026-12-04` with a summary paragraph; `[Unreleased]` back to "Nothing yet." placeholders; compare links (`[Unreleased]` base v0.11.0, `[v0.11.0]` added)                                                                                                   | tagged tree line 26; `docs-drift-check: OK` in the pre-tag log; commits `20f16b4`, `4b5c3a5`, `2a0e2f7` |
| 3  | CHANGELOG integrity: the 2026-12-03 Fleet skew entry that a parallel session had written into the RELEASED v0.9.0 section (`e14bb8b`) moved into v0.11.0 Fixed, text unchanged                                                                                                            | `git show e14bb8b`; entry now at v0.11.0 Fixed, absent from v0.9.0                                      |
| 4  | Version sync: README stability line "v0.11.0 alpha", "Latest release v0.11.0 (2026-12-04)", Facts stamp "Checked against the source at v0.11.0 (2026-12-04)"; AGENTS.md status line (v0.11.0, go-branded-id v0.7.1), file at 220 lines                                                    | pkg.go.dev v0.11.0 page shows the lines; `wc -l AGENTS.md` = 220                                        |
| 5  | samber/do per-service timeout identifier, first six sites: README lines 78 and 569, `docs/sharp-edges.md`, `docs/named-checks-design.md`, `docs/timeout-design.md`, `ROADMAP.md` now say `do.InjectorOpts.HealthCheckTimeout` / `do.NewWithOpts(&do.InjectorOpts{HealthCheckTimeout: d})` | positive and negative compile check (scope line); INCOMPLETE, see d-1                                   |
| 6  | README Facts row "What lands in your module graph": the clause "`health/checks` imports the root package" was false (`checks/checks.go` imports the standard library only) and now reads that the four packages ship in one module whose `go.mod` requires all three                      | `checks/checks.go` import block read 23:50                                                              |
| 7  | Release notes draft `docs/drafts/release-notes-v0.11.0.md`, committed in the tag (v0.10.0 precedent) and used as the GitHub Release body; its cascade snippet behavior-verified                                                                                                           | commit `eed6519`; throwaway `TestZZTmpDoHealthCascade` ok                                               |
| 8  | `tools/fleet-skew.allow.reason` rewritten with the numbers measured right before the tag (14 on v0.10.0, two on v0.8.1, wave command)                                                                                                                                                     | commit `eed6519`; skew log 00:5x, exit 0                                                                |
| 9  | go.mod hygiene: no `replace`, no pseudo-version placeholders, module path `github.com/larsartmann/go-health`, `go 1.27`                                                                                                                                                                   | `cat go.mod`, `grep -c 00010101` = 0                                                                    |
| 10 | Annotated tag `v0.11.0` at `eed6519`, message in the v0.10.0 house style; tagged tree checked (CHANGELOG section, README v0.11.0 lines, `ReadView` present, no `replace`)                                                                                                                 | `git tag --points-at HEAD`; `git ls-remote --tags origin` = `eed6519^{}`                                |
| 11 | Push order that protects the immutable tag: `master` first (`aa4c682..eed6519`), CI green, then the tag                                                                                                                                                                                   | run 47240951248 before tag push at 02:28; run 47243882470 on the tag ref                                |
| 12 | GitHub Release published (not draft, not prerelease, latest)                                                                                                                                                                                                                              | `gh release view` 02:36:55Z                                                                             |
| 13 | Post-release docs: AGENTS.md gotcha clauses (daemon push not guaranteed, CHANGELOG placement, throwaway-file capture, post-release docs-check red, README snippet blind spot) in `1f468fe`; TODO_LIST adoption-wave section rewritten for v0.11.0 (`1f468fe`, `c5fe149`)                  | both commits local, unpushed                                                                            |
| 14 | Cleanup: both throwaway tests removed, verify directory trashed, the captured throwaway dropped from the unpushed auto-commit                                                                                                                                                             | `git status` clean at 02:45 except nothing; `1255b59` amended to `b0b53d9`                              |

---

## b) PARTIALLY DONE

| # | Item                                           | Works now                                                | Still open                                                                                                                                                                    | Blocker                                      | Effort |
| - | ---------------------------------------------- | -------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------- | ------ |
| 1 | samber/do per-service timeout docs             | 6 sites corrected and compile-checked (a-5)              | 4 live sites still name `do.WithHealthCheckTimeout`: `options.go:157` (`WithTimeout` godoc), `doc.go:207` (package doc), `FEATURES.md:101`, `README.md:936` (Troubleshooting) | owner go-ahead (godoc change, tag is frozen) | S      |
| 2 | go-branded-id version in AGENTS.md             | status line says v0.7.1                                  | `AGENTS.md:31` says v0.7.0 (go.mod: v0.7.1)                                                                                                                                   | none                                         | S      |
| 3 | Post-release commits on `origin`               | `1f468fe`, `c5fe149` committed locally                   | unpushed since 02:45 (2.5 h at report time); no CI run on them                                                                                                                | push needs an explicit request               | S      |
| 4 | Release errata                                 | release notes state the README snippet fix               | the GitHub Release body does not say that the godoc in this tag is still wrong (releases are editable, tags are not)                                                          | owner go-ahead                               | S      |
| 5 | This report                                    | written, INDEX row added                                 | HARVEST of section (f) into `TODO_LIST.md` / `ROADMAP.md` not run                                                                                                             | owner said "wait for instructions"           | S      |
| 6 | Local `nix run .#docs-check` after the release | documented in AGENTS.md                                  | red by rule conflict on every commit past the tag ("[Unreleased] documents nothing although HEAD is past v0.11.0", measured 02:4x); CI immune                                 | policy decision (question 2)                 | S      |
| 7 | README Facts table                             | all 8 rows re-verified against the source and re-stamped | the stamp is a promise with no test behind it; nothing stops the next edit from breaking a row again                                                                          | none                                         | M      |

---

## c) NOT STARTED

| #  | Item                                                                                                                        | Why not                                                                                                                                   |
| -- | --------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------- |
| 1  | Fleet bump wave to v0.11.0 (16 repos, bridges first)                                                                        | consumer repos; needs owner go-ahead (question 1); the other session asked the same for two repos on 2026-12-03 and no answer is recorded |
| 2  | KeyHolderAI and nsfw-classifier (v0.8.1, two breaking minors behind)                                                        | same                                                                                                                                      |
| 3  | `FLEET_READ_TOKEN` repository secret and a Fleet skew re-dispatch                                                           | owner-only                                                                                                                                |
| 4  | Fix of the four remaining identifier sites and the errata release                                                           | found at 05:19 while collecting facts for this report; the instruction was to report and wait                                             |
| 5  | docs-check refinements (docs-only exemption, released-section integrity, `do.*` identifier guard)                           | documented in (e), not built                                                                                                              |
| 6  | Tests pinning the do-timeout snippet and the do-cascade registration                                                        | verified once with throwaways, not written as committed tests                                                                             |
| 7  | pre-tag skew hardening and `tools/fleet-repos.txt` review                                                                   | noticed tonight, untouched                                                                                                                |
| 8  | CONTRIBUTING release checklist extension                                                                                    | not written                                                                                                                               |
| 9  | Toolchain and coverage claims in README, AGENTS, CONTRIBUTING                                                               | noticed the drift (1.27.2 / 1.27.3 / 1.27.4, 99.3% / 99.4%), not reconciled                                                               |
| 10 | v0.11.0 announcement (`docs/announcements/` has a v0.5.0 precedent)                                                         | not drafted                                                                                                                               |
| 11 | `docs/INDEX.md` row for the other session's `2026-12-03_22-59_...` report                                                   | noticed missing; not this session's report                                                                                                |
| 12 | Quality surfaces outside `.#pre-tag` (BuildFlow full mode, ci-emulation, fuzz-long, erraudit, recorder-audit, doanalyzerv2) | not run; not release gates                                                                                                                |
| 13 | Owed GitHub Release drafts (v0.5.1, v0.7.0, v0.8.0/v0.8.1)                                                                  | carried from the 22:59 report; untouched                                                                                                  |
| 14 | pkg.go.dev federation page check for `ReadView`, `HealthCheck`, `ErrInvalidClient`                                          | only the root page was read                                                                                                               |

---

## d) TOTALLY FUCKED UP!

| #  | What is broken                                                                                                                                                                                                                                                               | Severity | Root cause                                                                                                                                                                                             | Mitigation / state                                                                                                                                                                                             |
| -- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1  | **v0.11.0 ships godoc that names a samber/do function which does not exist.** `options.go:157` (`WithTimeout` godoc) and `doc.go:207` (package doc) show `do.NewWithOpts(do.WithHealthCheckTimeout(2 * time.Second))`; `FEATURES.md:101` and `README.md:936` repeat the name | Medium   | Identifier entered the tree 2026-08-07 (`474315b`, timeout design analysis); no gate compiles godoc or README snippets; tonight my search went through `head -6` and I took six hits for the whole set | Fix the four sites on master; pkg.go.dev for v0.11.0 stays wrong until the next tag (tags are immutable); errata line in the editable GitHub Release; decision v0.11.1 now or later (question 3)               |
| 2  | My final summary overstated completeness (the identifier fix; "top TODO row")                                                                                                                                                                                                | Low      | written from memory after a 3.5-hour session instead of from a re-run of the search                                                                                                                    | corrected in section 0                                                                                                                                                                                         |
| 3  | AGENTS.md split brain: line 5 says go-branded-id v0.7.1, line 31 says v0.7.0                                                                                                                                                                                                 | Low      | I rewrote the status line and never grepped the file for the other home                                                                                                                                | one-line fix pending (f-4)                                                                                                                                                                                     |
| 4  | A throwaway test (`zz_tmp_do_health_test.go`) was committed by the auto-daemon mid-run (`1255b59`)                                                                                                                                                                           | Low      | the run outlasted the daemon interval; "create, run, trash in one command" is not enough                                                                                                               | removed by amending the unpushed commit (now `b0b53d9`); had it been pushed, the junk would be permanent. A history rewrite of a commit I did not fully author; the other session's change in it was preserved |
| 5  | Failed multiedit: 1 of 4 CHANGELOG edits rejected because I typed a line ending from memory; for about a minute the Fleet skew entry existed nowhere                                                                                                                         | Low      | violated my own exact-match rule                                                                                                                                                                       | re-added in the next edit; verified in the tagged tree                                                                                                                                                         |
| 6  | Exit-code discipline slipped twice: `${PIPESTATUS[0]}` is empty in this shell (tag push, post-release skew)                                                                                                                                                                  | Low      | habit from bash                                                                                                                                                                                        | tag push confirmed by `git ls-remote`; skew re-measured at 05:19 with `SKEW_EXIT=0`                                                                                                                            |
| 7  | Release date written as 2026-12-03 in three files, corrected to 2026-12-04 after midnight; session ran 23:25 to 02:50 on a host at load 180 to 280                                                                                                                           | Low      | host latency (each nix invocation took minutes) plus scope creep before the cut (section 0-8)                                                                                                          | corrected in `2a0e2f7`; procedure fix in (e-5)                                                                                                                                                                 |
| 8  | **First `nix run .#pre-tag -- v0.11.0` run exit 1**: all gates green, then its nested `nix run .#skew` silently chose `source: local` and failed closed on `LarsArtmann/cv` (no checkout at `/home/lars/projects/cv`)                                                        | Medium   | the `gh api rate_limit` probe (30 s default) failed under load, so auto fell back to local; the local fallback cannot work while the manifest lists `cv` and this host has only `CV`                   | re-run with `FLEET_SKEW_TIMEOUT=120` on a quieter host (load 43) gave `source: api`, exit 0. The green pre-tag is therefore a non-default-timeout run; pre-tag itself is unfixed (f-11)                        |
| 9  | Fleet skew CI job red by design: default `GITHUB_TOKEN` cannot read the 11 private consumers (run 47199113814)                                                                                                                                                               | Medium   | needs an owner-created `FLEET_READ_TOKEN`                                                                                                                                                              | every Crush session in this repo now starts with a "CI is failing" reminder because of it (f-13, f-14)                                                                                                         |
| 10 | Local `nix run .#docs-check` is red on every commit past the tag: "[Unreleased] documents nothing although HEAD is past v0.11.0"                                                                                                                                             | Medium   | rule conflict: the gate demands an entry, CONTRIBUTING forbids entries for docs-only work; CI is immune (store snapshot has no `.git`)                                                                 | documented in AGENTS.md; fix is an 8-line rule change (e-2), policy decision pending (question 2)                                                                                                              |
| 11 | Auto-commit daemon: heuristic messages (the release commit is "chore: auto-commit 3 changed file(s) (heuristic)"), piecemeal commits of one edit batch (CHANGELOG in `20f16b4` + `4b5c3a5`), throwaway capture, unreliable pushing                                           | Medium   | daemon design (outside this repo)                                                                                                                                                                      | 10 commits sat unpushed 21:55 to 02:05 until the release pushed them; the 2 post-release commits are unpushed since 02:45                                                                                      |
| 12 | A parallel session wrote a 2026-12-03 entry into the RELEASED v0.9.0 CHANGELOG section (`e14bb8b`)                                                                                                                                                                           | Low      | fuzzy edit anchor; no gate compares released sections with their tags                                                                                                                                  | fixed at the cut (a-3); gate proposed (e-3)                                                                                                                                                                    |
| 13 | Version, toolchain and coverage claims drift: README "CI pins 1.27.2", AGENTS/CONTRIBUTING "go1.27.3" and "federation 99.3%", dev shell go1.27.4, gate output 99.4%, `AGENTS.md:31` v0.7.0 vs go.mod v0.7.1                                                                  | Low      | each number has three to five ungated homes                                                                                                                                                            | reconcile (f-4, f-19, f-20), then gate or deduplicate (e-11)                                                                                                                                                   |

---

## e) WHAT WE SHOULD IMPROVE

| #  | What is suboptimal                                                                                | Impact                                                                                  | Suggested fix                                                                                                                                                                                                                                                                                         |
| -- | ------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1  | No gate resolves third-party identifiers used in README, FEATURES or godoc                        | a nonexistent samber/do function sat in the docs for four months and shipped in v0.11.0 | a Go test in `health_test`: collect `do\.[A-Z]\w*` from `README.md`, `FEATURES.md` and the comments of non-test `.go` files; resolve each against the pinned module (parse `$GOMODCACHE/github.com/samber/do/v2@<version>/*.go` with `go/parser`, exported funcs, types and fields of exported types) |
| 2  | docs-check's `[Unreleased]` rule has no docs-only exemption                                       | local `.#gates` red after every release until unrelated code lands                      | skip the rule when `git diff --name-only <tag>..HEAD` lists no file outside `*.md`, `docs/`, `.agents/` (about 8 lines in `docsDriftCheck`)                                                                                                                                                           |
| 3  | Released CHANGELOG sections are editable without any alarm                                        | a 2026-12-03 entry landed in the v0.9.0 section                                         | docs-check compares each `## [vX.Y.Z]` section with `git show vX.Y.Z:CHANGELOG.md` when the tag exists                                                                                                                                                                                                |
| 4  | pre-tag's nested skew can silently measure the wrong source                                       | first pre-tag run red for an environmental reason                                       | `nix run .#skew -- --source api` in pre-tag (the script's own doc calls api authoritative); print the fallback loudly; default `FLEET_SKEW_TIMEOUT` 120 under load; drop the `CV`/`cv` duplicate from the manifest after checking which clone is real                                                 |
| 5  | Release procedure order                                                                           | 2 h 40 min wall time and a midnight date fix-up                                         | run the code gates while docs are prepared; cut CHANGELOG and version lines last, reading `date` right before pre-tag; commit the cut as one explicit `release: vX.Y.Z` commit; keep verification-found doc fixes for a post-tag commit unless they block the release                                 |
| 6  | AGENTS.md gotchas grow as multi-kilobyte single lines to stay under the 220-line cap              | lines 208 to 210 are unreadable, un-diffable, and every session adds to them            | move gotchas to `docs/gotchas/*.md` with one INDEX line, or replace the line cap with a byte budget per line                                                                                                                                                                                          |
| 7  | Exit-code capture in this tool shell                                                              | two empty `${PIPESTATUS[0]}` captures                                                   | always "redirect to a file, then `echo EXIT=$?`"; add the trap to the "Gate output tails lie" gotcha                                                                                                                                                                                                  |
| 8  | Throwaway verification tests live in the tracked tree                                             | one was auto-committed                                                                  | verify in a temp module under `/tmp` with a `replace` to the repo, or create, run and trash within seconds                                                                                                                                                                                            |
| 9  | Search hygiene                                                                                    | the d-1 miss                                                                            | never truncate a find-all search with `head`; use `--hidden` when `.agents` or `.github` are in scope; after an identifier fix, re-run the search and classify every remaining hit                                                                                                                    |
| 10 | Release notes written before the gates run                                                        | "Gates at cut" is a promise at write time                                               | keep the conditional phrasing (true only if the tag is cut) and add a "Known doc errata in this tag" line when a fix lands after the cut (the GitHub Release is editable)                                                                                                                             |
| 11 | Numbers with several ungated homes (toolchain patch, coverage, dependency versions, release date) | d-13                                                                                    | gate them (docs-check against `go.mod`, the flake's Go version and the coverage gate's last output) or cut them to one home and link                                                                                                                                                                  |
| 12 | The auto-daemon is documented as pushing within minutes                                           | false for at least 7 of the last 10 hours                                               | owner-level: make pushing reliable or stop claiming it; teach the daemon to skip throwaway name patterns                                                                                                                                                                                              |
| 13 | Fleet skew job mixes public and private rows in one verdict                                       | a red run does not say which half failed                                                | report public and private counts separately (the 22:59 report proposed the same)                                                                                                                                                                                                                      |
| 14 | Status reports are not always registered in `docs/INDEX.md` at write time                         | the 22:59 report has no row                                                             | registration step in the status-report habit; this report adds its own row                                                                                                                                                                                                                            |
| 15 | The go-release skill does not defer to a project-defined pre-tag command                          | two pre-tag procedures coexist; its script uses the host `go`                           | skill lives in the SKILLS repo: "if the project defines a pre-tag app, run that instead"                                                                                                                                                                                                              |

---

## f) Up to 50 things to get done next (ranked by impact)

Impact: Critical / High / Medium / Low. Effort: S (<30 min) / M (30 min to 2 h) / L (>2 h).

| #  | Task                                                                                                                                                                                                       | Impact   | Effort | Category      | Owner   |
| -- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------- | ------ | ------------- | ------- |
| 1  | Fix the four remaining `do.WithHealthCheckTimeout` sites (`options.go:157`, `doc.go:207`, `FEATURES.md:101`, `README.md:936`) to `do.InjectorOpts.HealthCheckTimeout`; run `nix run .#gates`               | Critical | S      | Documentation | session |
| 2  | Decide the errata cadence: v0.11.1 for the comment-only godoc fix now, or fold into the next release (question 3)                                                                                          | High     | S      | Documentation | owner   |
| 3  | Add an errata line to the GitHub Release body: godoc in this tag still shows the nonexistent function                                                                                                      | High     | S      | Documentation | session |
| 4  | `AGENTS.md:31`: go-branded-id v0.7.0 to v0.7.1                                                                                                                                                             | Medium   | S      | Documentation | session |
| 5  | Go test resolving every `do.<Identifier>` in README, FEATURES and Go comments against the pinned samber/do module (e-1)                                                                                    | High     | M      | Quality       | session |
| 6  | Example pinning the per-service timeout snippet (`do.NewWithOpts(&do.InjectorOpts{HealthCheckTimeout: d})` + `health.New(injector)`)                                                                       | Medium   | S      | Quality       | session |
| 7  | Federation test pinning the do cascade through registration (`do.ProvideValue(injector, hub)`, then `injector.HealthCheckWithContext` returns an `ErrProbeUnhealthy` wrap for a dark remote)               | Medium   | S      | Quality       | session |
| 8  | Push `1f468fe` and `c5fe149`; confirm CI green on `master` past the tag                                                                                                                                    | Medium   | S      | Cleanup       | session |
| 9  | docs-check: docs-only exemption for the `[Unreleased]` rule (question 2)                                                                                                                                   | High     | S      | Quality       | session |
| 10 | docs-check: released-section integrity against `git show <tag>:CHANGELOG.md`                                                                                                                               | Medium   | S      | Quality       | session |
| 11 | pre-tag: `--source api` for the nested skew, loud fallback, `FLEET_SKEW_TIMEOUT` default 120                                                                                                               | High     | S      | Quality       | session |
| 12 | `tools/fleet-repos.txt`: resolve `LarsArtmann/CV` vs `LarsArtmann/cv`; confirm every entry still consumes go-health                                                                                        | Medium   | S      | Cleanup       | session |
| 13 | Create `FLEET_READ_TOKEN` (fine-grained, Contents: read on the consumer repos) as a repository secret; re-dispatch Fleet skew                                                                              | High     | S      | Bug           | owner   |
| 14 | Fleet skew workflow: report public and private counts separately                                                                                                                                           | Medium   | S      | Bug           | session |
| 15 | Fleet bump wave to v0.11.0: bridges first (go-health-dashboard, go-appkit `health`, cqrs-htmx `health`) and release them, then the 13 direct consumers; `go get` + build + test per repo (question 1)      | High     | L      | Cleanup       | session |
| 16 | KeyHolderAI: v0.8.1 to v0.11.0 crosses the v0.9.0 renames and the v0.10.0 routes; migrate per `docs/bumping.md`                                                                                            | High     | M      | Cleanup       | session |
| 17 | nsfw-classifier: same, local lineage entangled with peer work (carried TODO row)                                                                                                                           | High     | M      | Cleanup       | session |
| 18 | After the wave: delete `tools/fleet-skew.allow` and `.reason` (strict 0); update "Pins today" in `docs/bumping.md`                                                                                         | Medium   | S      | Cleanup       | session |
| 19 | Reconcile toolchain claims (README 1.27.2, AGENTS and CONTRIBUTING 1.27.3, dev shell 1.27.4 after `726e9cc`): print the gate apps' `go version`, then update the three docs                                | Medium   | S      | Documentation | session |
| 20 | Re-measure coverage with the current toolchain; update AGENTS.md and CONTRIBUTING (gate printed federation 99.4%, docs say 99.3%)                                                                          | Low      | S      | Documentation | session |
| 21 | CONTRIBUTING release checklist: add the traps hit tonight (date rollover, skew timeout, daemon commits, CHANGELOG placement, PIPESTATUS, post-release docs-check red, release flags convention)            | High     | S      | Documentation | session |
| 22 | AGENTS.md "Gate output tails lie" gotcha: add the PIPESTATUS trap                                                                                                                                          | Medium   | S      | Documentation | session |
| 23 | AGENTS.md: move gotchas out of multi-kilobyte single lines into `docs/gotchas/`                                                                                                                            | Medium   | M      | Documentation | session |
| 24 | pkg.go.dev: check `/federation@v0.11.0` renders `ReadView`, `HealthCheck`, `ErrInvalidClient` godoc                                                                                                        | Low      | S      | Documentation | session |
| 25 | pkg.go.dev "Jump to" listed "What go-health is NOT", "Quick Start" and "Which constructor should I use?" twice; check whether the README's manual table of contents duplicates headings (cause unverified) | Low      | S      | Documentation | session |
| 26 | v0.11.0 announcement draft in `docs/announcements/` (precedent `2026-10-08_v0.5.0.md`); owner posts                                                                                                        | Medium   | S      | Documentation | session |
| 27 | `docs/INDEX.md` row for the other session's `2026-12-03_22-59_...` report                                                                                                                                  | Low      | S      | Documentation | session |
| 28 | HARVEST this section into `TODO_LIST.md` and `ROADMAP.md` (docs-health HARVEST)                                                                                                                            | Medium   | S      | Documentation | session |
| 29 | `nix run .#ci-emulation` on master (not run since the `skew.yml` and `fleet-skew.sh` edits)                                                                                                                | Medium   | M      | Quality       | session |
| 30 | `buildflow --fix --build-mode=full` on the post-release tree; arbitrate reds against `.#gates`                                                                                                             | Medium   | L      | Quality       | session |
| 31 | `erraudit ./... --type-aware` (documented local gate, private tool)                                                                                                                                        | Low      | S      | Quality       | session |
| 32 | `nix run .#recorder-audit` and the doanalyzerv2 runner (reported 0 findings on 2026-10-27; not re-run tonight)                                                                                             | Low      | M      | Quality       | session |
| 33 | Owed GitHub Release drafts (v0.5.1, v0.7.0, v0.8.0/v0.8.1): publish or retire; v0.7.0 shows a bare title in `gh release list`                                                                              | Low      | S      | Cleanup       | owner   |
| 34 | Decide and record the release-flag convention: v0.x published as non-prerelease "Latest" (repo precedent, followed tonight) versus the go-release skill's `--prerelease` rule for all v0.x                 | Low      | S      | Documentation | owner   |
| 35 | go-release skill (SKILLS repo): defer to a project-defined pre-tag app; note the host-`go` caveat of its script                                                                                            | Low      | S      | Quality       | session |
| 36 | Repo-local go-health skill: add a router line for "cutting a release of go-health" (CONTRIBUTING checklist and AGENTS gotchas)                                                                             | Low      | S      | Documentation | session |
| 37 | Pin the mechanical README Facts rows (constructor names, `DefaultRoutes` patterns, default timeout, `ErrUnknownCriticalService`) with a test, or replace the stamp with "gated by <test>"                  | Medium   | M      | Quality       | session |
| 38 | docs-check: also gate the README "Latest release" row date and the Facts stamp date (only the stability line is checked today)                                                                             | Low      | S      | Quality       | session |
| 39 | Release commit hygiene: one explicit `release: vX.Y.Z` commit per cut (commit the cut in one step, or teach the daemon to leave a release in progress alone)                                               | Low      | S      | Process       | owner   |
| 40 | AGENTS.md: the out-of-tree throwaway-test recipe (temp module under `/tmp` with `replace`)                                                                                                                 | Low      | S      | Documentation | session |
| 41 | Weekly "Fuzz (long)" run 46352932641 on 2026-11-30 shows "cancelled" in the run list; check whether the weekly budget runs at all (not investigated)                                                       | Medium   | S      | Bug           | session |
| 42 | Four failed master CI runs on 2026-12-02 (46815664029, 46818215158, 46819342274, 46858263113): confirm they were the drift fixed later that day, or root-cause them (not investigated)                     | Medium   | S      | Bug           | session |

---

## g) Questions I can not answer myself

1. **Fleet wave.** May I run the v0.11.0 fleet bump (bridges first, with bridge releases, then the 13 direct consumers), or do you drive that yourself? Tried: the 22:59 report asked the same for KeyHolderAI and nsfw-classifier; no answer is recorded in TODO_LIST or AGENTS.md, and bridge releases are yours to authorize.
2. **docs-check policy after a release.** Should docs-only commits past the tag be exempt from the "[Unreleased] must document something" rule (my recommendation, e-2), or does every commit past a tag need a CHANGELOG entry (which would reverse CONTRIBUTING's "docs-only sessions do not get CHANGELOG entries")? Tried: read the rule's rationale in `flake.nix` and the CONTRIBUTING policy; the two texts conflict and nothing records which wins.
3. **Errata cadence.** Cut v0.11.1 now for the comment-only godoc fix (so pkg.go.dev's "Latest" shows the real samber/do API), or let it ride to the next release? Tried: tags are immutable, so v0.11.0 cannot be corrected; CONTRIBUTING has no rule for docs-only patch releases (v0.6.1, "security-gate tooling fix, no library change", is the nearest precedent).

---

_Commit note: not committed by hand (harness rule); the auto-commit daemon picks this file and the `docs/INDEX.md` row up. Section (f) is not yet harvested into `TODO_LIST.md` / `ROADMAP.md`; item 1 to 4 of section (f) are not started._
