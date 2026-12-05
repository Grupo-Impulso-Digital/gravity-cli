# Changelog

## v1.5.0 — Unreleased

### Added

- Multiple drafts (Gravity E21): a run keeps the `draftId` the server returns
  for each page it writes and sends it on the run's later writes and draft
  reads of that page (`draftId` on `POST /api/v1/runs/{runId}/changes`,
  `GET /api/v1/content/pages/{id}?state=draft&draftId=`). A draft the server
  refuses (`draft_not_found`, `draft_not_open`, `draft_page_mismatch`,
  `draft_not_participant`) is dropped and the request is retried without it.
  The result lists each page's draft (`draft <id>` in the run output,
  `pages[].draftId` and `drafts` in `--json`); a failed `gravity run --send`
  keeps the drafts in its recording so the retry writes into them. A server
  that returns no `draftId` sees the same requests as before.
- `gravity ci setup` prints when the repository token it minted expires, in the
  summary next to the secret it installed or printed (`Expires: 2027-10-25`
  with a reminder to run it again before then, or `Expires: never`). The server
  now gives a repository token a 365-day lifetime by default, and the CLI keeps
  sending `expiresInDays: null` to ask for that default. `--json` carries the
  date as `data.token.expiresAt`.
- `gravity run` and `gravity check` warn when their token has fewer than 14 days
  left (`token_expiring`), from the `whoami` answer every run already fetches,
  so there is no extra request. In a GitHub Actions job the warning is a
  `::warning title=Gravity token expiring::` annotation; on other CI providers
  and locally it is a plain warning, and `--json` lists it under `warnings`.

### Changed

- Page content reaches readers only through a draft and a change request: a
  real run says so instead of implying its pages are live. Each page keeps the
  change request the server returned with its draft (`change request <id>` in
  the run output, `pages[].proposalId` and `pages[].reviewUrl` next to
  `pages[].draftId` in `--json`, `proposalId` and `reviewUrl` in `drafts`), and
  the result card adds that an accepted change shows in the editor as
  Unpublished until a release publishes it. The doc-impact comment says
  `1 page proposed` instead of `1 page changed` and links "Review the change
  request in Gravity". A server that returns no `proposalId` gets the same
  output without it.
- The `token_expired` hint and the `token_expiring` warning of `gravity status`
  follow the kind of token, read from its prefix. A repository token is told to
  run `gravity ci setup`, or to mint one under CLI & tokens › Repo tokens in the
  app, and then to update the CI secret `GRAVITY_REPO_TOKEN`; a user token keeps
  `gravity login`; an organization token is sent to CLI & tokens. A server
  message that already says what to do (its `token_expired` text is now specific
  to the kind of token) is shown as it is, without the hint repeated after it.
  A rejected repository token in a profile no longer gets the advice to run
  `gravity login`.
- `gravity logout` and the missing-token error of a CI job name the app's
  CLI & tokens screen (`/app/cli`) instead of the old Settings › CLI & machines
  (`/app/settings/tokens`).

## v1.4.0 — 2026-10-25

### Added

