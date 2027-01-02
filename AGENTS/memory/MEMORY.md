# memory — index

Loaded every session, so it stays small. A short fact lives here as one or two lines. Facts that
cluster around one topic live in a topic file in this folder, listed in the table below and read
only when the task touches that topic. Keep this file under 150 lines.

## Rules

- Every solution must work in High Availability mode and be secure by design; no global variables
  in Go code — these are the owner's standing constraints for this repo.
- Never run tasks on the public demo stand `https://semaphore.orbantix.com` (login `demo`/`demo`,
  role task_runner) — it is public; details in `ui-stands.md`.
- Before repeating a release-notes claim, `git grep` the tag tree (`git grep <term> vX.Y.Z -- '*.go'`) —
  the published v2.19.7 GitHub notes were written from develop and advertise 2.20-only features
  (Prometheus `/api/metrics`, SSH host-key checking, `ldap_tls_skip_verify`, task-bound survey
  secrets, embedded docs, Argon2id, runner token hashing, runner version/platform columns).
- Template form UX (agreed 2026-09-09): hide only fields most users leave at default, one labelled
  inline toggle per hidden group (not accordion, not tabs), auto-expand on a non-default value or
  validation error. `TemplateForm.vue` already has two reveal patterns (chip → card, checkbox →
  `Callout`); `web/src` uses no `v-expansion-panels`.
- Verify a claim about Chromium wheel/scroll behaviour against the facts in
  `AGENTS/work/workflow-editor/` before changing wheel handling in the workflow editor — three
  rounds of fixes were built on guesses.
- A new API endpoint or route is the owner's call, even when a frontend task seems to need one —
  ask first, and look for a way to carry the ids in the URL instead (2026-11-17: `workflow_runs/{id}`
  added for the `?w=` run panel was called a mistake and reverted; `w=<workflow>/<run>` replaced it).
- A swipe in the web UI is checked in a browser with a gesture the browser takes from a device
  (CDP `Input.synthesizeScrollGesture`: `mouse` is a trackpad, `touch` a finger), never with
  Playwright's `mouse.wheel` — that is a notch of a mouse wheel, which Chrome smooths and snaps
  after each. Three rounds of the What's new slider were judged on the wrong events (2026-12-01).

## Gotchas

- Container executors (pro_impl `services/tasks/{docker,k8s}`): `docker.tls_verify` and `docker.poll_interval_seconds` are
  read but unused, Docker pulls send no registry auth, a K8s Pod stuck `Pending` keeps the task running forever, and
  neither executor sweeps leftovers on restart — documented in `docs/docs/admin-guide/executors/`; update it when fixed.
- Container executors clone with `Repository.GetGitURL(false)` and install only SSH keys
  (`pro_impl/services/tasks/{docker,k8s}/executor.go`), so an HTTPS repository key — login/password
  or string (PAT) — is never sent there; only the local executor and runners authenticate over HTTP.
- `default:` struct tags in `util/config.go` are applied at config load (when the section exists),
  so they — not in-package fallback constants — are the effective documented defaults.
- Removing a config option that restricted something: refuse it at startup, do not just delete the
  field — the JSON/YAML decoders drop unknown keys and an unread env var vanishes silently, so the
  restriction would disappear on upgrade. `util/config_removed.go` does this for `process`.
- `config.schema.yaml` is not a source of truth; it drifts (gave wrong k8s executor image
  defaults). Generate reference docs from the Go struct with `task docs:gen`.
- `docs/` is not a submodule: `8fd22965 chore: remove submodules` deleted `.gitmodules`, and `/docs/`
  and `/pro_impl/` are gitignored separate clones (a fresh worktree has neither). No CI job gets
  `docs/`, so nothing a build needs may live there, and drift in the generated reference is caught
  only by a local `task docs:check`.
- The docs clone's `main` may be generated from code ahead of `develop` (2026-10-25: it had the
  `ha.redis_sentinel.*` rows develop lacks) — after `task docs:gen`, diff `docs/reference/configuration.md`
  and keep only the rows your change produced, or you un-document another branch's feature.
  2026-12-01: docs `main` has the two-column layout of `docs/config_reference_two_columns`, so
  `docs:gen` from develop rewrites all 250 rows — restore the page and add your rows by hand.
- Anything the Vue build emits to `api/public` is `go:embed`-ed into the binary and served by
  `serveFile()`; ship static content that way, not through a new Go handler. Use relative paths
  (`publicPath: './'`) — `serveFile()` rewrites `<base href>` from `util.WebHostURL`.
