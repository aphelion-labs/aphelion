#!/usr/bin/env bash
# Tests .githooks/pre-push with real pushes from a worktree of a throwaway
# repository, where git sets GIT_DIR for the hook.
#
# usage: scripts/pre-push_test.sh
#
# The hook's go is a link to this file (see the dispatch below). It runs git init
# in a new folder, as a Go test may do.
set -euo pipefail

case "${0##*/}" in
  go)
    [ "$1" = test ] || exit 0
    git init -q "$MADE_BY_TEST"
    exit
    ;;
esac

root=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
# The user's git settings must not decide the result, nor the variables of a hook
# that runs this test.
mapfile -t git_vars < <(git rev-parse --local-env-vars)
unset "${git_vars[@]}"
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_SYSTEM=/dev/null
export GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@example.invalid GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@example.invalid
export MADE_BY_TEST=$tmp/made-by-test
mkdir "$tmp/bin"
ln -s "$root/scripts/${0##*/}" "$tmp/bin/go"
export PATH=$tmp/bin:$PATH

commit() { # <worktree> <file> <text>
  printf '%s\n' "$3" >"$1/$2"
  git -C "$1" add "$2"
  git -C "$1" commit -q -m "chore: change $2"
}

fail=0
check() { # <what> <command...>
  local what=$1
  shift
  if "$@"; then echo "ok: $what"; else echo "FAIL: $what"; fail=1; fi
}

git init -q --bare -b main "$tmp/remote"
git init -q -b main "$tmp/repo"
git -C "$tmp/repo" remote add origin "$tmp/remote"
commit "$tmp/repo" shared one
git -C "$tmp/repo" push -q origin main
git -C "$tmp/repo" config core.hooksPath "$root/.githooks"
git -C "$tmp/repo" worktree add -q "$tmp/work" -b topic

commit "$tmp/work" own two
check "a branch of its own is pushed" git -C "$tmp/work" push -q origin topic 2>/dev/null
check "git init in a test makes its own repository" test -d "$MADE_BY_TEST/.git"
check "git init in a test leaves this repository alone" test "$(git -C "$tmp/repo" config core.bare)" = false

# main changes the file that the branch changes next.
git -C "$tmp/repo" config core.bare false
commit "$tmp/repo" shared three
git -C "$tmp/repo" -c core.hooksPath=/dev/null push -q origin main
commit "$tmp/work" shared four
# shellcheck disable=SC2329 # called through check
refused() { ! git -C "$tmp/work" push -q origin topic 2>"$tmp/err" && grep -q "main changed these files" "$tmp/err"; }
check "a push over a change of main is refused" refused

exit "$fail"
