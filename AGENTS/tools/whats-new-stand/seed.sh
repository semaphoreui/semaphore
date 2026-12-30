#!/bin/bash
# Seed the stand: user "user1" (not an administrator), project "Whats New QA" with user1 as a
# member, a local bash repository with one template and one finished task. Works against the
# released binary too, so the data can exist before the upgrade. Writes the ids to ids.json.
# Idempotent.
set -euo pipefail
ROOT=$(cd "$(dirname "$0")/../../.." && pwd)
DIR=${WHATS_NEW_STAND_DIR:-$ROOT/AGENTS/tmp/whats-new-stand}
BASE=http://127.0.0.1:${WHATS_NEW_STAND_PORT:-3105}
JAR=$DIR/cookies.txt
REPO_PATH=$DIR/repo
rm -f "$JAR"

api() { local m=$1 p=$2 d=${3:-}
  if [ -n "$d" ]; then curl -sf -b "$JAR" -c "$JAR" -X "$m" -H 'Content-Type: application/json' -d "$d" "$BASE/api$p"
  else curl -sf -b "$JAR" -c "$JAR" -X "$m" "$BASE/api$p"; fi; }
jid() { python3 -c 'import sys,json;print(json.load(sys.stdin)["id"])'; }
find_by() { python3 -c "import sys,json
field, value = sys.argv[1], sys.argv[2]
ids=[t['id'] for t in json.load(sys.stdin) if t[field]==value]; print(ids[0] if ids else '')" "$1" "$2"; }

if [ ! -d "$REPO_PATH/.git" ]; then
  mkdir -p "$REPO_PATH"
  printf '#!/bin/bash\necho ok\n' > "$REPO_PATH/ok.sh"
  chmod +x "$REPO_PATH/ok.sh"
  git -C "$REPO_PATH" init -q -b main
  git -C "$REPO_PATH" add ok.sh
  git -C "$REPO_PATH" -c user.name=stand -c user.email=stand@example.com commit -q -m init
fi

api POST /auth/login '{"auth":"admin","password":"admin123"}' > /dev/null

ADMIN=$(api GET /users | find_by username admin)
USER1=$(api GET /users | find_by username user1)
[ -n "$USER1" ] || USER1=$(api POST /users '{"name":"User One","username":"user1","email":"user1@example.com","password":"user1pass1","admin":false,"alert":false}' | jid)
# The password is set by a second request in releases where POST /users ignores it.
api POST "/users/$USER1/password" '{"password":"user1pass1"}' > /dev/null || true

PID=$(api GET /projects | find_by name "Whats New QA")
[ -n "$PID" ] || PID=$(api POST /projects '{"name":"Whats New QA"}' | jid)
api POST "/project/$PID/users" "{\"user_id\":$USER1,\"role\":\"manager\"}" > /dev/null 2>&1 || true

KEY=$(api GET "/project/$PID/keys" | find_by name none)
[ -n "$KEY" ] || KEY=$(api POST "/project/$PID/keys" "{\"project_id\":$PID,\"name\":\"none\",\"type\":\"none\"}" | jid)
REPO=$(api GET "/project/$PID/repositories" | find_by name local)
[ -n "$REPO" ] || REPO=$(api POST "/project/$PID/repositories" "{\"project_id\":$PID,\"name\":\"local\",\"git_url\":\"$REPO_PATH\",\"git_branch\":\"main\",\"ssh_key_id\":$KEY}" | jid)
INV=$(api GET "/project/$PID/inventory" | find_by name local)
[ -n "$INV" ] || INV=$(api POST "/project/$PID/inventory" "{\"project_id\":$PID,\"name\":\"local\",\"type\":\"static\",\"inventory\":\"localhost ansible_connection=local\",\"ssh_key_id\":$KEY}" | jid)
TPL=$(api GET "/project/$PID/templates" | find_by name ok)
[ -n "$TPL" ] || TPL=$(api POST "/project/$PID/templates" "{\"project_id\":$PID,\"name\":\"ok\",\"app\":\"bash\",\"playbook\":\"ok.sh\",\"repository_id\":$REPO,\"inventory_id\":$INV,\"environment_ids\":[],\"type\":\"\"}" | jid)

TASK=$(api GET "/project/$PID/tasks/last" | python3 -c 'import sys,json; t=json.load(sys.stdin); print(t[0]["id"] if t else "")')
if [ -z "$TASK" ]; then
  TASK=$(api POST "/project/$PID/tasks" "{\"template_id\":$TPL}" | jid)
  for _ in $(seq 1 60); do
    status=$(api GET "/project/$PID/tasks/$TASK" | python3 -c 'import sys,json;print(json.load(sys.stdin)["status"])')
    case "$status" in success|error|stopped) break ;; esac
    python3 -c 'import time; time.sleep(0.5)'
  done
  echo "task $TASK: $status"
fi

printf '{"admin": %s, "user1": %s, "project": %s, "template": %s, "task": %s}\n' "$ADMIN" "$USER1" "$PID" "$TPL" "$TASK" > "$DIR/ids.json"
cat "$DIR/ids.json"
