#!/bin/bash
# The whole check of the "What's new" dialog on a community build, from an empty stand: the
# released binary creates the users, then this work copy replaces it as 2.21.0 and as the patch
# 2.21.1, then the modes and a new installation. Prints PASS/FAIL per check and a total.
#   run.sh [--no-build]     --no-build reuses the binaries built by an earlier run
set -uo pipefail
ROOT=$(cd "$(dirname "$0")/../../.." && pwd)
S=$ROOT/AGENTS/tools/whats-new-stand
DIR=${WHATS_NEW_STAND_DIR:-$ROOT/AGENTS/tmp/whats-new-stand}
OLD=${WHATS_NEW_OLD_TAG:-v2.20.24}
export NODE_PATH=${NODE_PATH:-$HOME/.npm/_npx/9833c18b2d85bc59/node_modules}
failed=0

phase() { echo "== $1"; node "$S/check.cjs" "$1" || failed=1; }

"$S/stand.sh" stop > /dev/null
if [ "${1:-}" != --no-build ]; then
  "$S/stand.sh" build 2.21.0 2.21.1 || exit 1
fi
[ -x "$DIR/semaphore-$OLD" ] || "$S/stand.sh" old "$OLD" || exit 1
"$S/stand.sh" reset

echo "== before the upgrade ($OLD)"
"$S/stand.sh" start "$OLD" && "$S/seed.sh" || exit 1
"$S/stand.sh" seen | sed 's/^/stored before the upgrade: /'
"$S/stand.sh" stop

"$S/stand.sh" start 2.21.0 || exit 1
for p in upgrade reopen upsell task-link api new-user delete-user gestures shots; do phase "$p"; done
"$S/stand.sh" stop

"$S/stand.sh" start 2.21.1 || exit 1
phase patch
"$S/stand.sh" stop

"$S/stand.sh" start 2.21.1 off || exit 1
phase mode-off
"$S/stand.sh" stop

"$S/stand.sh" start 2.21.1 current_plan || exit 1
phase mode-current-plan
"$S/stand.sh" stop

echo "== a new installation"
(
  export WHATS_NEW_STAND_DIR=$DIR/fresh WHATS_NEW_STAND_PORT=3106
  mkdir -p "$WHATS_NEW_STAND_DIR"
  cp "$DIR/semaphore-2.21.0" "$WHATS_NEW_STAND_DIR/"
  "$S/stand.sh" stop > /dev/null
  "$S/stand.sh" reset > /dev/null
  "$S/stand.sh" start 2.21.0 && "$S/seed.sh" > /dev/null && node "$S/check.cjs" fresh
  code=$?
  "$S/stand.sh" stop > /dev/null
  exit $code
) || failed=1

[ $failed = 0 ] && echo "ALL PASSED" || echo "SOME FAILED"
exit $failed
