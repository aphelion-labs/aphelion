Issue: #1

# Proposal

## Why

The change `1-read-errors-and-json-hooks` added its rules to two existing requirements, which made both longer than the 500 characters `openspec validate --all --strict` allows, so the living spec failed the check.

## What Changes

- The rule on unreadable directories and processes, and the rule on the hook content type, become requirements of their own: "Read errors do not end a session" and "Hooks are accepted only as JSON". No behaviour changes.
- Three scenarios are added for cases that had none: an unreadable process, a project folder of another user, and JSON with a charset.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `daemon`: the two requirements above are added; "Claude Code sessions are discovered from the registry" and "Hook receiver never makes a decision" are shortened.

## Impact

- Code: comments that cite the requirements.
