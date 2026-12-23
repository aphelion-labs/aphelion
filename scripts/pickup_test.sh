#!/usr/bin/env bash
# Tests when a tick of scripts/pickup.sh starts an APPLY run in the worktree an
# earlier run of the issue left behind (ADR 0010).
#
# usage: scripts/pickup_test.sh
#
# Each case is one --dry-run tick, which only logs, of a copy of the driver in a
# throwaway repository. The driver's PATH is one directory that holds links to
# the tools it needs and, as gh, a link to this file (see the dispatch below), so
# the real gh and claude cannot be reached.
set -euo pipefail

issue=7

# --- fake --------------------------------------------------------------------
# gh, for the one call a dry run makes: list the open issues with a label. The
# only issue has the labels in $ISSUE_LABELS.
fake_gh() {
  [ "$1 $2 $4" = "api --paginate --jq" ] || { echo "fake gh: unexpected call: $*" >&2; exit 1; }
  local asked=${3#*&labels=} filter=$5
  jq -n --argjson n "$issue" --arg l "$ISSUE_LABELS" --arg a "${asked%%&*}" \
    '[{number: $n, labels: ($l | split(" ") | map({name: .}))} | select(any(.labels[]; .name == $a))]' \
    | jq -r "$filter"
}

case "${0##*/}" in
  gh) fake_gh "$@"; exit ;;
esac

# --- harness -----------------------------------------------------------------
# Inside a git hook, git exports GIT_DIR and others; they would point the
# commands below at the real clone.
# shellcheck disable=SC2046
unset $(git rev-parse --local-env-vars)

scripts=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

mkdir "$tmp/bin"
for tool in bash cat dirname env git jq mkdir; do
  ln -s "$(command -v "$tool")" "$tmp/bin/$tool"
done
ln -s "$scripts/pickup_test.sh" "$tmp/bin/gh"

clone=$tmp/clone
state=$clone/.git/aphelion/$issue.json
git init -q "$clone"
mkdir -p "$clone/scripts" "$clone/.worktrees/$issue-fix-it" "$(dirname "$state")"
cp "$scripts/pickup.sh" "$clone/scripts/"

failed=0

# run_case <name> <mode:status of the last run, or none> <labels> <log line, a pattern>
run_case() {
  local name=$1 last=$2 want="pickup: #$issue: $4" got rc=0
  rm -f "$state"
  if [ "$last" != none ]; then
    jq -n --arg m "${last%:*}" --arg s "${last#*:}" '{mode: $m, status: $s}' >"$state"
  fi
  PATH=$tmp/bin ISSUE_LABELS=$3 "$clone/scripts/pickup.sh" --dry-run >"$tmp/log" 2>&1 || rc=$?
  got=$(grep "#$issue:" "$tmp/log" || true)
  # shellcheck disable=SC2053
  if [ "$rc" -eq 0 ] && [[ $got == $want ]]; then
    echo "ok: $name"
  else
    failed=1
    printf 'FAIL: %s\n  want: exit 0, %s\n  got:  exit %s, %s\n' "$name" "$want" "$rc" "$got"
    sed 's/^/  | /' "$tmp/log"
  fi
}

run_case "ready after a successful propose" \
  propose:succeeded "status:ready" "starting apply run *"
run_case "ready after a blocked apply" \
  apply:blocked "status:ready" "starting apply run *"
run_case "ready after a blocked apply, but still labelled blocked" \
  apply:blocked "status:ready status:blocked" "blocked; skipped"
run_case "ready after a successful apply" \
  apply:succeeded "status:ready" "worktree exists (*); skipped"
run_case "ready after a failed apply" \
  apply:failed "status:ready" "worktree exists (*); skipped"
run_case "ready with no state file" \
  none "status:ready" "worktree exists (*); skipped"

exit "$failed"
