# API key of an AI agent template

Run the cases in order: they share the templates created in case 1. The letters stand for IDs recorded during the run: **K1**–**K4** — secrets, **R** — the repository, **V** — the variable group, **T1** and **T2** — templates. An API case sends JSON with content type `application/json` as the user the case names; `<P>` is the ID of the project **Agent keys**.

## Fixture

Use the English UI on a stand built from the PR branch, any edition, with an empty database. The tasks run on the server itself; only case 6 uses a remote runner. No LLM is called: a script stands in for both command line tools.

1. On the machine of the server create a private directory, `<dir>` below, and in it an executable file `agent.sh`:

   ```sh
   #!/bin/sh
   cat > /dev/null
   env | grep -E '^(ANTHROPIC|CLAUDE_CODE_OAUTH|CODEX|OPENAI)_[A-Z_]*=' | grep -v CODEX_HOME | sort > <dir>/agent-env
   echo "anthropic: $ANTHROPIC_API_KEY"
   echo "codex: $CODEX_API_KEY"
   ```

2. In the config of the server set `path` of the apps `claude` and `codex` to `<dir>/agent.sh` and `active` to `true` for `claude`, `codex` and `bash`. Restart the server.
3. Create a git repository `<dir>/repo` with one commit on the branch `main` that adds `README.md`.
4. Sign in as an administrator. Create the projects **Agent keys** and **Agent keys 2**, then these secrets:

   | Letter | Project | Name | Type | Value |
   | --- | --- | --- | --- | --- |
   | K1 | Agent keys | `Anthropic key` | `string` | `e2e-llm-first` |
   | K2 | Agent keys | `OpenAI key` | `string` | `e2e-llm-second` |
   | K3 | Agent keys | `Sudo` | `login_password` | login `root`, password `e2e-llm-sudo` |
   | K4 | Agent keys 2 | `Foreign key` | `string` | `e2e-llm-foreign` |

5. In **Agent keys** create the repository **Local** (R) with the URL `<dir>/repo`, the branch `main` and the key **None**.
6. In **Agent keys** create the variable group **Agent variables** (V) with five plain environment variables, all with the value `e2e-llm-group`: `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN`, `CODEX_API_KEY`, `CODEX_ACCESS_TOKEN`.
7. Create the user `e2e-guest`, not an administrator, and add it to **Agent keys** with the role **Guest**.

Delete `<dir>/agent-env` before each run of a task. Wait for the final status of a task up to one minute; if it does not come, record the current status and the last log line as a failure.

## 1. The form requires a secret of type String

1. In **Agent keys** open **Task Templates → New template → Claude Code Agent**. The block **Claude Code options** has the field **API key \*** with the hint `A secret of type "String" from the Key Store`.
2. Enter the name `Claude`, choose the repository **Local** and the variable group **Agent variables**, enter the prompt `Say hi` and click **Create**. The form stays open and shows `API key is required`.
3. Open the **API key** list. It offers `Anthropic key` and `OpenAI key` only.
4. Choose `Anthropic key` and click **Create**. The template appears in the list. Record its ID as **T1**.
5. Open T1 and click the pencil. **API key** shows `Anthropic key`. Close the form and click the copy button: the form of the copy shows `Anthropic key` too. Close it without saving.
6. Open **New template → Bash Script**. The form has no **API key** field. Close it.
7. Create a **Codex Agent** template named `Codex` the same way with the secret `OpenAI key`. Record its ID as **T2**.

## 2. The API checks the secret and never returns its value

1. As the administrator send `POST /api/project/<P>/templates` with `{"name":"Rejected","project_id":<P>,"repository_id":<R>,"app":"claude","task_params":{"prompt":"Say hi"}}` and the changes below. Each answer is `400` with the error shown.

   | Change | `error` |
   | --- | --- |
   | none | `agent template API key can not be empty` |
   | `"harness_key_id":100500` | `template API key: secret 100500 not found in the project` |
   | `"harness_key_id":<K4>` | `template API key: secret <K4> not found in the project` |
   | `"harness_key_id":<K3>` | `template API key must be a secret of type string` |
   | `"app":"bash"`, `"playbook":"README.md"`, `"task_params":{}`, `"harness_key_id":<K1>` | `template API key is supported only for AI agent templates` |

