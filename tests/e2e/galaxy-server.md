# Built-in Galaxy server

Run the cases in order; they share the catalogue. `<collections>` stands for the folder of the fixture archives, `<project ID>` and `<collection ID>` are recorded during the run. To read the catalogue, open **Galaxy server** in the user menu.

Before each run of a template, empty its installed collections and requirement hashes: with no task running, delete the folder `project_<project ID>` in `tmp_path`. Otherwise the task log shows **has no changes. Skip galaxy install process.** and nothing is requested.

## Fixture

Use the English UI on a stand with a Pro plan built from the PR branch (`VUE_APP_BUILD_TYPE=pro_selfhosted`), with local execution, `ansible-core` 2.16 or later and Python 3 on the server. The catalogue is empty. Sign in as an administrator who has a Pro seat. Create a second user, `plain`, who is not an administrator and has no global role.

1. For each row run `ansible-galaxy collection init <namespace>.<name>`, set `version` and `dependencies` in its `galaxy.yml`, add `roles/hello/tasks/main.yml` with one `ansible.builtin.debug` task whose `msg` is `hello from <collection> <version>`, and run `ansible-galaxy collection build`.

   | Archive | Dependencies | Folder |
   | --- | --- | --- |
   | `demo-base-1.0.0.tar.gz` | `{}` | `<collections>` |
   | `demo-base-1.1.0.tar.gz` | `{}` | `<collections>` |
   | `acme-tools-1.0.0.tar.gz` | `{"demo.base": ">=1.0.0"}` | any other folder |
   | `demo-base-9.0.0.tar.gz` | `{}` | any other folder |

2. Start the stand-in for `galaxy.ansible.com`: `python3 tests/e2e/fixtures/galaxy_upstream.py <collections> 3199`. It answers 503 to everything while the file `<collections>/down` exists.
3. Set `"galaxy": {"enabled": true, "upstream_url": "http://127.0.0.1:3199"}` in the server configuration and start the server.
4. Create a local git repository with the three files below. "Require X" in a case means: set `name` of the only entry in `collections/requirements.yml` to X, set `    version: "<version>"` under it when the case names one and remove that line otherwise, then commit.

   ```yaml
   # collections/requirements.yml
   collections:
     - name: demo.base
   ```

   ```yaml
   # base.yml
   - hosts: localhost
     connection: local
     gather_facts: false
     roles:
       - demo.base.hello
   ```

   ```yaml
   # tools.yml
   - hosts: localhost
     connection: local
     gather_facts: false
     roles:
       - acme.tools.hello
       - demo.base.hello
   ```

5. Create a project with that repository, a static inventory `localhost ansible_connection=local`, and two Ansible templates, **Install base** (`base.yml`) and **Install tools** (`tools.yml`). Tick **Use the Semaphore Galaxy server** in both.

Wait up to one minute for a task to reach the named status. Another status, or none within a minute, is a failure: record the status and the last lines of the log.

## 1. A collection is fetched from upstream and kept

1. Require `demo.base` and run **Install base**. The task ends in `Success`. The log has `Downloading <server address>/api/galaxy/v3/artifacts/demo-base-1.1.0.tar.gz` and `hello from demo.base 1.1.0`.
2. Open **Galaxy server**. It lists one row: `demo.base`, `1.1.0`, **Cached**.

## 2. The kept copy is used while upstream is down

1. Create `<collections>/down` and run **Install base** again. The task ends in `Success` with `hello from demo.base 1.1.0`.
2. Require `demo.missing` and run **Install base**. The task ends in `Failed` within ten seconds. The log has `HTTP Code: 503` and `The upstream Galaxy server is unavailable and Semaphore has no copy of this collection`.

## 3. An uploaded collection is installed with its dependency

1. Leave upstream down. Click **Upload collection** and choose `acme-tools-1.0.0.tar.gz`. The list gets the row `acme.tools`, `1.0.0`, **Uploaded**.
2. Require `acme.tools` and run **Install tools**. The task ends in `Success`; the log installs `acme.tools:1.0.0` and `demo.base:1.1.0`.

## 4. An uploaded collection is never mixed with upstream

1. Delete `<collections>/down`. Upload `demo-base-9.0.0.tar.gz`. The list holds `demo.base` twice: `9.0.0` **Uploaded** and `1.1.0` **Cached**.
2. Require `demo.base` and run **Install base**. The log installs `demo.base:9.0.0`.
3. Require `demo.base` with `version: "1.1.0"` and run it again. The task ends in `Failed`, although upstream and the cache have that version.
4. Delete the row `9.0.0`. Require `demo.base` without a version and run it again. The log installs `demo.base:1.1.0`.

## 5. Wrong files are refused

Each row leaves the list unchanged.

| Upload | Result |
| --- | --- |
| `acme-tools-1.0.0.tar.gz` a second time | `400`, `This version of the collection already exists` |
| a JSON file | `400`, `The file is not a .tar.gz archive` |

## 6. Only administrators and running tasks have access

| Request | Result |
| --- | --- |
| `GET /api/galaxy_collections` as `plain` | `403` |
| `POST /api/galaxy_collections` with an archive as `plain` | `403` |
| `DELETE /api/galaxy_collections/<collection ID>` as `plain` | `403`, the row stays |
| `GET /api/galaxy_collections` as an administrator without a Pro seat | `403`, `The built-in Galaxy server is only available in PRO` |
| `GET /api/galaxy/v3/collections/demo/base/` without a token | `401`, `The token is not valid or its task has finished` |
| the same with the administrator's API token | `401` |

## 7. The cache stays within its limit

1. Stop the server, set `"cache_max_bytes": 1` in the `galaxy` section and start it. Delete every **Cached** row. Require `demo.base`, version `1.0.0`, and run **Install base**. The task ends in `Success`; the log has `hello from demo.base 1.0.0`.
2. Reload **Galaxy server**. There is no `demo.base` row with **Cached**, the uploaded rows are still there, and the page says `Cache: 0 KB of 1 KB`. The server log has `the collection was not cached: galaxy.cache_max_bytes leaves no room for it`.
3. Remove `cache_max_bytes` and restart the server. Reload **Galaxy server**. It says `Cache: 0 KB of 5.0 GB`.

## 8. A server that is turned off serves nothing

1. Remove `"enabled": true` from the `galaxy` section and restart the server. Reload the browser and open **Galaxy server**. The page has the alert `The Galaxy server is turned off.` and three steps, no table and no **Upload collection**. The tabs **Environment variable**, **Config file** and **Docker** of the first step show the setting for each, and the copy button copies the one shown.
2. Send `GET /api/galaxy_collections` as an administrator. The answer is `403` with `The Galaxy server is turned off`.
3. Run **Install base**. The task ends in `Failed`; the log has `Cannot use the built-in Galaxy server: The Galaxy server is turned off` and no `Downloading`.
4. Open the form of **Install base**. Under **Use the Semaphore Galaxy server** it says `The Galaxy server is turned off, so tasks of this template fail.` In the form of a new Ansible template the option is missing.
5. Stop the server, start it with `SEMAPHORE_GALAXY_ENABLED=true` and reload the browser. **Galaxy server** lists the same collections as before case 8.
