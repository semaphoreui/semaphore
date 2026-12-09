# ui-stands — throwaway stands and UI screenshots

## Local stand (`/tmp/semaphore-stand`)

- Survives between sessions: SQLite DB, admin `admin`/`admin123`, project 1 "Homelab", port
  `:3100` (3000 and 8080 are taken by the docs dev server and the dev stand). Config
  `config.json` there; `"dialect": "sqlite"` (`bolt` is rejected by config validation since 2.19).
- Released version: `gh release download vX.Y.Z -R semaphoreui/semaphore -p
  'semaphore_X.Y.Z_darwin_arm64.tar.gz'` (`-R` needed outside the repo). The Pro build enables
  Workflows without a license; secret storages and executors stay paywalled.
- Unreleased branch: `cd web && npm run build` (Vite since 2026-11; `vue-cli-service` is gone;
  `npm ci` first in a fresh worktree; the build empties `api/public` and deletes the tracked
  `api/public/.gitkeep` — `git checkout` it back), then `go build -tags netgo -o
  /tmp/semaphore-stand-bin ./cli` (the embed picks up `api/public`; a worktree without `go.work` /
  `pro_impl` builds community with `GOWORK=off`), then `migrate --config`, `user add --admin ...
  --config`, `server --config`.
- Before starting a stand, check the port with `lsof -nP -iTCP:<port> -sTCP:LISTEN`: several stands
  share `admin`/`admin123`, so a `ping` 200 and a successful login also come from somebody else's
  stand while the new server has died with "address already in use" (2026-12-05, `:3104`).
- A stand of the config-only kind needs five keys: `dialect: sqlite`, `sqlite.host` (file path),
  `port`, `tmp_path` and the three secrets (`cookie_hash`, `cookie_encryption`,
  `access_key_encryption`, base64 of 32 random bytes); add `"interface": "127.0.0.1"` — without it
  the server listens on every interface with the stand's `admin123`.
- `use_remote_runner: true` removes the "Global runners disabled" banner; a tagged runner is
  skipped by untagged templates, so mark the runner `is_default`.
- Seed through the REST API with the login cookie: `POST /api/auth/login {auth, password}` → 204,
  `POST /api/projects` → 201. Workflow nodes may be sent with arbitrary IDs (`nodeIDMap` remaps),
  but every PUT reinserts nodes, so old runs lose node statuses. Seed/shoot scripts live in
  `/tmp/semaphore-stand/` (`seed-hc.sh`, `shoot-hc.cjs`, `wheel-wf*.cjs`).
- Test current sources without a rebuild: run a second hot-reloading dev server proxying to :3100 —
  `cd web && SEMAPHORE_DEV_API_URL=http://127.0.0.1:3100 npx vite --port 8090 --strictPort --host
  127.0.0.1` (`devApiTarget` in `web/vite.config.mjs`; the host defaults to `0.0.0.0`). Playwright for the shoot scripts:
  `NODE_PATH=~/.npm/_npx/9833c18b2d85bc59/node_modules`, `chromium.launch({ channel: 'chrome' })`.
- Help-panel stand: `AGENTS/tools/help-stand/` builds, starts and seeds it (`:3100`, a sub-path
  instance on `:3102`) and holds the browser checks of the built-in help.
- Copying the SQLite file of a running stand loses its last writes (they are in the `-wal` file
  next to it): use `sqlite3 <db> ".backup '<copy>'"`.
- Community build has no `project_runners` feature: the Runner tag field of the inventory form
  never shows on such a stand.
- Stand workflow 1 shows the unsaved-changes dialog after merely selecting a node (pre-existing,
  unexplained).
- ⚠️ macOS purges files under `/tmp` untouched for ~3 days (directories stay): the stand's config, DB, admin
  user and the `wf-repo` scripts disappear between sessions. Recreate per `AGENTS/tools/wf-stand/README.md`
  (seen 2026-10-16); keep anything durable out of `/tmp`.
- Config `config-wf.json` + DB `database-wf.sqlite` is the workflow stand; `AGENTS/tools/wf-stand/`
  starts it, seeds workflows 5 "Exec happy" / 6 "Exec branches" (bash scripts from the local repo
  `/tmp/semaphore-stand/wf-repo`) and follows a run to its end. The older workflows 1–4 reference
  the demo repo, whose playbooks do not exist, so their tasks always end in `error`.
