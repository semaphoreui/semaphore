# Built-in Galaxy server (Pro)

Semaphore serves the read-only part of the Galaxy v3 API that `ansible-galaxy collection install` uses. It
passes requests to an upstream server (`galaxy.upstream_url`, default `https://galaxy.ansible.com`), keeps
every collection it downloads and serves the copy while the upstream is down. Admins upload their own.

Status (2026-12-29): collections only. The public repo has the tables (migration 2.21.20), interfaces,
stubs, UI and the task side; the server is in `pro_impl/services/galaxy`, `pro_impl/api/galaxy.go`.

## Decisions and why

- **Off by default** (`galaxy.enabled`, `SEMAPHORE_GALAXY_ENABLED`), and only the file or the environment turns
  it on. While it is off, the page shows how to turn it on, both APIs answer 403 and a task that needs the
  server fails instead of using a public one.
- **Opt-in per template** (`use_galaxy_server`). `ANSIBLE_GALAXY_SERVER_LIST` replaces the servers of a
  repository's own `ansible.cfg`, so it cannot be on for everybody. Only the collection step gets it.
- **Semaphore is the only server listed.** With several, `ansible-galaxy` merges their versions.
- **An uploaded `namespace.name` hides the upstream and the cache** in all versions: otherwise somebody could
  publish a higher version of a private name (dependency confusion). The name is not sent upstream either.
- **Archives live in the database** in 1 MB chunks: every HA node sees them, there is no shared storage.
- **The cache is limited** (`galaxy.cache_max_bytes`, 5 GiB); uploads neither count nor are removed. A write
  takes the row lock of `galaxy_cache_state`, so nodes evict and insert one after another. `last_accessed`
  moves at most once an hour, and a copy used within two hours is never removed: that protects running
  downloads without a lease. With no room the checked archive is sent and not kept.
- **A task gets its own token**; only its SHA-256 is stored. It works for an hour at most and dies with the task.
- **An archive is stored and checked before it is sent**, so a wrong checksum never reaches a client.
- After a failed request the upstream is left alone for 30 s, per node.

## Traps

- ⚠️ `cropTrailingSlashMiddleware` removes the final slash before the router, and `ansible-galaxy` always
  sends one. A router-level test does not see it: the routes match both forms (2026-12-29).
- ⚠️ Answer 503, not 502, when nothing can be served: the client repeats a 502 for about a minute.
- `download_url` must be absolute: `ansible-core` before 2.17 does not resolve it.
- The saved requirements hash also holds the server, so switching the setting installs again. Uploading or
  deleting a collection does not: unchanged requirements are still skipped.
- `ansible-galaxy` has no option for a CA. `runner.connection.server_ca_cert_file` reaches it as a temporary
  `SSL_CERT_FILE` with the system's certificates in it, because that variable replaces them.
- `updated_at` always moves, because the client caches the version list by it.

## Open

- Roles need the v1 API, and their archives are downloaded without a token.
- A runner older than the server ignores `galaxy_token` and uses its usual servers.
- `runner.connection.skip_tls_verify` is not passed on: collections need a certificate that can be checked.
- A server with TLS and no `web_host` sends its own tasks to `https://127.0.0.1`, which its certificate
  rarely covers. Set `web_host`.
- Docker and Kubernetes executors do not install Galaxy requirements at all.
- Collection signatures are not passed on.
- `galaxy.ansible.com` itself was not tried: it answered 503 to everything while this was built.
