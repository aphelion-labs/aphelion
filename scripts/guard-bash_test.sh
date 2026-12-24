#!/usr/bin/env bash
# Tests which merge commands .claude/hooks/guard-bash.sh lets a Claude session
# run: only the form in ADR 0016.
#
# usage: scripts/guard-bash_test.sh
#
# Each case gives the hook a command as text. Nothing is executed.
set -euo pipefail

hook=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)/.claude/hooks/guard-bash.sh
failed=0

# run_case <allow|deny> <name> <command>
run_case() {
  local want=$1 out got=allow
  out=$(jq -n --arg c "$3" '{tool_input: {command: $c}, cwd: "/"}' | "$hook") || got="exit $?"
  if [ -n "$out" ]; then
    got=$(jq -r '.hookSpecificOutput | "\(.permissionDecision) \(.permissionDecisionReason)"' <<<"$out")
    # Another rule's denial must not pass for this one.
    case "$got" in "deny Only one way to merge "*) got=deny ;; esac
  fi
  if [ "$got" = "$want" ]; then
    echo "ok: $want: $2"
  else
    failed=1
    printf 'FAIL: %s\n  command: %s\n  want: %s\n  got:  %s\n' "$2" "$3" "$want" "$got"
  fi
}

# The commands below are data: their variables must reach the hook unexpanded.
# shellcheck disable=SC2016
{
sha=0123456789abcdef0123456789abcdef01234567
pull=repos/aphelion-labs/aphelion/pulls/52
put="gh api -X PUT $pull/merge-async"
merge="$put -f sha=$sha -f merge_method=squash -F bypass_rules=false"
result=$pull/merge-async/7f3a2b1c-bf12-4d5e-9f00-fa0b1c2d3e4f

run_case allow "the form" "$merge"
run_case allow "the form with extra spaces" "  ${merge// /  } "
run_case allow "the form for the bot's repository" "${merge/aphelion\/pulls/aphelion-pr-bot/pulls}"
run_case allow "the result" "gh api $result"
run_case allow "the result, filtered" "gh api -X GET $result --jq '.status' | head -1"
run_case allow "the result, in a loop" \
  "id=7f3a; until [ \"\$(gh api $pull/merge-async/\$id --jq .status)\" != pending ]; do sleep 5; done"

run_case deny "no sha" "$put -f merge_method=squash -F bypass_rules=false"
run_case deny "a short sha" "${merge/$sha/0123456}"
run_case deny "no bypass_rules" "$put -f sha=$sha -f merge_method=squash"
run_case deny "bypass_rules true" "${merge/false/true}"
run_case deny "a second bypass_rules" "$merge -F bypass_rules=true"
run_case deny "a second bypass_rules, before" "${merge/ -f sha/ -F bypass_rules=true -f sha}"
run_case deny "a body from a file" "$merge --input body.json"
run_case deny "only a body from a file" "$put --input body.json"
run_case deny "another merge method" "${merge/squash/rebase}"
run_case deny "another HTTP method" "${merge/PUT/POST}"
run_case deny "a merge action" "$merge -f merge_action=direct_merge"
run_case deny "another host" "$merge --hostname example.invalid"
run_case deny "quotes" "$put -f 'sha=$sha' -f merge_method=squash -F bypass_rules=false"
run_case deny "a line break" "${merge/ -f sha/ \\$'\n' -f sha}"
run_case deny "a second line" "$merge"$'\n'"echo done"
run_case deny "a command after it" "$merge && echo done"
run_case deny "a command before it" "cd /tmp; $merge"
run_case deny "a pipe" "$merge | jq ."
run_case deny "a redirection" "$merge > out.json"
run_case deny "a subshell" "($merge)"
run_case deny "a prefix assignment" "GH_TOKEN=x $merge"
run_case deny "a variable as sha" "${merge/$sha/\$sha}"
run_case deny "a quoted variable as sha" "${merge/$sha/\"\$sha\"}"
run_case deny "a variable as pull request" "${merge/52/\$pr}"
run_case deny "a variable as bypass_rules" "${merge/false/\$bypass}"
run_case deny "a variable at the end" "$merge \$more"

run_case deny "gh pr merge" "gh pr merge 52 --squash"
run_case deny "gh pr merge --auto" "gh pr merge 52 --auto --squash"
run_case deny "gh pr merge --admin" "gh pr merge --admin 52"
run_case deny "gh pr merge, repository first" "gh -R aphelion-labs/aphelion pr merge 52"
run_case deny "gh pr merge, repository in the middle" "gh pr --repo aphelion-labs/aphelion merge 52"
run_case deny "gh pr merge, extra spaces" "gh   pr   merge   52"
run_case deny "gh pr merge, quoted" "\"gh\" 'pr' mer\"ge\" 52"
run_case deny "gh pr merge, escaped" 'g\h pr \merge 52'
run_case deny "gh pr merge, line break" "gh pr \\"$'\n'"  merge 52"
run_case deny "gh pr merge, by path" "/usr/bin/gh pr merge 52"
run_case deny "gh pr merge, chained" "make check && gh pr merge 52"
run_case deny "gh pr merge, in another shell" "bash -c 'gh pr merge 52'"
run_case deny "gh pr merge, through xargs" "echo 52 | xargs gh pr merge"
run_case deny "gh pr merge, variable as subcommand" 'for a in ready merge; do gh pr "$a" 52; done'
run_case deny "gh pr merge, only mentioned" 'git commit -m "docs: forbid gh pr merge"'

run_case deny "the synchronous merge" "gh api -X PUT $pull/merge -f sha=$sha -f merge_method=squash"
run_case deny "the synchronous merge, method last" "gh api $pull/merge --method=PUT"
run_case deny "the synchronous merge, method first" "gh -X PUT api $pull/merge"
run_case deny "the synchronous merge, flags in a variable" "gh api \$flags $pull/merge"
run_case deny "the synchronous merge, placeholders" "gh api -XPUT 'repos/{owner}/{repo}/pulls/52/merge'"
run_case deny "the synchronous merge, variables" 'gh api -X PUT "repos/$repo/pulls/$pr/merge"'
run_case deny "the synchronous merge, path in a variable" "url=$pull/merge; gh api -X PUT \"\$url\""
run_case deny "the synchronous merge, number looked up inline" \
  'gh api -X PUT "repos/{owner}/{repo}/pulls/$(gh pr view --json number -q .number)/merge"'
run_case deny "a bypass, number looked up inline" \
  'gh api -X PUT "repos/$repo/pulls/$(gh pr view --json number -q .number)/merge-async" -f merge_method=squash -F bypass_rules=true'
run_case deny "a bypass, number looked up with a pipe" \
  'gh api -X PUT repos/$repo/pulls/$(gh pr view --json number | jq .number)/merge-async -F bypass_rules=true'
run_case deny "a bypass, number looked up with a chain" \
  'gh api -X PUT repos/$repo/pulls/$(cd x && gh pr view --json number -q .number)/merge-async -F bypass_rules=true'
run_case deny "a bypass, number looked up with backticks" \
  'gh api -X PUT repos/$repo/pulls/`gh pr view --json number -q .number`/merge-async -F bypass_rules=true'
run_case deny "the synchronous merge, number cut from a URL" 'gh api -X PUT repos/$repo/pulls/${url##*/}/merge'
run_case deny "the synchronous merge, start of the path in a variable" 'gh api -X PUT "$base/52/merge"'
run_case deny "the synchronous merge, whole pull request in a variable" 'gh api -X PUT "$pull/merge"'
run_case deny "a write below a result" "gh api -X DELETE $result"
run_case deny "a merge call in a variable" 'gh api -X PUT "repos/$repo/pulls/$pr/$call"'
run_case deny "a branch merge" "gh api repos/aphelion-labs/aphelion/merges -f base=main -f head=x"
run_case deny "a merge through curl" "curl -sX PUT https://api.github.com/$pull/merge -d '{}'"
run_case deny "an async merge through curl" "curl --request PUT https://api.github.com/$pull/merge-async --json @body.json"
run_case deny "a GraphQL merge" \
  "gh api graphql -f query='mutation { mergePullRequest(input: {pullRequestId: \"x\"}) { clientMutationId } }'"
run_case deny "a GraphQL mutation on its own line" "gh api graphql -f query='"$'\n'"mutation(\$id: ID!) {"$'\n'"}'"
run_case deny "a GraphQL query from a file" "gh api graphql -F query=@merge.graphql"
run_case deny "a GraphQL query from a variable" 'gh api graphql -f query="$q"'
run_case deny "a GraphQL body from a file" "gh api graphql --input body.json"
run_case deny "a GraphQL mutation through curl" \
  "curl https://api.github.com/graphql -d '{\"query\": \"mutation { x }\"}'"
run_case deny "a GraphQL body from a file through curl" "curl -d @body.json https://api.github.com/graphql"

run_case deny "a changed ruleset" "gh api -X PUT repos/aphelion-labs/aphelion/rulesets/1 --input rules.json"
run_case deny "a new ruleset" "gh api repos/aphelion-labs/aphelion/rulesets -f name=x"
run_case deny "a deleted ruleset" 'gh api --method DELETE "repos/$repo/rulesets/$id"'
run_case deny "an organization ruleset" "gh api -X PATCH orgs/aphelion-labs/rulesets/1 -f enforcement=disabled"
run_case deny "a changed ruleset through curl" \
  "curl -X DELETE https://api.github.com/repos/aphelion-labs/aphelion/rulesets/1"
run_case deny "a changed environment" "gh api -X PUT repos/aphelion-labs/aphelion/environments/review"
run_case deny "a new branch rule of an environment" \
  "gh api repos/aphelion-labs/aphelion/environments/review/deployment-branch-policies -f name=x"

# What sessions, skills and prompts run today.
run_case allow "reading rulesets" "gh api repos/aphelion-labs/aphelion/rulesets --jq '.[] | .name'"
run_case allow "reading an environment" "gh api --method GET repos/aphelion-labs/aphelion/environments/review"
run_case allow "reading a ruleset, piped to a filter with -F" \
  "gh api repos/aphelion-labs/aphelion/rulesets/1 | grep -F aphelion-review"
run_case allow "the result, piped to a filter with -f" "gh api $result | jq -r .status | cut -f1"
run_case allow "reading rulesets through curl" \
  "curl -fsSL https://api.github.com/repos/aphelion-labs/aphelion/rulesets"
run_case allow "reading a ruleset next to a write to something else" \
  "rm -f r.json; gh api repos/aphelion-labs/aphelion/rulesets/1 > r.json && gh api -X PATCH $pull -F body=@b.md"
run_case allow "the result after a write to something else" \
  "gh api -X PATCH $pull -F body=@b.md; gh api $pull/merge-async/\$(jq -r .details.uuid m.json) --jq .status"
run_case allow "downloading a file under merge/" \
  'gh api repos/cli/cli/contents/pkg/cmd/pr/merge/merge.go; curl -sSfo m.go "https://example.invalid/$tag/pr/merge/merge.go"'
run_case allow "searching for gh pr" "grep -rn 'gh pr' \$dir/scripts"
run_case allow "a GraphQL query" \
  "gh api graphql -F n=52 -f query='query(\$n: Int!, \$o: String) { viewer { login } }'"
run_case allow "reading a pull request" "gh pr view 52 --json mergeable,mergedAt,mergeStateStatus"
run_case allow "reading a pull request in a variable's repository" 'gh pr -R "$repo" view 52'
run_case allow "listing merged pull requests" "gh pr list --state merged --search 'merge gate'"
run_case allow "a title with the word merge" "gh pr create --draft --title 'feat: merge overlap views' --body-file b.md"
run_case allow "marking ready" "gh pr ready 52 && gh pr checks 52"
run_case allow "a reply to a review comment" "gh api -X POST $pull/comments/9/replies -f body='moved the merge check'"
run_case allow "a label" 'gh api -X POST "repos/$repo/issues/$pr/labels" -f "labels[]=status:ready"'
run_case allow "a local request" "curl -X POST http://127.0.0.1:8080/hook -d @event.json"
run_case allow "a local merge" "git merge-base origin/main HEAD; git merge --ff-only origin/main"
}

exit "$failed"
