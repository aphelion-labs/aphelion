---
title: "The hook listener accepts only requests addressed to its own loopback address"
status: proposed
date: 2026-12-25
deciders: product owner
consulted: Claude, propose run for issue #45, 2026-12-25
---

# 0027 The hook listener accepts only requests addressed to its own loopback address

## Context and problem statement

The daemon receives Claude Code `http` hooks on `127.0.0.1:18787`, with no authentication (ADR 0014; owner, issue #1, 2026-12-23). It refuses a body that is not `application/json`, so a web page cannot post a hook without a CORS preflight. The review of pull request #27 (issue #45, item 3) showed that this does not stop DNS rebinding: a page at `attacker.example` rebinds its own name to `127.0.0.1`, and its JSON posts to `http://attacker.example:18787/hooks/claude-code` are then same-origin, need no preflight, and reach the receiver. A page in any browser on the machine could then write false facts, such as an open question, into any session's hook log. What must a request carry for the listener to accept it?

## Decision drivers

- A web page cannot post a hook, by any route.
- No authentication: the owner decided the receiver has none.
- Claude Code's hooks work unchanged, with the URL that #11 installs.
- One check for every adapter's route, because the listener is the daemon's (ADR 0014).
- Little code.

## Considered options

1. The listener accepts a request only when its `Host` header equals the listener's address, `127.0.0.1:18787`, exactly; otherwise it answers with a client error and records nothing.
2. As 1, but `localhost:18787` is accepted as well.
3. The listener refuses every request that carries an `Origin` header.
4. A shared secret in the hook URL or a header, written by the installer.

## Decision outcome

Chosen option: 1, because a rebound page always sends its own name in `Host`, so the check closes the attack, and it needs no secret and no change to Claude Code.

- The check sits at the daemon's hook listener, before any adapter's handler, so a second adapter (ADR 0009) gets it too. The private socket of ADR 0035 needs no such check, because no web page can reach it.
- The one hook URL that works is `http://127.0.0.1:18787/hooks/claude-code`, as `docs/daemon.md` says. Whether #11 installs `http` hooks at all is open since ADR 0035; if it does, they have this URL.
- A request with no `Host`, such as an HTTP/1.0 one, is refused.

### Consequences

- Good, because a rebound page is refused, whatever its `Origin`.
- Good, because it is one comparison, with no secret to install or keep.
- Bad, because a user who writes `localhost` in a hook URL by hand gets errors, which Claude Code reports as non-blocking hook errors, and the session loses the hook's facts. No hooks are installed for users yet.
- Neutral, because a local program can still post hooks, as before: the owner chose no authentication, and this does not change that.

### Confirmation

- Tests for the scenarios of the daemon requirement "Hooks are accepted only at the receiver's own address": a foreign `Host` with a matching `Origin`, `localhost`, and the listener's own address.
- Review checks that the installer of #11, if it writes `http` hooks, writes `127.0.0.1`, not `localhost`.

## Pros and cons of the options

### Exact Host match

- Good, because it closes DNS rebinding with one comparison.
- Bad, because a hand-written `localhost` URL fails.

### Exact Host match, localhost too

- Good, because a hand-written `localhost` URL works.
- Bad, because `localhost` can resolve to `::1`, where the listener does not listen, so such a URL may fail anyway, and two accepted names are two to keep right.

### Refuse requests with an Origin header

- Good, because browsers send `Origin` on cross-origin and on same-origin POST requests, and Claude Code is not a browser.
- Bad, because it rests on which headers browsers choose to send, which has changed between browser versions, where the `Host` check rests on the name the page itself was loaded from.

### Shared secret

- Good, because it would also keep out other local programs.
- Bad, because it is authentication, which the owner decided against for the receiver, and it needs a secret stored where the hook configuration can read it.

## More information

- Issue #45, item 3 (checked 2026-12-25).
- Code on main at c04e9e6: `internal/adapter/claudecode/hookhandler.go`, `internal/daemon/daemon.go` (`hookMux`).
- DNS rebinding: https://en.wikipedia.org/wiki/DNS_rebinding (checked 2026-12-25).
- Change folder: `openspec/changes/archive/2026-12-25-45-pin-hook-port/design.md`, D2.
