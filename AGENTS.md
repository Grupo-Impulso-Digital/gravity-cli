# AGENTS.md

Contributor + AI-agent guide for `gravity-cli`. This is the source of truth for
how the code is organized and the standard it's held to. For end-user command
usage see [README.md](README.md); this file is about building and extending the
tool.

## Purpose

`gravity` connects a repository to the Gravity docs platform and runs its
documentation **passes** in CI. Code facts live in the repository
(`.gravity.yaml`, manifest v2); editorial intent (targets, instructions,
review) lives in the app, and the CLI loads the effective configuration from
the app on every run. It is a single static Go binary that signals results
through its exit code. The authoritative design is the platform repository's
`docs/pipelines/spec.md` (CLI milestones C1-C4); CLI-side deviations are
recorded with each milestone.

## Architecture

One-way layering: dependencies point downward. **No package imports
`internal/cli`.**

```
cmd/gravity              entrypoint: signal-aware context
  └─ internal/cli        cobra command tree, global flags, exit codes, report publishing (orchestration)
       ├─ internal/ui         TTY / plain CI / --json envelope output, huh prompts, bubbletea progress, lipgloss cards
       ├─ internal/auth       profiles.yaml, credential precedence, device login
       ├─ internal/plan       plan fetch, manifest overlay, skip decisions
       ├─ internal/run        run orchestration: plan/lease loop, heartbeat, ingest (roles, documents), handoffs, passes, finish
       │    └─ internal/passes  Pass interface + guides, reference, verbatim, changelog, nucleus, check, capture;
       │         │              Ownership (product-wide units, roles, claim verdicts), unit reach, provenance
       │         ├─ internal/verbatim  Markdown/MDX -> native blocks, file -> page mapping, link rewriting
       │         └─ internal/agent     one harness: bundle-driven loop (caps, forced terminal, elision), git + doc tools, page drafts + checks, list tools
       ├─ internal/report     doc-impact comment and run summary; comment upsert on GitHub, GitLab, Bitbucket, Azure;
       │                      GitHub/Azure annotations, GitLab Code Quality; page diffs
       ├─ internal/changeset  range resolution, ChangeSet, OpenAPI diff, symbols, unit mapping
       ├─ internal/setup      setup suggestions: product ranking, target site, pass templates, structure drafts and diffs
       │    └─ internal/detect  local repository detection (languages, specs, routes, docs, releases, CI files)
       ├─ internal/cisetup    CI file templates per provider (also published under ci/), gh/glab secret installers
       ├─ internal/ci         CI provider detection
       ├─ internal/api        REST client for the CLI 1.0 contract + LLM gateway
       ├─ internal/docs       OpenAPI -> api blocks
       ├─ internal/checks     OpenAPI parsing
       ├─ internal/config     manifest v2 (embedded JSON Schema, strict parse, did-you-mean, structure:), YAML key edits, token scopes
       ├─ internal/normalize  productSlug, apiUnitKey, canonical JSON (golden fixtures shared with the platform)
       ├─ internal/git        thin wrapper over the system `git` binary
       ├─ internal/glob       doublestar matching (leaf)
       ├─ internal/version    the single version variable (ldflags stamp, else build info)
       ├─ internal/release    the next version from the tags (release.yml's cmd/next-version)
       └─ internal/pathsafe   repo-root path validation (leaf, stdlib-only)

internal/eval            model quality eval: fixture endpoints, recording scorer (cmd/score), JSON + Markdown results
internal/distribution    tests only: install.sh (major resolution, checksum), the GitHub action, ci/ templates, workflows
ci/                      the GitHub action (ci/github/action.yml) and the CI templates `ci setup` writes, per provider
plugin/                  the Claude Code plugin (skill, commands, MCP server); package plugin embeds skills/ for `agent install`
.claude-plugin/          the marketplace that publishes plugin/
install.sh, install.ps1  release installers (also mirrored by the app's /install.sh route)
```

`internal/cli` resolves credentials, the manifest and the repository, then each
command's `RunE` calls the capability packages, which know nothing about cobra.
`pathsafe` and `glob` are stdlib-only leaves.

## Build / Test / Lint

