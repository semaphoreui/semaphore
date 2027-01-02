# Repository connection test

Run the cases in order: they share the project **Repo test QA**. The letters stand for IDs recorded during the run: **P** - the project, **K** - the key **Git good**, **F** - the key **Git foreign**. An API case sends JSON with content type `application/json`, as an authenticated HTTP client signed in as the user the case names.

## Fixture

Use the English UI on a stand built from the PR branch, any edition, with the default Git client (`cmd_git`) and the programs `git` and `ssh` installed on the server. Set `"audit": {"enabled": true, "instance_id": "stand"}` in the configuration. Sign in as an administrator.

1. On the machine of the Semaphore server save this script as `git-fixture.py` and keep it running with `python3 git-fixture.py`. It creates the repository `ops.git` with the branches `main` and `feature/dev` and the tag `v1.0`, serves it on port `8418` to the login `bot` with the password `e2e-password`, and accepts connections on port `8419` without ever answering. Nothing may listen on port `8417`.

   ```python
   import base64, functools, http.server, os, socket, subprocess, threading

   ROOT = "/tmp/e2e-git"
   RUN = lambda *a: subprocess.run(a, check=True)
   RUN("rm", "-rf", ROOT)
   RUN("git", "init", "-q", "-b", "main", ROOT + "/work")
   GIT = ("git", "-C", ROOT + "/work", "-c", "user.name=e2e", "-c", "user.email=e2e@example.com")
   RUN(*GIT, "commit", "-q", "--allow-empty", "-m", "first")
   RUN(*GIT, "branch", "feature/dev")
   RUN(*GIT, "tag", "v1.0")
   RUN("git", "clone", "-q", "--bare", ROOT + "/work", ROOT + "/www/ops.git")
   RUN("git", "-C", ROOT + "/www/ops.git", "update-server-info")


   class Handler(http.server.SimpleHTTPRequestHandler):
       def do_GET(self):
           want = "Basic " + base64.b64encode(b"bot:e2e-password").decode()
           if self.headers.get("Authorization") != want:
               self.send_response(401)
               self.send_header("WWW-Authenticate", 'Basic realm="git"')
               self.end_headers()
               return
           super().do_GET()


   silent = socket.create_server(("127.0.0.1", 8419))  # accepts, never answers
   handler = functools.partial(Handler, directory=ROOT + "/www")
   http.server.ThreadingHTTPServer(("127.0.0.1", 8418), handler).serve_forever()
   ```

2. Create the projects **Repo test QA** (record its ID as **P**) and **Repo test QA 2**. Add these keys.

   | Letter | Project | Name | Type | Value |
   | --- | --- | --- | --- | --- |
   | K | Repo test QA | `Git good` | **Login with password** | login `bot`, password `e2e-password` |
   | | Repo test QA | `Git bad` | **Login with password** | login `bot`, password `e2e-wrong` |
   | | Repo test QA | `Git broken` | **SSH Key** | login `git`, private key `not a key` |
   | F | Repo test QA 2 | `Git foreign` | **Login with password** | login `bot`, password `e2e-password` |

3. Create three users who are not administrators and add them to the **Team** of **Repo test QA**: `e2e-guest` as **Guest**, `e2e-runner` as **Task Runner**, `e2e-manager` as **Manager**.

After a click on **Test connection** wait for the result under the button, at most 25 seconds. No result by then is a failure. Every result also shows **Tested from the Semaphore server. A remote runner can have different network access.**

## 1. A new repository is tested before it is saved

1. In **Repo test QA** open **Repositories** and click **New Repository**. **Test connection** is disabled.
2. Enter the URL `http://127.0.0.1:8418/ops.git`, the branch `main` and the key **Git good**, and leave **Name** empty. **Test connection** is enabled.
3. Click **Test connection**. The result is **Connected. The branch or tag exists.**
4. Send `GET /api/project/<P>/repositories?sort=name&order=asc`. The list is empty.
5. Change the branch to `v1.0`. The result disappears.
6. Click **Test connection**. The result is **Connected. The branch or tag exists.**

## 2. Each failure is explained

Continue in the dialog of case 1. For each row enter the values and click **Test connection**.

| URL | Branch / Tag | Key | Result |
| --- | --- | --- | --- |
| `http://127.0.0.1:8418/ops.git` | `missing` | **Git good** | **Connected, but there is no such branch or tag.** |
| `http://127.0.0.1:8418/ops.git` | `main` | **Git bad** | **Access denied, or there is no such repository. Check the URL and the access key.** |
| `http://127.0.0.1:8418/none.git` | `main` | **Git good** | **Access denied, or there is no such repository. Check the URL and the access key.** |
| `http://127.0.0.1:8417/ops.git` | `main` | **Git good** | **Can not connect to the server. Check the address, the network and the TLS certificate.** |
| `http://127.0.0.1:8418/ops.git` | `main` | **Git broken** | **The access key can not be read. Check it in the Key Store.** |
| `ssh://git@127.0.0.1:8417/ops.git` | `main` | **Git good** | **Can not connect to the server. Check the address, the network and the TLS certificate.** |
| `http://127.0.0.1:8419/ops.git` | `main` | **Git good** | **The server did not answer in time.** It comes 15 to 20 seconds after the click: the limit itself is under test. |

