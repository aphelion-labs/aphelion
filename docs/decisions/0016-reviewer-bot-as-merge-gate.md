---
title: "Reviewer bot as the merge gate, and its first-version engine (amends 0010 and 0011)"
status: proposed
date: 2026-12-23
deciders: product owner
consulted: Claude research 2026-12-23
---

# 0016 Reviewer bot as the merge gate, and its first-version engine

## Context and problem statement

ADR 0010 makes the owner the only merger, and ADR 0011 describes a reviewer bot with eight personas that only comments. Of ADR 0010, the local pickup and the responder workflow are on main, but the responder has not run a real round yet (issue #43). The bot of ADR 0011 is not built. In December 2026 the owner asked for routine pull requests to be reviewed by a fresh reviewer and merged without waiting for the owner, and for the reviewer bot to be built first. Until the bot exists, one-off Claude subagents do the reviews.

One of those reviews sets the quality bar. Dependabot's pull request #35 moved `anthropics/claude-code-action` from 1.0.271 to 1.0.296 and every required check was green. The reviewer looked at the upstream repository and found that 1.0.296 was still inside the range of a high-severity advisory (GHSA-3p87-cmgv-85j2, below 1.0.298), and that an earlier release had changed the default permission mode our workflow relied on.

What is the smallest bot that can review at that level and safely decide whether a pull request may merge?

Fixed before the options were compared: one reviewer; every same-repository, non-draft pull request, Dependabot's included; one COMMENT review and one pass/fail check per run; if the bot breaks or the model refuses, the pull request waits; Anthropic API credits; a GitHub App identity; its own repository, called as a reusable workflow.

Owner decisions of 2026-12-23, made on a draft of this record:

- The engine, trigger, gate, definition of a serious finding and Go, as described below.
- Claude Sonnet 5.6 instead of the Sonnet 5.5 of ADR 0011: same price, and 5.5 is now listed as legacy.
- Two stored keys to start with. Keyless sign-in comes later.
- 2 USD per review, and a workspace limit of 200 USD a month.
- Pull requests that change the gate itself always need the owner. When the bot is down, only the owner merges.
- The check becomes required only after the end-to-end run has failed a repeat of #35 and passed a normal pull request.

## Decision drivers

- It must be able to find what the reviewer found on #35.
- Every failure must block the merge, never allow it.
- A pull request must not be able to change, skip or forge its own review.
- The repository is public, so stored secrets and injected text are real risks.
- Little code for one maintainer, about 200 USD a month, free tiers otherwise.

## Considered options

Engine:

1. Our own program, one Messages API call over the diff.
2. Our own program with a tool loop and four read-only tools.
3. `anthropics/claude-code-action`, or the Claude Agent SDK, with an API key, read-only tools and structured output.

Trigger:

1. `workflow_run`, after the `ci` workflow finishes.
2. `pull_request`.
3. `pull_request_target`.

What the ruleset requires:

1. A check run posted by the bot's GitHub App.
2. The Actions job that runs the bot.

Credentials:

1. Two stored keys in an Actions environment limited to main.
2. Two stored keys as ordinary repository secrets.
3. No stored keys: GitHub App workload federation and Anthropic Workload Identity Federation.

## Decision outcome

Engine option 2, trigger option 1, a check run posted by the App, and credentials option 1.

### Engine

A small Go program calls Claude Sonnet 5.6 through the official Go SDK and its tool runner. The model has four tools, and none of them can write, run a command or reach an arbitrary address:

| Tool | What it returns |
|---|---|
| `get_change` | Title, body, full diff, and the published advisories for every changed action or module |
| `read_file` | A file, or part of one, from main or from the pull request |
| `search_files` | Lines matching a pattern, in main or in the pull request |
| `github_get` | A GET on `api.github.com`, limited to paths under `/repos/` and `/advisories` |

- The program looks up the advisories itself, so the model cannot forget to. It asks the upstream repository as well as the global database, because the advisory on #35 is only in the upstream repository.
- The program compares the commit on every changed `uses:` line with the commit that the version tag in its comment points to, in the action's own repository. GitHub warns that a commit can come from a fork of the action instead.
- The program makes the diff itself, with `git diff --no-renames --text --no-ext-diff --no-textconv`. A `.gitattributes` file in the pull request then cannot hide a file's content, and a moved file appears in full.
- The model returns findings in a fixed JSON schema. It does not return a verdict. The program computes the verdict from the findings.
- The rules the bot applies (CLAUDE.md, the ADRs) are read from main, never from the pull request.
- Pull request code is only read. It is never built or run.
- The review job restores no caches. A cache holds files that other runs wrote, and this job holds the keys. `actions/setup-go` restores one unless told not to.
- Language: Go, not the TypeScript that research proposed before Go was chosen (ADR 0002). It is the language of the product, `mnd` already enforces ADR 0001 for it, and the SDK has the tool runner and structured outputs.

### What blocks a merge

A finding is serious when merging the pull request as it stands would do at least one of these. The finding must carry the evidence named here.

| Kind | Test | Evidence |
|---|---|---|
| Vulnerable dependency | The pull request sets a dependency to a version inside the affected range of a published advisory | Advisory ID, range, version |
| Security hole | Untrusted input can run code, a secret is exposed, a token gets a permission the change does not use, or a check, hook or ruleset is weakened | The line and how it is abused |
| Breakage | A named input or event leads to a wrong result, crash, data loss, race or broken workflow, including through changed behaviour in an updated dependency | The line and the scenario |
| Broken requirement | It contradicts an acceptance criterion of the linked issue, a spec requirement, an ADR or a rule in CLAUDE.md | Both texts, quoted |

The program adds one serious finding of its own, without the model: a changed `uses:` line whose commit is not the one its version tag points to, or whose tag does not exist.

Everything else is minor and never blocks: style, optional refactors, problems already on main, and anything the reviewer is unsure about.

The program checks that each quote really appears in the file or tool result it cites. A minor finding that fails this is dropped and counted. A serious one is kept, still blocks, and is marked "evidence not confirmed", because dropping it would turn a doubt into a pass.

### The gate

| Outcome | Check `aphelion-review` | Merge |
|---|---|---|
| Review finished, no serious finding | `success` | allowed |
| At least one serious finding | `failure` | blocked |
| No serious finding, but the pull request needs the owner (list below) | `action_required`, review posted | owner only |
| No verdict: refusal, cut-off answer, answer that does not match the schema, API error, spend ceiling reached | `action_required`, no review | waits |
| No verdict: a lookup the program makes itself (diff, advisories, version tags) fails, is rate-limited or is refused | `action_required`, no review | waits |
| No verdict: a request of the model's GitHub tool is rate-limited, times out or gets a server error, also after retries | `action_required`, no review | waits |
| No verdict: more than one open pull request from this repository has this head commit | `action_required`, no review | waits |
| Run skipped, crashed, or never started | none | waits |

- `neutral` and `skipped` are never used. GitHub counts both as passing, so the neutral check on a refusal that the original brief asked for would have let the pull request through.
- The ruleset ties `aphelion-review` to the App's ID. A check of the same name from any other source does not count.
- The Actions job is not the required check. A skipped job reports success, and jobs started by `workflow_run` do not count towards required checks at all.
- The check belongs to one commit. A new push needs a new review.
- One verdict per commit. A re-run on a commit that already has `success` or `failure` makes no model call, so nobody can repeat a review until it passes. A commit with no verdict can be re-run.
- Only pull requests into main are reviewed. A pass earned against another base branch would otherwise count for main too, because checks attach to the commit. For the same reason, two open pull requests from this repository with one head get no verdict: a pass for one would count for the other. Fork pull requests are not counted, or an outsider could block a verdict by opening one at the same commit.
- A lookup that does not apply is not a failure. A Go module that is not hosted on GitHub has no upstream repository to ask, so only the global database is asked. A "not found" answer to the model's GitHub tool is not a failure either, because the model may guess a path.
- The review starts only after `ci` succeeds. A red pull request is blocked anyway, and this saves the call.

### Trigger

- `workflow_run` always uses the workflow file on main, so a pull request cannot edit the workflow that reviews it. If it removes or renames `ci`, no review starts and it waits.
- `pull_request` is rejected because it runs the pull request's own copy of the workflow, and Dependabot's runs get no Actions secrets. `pull_request_target` is rejected because GitHub has blocked it by default in public repositories since 2 December 2026.

### Credentials

Two keys are stored in the product repository, in an Actions environment named `review`: the GitHub App's private key and an Anthropic API key. Only branch `main` may use the environment, and administrator bypass is off. The bot repository stores nothing.

What this protects against:

- Forks and pull requests cannot read the keys, even by editing a workflow. A pull request run has the ref `refs/pull/<number>/merge` and a branch push has its own branch, so neither matches `main`. An ordinary repository secret would be readable by any workflow pushed to any branch, which is why option 2 is rejected.
- The model cannot read them. Each key goes only to the step that needs it, and no tool can reach the process environment.

What it does not protect against:

- The environment is limited to a branch, not to a workflow. Any workflow that reaches main and names the environment can read both keys. That is one reason why workflow changes need the owner (next section).
- The keys are long-lived. A copy keeps working until someone revokes it, and the App key never expires.

What a stolen key can do:

| Key | Damage | How to stop it |
|---|---|---|
| App private key | Post a passing `aphelion-review` on any commit, and write or edit pull requests, reviews and statuses in `aphelion`. It cannot push or merge, because the App has no Contents permission | Create a new key in the App, replace the secret, delete the old key |
| Anthropic API key | Spend up to the workspace limit of 200 USD in a month. The workspace holds nothing else | Disable the key in the Console, then replace the secret |

Option 3 is better on both counts: nothing to steal, and trust bound to one workflow file. It is postponed, not rejected. GitHub's half is a public preview announced on 18 December 2026, and it adds two trust policies to set up before anything works.

- App permissions: Checks write, Pull requests write, Commit statuses write, Metadata read; installed on `aphelion` only. GitHub's ruleset page says an App needs Commit statuses write to be chosen as the source of a required check. The short-lived tokens made from the key are requested with Checks and Pull requests only.
- The model's tools use the job's read-only `GITHUB_TOKEN`. The posting token is never passed to a tool.
- The job sets `deployment: false` on the environment. The branch limit still applies, and reviews add no entries to the repository's deployment list.

### Changes that need the owner

The program decides this by path and text, not by the model's judgement. Rename detection is off, so a moved file counts at its old and its new path.

| Files | Why |
|---|---|
| `.github/`, with the exception below | The workflows define the required checks, and `ci.yml` and `pr-title.yml` run from the pull request's own copy. Any workflow on main can name the environment `review` and read both keys |
| `.claude/`, `docs/decisions/` | `.claude/` holds the guard hook, and a `.claude/settings.local.json` in it can switch all hooks off. The ADRs are rules the bot applies |
| Every file in the repository root except `README.md`, `go.mod` and `go.sum` | CLAUDE.md holds rules the bot applies. Most other root files configure what the required checks test: the Makefile, the linter, the secret scanner. The rule names the exceptions and not the files, because tools also obey files that do not exist here yet, such as `GNUmakefile`, `.gitleaks.toml` or `go.work` |
| `scripts/check-*.sh`, and `.shellcheckrc` or `shellcheckrc` in any folder | They decide what the required checks test |
| `scripts/github-setup.sh` | It writes the ruleset that makes the checks required |

The exception is a higher version of an action already used: a `uses:` line, in a workflow other than `review.yml`, where only the commit and the version in the comment change. Dependabot's bumps of other actions therefore pass without the owner. A bump of the bot itself is in `review.yml` and needs the owner, because it replaces the program that judges. Dependabot gets a separate group for that pin, so that a new bot release does not make the whole weekly pull request wait.

### Merging

- After `aphelion-review` and the other required checks pass, the owner's Claude session may squash-merge without asking. It names the reviewed commit and asks for no bypass: `gh api -X PUT repos/aphelion-labs/aphelion/pulls/<number>/merge-async -f sha=<sha> -f merge_method=squash -F bypass_rules=false`.
- GitHub accepts this request before it evaluates the rules. The session then reads the result from `merge-async/<uuid>`, and only the status `merged` means merged.
- `gh pr merge` is not used. It sends the same request with and without `--admin`, and only the client stops a blocked merge. If GitHub has not worked out the state yet (`UNKNOWN`), the client lets it through, and the owner's account can bypass the rules.
- When the bot is down or wrong, only the owner merges, in the browser, through the bypass that main's ruleset already gives the owner.
- The Bash guard hook allows Claude sessions only this form. It denies `gh pr merge` and every other merge call through `gh api`, including `merge-async` without `sha` or without `bypass_rules=false`.

### Limits

| Limit | Value | Source |
|---|---|---|
| Spend per review | 2 USD, checked before each request | Owner decision, 2026-12-23 |
| Workspace spend | 200 USD a month | Owner decision, 2026-12-23 |
| Effort | `medium` | The default for Sonnet 5.6 and the starting point its documentation recommends |
| Maximum output of a request | 128,000 tokens, or what is left of the 2 USD at the output price if that is less | The model's documented maximum; the spend ceiling |
| Retries and timeouts | not set | Defaults of the SDK and of GitHub |

Without the second cap, one full answer of 128,000 tokens could add 1.28 USD to a review that is almost at the ceiling. With it, the last request can pass the ceiling only by the cost of its own input. Late in a review as large as #27 that is about 0.05 USD, or 0.90 USD if the prompt cache has expired (359,000 tokens, see the cost calculation below).

### What this amends

- ADR 0010: "The owner is the only merger" becomes the owner, or the owner's Claude session after a pass. The first version has one reviewer instead of two persona reviews. The responder is not a dependency (issue #43).
- ADR 0011: the bot still submits only COMMENT reviews, but its check now blocks. The review model is Sonnet 5.6. Personas, the Haiku classifier, forced rules, label overrides, rounds and deduplication are postponed, not rejected. It settles these open decisions: App rather than PAT, reusable workflow, Go, forks get no model call, and which check is required.

### Open decisions

- Largest tool result. Recommended: 50,000 characters, about 20,000 tokens or 0.05 USD. Above that the tool returns the size and asks for a narrower request. The purpose is to stop one oversized answer from using up the review's budget: GitHub's comparison of `claude-code-action` 1.0.271 with 1.0.296 is 942 kB, about 377,000 tokens or 0.94 USD, most of it generated code. The number is the point at which Claude Code itself stops putting an MCP tool's result straight into the conversation. The pull request's own diff is exempt.
- Expiry of the Anthropic key, which must be chosen when it is created. Recommended: never. An expiry would stop all merges on the day it passes, and the spend limit already bounds a leak.
- Whether `docs/decisions/` can be narrowed: the bot treats only ADRs with status `accepted` as rules, and only a change to one of those, or setting that status, needs the owner. The strict version above applies until the owner answers. Its cost: most feature pull requests add an ADR (CLAUDE.md rule 3; #27 adds two), so they would wait for the owner. Every ADR is still `proposed` today, so the narrow version would apply none of them until the owner accepts some.

### Consequences

- Good, because the bot can reach the sources that exposed the #35 problem.
- Good, because every failure leaves the pull request waiting.
- Good, because routine pull requests no longer wait for the owner.
- Good, because the credentials use only established features, and moving to keyless sign-in later changes the workflow and settings, not the review.
- Bad, because a public repository now holds two long-lived keys. A stolen App key can forge the gate, although a merge still needs an account with write access.
- Bad, because a model now decides what merges. It can miss a problem, or be talked into a pass by hostile text in upstream release notes or issues. Read-only tools limit the damage to a wrong verdict.
- Bad, because the Claude session uses the owner's GitHub account, which can bypass or edit the ruleset and change the environment's branch limit. The hook is a guard, not a wall. A separate agent account would close this and remains a later option.
- Bad, because Sonnet 5.6 can refuse a review, and then the pull request waits for the owner. Sonnet 5.5 has the same refusal categories except `cryptanalysis`, so the added risk is mainly in changes about cryptography.
- Bad, because a pull request as large as #27 is estimated at 2.01 USD, so it probably reaches the ceiling and waits for the owner.
- Bad, because pull requests that touch the owner-only files still wait for the owner, and for now that includes every new ADR.
- Bad, because a pass is not withdrawn when main moves on or a new advisory appears before the merge.
- Bad, because a new commit gets a new review, so a doubtful change can be tried more than once. The history shows it.
- Bad, because we maintain the loop and tools ourselves, an estimated 600 lines of Go before tests.

### Confirmation

- Tests with fake GitHub and Anthropic servers show that every outcome except a complete review with no serious finding ends without `success`, `neutral` or `skipped`.
- A test shows that every review is submitted with event COMMENT.
- A throwaway pull request that moves `claude-code-action` to 1.0.296 gets `failure` and names GHSA-3p87-cmgv-85j2, and an ordinary pull request gets `success`. Only then does main's ruleset list `aphelion-review` with the App's ID.
- The environment `review` lists `main` as its only branch, with administrator bypass off, and neither key exists as a repository or organization secret.
- A hook test shows that the guard allows only the merge form named under Merging.
- Once the check is required, that form does not merge a pull request with no verdict.

## Pros and cons of the engine options

Cost uses Sonnet 5.6 prices per million tokens: input 2.00, cache write 2.50, cache read 0.10, output 10.00 USD. Token counts are estimates from file sizes at 2.5 characters a token, the ratio on the model's page. They are not measurements.

| | One call | Own loop | Claude Code action |
|---|---|---|---|
| Small pull request | 0.09 USD | 0.45 USD | about 0.53 USD |
| Very large (#27 at `8ae1368`, 348 kB diff) | 0.39 USD | 2.01 USD | about 2.12 USD |
| Reviews for 200 USD | 510 to 2,200 | 100 to 440 | 94 to 380 |
| Could reach the #35 evidence | no | yes | yes |

Own loop, small: 20,000 tokens to start, then 12 rounds of 5,000 tokens of tool results and 1,000 of output, then a 4,000-token answer. Cache writes 92,000 (0.230) + cache reads 636,000 (0.064) + output 16,000 (0.160) = 0.45 USD. Large: 149,000 to start (139,000 for the diff, 10,000 for the rest), 30 rounds of 6,000 and 1,000, a 6,000-token answer. Cache writes 359,000 (0.898) + cache reads 7,515,000 (0.752) + output 36,000 (0.360) = 2.01 USD. One call: 20,000 in and 5,000 out, or 149,000 in and 9,000 out. The Claude Code column adds an assumed 20,000 tokens for its own prompt and tools.

December had 23 `ci` runs on pull requests by 23:30 UTC on the 23rd, about 10 USD at 0.45 USD each. A busy day costs much more than this monthly figure suggests: 22 of the 23 runs were on the 23rd, so nearly all of the 10 USD would fall on one day. Drafts and failed runs are not reviewed, which lowers the figure. Pull requests as large as #27 raise it, at up to about 2 USD a review.

### One call over the diff

- Good, because it is the least code and the cheapest.
- Bad, because it would have missed both problems on #35. The 27 kB pull request body lists only releases 1.0.290 to 1.0.296 and mentions neither the advisory nor the permission change. The advisory is not in GitHub's global database or in OSV, so an automatic lookup there finds nothing either.

### Own program with a tool loop

- Good, because both #35 problems are in reach: the advisory in the upstream repository's list, the permission change in the v1.0.273 release notes.
- Good, because an injected instruction finds no shell, no write access, no secret and no free choice of address.
- Good, because the whole path from finding to check is ours and can be tested without a model.
- Bad, because it is the most code of the three.

### Claude Code action or Agent SDK

- Good, because the loop, file tools and web access are ready made, and `--json-schema` returns structured output.
- Bad, because the gate would depend on a large, fast-moving component: 50 releases between 14 October and 23 December 2026, a changed default permission mode in v1.0.273, and the high-severity advisory about untrusted content that #35 was about.
- Bad, because it does not remove much code. When the action skips a run its step succeeds without output, so we would still need our own program to validate the result, compute the verdict and post the check.
- Bad, because the API key sits in the same job as an agent with general tools. Its own documentation calls the scrubbing of secrets best effort.
- The Agent SDK has no Go version.

### Also considered

- Claude's managed Code Review: Team and Enterprise plans only; the owner is on Max.
- Claude Managed Agents: no structured outputs, and one more platform for no gain here.
- GitHub Agentic Workflows: not evaluated.

## More information

Checked on 2026-12-23.

- Required checks, passing conclusions, skipped jobs, `workflow_run` jobs, expected App: https://docs.github.com/en/pull-requests/how-tos/merge-and-close-pull-requests/troubleshooting-required-status-checks and https://docs.github.com/en/pull-requests/reference/status-checks
- App as the source of a required check: https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/available-rules-for-rulesets
- `workflow_run`: https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#workflow_run
- `pull_request_target` blocked by default: https://github.blog/changelog/2026-11-02-pull_request_target-blocked-by-default-december-2/
- Environments and branch limits: https://docs.github.com/en/actions/reference/workflows-and-actions/deployments-and-environments and https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/manage-environments. `deployment: false`: https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/control-deployments#using-environments-without-deployments
- Merging with `merge-async`, `sha` and `bypass_rules`: https://docs.github.com/en/rest/pulls/pulls#merge-a-pull-request-asynchronously. What `gh pr merge` checks and sends: `blockedReason` and `mergePullRequest` in https://github.com/cli/cli/tree/v2.46.0/pkg/cmd/pr/merge
- Pinned commits and forks: https://docs.github.com/en/actions/reference/security/secure-use. Caches: https://docs.github.com/en/actions/reference/workflows-and-actions/dependency-caching. Order of Dependabot groups: https://docs.github.com/en/code-security/reference/supply-chain-security/dependabot-options-reference
- Local Claude Code settings and switching hooks off: https://code.claude.com/docs/en/settings and https://code.claude.com/docs/en/hooks
- Environment secrets in reusable workflows, passed by name: https://docs.github.com/en/actions/how-tos/reuse-automations/reuse-workflows
- App private keys (no expiry, a new key before the old one is deleted): https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/managing-private-keys-for-github-apps
- App permissions per endpoint (merging needs Contents write): https://docs.github.com/en/rest/authentication/permissions-required-for-github-apps
- GitHub App federation: https://docs.github.com/en/actions/how-tos/secure-your-work/security-harden-deployments/workload-federation-in-github-apps
- Anthropic keys and spend limits: https://platform.claude.com/docs/en/manage-claude/api-keys and https://platform.claude.com/docs/en/manage-claude/workspaces
- Sonnet 5.6, model ID `claude-sonnet-5-6`, released 21 December 2026: https://platform.claude.com/docs/en/models/sonnet-5-6/overview. Effort: https://platform.claude.com/docs/en/build-with-claude/effort. Changes from 5.5: https://platform.claude.com/docs/en/models/sonnet-5-6/migration-guide. Refusal categories by model: https://platform.claude.com/docs/en/build-with-claude/refusals-and-fallback/reference/categories. Prices: https://platform.claude.com/docs/en/about-claude/pricing
- Structured outputs and stop reasons: https://platform.claude.com/docs/en/build-with-claude/structured-outputs/troubleshooting and https://platform.claude.com/docs/en/build-with-claude/handling-stop-reasons
- Prompt injection guidance: https://platform.claude.com/docs/en/test-and-evaluate/strengthen-guardrails/mitigate-jailbreaks
- Claude Code's MCP output limits: https://code.claude.com/docs/en/mcp
- claude-code-action v1.0.298, `docs/security.md` and `docs/usage.md`: https://github.com/anthropics/claude-code-action/tree/v1.0.298/docs
- Managed Code Review plans: https://code.claude.com/docs/en/code-review
- Lookups made for #35: the upstream list `repos/anthropics/claude-code-action/security-advisories` returns the advisory, also without credentials; `advisories/GHSA-3p87-cmgv-85j2` returns 404; the global `affects` query and OSV return nothing.

Dependabot and secrets. GitHub's pages do not agree. One lists the events for which Dependabot's runs lose Actions secrets, and `workflow_run` is not among them (https://docs.github.com/en/code-security/reference/supply-chain-security/dependabot-on-actions). The secrets page says without exception that workflows triggered by Dependabot events get none. Real runs settle it for Actions secrets in general: 12 recent `workflow_run` jobs started by Dependabot in microsoft/playwright, grafana/grafana, quarkusio/quarkus and home-assistant/frontend all log "Secret source: Actions", while Dependabot's `pull_request` jobs in the same repositories log "Secret source: Dependabot". That an environment secret is delivered in such a run is still to be shown by the end-to-end run.

Not verified:

- No model was run on #35. The claim is that the evidence is in reach, not that the model will always find it. The end-to-end run tests it once.
- Token counts and the size of Claude Code's own prompt.
- That `environment: review` in the bot repository's reusable workflow uses the product repository's environment. The documentation implies it but does not say it for a workflow in another repository. The first run shows it.
- That the job's `GITHUB_TOKEN` can read another public repository's advisories. If not, the read is made without credentials.
- That Commit statuses write is really needed when the ruleset is set through the API.
- That `merge-async` with `bypass_rules` false really refuses when a required check is missing. The documentation implies it. A pull request with no verdict shows it once the check is required.