- Config `config-int.json` + DB `database-int.sqlite` (2026-10-18) is the stand of `feat/wf_integrations`:
  project 1 "Integrations QA", seeded with `PID=1 seed.sh` (workflows 1 "Exec happy" / 2 "Exec
  branches"), integrations 1 (template) and 2 (workflow, alias + extractor `tag` → `image_tag`),
  `use_remote_runner: false` so tasks run on the server. Started by hand (`stand.sh` is bound to
  `config-wf.json`): `migrate`, `server --config` with `nohup`, pid in `server-int.pid`. Screenshot
  script `shoot-integrations.cjs`, shots in `shots-int/`.
- ⚠️ `database-wf.sqlite` was migrated by `feat/wf_survey_vars` (2.20.13, column `survey_vars`): a
  build without that branch answers `GET /workflows` with 400 (`gorp: no fields [survey_vars]`).
  Use a separate DB per schema-diverging branch. `wf-repo` was found empty on 2026-10-18 and
  recreated (`ok.sh`, `fail.sh`, `slow.sh` on `main`).

- CLI-client stand (2026-10-27): the `:3100` server is `semaphore-vg` with `config-vg.json` /
  `database-vg.sqlite`, project 1 "VG QA" (repository `wf-local` = `/tmp/semaphore-stand/wf-repo`,
  inventory `local`, environment `app`). `wf-repo` has `ok.sh`, `fail.sh` (exit 1), `slow.sh` (60 s)
  and templates `cli-ok` (5), `cli-fail` (6), `cli-slow` (7) built for exit-code checks (0/3/6).
  Admin API token for scripts: `/tmp/semaphore-stand/cli-stage8.token` (0600); client config
  `client-stage8.yml` with context `127.0.0.1` — run `SEMAPHORE_CLIENT_CONFIG=… semaphore client …`.
  Since 2026-10-30 it also reproduces `waiting_confirmation`: `apps.terraform` enabled in
  `config-vg.json`, `wf-repo/tf` holds a `local_file` resource, template `tf-apply` (8) with
  inventory `tf-default` (type `terraform-workspace`, workspace `default`) and the empty
  environment `tf-empty` — the default inventory/environment break terraform (the inventory
  becomes the workspace name, every env var becomes a `-var`). To answer a prompt from a script,
  drive the binary through a pty (`python3 -c` with the `pty` module); the client asks only when
  stdin and stdout are terminals.
- Global-roles stand: `config-gr.json` + `database-gr.sqlite`, port `:3101`, binary `semaphore-gr`
  (built from this worktree), users `admin`/`admin123`, `manager`/`manager123` (holds the global
  role `user_manager`), `plain`/`plain1234`; roles were inserted with `sqlite3` because the community
  roles API is a stub. Screenshots in `shots-global-roles/`.
- Integrations-redesign stand (2026-11-01): `config-ri.json` + `database-ri.sqlite`, port `:3103`,
  binary `semaphore-ri` (this worktree, embedded UI), `admin`/`admin123`, project 1 "Upgrade QA".
  The DB was created by release `2.20.16-beta9` and migrated by the branch, so it shows
  the migrated layout: endpoints Default / own hmac / own none, four one-integration groups.
  ⚠️ 2026-12-05: that migration was renamed `v2.20.19` → `v2.21.11` → `v2.21.12` → `v2.21.14`; a DB migrated
  before a rename records the old version, so a newer binary re-runs it and fails — recreate the
  stand DB.
  `config-ri-mysql.json` / `config-ri-pg.json` point at throwaway containers on 33306 / 55432.
- AI agent stand (2026-11-08): `127.0.0.1:3102` (loopback only), started and seeded by `AGENTS/tools/agent-stand/`, data in
  `AGENTS/tmp/agent-stand` (outside `/tmp`, so macOS does not purge it); agents run a fake CLI
  unless started with `--real`. The sub-path instance of the help-panel stand defaults to the same
  `:3102` — start it with another `STAND_SUB_PORT` while this stand is up.
- Re-run stand (2026-11-17, `feat/workflow_rerun_only_failed`): `/tmp/semaphore-stand-rerun`, port
  `:3103`, `config.json` + `database.sqlite` (schema 2.20.19), binary `semaphore` there, pid in
  `server.pid`, admin `admin`/`admin123`. Project 1 "Rerun QA": workflow 1 "Build and deploy"
  (Build → Test → Approval → Deploy A / Deploy B → Notify) and 2 "Fan out"; `wf-repo/flaky.sh`
  fails while `/tmp/semaphore-stand-rerun/fail-flag` exists, so a node can fail, be "fixed" and be
  re-run. The `:3100` stand belongs to other branches — do not rebuild or migrate it from here.
- Release-page stand (2026-11-24): `AGENTS/tmp/release-221-stand`, `127.0.0.1:3104`, Pro build of
  `develop` (commits in `built-from.txt`), `admin`/`admin123`, project 1 "Production" with the managed
  inventory "Production servers" (`seed.py`, `shoot.cjs`); `seed-hosts.py` makes the inventory run
  locally and fills the hosts registry with ok / changed / failed / unreachable hosts,
  `shoot-hosts.cjs` shoots the Hosts page once the stand has a license. Group membership goes in
  `add_groups` / `add_children`, not `groups` / `children` (ignored silently). The owner pulls
  `develop` during a session: compare `git rev-parse HEAD` with the commit a stand was built from
  before trusting its screenshots. The marketing website is the separate checkout
  `~/src/semaphore/content/website`; release screenshots are staged in its gitignored `uploads/vX.Y/`.
- What's-new stand (2026-12-01): `AGENTS/tools/whats-new-stand/`, `127.0.0.1:3105` (a new
  installation on `:3106`), data in `AGENTS/tmp/whats-new-stand`, `admin`/`admin123` and
  `user1`/`user1pass1`. It builds the work copy as any version (`-X …/util.Ver=2.21.0`) and
  upgrades from a downloaded release, which is how to test anything that depends on the version.