Search the log of the Semaphore server for `e2e-password` and `e2e-wrong`. Neither is there.

## 3. A local repository has no button

1. In the same dialog enter the URL `/srv/ops`. **Test connection** is not shown.
2. Enter the URL `file:///srv/ops.git`. **Test connection** is not shown.

## 4. A failed test does not stop saving, and a test does not save

1. In the same dialog enter the name `Ops`, the URL `http://127.0.0.1:8417/ops.git`, the branch `main` and the key **Git good**. Click **Test connection**. The result starts with **Can not connect to the server.**
2. Click **Create**. The dialog closes and the list shows **Ops**.
3. Click the pencil of **Ops**, change the URL to `http://127.0.0.1:8418/ops.git` and click **Test connection**. The result is **Connected. The branch or tag exists.**
4. Click **Cancel**. The list of repositories in the API still has the URL `http://127.0.0.1:8417/ops.git`.

## 5. The API rejects what can not be tested

Send `POST /api/project/<P>/repositories/test` as the administrator with `{"git_url": "http://127.0.0.1:8418/ops.git", "git_branch": "main", "ssh_key_id": <K>}`, changed as the table says.

| Change | Status | Body |
| --- | --- | --- |
| none | `200` | `{"status":"ok","branches":["feature/dev","main"],"tags":["v1.0"]}` |
| `git_branch` is `missing` | `200` | `{"status":"branch_not_found","branches":["feature/dev","main"],"tags":["v1.0"]}` |
| `git_branch` is empty | `200` | `{"status":"ok","branches":["feature/dev","main"],"tags":["v1.0"]}` |
| `ssh_key_id` is F | `404` | empty |
| `git_url` is `/srv/ops`, `./ops`, `.` or `file:///srv/ops.git` | `400` | `{"error":"A local repository can not be tested"}` |
| `git_url` is `--upload-pack=x` | `400` | `{"error":"repository url is invalid"}` |
| `git_url` is empty | `400` | `{"error":"repository url can't be empty"}` |
| `git_branch` is `a..b` | `400` | `{"error":"repository branch name is invalid"}` |

## 6. Only a role that manages resources can test

Send the unchanged request of case 5 as each user.

| User | Status |
| --- | --- |
| `e2e-guest` | `403` |
| `e2e-runner` | `403` |
| `e2e-manager` | `200`, the `status` is `ok` |

## 7. A test is recorded in the audit log

1. Read the rows of the table `audit_event` with the `event_code` `resource.repository` and the `action` `test`. There is one for each test and each loaded list of branches that answered `200`, and none for the rejected requests of cases 5 and 6.
2. The row of the **Git bad** test has the target type `credential`, the target name `Git bad` and the metadata `{"git_url":"http://127.0.0.1:8418/ops.git","status":"auth_failed"}`.
3. The row of the `ssh` test has the `git_url` `ssh://127.0.0.1:8417/ops.git`: the user of the URL is removed. No row holds `e2e-password` or `e2e-wrong`.

## 8. The branch is chosen from a list

Open the developer tools of the browser to count the requests to `/repositories/test`.

1. In **Repo test QA** click **New Repository**. The fields go in this order: **Name**, **URL or path**, **Access Key**, **Branch / Tag**, **Single checkout for all templates**.
2. Click **Branch / Tag**. The list says **Fill in the URL and the access key to choose from a list. You can also type the name.** There is no request.
3. Enter the URL `http://127.0.0.1:8418/ops.git` and the key **Git good**. There is no request.
4. Click **Branch / Tag**. There is one request, and the list shows **Branches** with `feature/dev` and `main`, then **Tags** with `v1.0`.
5. Choose `feature/dev`. It is in the field. Open the list again: it is the same, with no new request.
6. Type `v1`. The list shows only **Tags** with `v1.0`.
7. Type `zzz`. The list says **Connected, but there is no such branch or tag.** Press Tab: the field keeps `zzz`.
8. Choose the key **Git bad** and click **Branch / Tag**. There is one request, and the list says **Access denied, or there is no such repository. Check the URL and the access key.** Type `main` and press Tab: the field has `main`.
9. Choose the key **Git good**, enter the URL `http://127.0.0.1:8419/ops.git` and click **Branch / Tag**. The list says **Loading branches and tags…** and, within 25 seconds, **The server did not answer in time.**
10. Enter the URL `file:///srv/ops.git` and click **Branch / Tag**. No list opens and there is no request.
11. Click **Cancel** and stop `git-fixture.py` with Ctrl+C in its terminal.
