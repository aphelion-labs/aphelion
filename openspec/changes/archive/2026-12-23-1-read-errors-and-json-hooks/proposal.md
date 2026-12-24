Issue: #1

# Proposal

## Why

The review of PR #27 found two gaps the daemon spec is silent on. A registry file that is unreadable or half-written for a moment made its session look ended, and so did a registry directory that could not be read. The hook receiver took any content type, so a web page could post hooks without a CORS preflight.

## What Changes

- A registry entry keeps its last parsed content while its file exists but cannot be read or parsed. Any other failed read of the registry, the projects or a process skips that snapshot, so a read error never reports a session as ended.
- The hook receiver accepts only `application/json`, which Claude Code sends (https://code.claude.com/docs/en/hooks, checked 2026-12-23), and answers 415 otherwise.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `daemon`: "Claude Code sessions are discovered from the registry" and "Hook receiver never makes a decision".

## Impact

- Code: `internal/adapter/claudecode` (registry, liveness, source, hook handler).
- Out of scope: a hook body size limit and the hook port, which are with the owner.
