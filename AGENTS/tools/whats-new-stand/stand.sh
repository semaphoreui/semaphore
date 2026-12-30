#!/bin/bash
# The throwaway stand of the "What's new" dialog: Semaphore from this work copy on 127.0.0.1:3105
# (never on another interface), built as any release you name, on its own SQLite database. Data
# in AGENTS/tmp/whats-new-stand (git-ignored).
#   stand.sh build [--pro] <version>...   web UI once, then one binary per version (2.21.0 2.21.1)
#   stand.sh old <tag>                    download a released binary (v2.20.24) as the "before"
#   stand.sh start <binary> [mode]        migrate and start; mode = all | current_plan | off
#   stand.sh stop | status | log [n] | reset
#   stand.sh user <login> <password> [--admin]   add a user with the binary that runs now
#   stand.sh seen                         the whatsNew rows of the option table
set -euo pipefail
ROOT=$(cd "$(dirname "$0")/../../.." && pwd)
DIR=${WHATS_NEW_STAND_DIR:-$ROOT/AGENTS/tmp/whats-new-stand}
PORT=${WHATS_NEW_STAND_PORT:-3105}
BASE=http://127.0.0.1:$PORT
CFG=$DIR/config.json
IMPORT=github.com/semaphoreui/semaphore

up() { curl -sf -o /dev/null "$BASE/api/ping"; }

wait_up() {
  for _ in $(seq 1 40); do up && return 0; python3 -c 'import time; time.sleep(0.5)'; done
  return 1
}

# config.json once (random keys, mode 600). Loopback only: the stand has a known admin password.
write_config() {
  mkdir -p "$DIR/tmp"
  python3 - "$DIR" "$CFG" "$PORT" <<'PY'
import base64, json, os, sys
d, cfg, port = sys.argv[1], sys.argv[2], sys.argv[3]
if os.path.exists(cfg):
    c = json.load(open(cfg))
else:
    key = lambda: base64.b64encode(os.urandom(32)).decode()
    c = {"sqlite": {"host": f"{d}/database.sqlite"}, "dialect": "sqlite",
         "tmp_path": f"{d}/tmp", "cookie_hash": key(), "cookie_encryption": key(),
         "access_key_encryption": key()}
c["interface"] = "127.0.0.1"
c["port"] = f":{port}"
fd = os.open(cfg, os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o600)
with os.fdopen(fd, "w") as f:
    json.dump(c, f, indent=2)
PY
}

running_binary() { [ -f "$DIR/server.bin" ] && cat "$DIR/server.bin"; }

case "${1:-status}" in
  build)
    shift
    edition=oss
    if [ "${1:-}" = --pro ]; then edition=pro; shift; fi
    [ $# -gt 0 ] || { echo "usage: $0 build [--pro] <version>..." >&2; exit 2; }
    mkdir -p "$DIR"
    if [ $edition = pro ]; then
      [ -f "$ROOT/go.work" ] || { echo "a Pro build needs go.work pointing at pro_impl" >&2; exit 1; }
      build_type=pro_selfhosted; gowork=
    else
      build_type=; gowork=off
    fi
    (cd "$ROOT/web" && VUE_APP_BUILD_TYPE=$build_type npm run build > "$DIR/web-build-$edition.log" 2>&1) \
      || { echo "web build failed: $DIR/web-build-$edition.log" >&2; exit 1; }
    git -C "$ROOT" checkout -- api/public/.gitkeep   # the Vite build empties api/public
    for version in "$@"; do
      bin=$DIR/semaphore-$version$([ $edition = pro ] && echo -pro || true)
      (cd "$ROOT" && GOWORK=$gowork go build -tags netgo \
        -ldflags "-X $IMPORT/util.Ver=$version -X $IMPORT/util.Commit=$(git -C "$ROOT" log --pretty=format:%h -n 1)" \
        -o "$bin" ./cli > "$DIR/go-build.log" 2>&1) || { echo "go build failed: $DIR/go-build.log" >&2; exit 1; }
      echo "built $bin"
    done ;;
  old)
    tag=${2:?usage: $0 old <tag>}
    mkdir -p "$DIR/old-$tag"
    gh release download "$tag" -R semaphoreui/semaphore -D "$DIR/old-$tag" --clobber \
      -p "semaphore_${tag#v}_$(uname -s | tr '[:upper:]' '[:lower:]')_$(uname -m | sed 's/x86_64/amd64/').tar.gz"
    tar -xzf "$DIR/old-$tag"/*.tar.gz -C "$DIR/old-$tag" semaphore
    mv "$DIR/old-$tag/semaphore" "$DIR/semaphore-$tag"
    rm -rf "$DIR/old-$tag"
    echo "downloaded $DIR/semaphore-$tag" ;;
  start)
    name=${2:?usage: $0 start <binary> [mode]}
    bin=$DIR/semaphore-$name
    [ -x "$bin" ] || { echo "no binary $bin, run: $0 build $name" >&2; exit 1; }
    if up; then echo "already up at $BASE, run: $0 stop" >&2; exit 1; fi
    write_config
    cd "$DIR"
    "$bin" migrate --config "$CFG" > migrate.log 2>&1
    "$bin" user get --login admin --config "$CFG" > /dev/null 2>&1 \
      || "$bin" user add --admin --login admin --name Admin --email admin@example.com --password admin123 --config "$CFG" > /dev/null
    # The mode comes from the environment, so one config serves every mode.
    if [ -n "${3:-}" ]; then export SEMAPHORE_WHATS_NEW_MODE=$3; fi
    nohup "$bin" server --config "$CFG" > server.log 2>&1 &
    echo $! > server.pid
    echo "$bin" > server.bin
    wait_up && echo "stand: up at $BASE ($name, mode ${3:-default}, pid $(cat server.pid))" ;;
  stop)
    [ -f "$DIR/server.pid" ] && kill "$(cat "$DIR/server.pid")" 2>/dev/null || true
    rm -f "$DIR/server.pid"
    for _ in $(seq 1 20); do up || break; python3 -c 'import time; time.sleep(0.25)'; done
    echo "stand: stopped" ;;
  status) up && echo "stand: up at $BASE ($(basename "$(running_binary)"))" || { echo "stand: down"; exit 1; } ;;
  log) tail -n "${2:-50}" "$DIR/server.log" ;;
  reset)
    up && { echo "stop the stand first" >&2; exit 1; }
    rm -f "$DIR"/database.sqlite* "$DIR/config.json"
    echo "stand: database and config removed" ;;
  user)
    bin=$(running_binary) || { echo "start the stand first" >&2; exit 1; }
    login=${2:?usage: $0 user <login> <password> [--admin]}
    "$bin" user add ${4:+--admin} --login "$login" --name "$login" --email "$login@example.com" \
      --password "${3:?password}" --config "$CFG" ;;
  seen)
    sqlite3 "$DIR/database.sqlite" \
      "select o.key, o.value, u.username from option o left join user u on o.key = 'user' || u.id || '.whatsNew.seenVersion' where o.key like 'user%.whatsNew.seenVersion' order by o.key" ;;
  *) echo "usage: $0 {build [--pro] <version>...|old <tag>|start <binary> [mode]|stop|status|log [n]|reset|user <login> <password> [--admin]|seen}" >&2; exit 2 ;;
esac
