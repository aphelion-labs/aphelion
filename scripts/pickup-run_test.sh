#!/usr/bin/env bash
# Tests how scripts/pickup-run.sh records the end of a run (ADR 0010): exit
# code, state file status, the issue's status:* labels and the driver's comments.
#
# usage: scripts/pickup-run_test.sh
#
# Each case runs a copy of the driver in a throwaway repository with a local
# bare origin. The driver's PATH is one directory that holds links to the tools
# it needs and, as gh and claude, links to this file (see the dispatch below),
# so the real gh and claude cannot be reached.
set -euo pipefail

issue=7
# Time limit and grace period of the time limit cases, kept short so the suite
# stays fast; the fake claude's hang outlasts both by far.
test_limit=1s test_grace=1s hang_seconds=60

# --- fakes -------------------------------------------------------------------
# gh, for the calls the driver makes. The issue and its PR are files in
# $CASE_DIR: labels.json, comments, and draft (true or false; absent: no PR).
fake_gh() {
  local call="$1 $2" fields='' filter=. add='' remove='' body='' data
  shift 2
  while [ "$#" -gt 0 ]; do
    case "$1" in
      --json) fields=$2; shift ;;
      --jq) filter=$2; shift ;;
      --add-label) add=$2; shift ;;
      --remove-label) remove=$2; shift ;;
      --body) body=$2; shift ;;
    esac
    shift
  done
  case "$call" in
    "issue view")
      data=$(jq --argjson n "$issue" \
        '{number: $n, title: "Fix it", state: "OPEN", labels: map({name: .})}' "$CASE_DIR/labels.json") ;;
    "issue edit")
      data=$(jq --arg a "$add" --arg r "$remove" \
        '. - ($r | split(",")) + ($a | split(",")) | unique' "$CASE_DIR/labels.json")
      printf '%s\n' "$data" >"$CASE_DIR/labels.json"
      return ;;
    "issue comment")
      # One line per comment, so they can be counted.
      printf '%s: %s\n' "$call" "${body//$'\n'/ }" >>"$CASE_DIR/comments"
      return ;;
    "pr list")
      data='[]'
      if [ -f "$CASE_DIR/draft" ]; then
        data=$(git -C "$CASE_DIR/origin.git" rev-list "main..$issue-fix-it" \
          | jq -Rn --argjson d "$(cat "$CASE_DIR/draft")" \
            '[{number: 8, url: "https://example.invalid/pull/8", isDraft: $d, commits: [inputs | {oid: .}]}]')
      fi ;;
    *) echo "fake gh: unexpected call: $call" >&2; exit 1 ;;
  esac
  # Like the real gh, return only the fields asked for.
  jq --arg f ",$fields," '
    def asked: with_entries(select(.key as $k | $f | contains(",\($k),")));
    if type == "array" then map(asked) else asked end' <<<"$data" | jq -rc "$filter"
}