- The Hosts page and the task Summary tab need a Pro plan (`pro_impl/pkg/features`), and the plan
  comes only from a signed license key: a stand without a key shows the "only for PRO" alert, so
  these pages cannot be shot there.
- macOS has no `timeout`; wait for a server with a `for` loop around `curl -sf …/api/ping` and
  `python3 -c 'import time; time.sleep(0.5)'`.
- Admin pages (`/users`, `/roles`, `/runners`…) render without the navigation drawer; the
  bottom-left account menu (`.v-navigation-drawer .v-list-item:has(.mdi-account)`) exists only on
  project pages, and a user without projects has no drawer at all.

## Playwright recipe

- Playwright is not installed globally; the module lives in
  `~/.npm/_npx/9833c18b2d85bc59/node_modules` — set `NODE_PATH`, which only works for CommonJS
  (`.cjs` + `require('playwright')`). Its browsers are outdated, so
  `chromium.launch({ channel: 'chrome' })`.
- Log in via `ctx.request.post('/api/auth/login')` — it shares cookies with the page.
- The UI is Vue 3 + Vuetify 4 (2026-11): select by `data-testid`, which nearly every form control
  and dialog has (`inventoryDialog`, `editDialog-save`, `templateForm-*`, `newTask-*`); a
  `v-text-field` keeps its `data-testid` on the wrapper, so target `[data-testid=…] input`.
  Several dialogs stay in the DOM — take `.last()`.
- Editor "fit to page" does not zoom out; use a 1680px viewport plus one zoom-out click. The
  playbook picker dropdown never rendered headless.
- Wheel behaviour is testable: `page.mouse.wheel()` goes through CDP as trusted input; log
  `defaultPrevented` from a window capture listener via `setTimeout(0)`. The macOS Back swipe
  cannot be simulated (CDP `Input.synthesizeScrollGesture` gives Began/Changed/Ended only;
  CGEvent injection fights the user's cursor).

## Public demo stand

`https://semaphore.orbantix.com`, login `demo`/`demo`, Pro v2.19.11 (2026-09-13), all feature
flags on, one project "Demo Stand" (id 1) with 12 templates, 4 inventories, 3 keys, a Vault
storage, 2 project runners, 1 integration. User `demo` is role task_runner, `admin: false`:
list/template/task pages, New Task dialogs, Settings, /tokens, /apps, /users render, but
New/Edit dialogs for resources do not open, /runners /cluster /tasks return 403, "New App" is
disabled. Document forms from `web/src/components/*Form.vue` or the local stand instead. Do NOT
run tasks there.
