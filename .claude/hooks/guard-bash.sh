#!/usr/bin/env bash
# PreToolUse (Bash): denies git hook bypasses (ADR 0005), shell writes into living specs (ADR 0004), force pushes without a lease (ADR 0005), pushes to main (ADR 0010) and every merge but the one form in ADR 0016. A match over command text is a guard, not a sandbox (ADR 0005).
set -u

if ! command -v jq >/dev/null 2>&1; then
  # Fail closed: without jq this guard cannot read the tool call.
  echo "guard-bash: jq is required by this repository's Claude Code hooks; install jq" >&2
  exit 2
fi

deny() {
  jq -n --arg r "$1" '{hookSpecificOutput: {hookEventName: "PreToolUse", permissionDecision: "deny", permissionDecisionReason: $r}}'
  exit 0
}

input=$(cat)
cmd=$(printf '%s' "$input" | jq -r '.tool_input.command // ""')
cwd=$(printf '%s' "$input" | jq -r '.cwd // ""')

reason_verify="Skipping git hooks is not allowed (ADR 0005): no --no-verify, no -n on git commit or git push. Fix what the hook reports. If pre-push refused because main changed the same files: git fetch origin && git rebase origin/main, resolve, re-test, then git push --force-with-lease. This check matches the whole command text, so file content passed through a shell heredoc also trips it; write such files with the Write tool."
reason_hookspath="core.hooksPath must stay .githooks (ADR 0005); scripts/setup-hooks.sh sets it and prints it. Commands that mention core.hooksPath are denied. This check matches the whole command text, so file content passed through a shell heredoc also trips it; write such files with the Write tool."
reason_specs="Living specs under openspec/specs/ change only through 'openspec archive' of a change folder in the same PR (ADR 0004). Write a delta spec in openspec/changes/<issue>-<slug>/ instead, for example with /aphelion-sdlc:issue-propose. This check matches the whole command text, so file content passed through a shell heredoc also trips it; write such files with the Write tool."
reason_force="Force pushes without a lease are not allowed. After a rebase use git push --force-with-lease, without --force, -f or a +refspec: git's docs say --force disables the lease check (ADR 0005)."
reason_main="Pushing to main is not allowed. main changes only through a squash-merged PR (ADR 0010, 0016). Push your ticket branch <issue>-<slug> and open a PR."
reason_merge="Only one way to merge is allowed (ADR 0016), as the whole command and with literal values: gh api -X PUT repos/<owner>/<repo>/pulls/<number>/merge-async -f sha=<full commit id> -f merge_method=squash -F bypass_rules=false. Use it only after aphelion-review and the other required checks have passed, never when the bot asks for the owner. Then read merge-async/<uuid> in a separate command; only the status merged means merged. Also denied: gh pr merge, and through gh api or curl every other merge call, GraphQL mutations or queries this hook cannot read, and writes to rulesets and environments (read those without fields). This check matches the whole command text, so text that only mentions such a call also trips it; write it to a file with the Write tool."

# Whole-command checks.
case "$cmd" in *--no-verify*) deny "$reason_verify" ;; esac
if printf '%s' "$cmd" | grep -qi 'core\.hookspath'; then deny "$reason_hookspath"; fi
# Redirection into openspec/specs/: >, >>, >|, 2>, &> followed by a path with that segment.
if printf '%s' "$cmd" | grep -Eq ">[>|]?[[:space:]]*[\"']?([^[:space:]\"';&|<>]*/)?openspec/specs(/|[[:space:]\"';&|)]|$)"; then
  deny "$reason_specs"
fi