```bash
make build   # build ./bin/gravity
make test    # go test ./...
make lint    # go tool golangci-lint run  (govet + staticcheck + the curated set)
make fmt     # go tool golangci-lint fmt  (gofumpt + goimports)
make ci      # lint + test + build  — what CI runs
make eval MODEL=<id> [MAX_OUTPUT=<n>]  # model quality eval (docs/model-eval.md)
```

The linter is pinned via the go.mod `tool` directive, so `make lint` uses the
same `golangci-lint` version as CI with no separate install. Config lives in
[`.golangci.yml`](.golangci.yml). CI runs on every pull request to and push
of `develop` and `hotfix/**` via `.github/workflows/ci.yml`, which is
self-contained on purpose: this repository is public and cannot call the
organization's private reusable `go-ci.yml`, so it mirrors that contract
directly.

## Releasing / distribution

Trunk delivery ([docs/adr/0001-trunk-delivery.md](docs/adr/0001-trunk-delivery.md),
after Gravity's ADR-0001). `develop` is the trunk and default branch; every
change lands by pull request, squash or rebase only. `hotfix/vX.Y` branches
patch the newest released line. `main` is frozen: nothing merges into it.

- **CI** (`.github/workflows/ci.yml`) runs on every pull request to and push of
  `develop` and `hotfix/**`: gofmt, `go vet`, `make lint`, `go test -race
  -cover`, `goreleaser check` and a GoReleaser snapshot cross-build. `ci-ok`
  is the one required check.
- **Merging never releases. Nobody tags by hand.** An approver (repository
  variable `PRODUCTION_APPROVERS`) runs `.github/workflows/release.yml`:

  ```bash
  gh workflow run release.yml -f bump=minor -f prerelease=true   # v1.2.0-rc.1, then rc.2, ...
  gh workflow run release.yml -f bump=minor                      # v1.2.0
  gh workflow run release.yml -f bump=patch -f commit=<sha>      # a given develop commit
  gh workflow run release.yml --ref hotfix/v1.2 -f bump=patch    # patch the newest line from a hotfix branch
  ```

  It picks the newest commit of the branch whose `ci-ok` passed (or
  `commit`), refuses one already released, older than the last release or,
  for a stable version, without a `## vX.Y.Z` section in `CHANGELOG.md`,
  computes the version from the tags (`internal/release`), pushes the tag
  with `GITHUB_TOKEN`, runs GoReleaser from that tag (archives,
  `checksums.txt`, the Homebrew cask in `Grupo-Impulso-Digital/homebrew-tap`,
  the Scoop manifest in `Grupo-Impulso-Digital/scoop-bucket`, each as a pull
  request, see below), merges those two pull requests, moves the
  major tag (`v1`) that `uses: …/ci/github@v1` resolves, and runs `docs.yml`
  on the tag. A failed publish is retried with "Re-run failed jobs"; a full
  re-run refuses the already tagged commit.
- **Release candidates** (`-f prerelease=true`) are GitHub pre-releases, never
  marked latest. Majors and `latest` in `install.sh`/`install.ps1` (and so the
  action and the CI templates) resolve to stable `vX.Y.Z` releases only, and
  the cask and Scoop manifest skip pre-releases (`skip_upload: auto`). Try one
  with `GRAVITY_VERSION=v1.2.0-rc.1` or the action's `version: v1.2.0-rc.1`,
  then release the same commit with the same bump.
- **Reproducible, not rebuilt elsewhere.** The version is stamped at link time
  (`-X …/internal/version.Version={{.Version}}`, plus `Commit` and `Date`, the
  same symbols the Makefile sets; an unstamped `go install` build falls back
  to `debug.ReadBuildInfo`), so the release builds from the verified commit
  with `-trimpath`, the commit date in the ldflags, `mod_timestamp` and
  archive entries stamped with the commit time and owned by `root`: two
  builds of one commit and version give the same `checksums.txt`.
- `CHANGELOG.md` keeps the next version's section at the top
  (`## vX.Y.Z — Unreleased`); the `bump` you release with must produce that
  version.
- **The tap and the bucket change through pull requests.** The organization
  ruleset `org-protected-branches` covers every repository's default branch: a
  pull request is required (0 approvals) and nobody bypasses it for a direct
  push, so GoReleaser's own push failed with `409 Repository rule violations`
  on v1.2.0. `homebrew_casks[].repository` and `scoops[].repository` therefore
  set `branch: gravity-{{ .Tag }}` and `pull_request` (`enabled: true`, base
  `main` of the same repository); GoReleaser pushes the manifest to that
  branch and opens the pull request. After it, `release.yml`'s "Merge the
  Homebrew tap and Scoop bucket pull requests" step (stable releases only,
  pre-releases skip the cask and manifest) finds each pull request by its head
  branch `gravity-${TAG}`, squash-merges it with `GORELEASER_TOKEN` (three
  tries, since a new pull request can report itself unmergeable for a moment),
  then deletes the branch. A missing pull request, a failed merge or an
  unset token is a `::warning::` that names the repository and the pull
  request to merge by hand; the GitHub release and the major tag still ship.
  `internal/distribution` pins the keys, the shared branch name and the
  merge step.