2. `GET /api/project/<P>/templates` lists no template named `Rejected`.
3. Send `PUT /api/project/<P>/templates/<T1>` with the body of T1 without `harness_key_id`. The answer is `400` with `agent template API key can not be empty`.
4. `GET /api/project/<P>/templates/<T1>` answers `200` with `"harness_key_id":<K1>`. The body does not contain `e2e-llm-`.

## 3. A guest can not change the key

1. Sign in as `e2e-guest` and open T1. The page has neither the pencil nor the copy button.
2. As `e2e-guest` send `PUT /api/project/<P>/templates/<T1>` with the body of T1 and `"harness_key_id":<K2>`. The answer is `403`.
3. As the administrator read T1. `harness_key_id` is still K1.

## 4. The agent gets the key of its template and no other credential of its own

1. Run T1. The status becomes `success`. The log contains `anthropic: ********` and does not contain `e2e-llm-first`.
2. `<dir>/agent-env` contains `ANTHROPIC_API_KEY=e2e-llm-first`. It has no line that starts with `ANTHROPIC_AUTH_TOKEN` or `CLAUDE_CODE_OAUTH_TOKEN`.
3. Run T2. The status becomes `success`. The log contains `codex: ********` and does not contain `e2e-llm-second`.
4. `<dir>/agent-env` contains `CODEX_API_KEY=e2e-llm-second`. It has no line that starts with `CODEX_ACCESS_TOKEN`.

## 5. A secret in use can not be deleted, and a broken one stops the task

1. `GET /api/project/<P>/keys/<K1>/refs` lists T1 in `templates`.
2. `DELETE /api/project/<P>/keys/<K1>` answers `400` with `{"error":"Access Key is in use","inUse":true}`. The secret stays in the **Key Store**.
3. Send `PUT /api/project/<P>/keys/<K1>` with `{"id":<K1>,"project_id":<P>,"name":"Anthropic key","type":"login_password","override_secret":true,"login_password":{"login":"a","password":"e2e-llm-retyped"}}`. The answer is `204`.
4. Run T1. The status becomes `error`, the log contains `API key of claude, secret "Anthropic key": access key type not supported for agent API key`, and `<dir>/agent-env` does not exist.
5. Send the same request with `"type":"string"` and `"string":"e2e-llm-rotated"` instead of `login_password`. The answer is `204`. Run T1: the status becomes `success` and `<dir>/agent-env` contains `ANTHROPIC_API_KEY=e2e-llm-rotated`.

## 6. A remote runner gets the key

1. Restart the server with `use_remote_runner` set to `true`. Register a runner whose config sets the same `path` for `claude` and `codex`, enable it, make it a default runner and start it.
2. Run T1, then T2. Both become `success`. `<dir>/agent-env` contains `ANTHROPIC_API_KEY=e2e-llm-rotated` after T1 and `CODEX_API_KEY=e2e-llm-second` after T2.
3. The task logs, the output of the runner and the log of the server contain neither `e2e-llm-rotated` nor `e2e-llm-second`.
4. Stop the runner and restart the server without `use_remote_runner`.

## 7. A backup keeps the reference without the value

1. `GET /api/project/<P>/backup` gives `"harness_key":"Anthropic key"` for `Claude` and `"harness_key":"OpenAI key"` for `Codex`. The body contains neither `harness_key_id` nor `e2e-llm-rotated` nor `e2e-llm-second`.
2. Change `meta.name` to `Agent keys restored` and send the body to `POST /api/projects/restore`. The answer is `200`. In the new project `harness_key_id` of `Claude` is the ID of that project's own secret `Anthropic key`.
3. Run `Claude` in the restored project. The status becomes `error`, the log contains `API key of claude: secret "Anthropic key" is empty or not of type string`, and `<dir>/agent-env` does not exist.