- `gravity doctor` reports whether AI is ready for the organization: the
  connected providers, the default model and the active spend caps (this run,
  the month and each feature, with the month's spend and the reset date). It
  reads `GET /api/llm/v1/config`, needs a token but not a repository, and shows
  the caps only when the server sends them (the optional `spend` object); an
  older server gets a note instead of numbers, and `--json` carries
  `data.spend: null`. With no provider connected it prints the rest, then ends
  with the `no_provider_key` error and exit `3`.
- A `402 no_provider_key` (the organization has neither Origin nor a provider
  key) is a typed `api.NoProviderKeyError` with a message that says what to do:
  "No AI provider is connected for this organization. An organization admin can
  connect Origin or add a provider key in Gravity › Settings › AI." The run
  still halts and is finished as failed; `--json` carries
  `error.code: no_provider_key` and `exitCode: 3`.

### Changed

- A missing AI provider exits `3`, the code of the other refusals an
  organization admin has to lift (`module_disabled`, `seat_limit`,
  `ai_disabled`), instead of the generic `2`; it ranks with them above a
  rejected token (`4`) and a spend cap (`5`). The CI templates and the GitHub
  action pass it through unchanged.

## v1.3.0 — 2026-10-25

### Added

- A spend cap refusal (`402 budget_exceeded`) is a typed
  `api.BudgetExceededError` and exits `5`, which CI can tell apart from an
  operational error (`2`). The run still halts and is finished as failed. The
  message says which cap was reached (this run, the month or a feature), the
  limit and the spend, and when it resets, whichever the server sends, and
  tells you to ask an organization admin to raise the cap in Gravity › AI usage.
  `--json` carries `error.code: budget_exceeded`, `exitCode: 5` and
  `error.details` (`scope`, `feature`, `limitUsd`, `spentUsd`, `resetsAt`).
  Precedence: a licence refusal (`3`) and a rejected token (`4`) still win over
  a spend cap anywhere in the error chain; the spend cap wins over the
  command's own code. The GitHub action's `exit-code` output and the CI
  templates pass `5` through unchanged. The server's CLI 1.2 body
  (`details.scope`, `feature`, `limitUsd`, `spentUsd`, `resetsAt`, with
  `runId` and `runKind` ignored) and the list form older callers get are both
  read.
- A `403 ai_disabled` (AI turned off for the organization) is a typed
  `api.AIDisabledError` that exits `3`, with the licence refusals: "AI is
  turned off for this organization. An organization admin can turn it on in
  Gravity › AI usage." The run halts, no new pass starts, and it is finished
  as failed; `--json` carries `ai_disabled`.
- A `429 concurrency_limited` is retried after its `Retry-After` like any rate
  limit.

## v1.2.0 — 2026-10-24

### Added

- `gravity run --model <id>` runs the AI passes on that model instead of the
  one configured in Gravity: it is sent on the plan, the run start and every
  instructions bundle request.
- The plan view names each AI pass that runs with its model, quality label
  and output language (`<pass> model: <label> · <quality> · <language>
  (<code>)`), warns about a fallback model (`model_fallback`) and a model
  rated `not_recommended` (`model_not_recommended`; `--yes` still proceeds;
  in CI the warning is printed at launch), and stops the run before the
  confirm, with `model_unavailable` and exit `2`, when a model cannot run
  (not enabled, no provider key, model catalog unreachable).
- `gravity show` prints the model, quality label and output language of each
  AI pass from the plan; `gravity show --model <id>` previews another model.
- `gravity run --debug` keeps each pass's instructions bundle
  (`.gravity/runs/<runId>/<runPassId>.instructions.json`) and page drafts
  (`.gravity/runs/<runId>/<runPassId>/`).
- Model quality eval kit (`docs/model-eval.md`): `testdata/eval/make-fixture.sh`
  generates the Topics API fixture (17 endpoints, 3 internal, English and
  French commits), `testdata/eval/setup.sh` seeds a Gravity server for it,
  and `make eval MODEL=<id> [MAX_OUTPUT=<n>]` runs a dry run on it and scores
  the recording (check pass rate, public endpoint coverage n/14, words per
  endpoint section, internal leaks, turns, tokens, duration) into JSON and
  Markdown under `testdata/eval/results/`.
- A hidden `gravity run --max-output <n>` lowers the model's output limit for
  model evaluation (sent as the bundle's `maxOutput`).
- Recorded dry runs keep, per AI pass, `generation` (instructions version,
  model, provider) and `usage` (turns, input and output tokens);
  `gravity run --send` forwards `generation` in the pass reports and refuses
  `--model` and `--max-output`. `gravity run --json` carries
  `passes[].generation` and `plan.passes[].model`/`language`.
- A run whose AI passes need instructions from a server without the bundle
  endpoint fails with `server_too_old`; an unsupported tool contract fails
  with `tool_contract_unsupported`.
- API client for the harness v2 contract: the `gravity.instructions/1`
  bundle (`GET /api/llm/v1/instructions`, with `model` and `maxOutput`),
  checked for its schema and tool contract majors; an older server fails with
  "this Gravity server is too old for gravity 1.2 (no instructions bundle);
  upgrade the server or use gravity 1.1".
- Plans and run starts carry a requested `model`; plan passes report their
  resolved `model` (label, quality, limits, fallback, unavailable reason) and
  output `language`. Pass reports can carry `generation` (instructions
  version, model, provider).
- Model calls can send `system` as cached text blocks, cache breakpoints on
  message parts, `context.instructionsVersion` and `context.phase`, and read
  cache token usage and the `x-gravity-model`, `x-gravity-provider` and
  `x-gravity-fallback` headers.
- Error codes `model_unavailable` (with its reason), `model_conflict`,
  `bundle_required`, `context_too_large` and `provider_bad_request`, with
  hints; object-shaped error `details` are decoded. `budget_exceeded` and
  `no_provider_key` are run-halting (`api.HaltsRun`).
- The agent loop runs every phase from the run pass's instructions bundle:
  the phase's rendered system prompt as one cached block, the bundle's tool
  descriptions, its turn and tool-call caps (the terminal tool is forced for
  the last three turns), `max_tokens` sized from the model's output limit and
  context window, old tool results elided above 60% of the window, one retry
  after `413 context_too_large`, and handling of the `max_tokens`
  (`output_limit` after three in a row), `end_turn` (continue nudges, then
  `no_submit`) and `refusal` stop reasons.
- Pages are written incrementally in a draft workspace: the write phases
  (`guides.write`, `reach.write`, `reference.prose`) seed the draft from the
  page (human, non-authored, `api`/`verbatim`-bound, person-edited hybrid
  and, for unit reach, unbound blocks are locked), edit it with `draft_view`,
  `draft_append`, `draft_replace`, `draft_delete`, `check_page` and
  `raise_hint`, and end with `submit_page`, which maps the draft diff to one
  change (upserts chained with `after`, `"^"` for the top, removed keys, new
  keys `guide:<slug>:<n>` or `ref:<slug>:<n>`).
- Deterministic page checks on new and changed blocks: wrong output language,
  code or JSON in prose, markdown headings in text, planning voice, output
  markers and uncovered `mustCover` tokens are errors `submit_page` refuses;
  short new pages and duplicate adjacent blocks are warnings.
- `read_file`, `git_diff` and `read_page` page through long content with
  `offset` and `limit`; `read_page` also takes a `slug`.
- List phases build their result over many calls: `add_pages`/`finish_plan`
  (with `mustCover` and `why`, and `page budget reached (<n>)` past
  `maxPages`), `add_release_items`/`finish_release_notes` (grouped by section
  by the CLI), `add_atoms`/`finish_atoms` (`maxAtoms` across calls),
  `add_findings`/`finish_review` and `add_units`/`finish_units`. Invalid items
  are refused one by one and the valid ones kept.
- The bundle of every model pass is fetched right after the run starts and
  before ingest; any error finishes the run as failed before a pass starts.
  The CLI prints `model · quality · language · instructions <version8>` per
  pass, keeps the bundle under `--debug`
  (`.gravity/runs/<runId>/<runPassId>.instructions.json`) and sends
  `generation` in pass reports.
- `budget_exceeded` and `no_provider_key` halt the run: no other pass starts,
  passes in flight are canceled, and the run is finished as failed with the
  reason.

### Changed

- Releases come from a workflow run on a commit CI already passed, never from
  a merge. Release candidates (`vX.Y.Z-rc.N`) are GitHub pre-releases:
  `GRAVITY_VERSION=1`, `latest`, `ci/github@v1`, Homebrew and Scoop never
  install one; `GRAVITY_VERSION=v1.2.0-rc.1` (or the action's `version`) does.
- Release builds are reproducible: `gravity version` reports the commit date
  as the build date.
- The doc tools `recall_nucleus` and `product_inventory` are now `recall` and
  `inventory` (`gravity.tools/1`).
- The writer kickoff carries data only and no longer inlines the current page.
- Every kickoff (plan, changelog, nucleus, check, units map) is tagged data
  with no instructions; the guides plan's `reason` is now `why` and is added
  to the change request summary.
- Map-units ingests its units, as a complete list, only after an unforced
  `finish_units {complete: true}`; otherwise none is ingested.
- A failed reference prose page fails the pass (it was a warning).
- Reference prose for a page that is not readable yet (its create still
  pending) is skipped with a warning instead of sending an update without a
  page id.
- On a forced turn, or past the tool-call cap, refused work calls no longer
  block the terminal tool in the same reply, so a forced list-phase terminal
  keeps its partial result instead of ending with `cap_reached`.
- The eval scorer splits each section's words among the endpoints it names
  before choosing an endpoint's section, so an overview table no longer hides
  the per-endpoint sections.
- List blocks hold one item: an `items` array is no longer joined into one
  block, and the `task` variant becomes `bulleted`. Callout variants are
  `info`, `success`, `warning` and `danger`.
- Model calls get a 15 min deadline per attempt (other calls keep 120 s) and
  retry `429`, `5xx` and network errors, honoring `Retry-After`, for up to
  30 min in total instead of three attempts.

### Removed

- The `submit_page_changes` tool: pages are built through the draft tools.
- The one-shot terminals `submit_page_plan`, `submit_release_notes`,
  `submit_atoms`, `report_findings` and `submit_units`, the plan action
  `none` and the release notes `title`.
- The prompts baked into the binary and the hosted prompt resolver
  (`GET /api/llm/v1/prompts/{name}`): the instructions bundle is the only
  instruction source.
- The pass token budget (400k tokens per pass); the server's run and month
  budgets apply.

### Fixed

- Slugs keep accented letters as their ASCII base, exactly like Gravity's
  slugifier: the API reference page of the tag `État des actifs` is
  `etat-des-actifs`, no longer `tat-des-actifs`, and the same holds for
  verbatim pages, collections and heading anchors, guides collections and
  the docs spaces `setup` suggests. Pages created under the old slug are
  updated in place: the reference pass falls back to it, and the verbatim
  pass keeps the live slug of the pages it manages and an existing
  collection's old slug. Block keys keep the old form, so no existing block
  changes identity. Product slugs are unchanged.
- A dropped connection during a model call (`connection reset by peer`) is
  retried instead of failing the page.

## v1.1.0 — 2026-10-06

The guided CLI. `gravity` now walks a repository from sign-in to a reviewed
change request, says what it is about to do before it does it, and shows
what it did. Breaking: the 1.0 compatibility paths are gone (see Removed).

### Added

- `gravity setup`, the front door: signs you in, detects the repository
  (languages, monorepo packages, READMEs and docs folders, OpenAPI, changelog,
  CI), asks for the product and the site, drafts the docs structure, suggests
  passes, writes `.gravity.yaml`, validates it, shows it, then offers to apply
  the structure, to dry-run and to wire CI. Re-running is safe; `--yes` without
  a terminal; `--json` alone prints the proposal and writes nothing.
- `structure:` in `.gravity.yaml` (site, spaces, collections nested up to five
  levels, pages with an optional `source:`) and `gravity structure plan`
  (deterministic draft from the repository and the live site, YAML plus tree
  diff, `--write`, `--repo` for sibling repositories), `gravity structure
  apply [--dry-run]` (creates what is missing, never deletes, never creates a
  page a verbatim pass imports) and `gravity structure show`.
- `gravity show`: the manifest as a structure tree, a verbatim mapping table
  (source file to collection, slug and title, flagged empty, duplicate slug,
  package-name title, page exists, not in structure), a pass table (triggers,
  branches, audiences, requested and effective languages, AI, estimate) and the
  CI status.
- `gravity validate`: schema, local rules and the platform's checks
  (`POST /repos/self/validate`) grouped by pass with a fix for each issue, plus
  the languages each pass will really produce; exits `1` on errors.
- `gravity run` outside CI: fetches and refuses a branch behind or diverged
  from its upstream, or uncommitted tracked files (`--allow-dirty` for dry
  runs), with the git commands to fix it; validates first; shows the plan
  (passes that run and why the others do not, estimates, total cost) and asks
  before AI passes on a terminal unless `--yes`; announces a lease wait at once
  with the holder, its trigger, branch and age, and a countdown (also with
  `-q`); shows live progress; Ctrl-C finishes the run as cancelled and exits
  `130`.
- Dry runs are recorded in `.gravity/runs/<runId>.json` and rendered as a
  result report; on a terminal gravity asks whether to send them.
  `gravity run --send <runId|latest>` replays the recorded changes as a real
  run without recomputing, and refuses when HEAD or `.gravity.yaml` changed.
- Real runs from any branch use the local `.gravity.yaml` (the manifest
  snapshot is sent with the write run) and end with the change request link.
- `gravity review [runId|latest]`, `gravity runs [--watch]`,
  `gravity runs show <id>` (per-pass status, progress, lease, change request),
  `gravity runs cancel <id>`, `gravity approve [site/space]... [--all]`,
  `gravity org [list|use]`, `gravity ci setup` and `gravity ci check`.
- `gravity agent install [--tool claude|cursor|codex|agents-md] [--global]`
  and a Claude Code plugin marketplace in this repository (`plugin/`: the
  Gravity skill with its references, `/gravity:setup`, `/gravity:structure`,
  `/gravity:run`, `/gravity:review`, and the Gravity MCP server). The skill
  teaches the guided workflow and the guardrails.
- Terminal output: section headings, box-drawing trees, bordered tables and
  cards with colour and icons on a terminal; plain ASCII columns in CI or
  without a terminal; one `--json` envelope for every command.

### Changed

- A leading H1 equal to the page title is dropped wherever the title comes
  from; package-name titles (`@scope/polaris-admin`) become `Polaris Admin`
  and slugs never come from package names.
- A verbatim file with nothing but a title is skipped with a warning unless
  `options.allowEmpty: true`.
- `install.sh` and `install.ps1` pick the newest release that has an archive
  for the platform, falling back to the previous one.
- Against a server without the 1.1 endpoints, validation is local only (with a
  warning), `approve` links to the app, `runs` reads `status`, and a refused
  manifest snapshot falls back to the stored passes.

### Removed

- `gravity init` (use `gravity setup` and `gravity ci setup`), `gravity
  passes` (use `gravity show`) and `gravity preview` (use
  `gravity run --dry-run`).
- v1 manifest conversion: a manifest without `version: 2` is now a schema
  error.
- The hidden stubs of the commands 1.0 removed, the import of the v0.x
  `config.yaml` token, and the 0.x pipeline detection of the CI setup.

## v1.0.4 — 2026-10-04

### Changed

- Target approvals are grants per site/space and stay out of the way: one
  grant covers every pass of the repository targeting that space, and the plan,
  `show`, `validate` and the run view only mention approval when a pass needs
  one (verbatim imports or auto-accepting passes that skip review, nucleus
  passes, or a space that is not public). `gravity approve` lists the waiting
  spaces with the reason in plain words ("Allow polaris-repo to write to
  polaris/developers — verbatim imports go live without review") and grants
  `site/space` arguments; a pass name still grants that pass's space.
  `gravity setup` asks one yes/no per grant the server did not already make
  for you. Needs a platform with grants (`GET /repos/self/approvals` returning
  `pending[].target`).

### Fixed

- The guides pass no longer warns that a page "already has an open change"
  when the only pending change on it comes from this repository and pass,
  which the platform supersedes. It reads the open change request's
  `pending` list (repository, pass, run): another repository or pass is named
  in the warning, this pass's own earlier change gets a quiet "replaces the
  pending change" note, and an empty list says nothing. Against servers
  without the list, the previous behaviour stays.
- A page the guides pass creates gets a collection path of slugs: segments
  the AI planned are slugified, and a plan that repeats the target collection
  no longer nests it twice (`guides/guides`).

## v1.0.3 — 2026-10-03

### Changed

- The GitHub action takes the repository token as `repo-token` and a user or
  organization token as `token`, and exports them as `GRAVITY_REPO_TOKEN` and
  `GRAVITY_TOKEN`; the template passes `secrets.GRAVITY_REPO_TOKEN` and
  `secrets.GRAVITY_TOKEN` separately, so `whoami` and `status` name the
  secret that was used. Both inputs are optional.
- When every token variable holds an unexpanded reference, a local run falls
  back to the profile with a warning; CI still fails with `token_unresolved`.
- The GitLab template also runs on `web` and `api` pipelines of any branch.
- This repository's `cli-guides` pass targets the `guides` collection of the
  CLI space, for task-oriented guides beside the curated reference pages it
  used to edit. It stays disabled until that collection exists and the target
  is approved in the app.

### Fixed

- `gravity status` names the token actually used: an environment variable
  that won over a stored profile is no longer reported as the profile.
- `gravity preview` in a Dependabot job is skipped with
  `dependabot_no_token` and exit `0`, like `run` and `check`.
- `gravity logout` trims token variables and skips unexpanded references, like
  every other command.
- The `--token` help, the `token_host_mismatch` error and the manifest
  `token:` error name `GRAVITY_REPO_TOKEN` and `GRAVITY_TOKEN` in resolution
  order.
- The "no pass documents it" and drift details describe the rule the check
  applies (a reference pass that runs on push, or on this branch).
- A pending change from an earlier run of the same pass and repository is
  reported as replaced (the platform supersedes it), not as competing.
- `.markdown` files count as documentation, not code, in claim review.
- ci/README describes manual starts per provider and how each template passes
  the token, as the templates do.
- `gravity status` flags gravity CI files written by 1.0.0 to 1.0.2 that pass
  only `GRAVITY_TOKEN` (or both secrets through one input), with the lines to
  change; re-running `gravity init` rewrites such a file when it is unedited.
  See "Upgrading CI files from 1.0.0-1.0.2" in the README.

## v1.0.2 — 2026-10-03

### Changed

- Repository tokens live in `GRAVITY_REPO_TOKEN`. The CLI reads `--token`,
  then `GRAVITY_REPO_TOKEN`, then `GRAVITY_TOKEN` (user and organization
  tokens, and the gravity 0.x name), then the profile; a variable that holds
  an unexpanded reference is skipped. `whoami` and `status` name the variable.
- `gravity init` stores the minted token as `GRAVITY_REPO_TOKEN` and never
  touches `GRAVITY_TOKEN`, so a gravity 0.x pipeline keeps working until it is
  removed; init only names such pipelines. `--replace-secret` is now a hidden
  no-op that warns.
- The CI templates pass `GRAVITY_REPO_TOKEN` with the `GRAVITY_TOKEN`
  fallback (GitHub `secrets.GRAVITY_REPO_TOKEN || secrets.GRAVITY_TOKEN`, both
  variables on Azure, credential `gravity-repo-token` on Jenkins); the action
  documents the same expression.
- The Bitbucket template adds a `gravity-manual` custom pipeline, and the
  CircleCI snippet passes `pipeline.trigger_source`.

### Fixed

- The manual-run summary names the passes that were eligible, which wrote,
  which ran without changes, which were skipped and why, and which failed,
  instead of calling every eligible pass "ran".
- `gravity run --pass <check pass>` no longer reports operations as
  undocumented when an unselected reference pass documents them: coverage and
  drift count every enabled pass that would document the unit.
- GitHub runs started by Dependabot (no Actions secrets) are skipped with a
  notice and exit `0`, like fork pull requests, instead of exiting `4`.
- Manual starts are detected on Jenkins (`BUILD_CAUSE`/`ROOT_BUILD_CAUSE`
  user and timer causes, `BUILD_USER_ID`) and CircleCI
  (`CIRCLE_PIPELINE_TRIGGER_SOURCE` `api` or `scheduled_pipeline`);
  `GRAVITY_TRIGGER=manual` remains the override everywhere.
- A workflow calling the shared `gravity-docs.yml` is no longer treated as a
  0.x pipeline: init keeps it instead of adding `gravity.yml`.
- A `401` inside a pass stops the run without its finish call and exits `4`,
  like every other credential failure.
- A rejected token adds "run `gravity login` to sign in again" locally with a
  profile token, and names the variable when the token came from one.
- The pull request comment's "N notes." line no longer renders as a table
  row when there are no findings.
- Claim review takes locked verbatim pages whose file the range changes
  first, and reviews them even when only Markdown changed.
- A check pass's `annotate: false` keeps its findings out of the CI
  annotations.
- An unstamped build reports `dev+<commit>` instead of `dev`, the action's
  source build stamps `git describe`, and `status` shows this CLI's version
  next to the last one the platform saw.

## v1.0.1 — 2026-10-03

Hardening of 1.0 after a documentation audit and the first production runs.

### Fixed

- A local `gravity run` (and a GitHub `workflow_dispatch`) no longer ends
  silently with nothing written. With the matching platform release a manual
  run runs the passes triggered on `manual`, `push` or `schedule`, and
  `gravity run --pass <name>` runs that pass whatever its triggers; the CLI
  names the passes a manual run left out, and fails with `pass_not_applicable`
  and a hint when an older server still refuses a named pass. An unknown
  `--pass` fails with `pass_unknown` instead of skipping everything.
- `gravity run` warns about uncommitted changes: a run reads committed history
  only (`gravity preview` reads the working tree), and its help now says so.
- `gravity check` no longer fails every pull request that changes a documented
  API operation. Drift compares api blocks with the pull request's base and
  head: a change that a push-triggered reference pass will apply on merge is a
  note, drift that predates the pull request is a warning, and only a change
  nothing will follow fails (`drift` stays in the default `failOn`).
- The built-in check now covers coverage, as documented: new operations that no
  pass will document are reported (warnings, or failures with
  `--fail-on coverage`), with the share of documented units as a note. Help,
  README and this changelog say exactly what the built-in check covers.
- Missing credentials are an error, not a pass: an empty `GRAVITY_TOKEN` in CI,
  a signed-out local `gravity check`, a literal `$(GRAVITY_TOKEN)` (an undefined
  Azure variable) or another unexpanded reference, and a token the server
  rejects (`401`) exit `4` (`token_missing`, `token_unresolved`,
  `unauthorized`). Only a fork pull request, detected per provider, skips with
  exit `0` and a notice.
- `code.include` is honoured: passes without `scope.paths` react to changes
  under it (plus `code.openapi`), and symbols are read only there.
- The survey depth set on the repository in the app
  (`capabilities.limits.surveyMaxCommits` in the plan) is used for passes
  without a watermark, unless a pass sets `surveyCommits`.
- `gravity logout` names the right screen for repository and organization
  tokens: Settings › CLI & machines, with its link; app links derived from the
  API host now also work for hosts like `api.gravity.<domain>`.
- `gravity passes --trigger manual` shows what a manual write run does, instead
  of the preview rule that applies every pass.
- `gravity passes edit` links the manifest on the repository's own host
  (GitHub, GitLab, Bitbucket, Azure DevOps, including Azure SSH remotes) and
  prints the file and branch for other hosts instead of a GitHub-style link.
- `gravity init` no longer replaces a `GRAVITY_TOKEN` that a gravity 0.x
  pipeline still uses (0.x refuses repository tokens): it detects 0.x CI files
  and v1 manifests, keeps the secret and prints the new token to set when the
  migration is merged. `--replace-secret` replaces it anyway; without a terminal
  init mints nothing it could not show.
- AI-authored list blocks with a variant the platform does not know
  (`unordered`, `ordered`, ...) are normalized to `bulleted`, `numbered` or
  `task`, and heading levels are clamped, so guides pages are no longer refused
  with `Invalid content for list block`. The tool schema names the variants.
- Nucleus atoms with an unknown kind are written as `other` instead of being
  refused.
- Cross-repository hints that no repository can receive are dropped with a
  warning instead of failing the whole batch (`has no recipient repository`);
  `forRepos` is limited to the product's repositories, and a refused batch is
  retried hint by hint.
- `gravity check` reviews a locked verbatim page whose file the pull request
  changes against the file as it will be imported, not the stale page, so a
  pull request that fixes a contradiction no longer fails on it.
- The unit mapper retires units whose surface the repository no longer
  provides (commands kept only to print a removal notice are not units).
- `docs/platform-authoring-api.md` describes the 1.x client instead of 0.x.
- The v0.3.0 entry below said the action's `version` input defaulted to
  `latest`; it defaults to `0`.

### Changed

- New exit code `4` for missing, unresolved or rejected credentials; the
  action's `exit-code` output documents it.

## v1.0.0 — 2026-10-02

Clean break: the v0.x command set and the v1 manifest are removed, and every CI
provider runs one step, `gravity run`. This entry covers milestones C1 (CLI
core), C2 (passes), C3 (setup UX) and C4 (multi-repository intelligence and
CI). It is published only after the major-pinned v0.3.x release, so v0.3
pipelines never pick it up by accident.

### Upgrading from 0.x

- Pipelines on `ci/github@v0`, `GRAVITY_VERSION=0` or the 0.x templates keep
  installing the newest 0.x release.
- Run `gravity init` in the repository: it converts `.gravity.yaml` to version
  2 once (the original is kept as `.gravity.v1.yaml.bak`), registers the
  passes, mints a repository token with the right scopes, writes the
  single-step CI file and installs the secret.
- Prefer the repository token (`gr_repo_…`) that init mints over a v0.x
  organization key in CI: it carries only the scopes its passes need.

### Added

- Multi-repository ownership (C4). Units are product-wide and any pass whose
  change touches a unit may update the blocks bound to it, whichever repository
  wrote them last: guides now reach pages outside their target through units
  the repository declares or implements (updates of bound blocks only). Every
  authored block carries provenance (commits and source refs), and repositories
  that only document a unit are recorded with the `documents` role.
- Claim verdicts are settled against the product inventory, block writers and
  Nucleus: `true-elsewhere` (with the owning repository as evidence),
  `unverifiable` (a soft note), `contradicted-here` (a finding); a
  contradiction about behaviour another repository implements becomes a
  cross-repository hint for that repository.
- Handoffs: pull requests predict them from the API units the change adds or
  removes; write runs report what the platform detected on ingest. Competing
  changes (another run's open proposal on the same blocks) are listed in the
  run output, the step summary and the pull request comment.
- `gravity explain <page>`: per block the last writer (repository, pass,
  commit, run), the earlier writers, the ownership, and the page's repository
  lock with a link to the file.
- Pull request comments on GitHub, GitLab (`GITLAB_TOKEN`), Bitbucket
  (`BITBUCKET_ACCESS_TOKEN`) and Azure DevOps (`SYSTEM_ACCESSTOKEN`), upserted
  by a per-repository marker and created only once a pull request has impact.
  Findings become GitHub workflow commands, Azure logging commands or a GitLab
  Code Quality report (`gl-code-quality-report.json`); `--annotate` on `run`
  and `check`.
- Every CI run writes a summary: GitHub step summary (pushes and releases too),
  Azure build summary, `gravity-report.md` elsewhere. The GitHub action
  receives `run-url` and `exit-code` outputs.
- The 1.0 GitHub action (`ci/github@v1`): one step that resolves the version,
  caches the prebuilt binary per release, installs it with `install.sh` (or
  `install.ps1` on Windows) and runs `gravity run`, `check` or `status`.
  Inputs `token`, `command`, `args`, `version` (default `1`),
  `working-directory`, `api-url`.
- Single-step templates for GitLab (with the Code Quality artifact), Bitbucket
  and Azure under `ci/`, identical to what `gravity init` writes.
- `install.sh` and `install.ps1` resolve `GRAVITY_VERSION=<major>` to the
  newest release of that major and default to `1`; `latest`, `v1.2.3` and
  `1.2.3` still work. `GRAVITY_RESOLVE_ONLY=1` prints the tag without
  installing.

- `gravity init` (C3): local detection (remote, languages, OpenAPI documents,
  UI and server routes, docs folders, runbooks, releases, CI provider), at most
  three questions (product, passes with the target site chosen inside the
  question, write), a preview of every file, app-first pass registration or
  `--passes-as-code`, missing spaces created through `createTargets`, a
  repository token minted with exactly the scopes of its passes, the CI file
  for GitHub, GitLab, Bitbucket or Azure (snippets for Jenkins and CircleCI),
  and the secret installed with `gh`/`glab` on stdin or printed once to paste.
  `--yes`, `--ci`, `--no-secret`, `--dry-run`, `--repo`, `--app-passes`.
  A developer without `docs.repos.manage` gets the pre-registration hint
  without being asked anything.
- One-shot v1 conversion inside `gravity init`: every live v1 key is mapped or
  reported, converted verbatim passes carry `adopt: true` and per-file
  slug/title overrides, the original is kept as `.gravity.v1.yaml.bak`, and
  converting the output again is a no-op.
- `gravity status` adds the profile and token expiry, locked (repo-managed)
  passes, and capability warnings: expiring or expired token, missing modules,
  missing token scopes, no AI provider, server features a pass needs.
- `gravity login --token <token>` stores a token headlessly; the device flow
  shows a spinner while it waits for approval.
- Terminal UI: `charmbracelet/huh` prompts (accessible mode with
  `ACCESSIBLE=1`), live per-step progress (`bubbletea`) for `init`, `run`,
  `preview` and `check`, and a summary card with links (`lipgloss`). Plain
  output for `--json`, `CI=true`, `NO_COLOR` and non-terminals.

- `gravity run`: connect, plan (dry runs overlay the branch's manifest by
  hash), per-pass ranges with `stale_head`, one ChangeSet per distinct base,
  zero-cost scope skips and the no-run rule, `POST /runs` with lease waiting
  (`--lease-timeout`) and re-planning on `plan_stale`, heartbeats, inventory
  ingest v2 with `roles[]` (authoritative and release runs; batches plus a
  closing `entries` call), passes in plan order (`--parallel N`, never two
  passes on one space at once), pass reports, finish. `lease_lost` stops the
  run without a finish call.
- Pass kinds: `guides` (impact from unit bindings, search and hints; an AI plan;
  block-level edits that cite commits, never touch human blocks or locked
  pages, deprecate instead of deleting; cross-repo hints), `reference`
  (deterministic api blocks with endpoint bindings and canonical unit keys,
  upgrades v0.3 pages in place, explicit removals, optional AI prose),
  `verbatim` (Markdown/MDX import with front matter, admonitions, GitHub
  alerts, MkDocs, details, MDX tabs, mermaid, tables, task lists, footnotes,
  images uploaded once per run, intra-repository links rewritten, folders to
  collections, whole-page re-import on hash change, deletion proposals,
  translated files such as `guide.fr.md` or `lang: fr` uploaded as the
  source page's language version after every source page),
  `changelog` (release pages and the Unreleased page), `nucleus` (namespaced,
  repository-tagged atoms), `check` (drift, coverage, claim verdicts, verbatim
  contradictions, PR notes) and `capture` (waits for the server Doc Agent run).
- One agent harness for every AI pass: forced submit on the last turn, a token
  budget per pass, `read_file` at the range head or any ref (the working tree
  for previews), and doc tools `read_page`, `search_docs`, `recall_nucleus`,
  `product_inventory`, `list_target`. Hosted pass prompts fall back to baked
  copies.
- `gravity preview`: every pass as a dry run over the working tree, with page
  diffs, the composed instruction layers and the cost.
- `gravity check`: the PR gate, with a built-in drift and coverage check when
  no check pass is declared, the doc-impact report, annotations and the
  upserted PR comment, and exit `1` on findings in `--fail-on`. Fork pull
  requests without a token exit `0` with a warning.

- New command tree: `login` (device flow, `--with-token`), `logout`, `whoami`,
  `init`, `status`, `passes`
  (`list`, `show`, `edit`), `explain`, `version`.
- Global flags `--profile`, `--api-url`, `--token`, `--manifest`, `-C`,
  `--json` (one envelope on stdout), `--no-color`, `-q`, `-v`.
- Profiles in `~/.config/gravity/profiles.yaml`; the v0.x `config.yaml` token
  is copied once into profile `default` and the old file is never modified.
- Manifest v2: strict parsing, embedded JSON Schema, did-you-mean for unknown
  keys, `kind` required on every pass, v1 detection.
- REST client for the CLI 1.0 contract (auth, repos, plan, status, runs,
  content, bundle writes, inventory, hints, Nucleus, gateway run context),
  error envelope with details, retries with backoff on `429`/`5xx`, versioned
  `User-Agent` (`gravity-cli/<v> (<os>; <arch>)`).
- CI provider detection (GitHub, GitLab, Bitbucket, Azure, Jenkins, CircleCI,
  generic) with `GRAVITY_*` overrides.
- Range resolution per trigger (watermarks, stale head, survey, release tags,
  shallow-clone deepening) and the ChangeSet (commits, files, renames, unit
  mapping through source refs, deterministic OpenAPI diff, removed/renamed
  symbols).

### Security

- A profile token is only sent to the host that issued it. When `--api-url`,
  `GRAVITY_API_URL` or a manifest `apiUrl` points elsewhere, the command exits
  `2` (`token_host_mismatch`) before any request; a cloned repository can no
  longer redirect a stored token. `--token`/`GRAVITY_TOKEN` may target any host.
- `gravity init` refuses to start the browser sign-in against a `.gravity.yaml`
  `apiUrl` other than the default host (`manifest_api_url`); name the host
  yourself with `gravity login --api-url <url>`. `logout` revokes a token only
  on the host that issued it, whatever `--api-url` says.
- API URLs must be https; plain http is accepted for loopback hosts only.
- A `token_to_manifest_host` warning fires when `--token`/`GRAVITY_TOKEN` is
  sent to a manifest `apiUrl` that is not the default host.

### Changed

- `.github/workflows/docs.yml` (this repository's own docs) is one step on
  pushes, tags and pull requests; this repository's `.gravity.yaml` is version
  2 with passes-as-code.
- The release workflow refuses a `v1.*` tag until a major-pinned v0.x release
  exists, and moves the `v1` tag the action is referenced by.
- `gravity logout` with `--token`/`GRAVITY_TOKEN` holding a user token revokes
  that token on the host it is used against and removes any profile holding
  it; repository and organization tokens are refused with a warning
  (`token_kind_unsupported`), since they are revoked in the app.
- Reference pages per OpenAPI tag are titled with the tag's `x-displayName`,
  else the tag name in title case (`payment_methods` → `Payment Methods`).
- `gravity init --yes` in an organization with exactly one product joins it
  when nothing points to another product, instead of creating a new one.
- On GitLab and Bitbucket, init's preview and closing summary name the comment
  token to create (`GITLAB_TOKEN`, `BITBUCKET_ACCESS_TOKEN`); both templates
  keep `gravity-report.md` as a job or step artifact.

### Removed

- The v0.x GitLab template and Bitbucket pipe (`ci/gitlab/.gitlab-ci.yml`,
  `ci/bitbucket/pipe`), and the action's `site`, `format`, `since` and
  `continue-on-findings` inputs.
- `auth *`, `doctor`, `ping`, `repos`, `spaces`, `sync`, `docs *`,
  `release-notes`, `check api|docs`, `coverage`, `capture`, `nucleus *`:
  invoking one prints its replacement and exits `2`.
- The global `--ci` and `--site` flags; CI mode follows `CI=true`.
- The v1 manifest (`site`, `spaces`, `sources`, `documents`, ...): CLI 1.x
  refuses it outside `gravity init`, which converts it.

## v0.3.0 — 2026-10-02

Stop-the-bleeding release for current v0.2 users: no new architecture, every
fix below is backward compatible with a valid v0.2 `.gravity.yaml` except the
two removed keys (run `gravity init --migrate` to drop them).

Pins every 0.x pipeline to major 0 before CLI 1.0 ships (milestone C0.1). CLI
1.0 refuses v0.x manifests and commands, so a pipeline that installs `latest`
would break the day 1.0 is published.

### Action required

- GitHub Actions: reference the action as
  `Grupo-Impulso-Digital/gravity-cli/ci/github@v0` (not `@main`, not a
  branch). `@v0` now moves with every 0.x release.
- GitLab and Bitbucket: copy the updated template, or set
  `GRAVITY_CLI_VERSION` to `0` (or a release such as `v0.3.0`) if you set it
  to `latest`.
- Scripts calling `install.sh` or `install.ps1` with `GRAVITY_VERSION=latest`
  should use `GRAVITY_VERSION=0`.

### Changed

- `install.sh` and `install.ps1` default to `GRAVITY_VERSION=0` and resolve a
  major version (`0`, `v0`) to the newest release of that major; `latest`,
  `v0.3.0` and `0.3.0` still work. `GRAVITY_RESOLVE_ONLY=1` prints the
  resolved tag without installing.
- The GitHub action's `version` input defaults to `0` and resolves it through
  `install.sh`. The GitLab template and the Bitbucket pipe default
  `GRAVITY_CLI_VERSION` to `0` and re-resolve a major version on every run.
- The release workflow moves the `v<major>` tag (`v0`) on every non-prerelease
  tag, so `ci/github@v0` exists and follows 0.x.
- A licence refusal (`module_disabled`, `seat_limit`) exits `3` with a message
  that names the module and says to ask an administrator, distinct from an auth
  or network error (`2`).
- `.gravity.yaml` is parsed strictly: an unknown key fails with its line and a
  "did you mean" suggestion.
- Removed manifest keys `sources[].generator` and `knowledge.scope` (neither was
  ever used); they now fail with a clear message. `kind: code` is no longer
  advertised by the scaffold.
- `init --yes` detects OpenAPI specs and documentation Markdown (`README.md`,
  `docs/**`) and maps them, skipping `AGENTS.md`, `CLAUDE.md`, `CONTRIBUTING*`,
  `CODE_OF_CONDUCT*`, `LICENSE*`, `SECURITY*`, `CHANGELOG*`, `.github/**`,
  `node_modules`, `vendor` and `dist`. The wizard no longer asks for the API URL
  (pass `--api-url` for a self-hosted platform), explains what `role` does,
  preselects only `README.md` and `docs/**`, and no longer creates spaces on the
  platform — `sync` does. New `init --dry-run` prints the file without writing.
- `--ci` is one global flag on every command, also switched on by `CI=true`:
  never prompt, plain ASCII output without emoji or tree glyphs. The per-command
  `--ci` flags are gone.
- `--json` is accepted by every reporting command: new on `release-notes`,
  `sync` and `docs generate`; a shorthand for `--format json` on `check`,
  `coverage`, `capture` and `nucleus query`.
- One version variable (`internal/version`), stamped at build time with a
  `debug.ReadBuildInfo` fallback for `go install` builds, and sent in a
  versioned `User-Agent` (`gravity-cli/<version> (<os>/<arch>)`).

### Fixed

- A release range with no earlier tag starts at the root of history instead of
  the first commit: the first commit's changes are included, and a tag on the
  root commit no longer resolves to an empty `root..root` range.
- `release-notes` posts into `releaseNotes.space` (default `changelog`) instead
  of `spaces.default`; `--space` overrides it (`GRAVITY_SPACE` does not apply).
  Before the agent runs, a missing target space is created as a
  `release-notes` space, or the command fails early with a clear message when
  the token cannot create it. `--output file` writes `releaseNotes.changelog`
  (default `CHANGELOG.md`) unless `--changelog` is given.
- `sync` honours `--space` and `GRAVITY_SPACE` as an override of
  `spaces.default`; mappings with their own `space:` keep it.
- A mistyped site is no longer "not yet available; skipping" with exit `0`: a
  404 reports `site '<slug>' not found` (or `space '<slug>' not found`) with the
  slugs you can use, and exits `2`. Feature availability comes only from the
  features `/whoami` advertises.
- Non-JSON error bodies (HTML gateway pages, plain text) are summarized to the
  status and the page title or first line instead of being dumped.
- Raw git stderr is humanized: `not a git repository — run inside your repo`,
  `unknown git ref "<ref>" — … fetch full history`, `this repository has no
  commits yet`.
- An empty commit range is a clean no-op (`no commits in range …; nothing to
  do`, exit `0`) for `release-notes`, `nucleus sync` and `check docs --ai`, and
  spends no LLM call.
- `check api` diffs the OpenAPI specs mapped under `sources[]` when `--openapi`
  is absent, and both `check api` and `check docs` are scoped to this repo's
  pages: `--space` when given, else the pages the platform attributes to this
  repo, else the spaces `.gravity.yaml` declares (pages another repo writes are
  left out). `check docs` never falls back to the whole site.
- The docs-gap agent and the docs author receive the actual (bounded) text of
  the pages they judge or rewrite, not just titles and block types.
- The agent loop forces the terminal submit tool on its final turn, after the
  model ends a turn without submitting, and after the tool-call budget runs out,
  so a run no longer ends empty-handed at its cap. A model that rejects a forced
  `tool_choice` is retried once with an explicit instruction instead.
- The docs-plan phase gets a 16k-token output budget (was 4k, which truncated
  large inventories).
- `read_file` reads files at the end of the range under review (`--to`) instead
  of always at `HEAD`.
- `doctor` and `auth status` no longer print `(unset) (unset)`; unset values say
  `not set` and how to set them.
- `init --migrate` is lossless: `spaces.declare`, `discovery`, `i18n`,
  `coverage`, `knowledge`, collections and document versions all survive. It
  converts the legacy top-level `space:` and reports every key it drops. The
  file is re-rendered, so YAML comments are not kept (the command says so).
- `init` and `init --migrate` no longer set `releaseNotes.space` to the docs
  space, and a legacy top-level `space:` no longer retargets release notes.
- The default release-notes range skips the `docs-synced` CI marker tag: it
  starts at the previous `v*` release tag (any other tag only when there is
  none).
- `--ci` plain output applies to human-readable text only; `--json`,
  `--format json|github` and `--output stdout` payloads are written unchanged.
- `.gravity.yaml` YAML merge keys (`<<: *anchor`) are accepted by the strict
  parser.
- `docs generate --json` still prints its report when every planned page
  fails.

### CI templates

- The GitHub composite action downloads the prebuilt release binary through
  `install.sh` (`version` input, default `0`, cached per release) instead of
  installing Go and building on every run. `--format` is appended only for
  `check api`, `check docs` and `coverage`; `api-url` and `site` default to empty
  so `.gravity.yaml` wins. `version: source` builds from the action checkout.
  Windows runners install through `install.ps1`.
- The GitLab and Bitbucket templates stop hardcoding `GRAVITY_SITE`,
  `GRAVITY_API_URL` and `--space changelog`, install the release binary, and
  move the `docs-synced` marker after a successful generate so later runs stay
  incremental. GitLab pushes the marker with `-o ci.skip` and runs
  `release-notes` only for `v*` tags.

## v0.2.2

- Reject the marketing site as the API URL.
- Default to the API host, `api.gravitydocs.io`.