- **Majors are pinned everywhere.** `install.sh`/`install.ps1` default to
  `GRAVITY_VERSION=1` and resolve `<major>` to the newest `v<major>.x.y`
  release; the action's `version` input defaults to `1`; the CI templates
  install `GRAVITY_VERSION=1`. Bump all of them together for a new major. The
  app's `/install.sh` and `/install.ps1` proxy these files.
- **Validate** with `goreleaser check`; dry-run with
  `goreleaser release --snapshot --clean` (writes `dist/`).
- **Secrets**: the default `GITHUB_TOKEN` pushes the tag, creates the release
  and moves the major tag; a fine-grained `GORELEASER_TOKEN` (Contents and
  Pull requests read/write on the tap and bucket repositories only) pushes the
  release branches, opens the pull requests and merges them. Without it the
  binaries still ship.
- `install.sh` reconstructs the archive name from the tag and `uname`; keep it
  in lockstep with the archive `name_template`.
- The binaries are unsigned; the cask strips the quarantine attribute.

## Coding standard

- **Code is comment-free** (the owner's rule; it replaces the old "comment the
  why" guidance). Write no narrative or explanatory comments, no doc prose
  beyond what tools demand, and no arrange/act/assert markers in tests. Keep
  only what tooling requires: the one-line package doc, a one-line doc comment
  on exported symbols (`revive`'s `exported` rule), `//go:` directives, and
  `//nolint:x // reason`. The same holds for `install.sh`, `install.ps1`,
  `.goreleaser.yaml`, the workflows and the `ci/` files: the shebang is the only
  comment they need. Explanations belong in commit messages, README,
  `ci/README.md` and this file. Never edit string or template literals that
  merely look like comments (prompts, YAML templates).
- **Errors.** `errors.New` for static messages; `fmt.Errorf("…: %w", err)` to
  wrap an underlying error (preserve the chain — `errorlint` guards it). Error
  strings are lowercase and unpunctuated. No `panic` in non-test code.
- **Exit-code contract** (`internal/cli/exit.go`): `0` success/no findings,
  `1` findings produced, `2` operational error (network/bad input),
  `3` license or organization-policy refusal (`module_disabled`, `seat_limit`,
  `ai_disabled`, `no_provider_key`), `4` no usable credentials (`token_missing`,
  `token_unresolved`, any `401`, which `api.StopsRun` also treats as
  run-stopping), `5` an AI spend cap reached (`budget_exceeded`); precedence
  3 > 2 > 1 > 0 for pass outcomes. In an error chain `CodeFor` ranks 3 > 4 > 5 >
  the command's own code (2, 1), so a spend cap beats the `2` a halted run
  used to end with but never a licence or credential refusal. Only a job
  `internal/ci` marks `NoSecrets()` (a fork pull request, a Dependabot event)
  may skip without a token. Commands return an
  `*ExitError` (with an `ErrCode` for the `--json` envelope); never call
  `os.Exit` inside a command.
- **Spend cap refusals** (`internal/api/budget.go`): a 402 whose envelope code
  is `budget_exceeded` decodes to `*api.BudgetExceededError` (embeds the raw
  `*APIError`, so `HaltsRun` and `HasCode` still see it). Its `BudgetDetails`
  (`scope` `run`/`month`/`feature`, `feature`, `limitUsd`, `spentUsd`,
  `resetsAt`) are all optional: the repository budget the server sends today
  as `details: [{path: "budget.maxCostUsdPerRun" | "…PerMonth", message:
  "<limit>"}]` and the org cap object are both read, and the message stays
  correct with none of them (`This run's AI budget is used up: $5.20 spent of
  a $5.00 limit. Ask an organization admin to raise the cap in Gravity › AI
  usage.`). `CodeFor` maps it to `5` from anywhere in the chain, `runError`
  keeps the typed error as the whole message of a halted run, and the
  `--json` envelope carries `error.code: budget_exceeded` plus the details in
  `error.details`. The run still halts and is finished as failed. A pass
  skipped with the plan's `budget_exceeded` reason is not an error and does not
  change the exit code.
- **License refusals** (`internal/api/license.go`): a 403 whose envelope code is
  `module_disabled` (with `module`) or `seat_limit` decodes to
  `*api.ModuleDisabledError` / `*api.SeatLimitError`, whose message tells the
  user to ask an administrator. A 403 `ai_disabled` (AI turned off by an
  organization admin, no details) decodes the same way to `*api.AIDisabledError`
  (`AI is turned off for this organization. An organization admin can turn it on
  in Gravity › AI usage.`); it also halts the run (`api.HaltsRun`: no new pass
  starts, the run is finished as failed) and `runError` keeps it as the whole
  message. All three satisfy `api.IsLicenseError`, are *not* `IsAuth()` (the token
  is fine) and `CodeFor` maps them to `3` from anywhere in the chain — so wrap
  with `%w`, never flatten one into a `Failf` string. The `--json` envelope
  carries the envelope code (`module_disabled`, `seat_limit`, `ai_disabled`). The
  CLI never calls `/api/mcp`, so the JSON-RPC `MODULE_DISABLED` shape needs no
  handling here. A 429 `concurrency_limited` is an ordinary rate limit: the
  retry policy below waits its `Retry-After` (or `retryAfter`) and tries again.
- **Missing AI provider** (`internal/api/provider.go`): a 402 `no_provider_key`
  (the organization has neither Origin nor a provider key) decodes to
  `*api.NoProviderKeyError`: `No AI provider is connected for this
  organization. An organization admin can connect Origin or add a provider key
  in Gravity › Settings › AI.` It is a licence-class refusal like `ai_disabled`
  (an admin changes the organization's AI settings; retrying or signing in
  again does not help), so `api.IsLicenseError` is true, `CodeFor` maps it to
  `3` from anywhere in the chain, `runError` keeps it as the whole message of a
  halted run and `--json` carries `error.code: no_provider_key`. It halts the
  run like the other AI refusals (`api.HaltsRun`). It used to exit `2`.
- **Doctor** (`internal/cli/doctor.go`): `gravity doctor` needs a token, not a
  repository. It calls `GET /whoami` and `GET /api/llm/v1/config` and prints
  the connected providers, the default model and the active spend caps (per
  run, per month, per feature, with the month's spend). The caps are the
  optional `spend` field of the config response (`api.Spend`: `monthStart`,
  `resetsAt`, `org` and `features`, each line `feature`, `spentUsd`,
  `maxUsdPerRun`, `maxUsdPerMonth`); a server that does not send it gets one
  line saying so and `spend: null` in `--json`, never invented numbers.
  `hasKey: false` ends doctor with the `no_provider_key` error (exit `3`) after
  printing everything else, with the data in the failure envelope.
- **Token-security boundary** (`internal/auth`): a token comes only from
  `--token`, `GRAVITY_REPO_TOKEN`, `GRAVITY_TOKEN` or a profile in `~/.config/gravity/profiles.yaml`
  (mode `0600`). A `token:` anywhere in `.gravity.yaml` is a manifest error.
  The v0.x `config.yaml` is ignored (1.1 removed its one-time import).
- **Precedence**: token `--token` > `GRAVITY_REPO_TOKEN` > `GRAVITY_TOKEN` >
  profile (`--profile` > `GRAVITY_PROFILE` > current). `auth.EnvToken` trims
  values and skips unexpanded references; when only references are set, CI
  fails with `token_unresolved` and a local run falls back to the profile with
  a warning. API URL `--api-url` > `GRAVITY_API_URL` >
  manifest `apiUrl` > profile `apiUrl` > default. `auth.Resolve` refuses a
  profile token whose issuing host differs from the resolved API URL
  (`HostMismatchError`), so a cloned repository's `apiUrl` never receives a
  stored token.
- **Path safety**: any caller-supplied path that hits the filesystem or git goes
  through `internal/pathsafe` (rejects absolute paths and `..` escapes). Don't
  re-implement the check inline.
- **One file per cobra command** in `internal/cli` (`newXxxCmd`, registered in
  `root.go`).
- **Dependencies**: stdlib-first. The HTTP clients (platform, LLM gateway,
  GitHub, GitLab, Bitbucket and Azure comment APIs) and the Messages protocol
  are hand-rolled on `net/http`; no provider SDK is worth its tree for four
  endpoints each. Every direct dependency has one job:
  - `spf13/cobra`: the command tree, flags and help.
  - `pb33f/libopenapi`: OpenAPI 3.x/Swagger parsing and the deterministic
    OpenAPI diff of the ChangeSet.
  - `yuin/goldmark`: Markdown parsing for the verbatim converter (GFM,
    footnotes, definition lists).
  - `go.yaml.in/yaml/v3`: the manifest, CI files and the action under test.
  - `santhosh-tekuri/jsonschema/v6`: validating the manifest against the
    embedded schema, as the spec requires.
  - `golang.org/x/text`: NFKD for `docs.Slug`, which transliterates exactly
    like the platform's `slugText` (already in the module graph).
  - `charmbracelet/huh`: the prompts of `setup`, `run` and `approve`, with an
    accessible line mode that also drives the scripted tests.
  - `charmbracelet/bubbletea` + `charmbracelet/bubbles`: the live per-step
    progress of `login`, `run`, `check` and the lease countdown (bubbles only for
    its spinner).
  - `charmbracelet/lipgloss` + `muesli/termenv`: cards and bordered tables
    (`lipgloss/table`); termenv to force an ASCII profile with `--no-color`.
    Trees are drawn by `ui.Tree` itself so the ASCII fallback stays exact.

  The terminal libraries are used only on a terminal; `--json`, `CI=true` and
  non-terminals never start them. They stay on the v1 lines already in the
  module cache (huh v1.0.0, bubbletea v1.3.10, lipgloss v1.1.0), and
  `charmbracelet/x/cellbuf` is pinned to `v0.0.15` because the version huh's
  stack selects is incompatible with the newer `x/ansi` golangci-lint pulls
  in. `golangci-lint` itself is a go.mod `tool`, not a build dependency. A new
  dependency needs the same one-line justification here, in the same commit.
- **Testing**: stdlib `testing` + `httptest` mocks, table-driven where it fits.
  No live-server integration tests.
- **Capabilities, and 404 only for 1.1 endpoints**: server features come from
  `/whoami` and `plan.capabilities` (connect's `serverFeatures` is decoded, not
  consulted). CLI 1.x refuses a server without `pipelines`. The guided-runs
  endpoints (`repos/self/validate`, `repos/self/approvals`, `repos/self/runs`,
  `runs/{id}/cancel`, `structure`, `structure/apply`) are new: a `404` with an
  empty or `not_found` code there is `api.IsUnsupported` and the command
  degrades (see docs/platform-authoring-api.md). Every other `404` is an error
  (`repo_not_connected` hints `gravity setup`). A write run whose
  `manifestHash` an older server refuses (`api.RejectsWriteManifest`) is
  retried once without it.
- **Retries** (`internal/api`): `429` and `5xx` get up to three attempts with
  exponential backoff from 1 s, honoring `Retry-After`; network errors are
  retried for GET and model calls only. Calls have a 120 s deadline; model
  calls get 15 min per attempt and retry `429`, `5xx` and network errors until
  30 min in total (`LLMTimeout`, `LLMRetryCap`). `lease_lost` and
  `run_not_running` stop a run without a finish call (`api.StopsRun`);
  `budget_exceeded`, `no_provider_key` and `ai_disabled` halt it, then finish it
  as failed (`api.HaltsRun`; `budget_exceeded` ends with exit `5`, `ai_disabled`
  and `no_provider_key` with `3`).
- **Output** (`internal/ui`): `--json` writes exactly one envelope on stdout and
  all human output on stderr. With `CI=true` or without a terminal, output is
  plain ASCII and nothing prompts. There is no global `--ci` flag in 1.x
  (`ci setup --provider <provider>` picks the CI file to write). Prompts go through
  `ui.Prompter` (huh; `ACCESSIBLE=1` or `TERM=dumb` selects its line mode);
  long work goes through `ui.Progress`, which on a terminal redirects the
  printer's output above its live view until `Stop`; summaries go through
  `Printer.Card`, sections through `Printer.Section`, trees through
  `Printer.Tree` and tables with headers through `Printer.Grid` (bordered on a
  terminal, tabwriter columns elsewhere). Renderers are plain functions of a
  `*ui.Printer` and their data (`renderShow`, `renderIssues`, `renderPlanView`,
  `renderRunResult`, ...) so golden tests cover both modes
  (`internal/cli/testdata/golden/*.txt`, `go test ./internal/cli -update`).
- **Setup** (`internal/cli/setup.go`): product, site, structure draft,
  passes, write, then validate + show and offers (structure apply, dry run, CI).
  Re-running keeps what the manifest declares (`config.SetKey`,
  `config.UpsertPass` edit the YAML in place). Without a terminal it needs
  `--yes`; `--json` alone prints the proposal and writes nothing. `ci setup`
  (`internal/cli/ci.go`) mints the repository token and prints it only on
  stderr, only when it was not installed; secret installers get it on stdin.
- **Runs outside CI** (`internal/cli/run.go`, `runview.go`): preflight (fetch,
  behind/diverged/dirty refusals), the local model and server validation
  (`modelFor`), the plan view through `engine.Env.Confirm`, lease waits through
  `Env.OnLease`, then the result report. Dry runs are recorded with
  `engine.NewRecording`/`SaveRecording` and sent with `engine.Replay`. CI runs
  keep the 1.0 output (`printRun`) and never prompt. `--model` reaches the
  plan query, `POST /runs` and every bundle request (`Options.Model`); the
  hidden `--max-output` only the bundle request (`Options.MaxOutput`);
  `--debug` sets `Options.Debug`. A pass that will run and call a model whose
  plan `model.unavailable` is set stops the run before the plan view
  (`engine.ModelUnavailableError`, `model_unavailable`). The plan view
  (`renderPlanView`) and `show` print one model line per AI pass;
  `not_recommended` and fallbacks are warnings.
- **Manifest** (`internal/config`): YAML is decoded to a generic tree, checked
  for tokens, validated by friendly Go rules and the embedded JSON
  Schema (byte-identical to the spec's, pinned by sha256 in
  `manifest_test.go`), then decoded strictly into the typed `Manifest`. Add a
  key in the spec's schema first, then the typed field. The manifest hash is
  sha256 of its RFC 8785 canonical JSON.

## Recipes

- **Add a command**: new `internal/cli/<name>.go` with `newXxxCmd(a *app) *cobra.Command`;
  register it in `internal/cli/root.go`; print through `a.ui`, return data with
  `a.ui.Result(data)` for `--json`, and failures as `*ExitError`. Test it with
  the fake platform in `internal/cli/harness_test.go`.
- **Change setup or a prompt**: script it with the harness's accessible
  prompter (`h.terminal = true`, `h.stdin` holds one answer per line, `0`
  confirms a multi-select) and assert the prompt titles in `h.prompts`; fake
  `gh`/`glab` go on `PATH` with `h.secrets = cisetup.ExecRunner`. CI templates
  are golden files (`go test ./internal/cisetup -update`).
- **Change a renderer**: update the golden files with
  `go test ./internal/cli -update` (plain and terminal variants) and
  `internal/ui/render_test.go`; review the diff.
- **Change the agent skill**: edit `plugin/skills/gravity/`; `plugin_test.go`
  and `TestAgentInstallWritesThePluginSkill` keep the embedded copy and the
  installed files identical to it.
- **Add an API endpoint**: typed request/response next to its siblings in
  `internal/api` and a thin method on `Client`; add an `httptest` case to
  `endpoints_test.go` built from the spec's JSON example.
- **Change range or ChangeSet logic**: cover it with a scripted repository in
  `internal/changeset` (`newScripted`), never a fixture checkout.
- **Add or change a pass kind**: implement `passes.Pass` in
  `internal/passes/<kind>.go`, register it in `passes.For`, write only through
  the `Sink`, and test it with the in-process fakes of
  `internal/passes/fake_test.go` on a scripted repository. Engine behaviour
  (lease, heartbeat, finish, exit codes) is tested against the httptest
  platform in `internal/run/platform_test.go`.
- **Change the Markdown converter**: update `internal/verbatim` and regenerate
  the golden with `go test ./internal/verbatim -update`; review the diff.
- **Change a CI template**: edit it in `internal/cisetup`, then
  `go test ./internal/cisetup -update` rewrites the cisetup goldens and the
  published copies under `ci/`; `internal/distribution` checks that every
  template installs major `1`, runs `gravity run` and never uses
  `pull_request_target`.
- **Add a CI provider's comments or annotations**: a `report.Commenter`
  (`Upsert` by `report.Marker`, editing only its own comment) tested against an
  `httptest` API in `internal/report/providers_test.go`, then wire its token in
  `internal/cli/publish.go` (`commentTarget`).
- **Change ownership rules**: `passes.Ownership` (`Settle` for claim verdicts,
  `Others`, `Role`) is the one place that reads contributors; guides' unit
  reach is `internal/passes/reach.go`; expected handoffs and the `documents`
  role are `internal/run/handoffs.go`. Cover rule changes in the table test of
  `internal/passes/ownership_test.go`.
- **Change the eval fixture**: edit `testdata/eval/make-fixture.sh` and
  `eval.FixtureEndpoints` together; `TestMakeFixtureMatchesTheScorer`
  generates the fixture and compares its OpenAPI operations with the list.
  The scorer reuses the page checks through `agent.CheckBlocks`.
- **Change the installer or the action**: `internal/distribution` runs
  `install.sh` against a fake `curl` and runs the action's `gravity` step with a
  fake binary; keep both green.

## Known limitations / deliberate decisions

- **`ci setup` writes CI files only when they do not exist**: an existing workflow,
  `bitbucket-pipelines.yml` or a `.gitlab-ci.yml` with its own `include:` list
  is kept and a snippet is printed instead. Jenkins and CircleCI always get a
  snippet.
- **The CLI owns no instructions.** Every system prompt and tool description
  comes from the run pass's `gravity.instructions/1` bundle
  (`GET /api/llm/v1/instructions`, fetched once per run pass). Calls send `context { runId, runPassId,
  purpose, instructionsVersion, phase }`. The loop's caps come from the
  bundle's `harness`, and there is no CLI token budget.
- **Writes only through a `passes.Sink`**: `PlatformSink` in write runs,
  `Recorder` in dry runs (PRs, `--dry-run`), which records the would-be
  requests into the pass report; a recorded dry run replays them.
- **Drafts are per run** (`passes.Drafts`): `PlatformSink` sends the
  `draftId` the server returned for a page on later writes, `passes.DraftReads`
  adds it to that page's draft reads, and a refused draft is retried without
  it. Nothing sends a `draftId` the server did not return first.
- **Unit keys are filtered client-side** (`passes.Units`: plan inventory plus
  what this run ingested) before `/changes`, so a write never fails on a key
  the product does not know yet.
- **Pull request comments need the provider's token** (`GITHUB_TOKEN`,
  `GITLAB_TOKEN`, `BITBUCKET_ACCESS_TOKEN`, `SYSTEM_ACCESSTOKEN`); without it
  the report goes to `gravity-report.md`. Jenkins and CircleCI only get the
  file. A comment is created only once a pull request has had impact; after
  that it is updated, down to "No documentation impact".
- **List phases accumulate** (`agent.PlanList`, `ReleaseNotes`, `AtomList`,
  `Review`, `UnitList`): `add_*` tools keep valid items and refuse the others
  one by one, a `finish_*` terminal ends the task, and a forced finish is
  partial. Kickoffs are tagged data; Go owns no instruction text.
- **Bundles are fetched at launch**: `run` fetches every model pass's bundle
  right after the run starts and before ingest, and fails the run on any
  error; `api.HaltsRun` errors halt the run (`run.ErrHalted`). Pass results,
  pass reports and recordings carry `generation`; recordings also keep
  `usage` (turns, input and output tokens), and `--send` forwards
  `generation`.
- **`show` renders models from the plan**, not from the platform's
  `passes.render`: that procedure is tRPC only and needs a run pass, and the
  CLI talks REST.
- **Pages are written through a draft** (`agent.Draft`): write phases seed it
  from the page, edit it with the draft tools and map the diff to one change
  at `submit_page`, which refuses error findings of the deterministic checks.
  Locks (human, non-authored types, `api`/`verbatim` bindings, person-edited
  hybrid blocks, unbound blocks under unit reach) live in `lockReason`.
- **Unit reach is update-only and block-bound**: guides change a page outside
  their target only through existing blocks bound to a touched unit this
  repository declares or implements; the server re-checks reach and a refusal
  is a warning, not a failure.
- **Handoffs in pull requests are predictions** from API units added or removed
  in the ChangeSet; write runs report what the platform detected on ingest.
- **The dogfood `.github/workflows/docs.yml` builds the CLI from source**
  (`version: source`, stamped with `git describe`) so pull requests exercise
  their own code; it reads `GRAVITY_REPO_TOKEN`, else `GRAVITY_TOKEN`.
- **`read_file` reads at the end of the range under review** (`--to`, else
  `HEAD`), not the working tree, so the agent stays deterministic in CI.
- **`gravity run` never reads the working tree.** Writes cite commits and
  watermarks advance to commits, so a run covers committed history only;
  outside CI it refuses uncommitted tracked files (`--allow-dirty` for dry
  runs). `show` and `validate` read the working tree.
- **Manual runs and `--pass`.** Trigger matching is the server's
  (`evaluateSkip`): a write-mode manual run runs passes triggered on `manual`,
  `push` or `schedule`, and a pass named in the plan's `pass=` runs whatever
  its triggers (`POST /runs` recovers the selection from the `not_selected`
  skips the CLI sends). `plan.TriggerMatches` mirrors the rule for local
  overlays. The CLI fails a manual run whose named pass the plan still skips
  for `disabled`, `trigger_mismatch` or `branch_mismatch` (`pass_not_applicable`,
  older servers) instead of writing nothing; an unknown `--pass` is
  `pass_unknown`.
- **Check drift has a baseline.** Drift compares api blocks with the range's
  base and head: a change a push-triggered reference pass will apply is a note,
  drift that predates the range is a warning, and only a change nothing will
  follow is an error.
- **`ci setup` and the shared workflow.** `ci setup` stores the repository
  token as `GRAVITY_REPO_TOKEN` and never touches `GRAVITY_TOKEN`. A caller of
  the shared `gravity-docs.yml` is 1.x-ready (`cisetup.SharedWorkflowCaller`),
  so it is kept instead of writing `gravity.yml`.
- **Structure pages with `source:` are never created by `structure apply`**;
  the verbatim import creates them, so an apply can never leave a stub that
  makes the import fail with `slug_taken`.
- **The manifest schema gained `structure:` and verbatim `allowEmpty`.** The
  platform's `docs/pipelines/gravity.schema.json` must carry the same bytes
  (`pinnedSchemaSHA256`).
- **Slugs transliterate; identifiers do not.** `docs.Slug` matches the
  platform's `slugText` (`internal/docs/testdata/slug.json` mirrors its
  vectors) for page, collection and space slugs and heading anchors.
  `docs.LegacySlug` (CLI 1.1 and earlier, accents dropped) keeps block keys
  stable, and pages created under it are found by it: the reference pass
  falls back to the legacy slug, and the verbatim pass keeps the live slug of
  the pages it manages and a collection that exists only under its legacy
  slug (`Mapping.Settle`). `normalize.ProductSlug` is a contract with the
  platform's `productSlug` and still drops accents.
- **No live integration tests**: server interactions use `httptest` mocks.
- **`gosec` is intentionally not enabled yet**; the git `exec.Command` and
  computed-path reads are sandboxed.

## Pointers

- [README.md](README.md): install, commands, flags, exit codes.
- The platform's `docs/pipelines/spec.md`: the REST contract, manifest schema
  and CLI milestones.
- [ci/](ci/): the GitHub action and the CI templates, with
  [ci/README.md](ci/README.md) for consumers.