# claude -p <prompt> ...: does the steps in $AGENT_STEPS, in the worktree the
# driver starts it in.
fake_claude() {
  local step prompt=$2
  # Without this, claude -p stops a subagent that works for more than 10 minutes.
  [ "${CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS:-}" = 0 ] \
    || { echo "fake claude: background work is capped" >&2; exit 1; }
  for step in $AGENT_STEPS; do
    case "$step" in
      commit) echo work >>work.txt; git add work.txt; git commit -q -m "feat: work" ;;
      push) git push -q --force-with-lease origin HEAD ;;
      # main gains a commit, then the branch is rebased onto it.
      rebase)
        git -C "$CASE_DIR/origin.git" update-ref refs/heads/main \
          "$(git -C "$CASE_DIR/origin.git" commit-tree -p main -m "chore: move main" 'main^{tree}')"
        git fetch -q origin main
        git rebase -q origin/main ;;
      draft-pr) echo true >"$CASE_DIR/draft" ;;
      # An apply agent opens a PR only if the prompt says so.
      draft-pr-if-told)
        [[ $prompt == *"gh pr create --draft"* ]] || { echo "fake claude: not told to open a PR" >&2; exit 1; }
        echo true >"$CASE_DIR/draft" ;;
      ready) echo false >"$CASE_DIR/draft" ;;
      label:*) gh issue edit "$issue" --add-label "status:${step#label:}" ;;
      crash) exit 1 ;;
      # Never exits on its own: the cases that use it set a time limit far
      # below $hang_seconds.
      hang) sleep "$hang_seconds" ;;
      # Also ignores the request to stop, and so does its child, which inherits
      # the ignored signal. uutils timeout force-kills only claude.
      hang-ignoring-term)
        trap '' TERM
        sleep "$hang_seconds" &
        echo "$!" >"$CASE_DIR/child"
        wait ;;
      # Ctrl-C in the driver's terminal: it goes to the driver's process group.
      # What claude starts must still see such a signal: bash cannot trap one that
      # was ignored when it started, so this very test would fail in a run.
      ctrl-c)
        [ "$((0x$(awk '/^SigIgn/ { print $2 }' "/proc/$$/status") & 1 << (2 - 1)))" -eq 0 ] \
          || { echo "fake claude: started with SIGINT ignored" >&2; exit 1; }
        read -r _ _ _ _ group _ <"/proc/$(jq -r .pid "$CASE_DIR/clone/.git/aphelion/$issue.json")/stat"
        kill -INT -- "-$group" ;;
      # Killed from outside, as an out-of-memory kill would be.
      killed) kill -KILL "$$" ;;
      *) echo "fake claude: unknown step $step" >&2; exit 1 ;;
    esac
  done >&2
  echo '{"result": "last message", "is_error": false}'
}

case "${0##*/}" in
  gh) fake_gh "$@"; exit ;;
  claude) fake_claude "$@"; exit ;;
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
for tool in awk bash cat chmod date dirname env git grep hostname jq mkdir mktemp mv sed sleep timeout tr; do
  ln -s "$(command -v "$tool")" "$tmp/bin/$tool"
done
ln -s "$scripts/pickup-run_test.sh" "$tmp/bin/gh"
ln -s "$scripts/pickup-run_test.sh" "$tmp/bin/claude"

# No user or system git config, so signing and global hooks stay out.
export HOME=$tmp GIT_CONFIG_NOSYSTEM=1
export GIT_AUTHOR_NAME=test GIT_AUTHOR_EMAIL=test@example.invalid
export GIT_COMMITTER_NAME=test GIT_COMMITTER_EMAIL=test@example.invalid
unset XDG_CONFIG_HOME
# A pickup run that runs this test has it set, which would hide a driver that
# does not set it.
unset CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS

# drive <mode> <agent steps>: one driver run in the current case.
drive() {
  PATH=$tmp/bin AGENT_STEPS=$2 APHELION_RUN_ID=$1-run "$CASE_DIR/clone/scripts/pickup-run.sh" "$1" "$issue"
}

failed=0

