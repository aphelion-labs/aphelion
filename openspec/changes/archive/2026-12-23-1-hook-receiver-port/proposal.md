Issue: #1

# Proposal

## Why

On 2026-12-23 the owner moved the hook receiver from `127.0.0.1:8787` to `127.0.0.1:18787` (issue #1), replacing the address decided on 2026-11-18. Another program on the development machine already uses 8787, and IANA registers it to another service.

## What Changes

- The hook receiver listens on `127.0.0.1:18787`, still with no authentication.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `daemon`: "Hook receiver never makes a decision".

## Impact

- Code: the `HookAddr` constant in `internal/daemon`.
- Docs: `docs/daemon.md` and ADR 0014.
- Hooks already set up with the old address must be changed to the new one.