# Merging (ADR 0016). A full commit id is 40 hex digits (SHA-1).
merge_form='^ *gh +api +-X +PUT +repos/[A-Za-z0-9._-]+/[A-Za-z0-9._-]+/pulls/[0-9]+/merge-async +-f +sha=[0-9a-f]{40} +-f +merge_method=squash +-F +bypass_rules=false *$'
if [[ ! "$cmd" =~ $merge_form ]]; then
  # One command a line, without quotes and backslashes, and without -X GET, which only reads.
  text=${cmd//\\$'\n'/ }
  for sep in '&&' '||' ';'; do
    text=${text//"$sep"/$'\n'}
  done
  text=$(printf '%s\n' "$text" | tr -d "\"'\\\\" | tr -s '[:blank:]' ' ' | sed -E 's/ (-X|--method|--request)[ =]?GET( |$)/ /g')
  has() { grep -Eq -- "$1" <<<"$text"; }
  start='(^|[^A-Za-z0-9_.-])'
  end='([^A-Za-z0-9_./-]|$)'
  flags='( -[^ ]+( [^- ][^ ]*)?)*'
  has "${start}gh$flags pr($flags merge$end| \\\$[^ /]+( |\$))" && deny "$reason_merge"
  if has "${start}(gh$flags api|curl) "; then
    # Merge calls anywhere, also with the path or the number in a variable or looked up in place, which can
    # hold spaces and separators: so all on one line. A path below merge-async is the result of a merge.
    grep -Eq "(pulls/|\\\$|\`).*/merge(-async)?$end|(repos/|\\\$|\`).*/merges$end" <<<"${text//$'\n'/ }" && deny "$reason_merge"
    # Writes, told by a method or a body, to the gate or to an unseen part of a pull request. Split at pipes
    # too: the options of a filter such as grep -F are not a body.
    grep -E '(^|[^A-Za-z0-9_.-])(gh (.* )?-(-method|-field|-raw-field|-input|[A-Za-z]*[XfF])|curl (.* )?-(-request|-data|-json|-form|-upload-file|-config|[A-Za-z]*[XdFTK]))' <<<"${text//|/$'\n'}" \
      | grep -Eq '(repos|repositories|orgs|\$)[^ ]*/(rulesets|environments|merge-async|pulls/[^ /]+/\$)' && deny "$reason_merge"
    has "graphql$end" && has "mutation$end|query=[@\$]|--input|(-[A-Za-z]*d|--data[a-z-]*|--json)[ =]*[@\$]" && deny "$reason_merge"
  fi
fi

is_spec_path() { [[ "$1" =~ (^|[/=])openspec/specs(/|$) ]]; }

current_branch() { git -C "${cwd:-.}" symbolic-ref --short -q HEAD 2>/dev/null; }

# Split into simple commands on ; && || | & ( ) ` $( and newlines.
s=$cmd
for sep in "\$(" '&&' '||' ';' '|' '&' '(' ')' '`'; do
  s=${s//"$sep"/$'\n'}
done

while IFS= read -r seg; do
  read -r -a raw <<<"$seg" || true
  toks=()
  for t in ${raw[@]+"${raw[@]}"}; do
    t=${t//\"/}
    t=${t//\'/}
    toks+=("$t")
  done
  # Drop leading VAR=value assignments and the wrappers sudo, env and command.
  while [ ${#toks[@]} -gt 0 ]; do
    case "${toks[0]}" in
      sudo | env | command) ;;
      *=*) [[ "${toks[0]}" =~ ^[A-Za-z_][A-Za-z0-9_]*= ]] || break ;;
      *) break ;;
    esac
    toks=(${toks[@]+"${toks[@]:1}"})
  done
  [ ${#toks[@]} -eq 0 ] && continue
  name=${toks[0]##*/}
  args=(${toks[@]+"${toks[@]:1}"})

  case "$name" in
    rm | mv | tee)
      for a in ${args[@]+"${args[@]}"}; do is_spec_path "$a" && deny "$reason_specs"; done
      ;;
    sed)
      inplace=0
      for a in ${args[@]+"${args[@]}"}; do
        [[ "$a" =~ ^(--in-place|-[A-Za-z]*i) ]] && inplace=1
      done
      if [ "$inplace" -eq 1 ]; then
        for a in ${args[@]+"${args[@]}"}; do is_spec_path "$a" && deny "$reason_specs"; done
      fi
      ;;
    cp)
      # The destination is the -t/--target-directory value, else the last operand.
      dest=""
      last=""
      i=0
      while [ "$i" -lt ${#args[@]} ]; do
        a=${args[$i]}
        case "$a" in
          -t) i=$((i + 1)); dest=${args[$i]:-} ;;
          --target-directory=*) dest=${a#*=} ;;
          -*) ;;
          *) last=$a ;;
        esac
        i=$((i + 1))
      done
      [ -n "$dest" ] || dest=$last
      is_spec_path "$dest" && deny "$reason_specs"
      ;;
    git)
      # Find the subcommand after git's global options (-C <dir>, -c <k=v>).
      i=0
      sub=""
      while [ "$i" -lt ${#args[@]} ]; do
        a=${args[$i]}
        case "$a" in
          -C | -c | --git-dir | --work-tree) i=$((i + 1)) ;;
          -*) ;;
          *) sub=$a; break ;;
        esac
        i=$((i + 1))
      done
      rest=(${args[@]+"${args[@]:$((i + 1))}"})
      case "$sub" in
        commit)
          for a in ${rest[@]+"${rest[@]}"}; do
            [[ "$a" =~ ^-[A-Za-z]*n[A-Za-z]*$ ]] && deny "$reason_verify"
          done
          ;;
        push)
          positional=()
          skip_next=0
          for a in ${rest[@]+"${rest[@]}"}; do
            if [ "$skip_next" -eq 1 ]; then skip_next=0; continue; fi
            case "$a" in
              --force | --force=*) deny "$reason_force" ;;
              --force-with-lease* | --force-if-includes) ;;
              --all | --mirror) deny "$reason_main" ;;
              -o | --push-option | --repo | --receive-pack | --exec) skip_next=1 ;;
              --*) ;;
              -*)
                [[ "$a" =~ ^-[A-Za-z]*n ]] && deny "$reason_verify"
                [[ "$a" =~ ^-[A-Za-z]*f ]] && deny "$reason_force"
                ;;
              *) positional+=("$a") ;;
            esac
          done
          # positional[0] is the remote; the rest are refspecs.
          if [ ${#positional[@]} -le 1 ]; then
            [ "$(current_branch)" = "main" ] && deny "$reason_main"
          else
            for r in "${positional[@]:1}"; do
              case "$r" in +*) deny "$reason_force" ;; esac
              dst=${r##*:}
              case "$dst" in
                main | refs/heads/main) deny "$reason_main" ;;
                HEAD | @) [ "$(current_branch)" = "main" ] && deny "$reason_main" ;;
              esac
            done
          fi
          ;;
      esac
      ;;
  esac
done <<<"$s"

exit 0