# run_case <name> <mode> <agent steps> <exit code> <state> <status labels> <driver comments> [<comment pattern>]
# The optional pattern is an extended regex that one of the driver's comments
# must match.
run_case() {
  local name=$1 mode=$2 agent=$3 want="exit $4, state $5, labels $6, comments $7" got rc=0 clone
  [ -z "${8:-}" ] || want="$want, a comment matches $8"
  CASE_DIR=$(mktemp -d "$tmp/case.XXXXXX")
  export CASE_DIR
  clone=$CASE_DIR/clone
  git init -q --bare -b main "$CASE_DIR/origin.git"
  git init -q -b main "$clone"
  git -C "$clone" remote add origin "$CASE_DIR/origin.git"
  mkdir "$clone/scripts" "$clone/.githooks"
  cp "$scripts/pickup-run.sh" "$scripts/setup-hooks.sh" "$clone/scripts/"
  # The grace period is a constant, not a setting; shorten it in the copy.
  sed -i "s/^kill_after=3m\$/kill_after=$test_grace/" "$clone/scripts/pickup-run.sh"
  grep -qx "kill_after=$test_grace" "$clone/scripts/pickup-run.sh" \
    || { echo "pickup-run_test: no kill_after=3m line in pickup-run.sh" >&2; exit 1; }
  # setup-hooks.sh needs a file here, committed as executable or its chmod
  # leaves the worktree dirty. Not the real hooks: pre-push runs go.
  touch "$clone/.githooks/none"
  chmod +x "$clone/.githooks/none"
  git -C "$clone" add .
  git -C "$clone" commit -q -m "chore: start"
  git -C "$clone" push -q origin main

  echo '["type:fix"]' >"$CASE_DIR/labels.json"
  # An apply follows the propose run that left its worktree and draft PR, unless
  # the ticket needs no spec.
  if [ "$mode" = apply ] && [ -z "${NO_SPEC:-}" ]; then
    drive propose "commit push draft-pr" >"$CASE_DIR/propose.log" 2>&1
  fi
  echo '["type:fix", "status:in-progress"]' >"$CASE_DIR/labels.json"
  : >"$CASE_DIR/comments"

  # In a process group of its own, as pickup.sh and a terminal both start it.
  set -m
  drive "$mode" "$agent" >"$CASE_DIR/log" 2>&1 </dev/null &
  set +m
  wait "$!" || rc=$?
  got="exit $rc, state $(jq -r .status "$clone/.git/aphelion/$issue.json")"
  got="$got, labels $(jq -r 'map(select(startswith("status:"))) | join(" ")' "$CASE_DIR/labels.json")"
  got="$got, comments $(grep -c . "$CASE_DIR/comments" || true)"
  if [ -n "${8:-}" ] && grep -qE "$8" "$CASE_DIR/comments"; then
    got="$got, a comment matches $8"
  fi
  if [ -f "$CASE_DIR/child" ] && kill -KILL "$(cat "$CASE_DIR/child")" 2>/dev/null; then
    got="$got, a process was left behind"
  fi
  if [ "$got" = "$want" ]; then
    echo "ok: $name"
  else
    failed=1
    printf 'FAIL: %s\n  want: %s\n  got:  %s\n' "$name" "$want" "$got"
    sed 's/^/  | /' "$CASE_DIR/log"
  fi
}

run_case "apply blocked by the agent" \
  apply "label:blocked" 1 blocked status:blocked 0
run_case "apply with the PR still a draft" \
  apply "commit push" 1 blocked status:blocked 1
run_case "apply with the PR ready but no new commit" \
  apply "ready label:in-review" 1 blocked status:blocked 1
run_case "apply with the PR ready but only a rebase" \
  apply "rebase push ready label:in-review" 1 blocked status:blocked 1
run_case "apply done, with a leftover status label" \
  apply "label:spec-review commit push ready label:in-review" 0 succeeded status:in-review 0
run_case "apply done after a rebase" \
  apply "commit rebase push ready label:in-review" 0 succeeded status:in-review 0
run_case "apply crashed, with a leftover status label" \
  apply "label:spec-review crash" 1 failed status:blocked 1
# Bash exports an assignment before a function call to the commands it runs.
NO_SPEC=1 run_case "apply without a propose run opens the PR itself" \
  apply "commit push draft-pr-if-told ready label:in-review" 0 succeeded status:in-review 0
APHELION_MAX_RUNTIME=$test_limit run_case "apply stopped at the time limit" \
  apply "commit hang" 1 blocked status:blocked 1 \
  "time limit of $test_limit.*stopped when asked.*Worktree left for inspection: \`[^\`]*/\.worktrees/$issue-fix-it\`"
APHELION_MAX_RUNTIME=$test_limit run_case "apply force-killed after the grace period" \
  apply "commit hang-ignoring-term" 1 blocked status:blocked 1 \
  "time limit of $test_limit.*force-killed $test_grace later.*Worktree left for inspection: \`[^\`]*/\.worktrees/$issue-fix-it\`"
run_case "apply killed before the time limit" \
  apply "killed" 1 failed status:blocked 1 "claude exited with status 137"
# The limit only ends the case if Ctrl-C does not.
APHELION_MAX_RUNTIME=5s run_case "apply stopped with Ctrl-C" \
  apply "commit ctrl-c hang" 1 failed status:blocked 1 "stopped by a signal"
run_case "propose done with a draft PR" \
  propose "commit push draft-pr label:spec-review" 0 succeeded status:spec-review 0
run_case "propose blocked by the agent, no PR" \
  propose "label:blocked" 1 blocked status:blocked 0

exit "$failed"