- Frontend build code lives in `web/vite/` (`build/` is gitignored at any depth, `.gitignore:2`);
  the Vite 8 config loader resolves a relative `.mjs` import only with its extension, and
  `npm run build` run by hand deletes the tracked `api/public/.gitkeep` — `git checkout` it.
- `go.mod` has `replace .../pro => ./pro`; `go.work`, `/pro_impl/` and `/docs/` are gitignored.
  Submodules were removed again (`8fd229657 chore: remove submodules`), so a fresh worktree has
  none of the three: clone `semaphorepro-module` and `semaphore-docs` into it (a local clone of
  the main checkout's copy, then `remote set-url origin` + fetch, is fastest), branch both, and
  copy `go.work` — check `pro_impl` is on the commit you expect before trusting a build. Any Dockerfile layer
  running `go mod download` must also COPY `pro/go.mod` + `pro/go.sum`; build images from a
  shallow `git clone file://<repo>` so they never see `go.work`.
- A fresh worktree of `develop` (seen 2026-11-17 at `526f6eb5`) has no `.gitmodules`, no `pro_impl/`
  and no `docs/`: for a Pro build write a gitignored `go.work` that `use`s `.` and the absolute
  path of the main checkout's `pro_impl`; the user guide lives in the main checkout's `docs/`
  (its own repo, often with someone's uncommitted work — do not edit it from another worktree).
- `go mod why` in workspace mode blames `pro/services/tasks/docker`; use `GOWORK=off` to see the
  real dependency chain. A version-specific `replace` (not a wildcard) is used to pin grpc, because
  a wildcard downgrades the Pro workspace.
- `integration-tests/` inside the checkout is a separate untracked git repo (Java/Gradle,
  Bookwright); see `integration-testing.md`.
- goreleaser's `sboms` pipe runs the command from the dist dir (`bin/`, hence `../` for the module)
  with a fresh env (only HOME/PATH/TMP* pass through): every Go var the SBOM needs (`GOOS`, `GOARCH`,
  `GOFLAGS`, `GOWORK`) must be listed in `sboms[].env`, or a local `GOWORK=off` run gets a Pro graph.
  Test with `goreleaser release --snapshot --skip=sign,publish,nfpm` on a config copy with one target.
- Docker Desktop on this Mac is not running by default: `open -a Docker` starts it in ~2 s.
- The shell `grep` is ugrep and silently returns 0 matches on Cyrillic patterns in built HTML;
  verify locale pages with Python.
- Port 3000 is usually taken by the Docusaurus dev server; 8080 by the dev stand; local stands use
  3100 (see `ui-stands.md`).
- Research MCP: `query_search_run` returned zero sources on several days (2026-09-08/09) and many
  fetches return `error`; check `sources_list` before assuming a search worked, and expect to fall
  back to WebSearch/WebFetch with URLs cited in notes.
- Workbench MCP: every session starts unbound and can silently lose the binding mid-session —
  re-run `workspace_use` on the first "not bound" error.
- Workbench MCP: `task_update` refuses to change context/constraints/criteria of a human-created
  task (only type, priority, group/parent change) — propose a brief via `journal_add(type="decision")`.
- Workbench MCP: body limits refuse instead of trimming — task plan accepts ≥5 300 chars, a task note ≥9 000 (limit 65 536 per the tool, seen 2026-10-15);
  stages exist only on `extended` tasks and have their own bodies, so move detail there.
  Exceptions: task `result` refuses past 2 048, and `stage_close` evidence is cut silently near 1 000 (seen 2026-12-01) — put the proof first.
- Subagents on the Fable model hit 403 twice during the docs audit and had to be rerun on Opus.
- `GOWORK=off go test ./api/` hangs locally in `TestGlobalRoutes_TableCoversTheRouter` (probe of
  `GET /api/info`, spins in `GetSystemInfo`; same on a clean HEAD, 2026-10-19) — run the package
  with `-skip TestGlobalRoutes_TableCoversTheRouter`; the rest passes in ~20 s.
- A Pro plan gate in community handlers: `api/projects/pro_features.go proFeatureGate` (plan via
  `features.CurrentPlan`, which the OSS stub `pro/pkg/features` also has) — tests inject
  `getFeatures` so they hold in both builds; a plan 403 records no audit deny event.
- `ItemListPageBase` calls `allowActions()` from `data()`, before computed properties exist — an
  override must read props (`this.user`, `this.isAdmin`) directly, or the actions column silently
  disappears (hit in `Users.vue`/`Roles.vue`, 2026-10-17).
- Vuetify 4 `.v-overlay__content` has `contain: layout`, so a `position: fixed` child of a dialog is
  laid out against the dialog, not the window — set `contain: none; isolation: isolate` on the
  content element (through `content-class`) for anything that must reach the window edge.
- Semaphore web: `/api/user` carries `global_permissions` (mask) — gate admin menus and pages with
  `hasGlobalPermission(user, GLOBAL_PERMISSIONS.x)` from `web/src/lib/role-permissions.js`, not `user.admin`.
- An object that runs "a template or a workflow" (integration, schedule) shares one shape: nullable
  `template_id`/`workflow_id`, `Validate()` + store `validateRunTarget`, a `projects.*Controller`
  with `proFeatureGate` on its own `Features.Workflow*Management` flag, backup by name, and a
  `WorkflowRunParams` id that only `pro_impl`'s `StartWorkflow` stamps on the root task — copy
  `AGENTS/work/schedules/workflow-target.md` before adding a third one.
- A Pro feature with its own tables follows `feat/group-role-mappings`: community keeps the migration,
  the `db.XStore` interface, a stub in `pro/db/sql` + `pro/db/factory`, a stub controller in `pro/api`
  and the `api.Route` parameter wired in `cli/cmd/root.go`; `pro_impl` holds the real store
  (`db/sql`, wrapping `*coresql.SqlDb`), `db/factory` and the controller. Pro endpoints stay out of
  `api-docs.yml`/Dredd. Build community with `GOWORK=off`, Pro with the gitignored `go.work`.
- An `api/` test that builds the real `api.Route` must pass under `go.work` too: the Pro controllers
  dereference nil stores and the subscription service — pass fakes (`noLicense{}`, `fakeRoleMappingStore`
  in `api/global_routes_test.go`) and expect a plan 403 without an audit deny event on roles/audit routes.
- A worktree has its own `pro_impl/` clone (not a git worktree of the main one): branch it, test
  it with `cd pro_impl && go test ./...`, and remember its commits live in that clone.
- A test fake that embeds a nil `db.WorkflowManager` / `pro_interfaces.WorkflowService` hangs the
  package (10 min timeout) instead of failing when a handler starts calling a method the fake
  lacks — after adding a store or service call, run `go test ./api/projects/ -timeout 90s -v`.
- `web/` builds with Vite: `VUE_APP_BUILD_TYPE=pro_selfhosted npm run build` (not
  `vue-cli-service`); it deletes the tracked `api/public/.gitkeep` — `git checkout` it back.
- `docs.cyberark.com` returns 404 to WebFetch/curl for every page; use the Ansible collection
  `cyberark/ansible-security-automation-collection` and the Go client `infamousjoeg/cybr-cli`
  as the PVWA API reference.
- `PUT /project/{p}/templates/{id}` with no `vaults` field deletes the template's vaults, and the
  `GET /templates` list omits `vaults` — re-read a template by id before updating it from a script
  (`db/sql/template_vault.go UpdateTemplateVaults`, seen 2026-10-10).
- Pre-2026-09-27 plan, task and research-digest files (`AGENTS/plans/…`, `AGENTS/tasks/…`,
  `AGENTS/research/*.md`) cited as sources in `AGENTS/work/` docs were removed from the tree; read them
  with `git show 539d98ad:<path>`. Some plans exist only on feature branches (`feat/cyberark-secret-storage`,
  `feat/project-alerts-mail-refactor`).
- ansible-core ≥ 2.19 (bundled in every current image) re-resolves an `!unsafe` scalar as plain,
  quotes ignored: `!unsafe "2026.08"` is a float, `"00123"` the int 83. Tag only strings holding a
  Jinja2 delimiter or a `#jinja2:` header (`isPossiblyTemplate`, `services/tasks/extra_vars_file.go`);
  check a generated extra-vars file with the real loader, not yaml.v3 (`extra_vars_ansible_test.go`).
- `.dredd/hooks` is a dot-directory: `go build ./...` and `go vet ./...` skip it, so a Store interface
  change leaves the hooks broken silently — vet it explicitly (`go vet ./.dredd/hooks/`).
- `db/migration` imports `services/export`, so `go build ./db/...` compiles the exporters: a schema
  change in `db/` must adapt `services/export/*.go` in the same step or the db packages do not build.
- Store tests run on SQLite only (`InitConfigCreateTestStoreAt`). A migration that moves data was
  verified on MySQL/Postgres (2026-10-31) with throwaway containers (`mysql:8.4` on 33306,
  `postgres:16` on 55432, user/pass `semaphore`/`p455w0rd`) and a one-off `package main` under a
  `_`-prefixed dir in `AGENTS/tmp/` that sets `util.Config` and calls `db.Migrate`/`db.Rollback`;
  Postgres needs `Options: {"sslmode": "disable"}`, MySQL refuses a `db.Task` without `Created`.
- Never take `RowsAffected() == 0` for "row not found": the MySQL DSN has no `clientFoundRows`, so
  an UPDATE that changes nothing reports 0 for a row that exists (SQLite and PostgreSQL count
  matched rows, so SQLite unit tests do not catch it). Look the row up in the same transaction.
- Two SELECTs, even in one transaction, are not one snapshot (PostgreSQL defaults to READ
  COMMITTED): data that must match — an MCP server URL and its token — is read by one statement
  (`GetMcpServersWithTokens`).
- `RunnerState.AccessKeys` holds one value per key ID for all new jobs of a poll, so a secret that is
  a per-task snapshot (an MCP token, read with its URL) goes in `JobData.AccessKeys` — an edit keeps
  the key ID, and a shared map would hand one task's token to another task's URL.
- A file or directory written for a child app must be handed to the process config user
  (`util.ChownDir` / `util.ChownTree`): with `process.user` or `process.uid`+`gid` the child is not
  the server user and cannot read a 0600/0700 tree the server created.
- A new per-task execution step (hooks, extra commands) must be implemented twice: in
  `services/tasks/local_executor.go` (server and runner local executor share it) and in the Pro
  container executors, which render one `sh -c` script under `set -e` in
  `pro_impl/services/tasks/containerexec` (Docker and K8s). On `develop` the server stores no runner
  version (`db/Runner.go`), so an old runner silently ignores new `JobData.Template` fields.
- The `migrations` ledger records a version *string*, so a number applied on one branch never re-runs
  on another where it means different SQL. Use one database per branch; to repair, delete the rows
  (`delete from migrations where version in (…)`) and restart so the real migrations apply.
- ⚠️ 2026-10-21: an empty-body 400 on every project page is the symptom (`helpers.WriteError`'s
  default branch, stack trace in the server log) — seen when develop's 2.20.12/13/14 were skipped
  this way and `project__user_role` was missing. The other branch's DDL stays applied but
  unrecorded, so drop it too or it collides again when that branch merges.
- `claude -p` in its default text format prints nothing until the run is over, so an agent run asks for
  `--output-format=stream-json --verbose --include-partial-messages`; Codex runs as `codex exec --json`.
  Check a new agent CLI for this (measured 2026-11-12). How the events reach the log and the
  client — `AGENTS/work/ai-agents/agent-log.md`.
- An agent CLI's MCP setup must be tried against a real MCP server: the agent stand's fake CLI calls
  nothing, and `codex exec` refused every MCP call with `default_tools_approval_mode = "auto"` until
  2026-11-12 (`"approve"` works). A 60-line HTTP server answering `initialize`, `tools/list` and
  `tools/call` with JSON is enough.
- pro_impl `services/tasks/k8s`: the three `TestStreamPodLogsLive_*` tests hang in the fake clientset's
  `GetLogs` (client-go v0.36.2; same on a clean HEAD, 2026-11-12) — run the package with
  `-skip TestStreamPodLogsLive` and test log handling through `pumpContainerLogs`.
- Tabs that link to separate pages go through `web/src/design-system/components/PageTabs.vue`,
  never a bare `<v-tabs>`: a `v-tabs` mounted anew on each page force-selects its first tab and slides from it.

## Topic files

| When you need it | Read |
| --- | --- |
| Editing or building the docs submodule: build/verification commands, webpack cache trap, generated reference pages, locale rules, MDX/image conventions, where executor docs live, docs research pointers | `docs-site.md` |
| Documenting or changing 2FA (TOTP, e-mail OTP): what is actually wired, divergences from the config docs, Playwright trap on the code input | `two-factor.md` |
| Spinning up a throwaway Semaphore stand, shooting UI screenshots with Playwright, using the public demo stand, running a hot-reload dev server against a stand | `ui-stands.md` |
| Running or extending integration tests: SMTP/Mailpit tests, subscription-proxy container tests (MockServer + mitmproxy), Dredd alert hooks and local Dredd runs, the Bookwright `integration-tests/` repo | `integration-testing.md` |
