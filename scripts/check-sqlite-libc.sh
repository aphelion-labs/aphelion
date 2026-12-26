#!/usr/bin/env bash
# Fails if go.mod's modernc.org/libc differs from the version that
# modernc.org/sqlite requires. The driver can fail at run time with any other
# libc version, so the two move together (ADR 0002, draft ADR 0028).
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

# The versions as go.mod states them, without resolving the module graph.
required_by_gomod() {
  go mod edit -json | awk -v mod="\"$1\"" '
    $1 == "\"Path\":" && $2 == mod "," { found = 1; next }
    found && $1 == "\"Version\":" { gsub(/[",]/, "", $2); print $2; exit }'
}

sqlite=$(required_by_gomod modernc.org/sqlite)
libc=$(required_by_gomod modernc.org/libc)
if [ -z "$sqlite" ] || [ -z "$libc" ]; then
  echo "check-sqlite-libc: go.mod requires no modernc.org/sqlite or no modernc.org/libc" >&2
  exit 1
fi

# What the go.mod of that modernc.org/sqlite release requires.
mod=$(go mod download -json "modernc.org/sqlite@$sqlite" | awk '$1 == "\"GoMod\":" { gsub(/[",]/, "", $2); print $2 }')
want=$(awk '$1 == "modernc.org/libc" { print $2; exit }' "$mod")

if [ "$libc" != "$want" ]; then
  echo "check-sqlite-libc: go.mod has modernc.org/libc $libc, but modernc.org/sqlite $sqlite requires $want" >&2
  echo "check-sqlite-libc: run go get modernc.org/libc@$want" >&2
  exit 1
fi
echo "check-sqlite-libc: ok (modernc.org/sqlite $sqlite, modernc.org/libc $libc)"
