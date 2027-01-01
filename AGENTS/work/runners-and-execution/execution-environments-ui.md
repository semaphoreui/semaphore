# Execution environments — the web interface and what it expects of the server

Status 2027-01-01: the interface is written, the server part is not. ⚠️ The routes, the field
names and the edition below are proposals the owner has not approved yet.

## How it is switched on

- `features.execution_environments` of `GET /api/info` decides everything:
  - absent: the server has no environments; no menu item, and the template form shows the old
    `executor_image` field;
  - `false`: the plan lacks them; the page shows the Pro offer and still lists what exists;
  - `true`: on.
- The Go field is therefore added in the change that brings the routes, not earlier: a `bool`
  without `omitempty` is sent as `false`, which shows the menu item.
- The menu items also need a Pro build (`VUE_APP_BUILD_TYPE=pro_*`).

## Working on it without the server

`cd web && VUE_APP_BUILD_TYPE=pro_selfhosted VUE_APP_MOCK_EXECUTION_ENVIRONMENTS=1 npx vite`
against any running Semaphore (`SEMAPHORE_DEV_API_URL`). `web/src/mocks/executionEnvironments.js`
answers the requests below in the browser, keeps its state in `localStorage`
(`mock_execution_environments`; `licensed: false` there shows the Pro offer) and passes the rest to
the server. Without the variable the file is not in the build.

To connect the real server: delete that file, its import in `web/src/main.js` and the variable in
`web/vite.config.mjs`. In the same change drop the `executor_image` field of `TemplateForm.vue` with
its `v-else` branch, its help sections (`template*.md`) and its strings.

## Requests

`{base}` is `/api/project/{id}/execution_environments`, or `/api/execution_environments` for the
global ones (permission: manage the system).

| Request | Meaning |
| --- | --- |
| `GET {base}` | In a project: its own environments and the global ones |
| `POST {base}`, `GET`/`PUT`/`DELETE {base}/{id}` | In a project, writes to a global one are refused |
| `GET {base}/{id}/refs` | `{templates, projects}` of `{id, name}`; `projects` are those that have it as the default (for a global one, also those whose templates use it) |

An environment: `id`, `project_id` (null is global), `name`, `description`, `image`, `pull_policy`
(`always`, `if-not-present`, `never`, null is the setting of the runner), `registry_key_id` (never in
a global one), `system_default`, and in a project list the read-only `project_default`.

Fields of other objects:

- project: `default_execution_environment_id`, saved with `PUT /api/project/{id}`;
- system default: `PUT /api/execution_environments/{id}` with `system_default`; setting it clears the
  previous one. No separate route. A refusal (no container runner) is shown from `error`;
- template: `execution_environment_id`, and `execution_environment_disabled` to refuse the defaults;
- task, copied when it is created: `execution_environment_id`, `execution_environment_name`,
  `execution_environment_image`, `execution_environment_pull_policy`;
- refs of a key: `execution_environments`.

## Left to the server

The interface only helps: the server must itself check the image reference, the scope of the key
and its type, the permissions, and that an environment or a key in use is not deleted. The form
clears the credential when the image moves to another registry; a `PUT` that changes the registry
and keeps the key cannot be told from a deliberate choice.
