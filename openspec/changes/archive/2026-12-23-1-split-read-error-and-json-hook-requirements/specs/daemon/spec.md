# Spec Delta

## MODIFIED Requirements

### Requirement: Claude Code sessions are discovered from the registry

The Claude Code adapter SHALL list every session that has a parseable `*.json` entry in `~/.claude/sessions/` backed by a live process, whatever started it: an interactive terminal session, a `claude -p` run or a background session. Claude Code rewrites entries in place, so while an entry's file exists but cannot be read or parsed, the adapter SHALL keep the entry it last parsed from that file.

#### Scenario: Interactive session

- **WHEN** a registry entry has `entrypoint` `cli` and `kind` `interactive`, and its process is live
- **THEN** the session is listed

#### Scenario: Headless run

- **WHEN** a `claude -p` run is live, which registers with `kind` `interactive` and an `entrypoint` starting with `sdk`
- **THEN** the session is listed

#### Scenario: Background session

- **WHEN** a registry entry has `kind` `bg` and its process is live
- **THEN** the session is listed

#### Scenario: Half-written entry

- **WHEN** a live session's registry file is empty or cut short while Claude Code rewrites it
- **THEN** the session keeps its last parsed entry and no event is written

#### Scenario: Unreadable registry

- **WHEN** the registry directory exists but cannot be read
- **THEN** the daemon logs the error and writes no event until it can be read again

### Requirement: Hook receiver never makes a decision

The daemon SHALL receive Claude Code `http` hooks and answer each with an empty success response that carries no decision, so a hook can never change what a session does. A request without a session id or event name SHALL be rejected and not recorded. Owner decision (2026-11-18, issue #1): the receiver listens on `127.0.0.1:8787` with no authentication.

#### Scenario: PermissionRequest hook

- **WHEN** the receiver gets a `PermissionRequest` hook for `Bash`
- **THEN** it answers with a success status and an empty body
- **AND** it appends one record to the session's hook log

#### Scenario: Malformed hook body

- **WHEN** the receiver gets a body that is not a hook JSON object with a session id and event name
- **THEN** it answers with a client error and records nothing

#### Scenario: Hook posted by a web page

- **WHEN** the receiver gets a hook body with `Content-Type` `text/plain`
- **THEN** it answers 415 and records nothing

## ADDED Requirements

### Requirement: Read errors do not end a session

When the registry directory, the projects directory, a project folder or a process's `/proc/<pid>/stat` exists but cannot be read, the daemon SHALL log the error and skip that snapshot, so that no session is reported as ended because of it. A project folder the user has no permission to read SHALL hide only its own sessions.

#### Scenario: Unreadable process

- **WHEN** a live session's `/proc/<pid>/stat` exists but cannot be read
- **THEN** no event is written for that snapshot

#### Scenario: Project folder of another user

- **WHEN** the user has no permission to read a project folder
- **THEN** the sessions of every other folder are still reported

### Requirement: Hooks are accepted only as JSON

The hook receiver SHALL answer a request whose `Content-Type` is not `application/json`, parameters such as `charset` aside, with 415 and record nothing, so that a web page cannot post a hook without a CORS preflight.

#### Scenario: JSON with a charset

- **WHEN** the receiver gets a hook with `Content-Type` `application/json; charset=utf-8`
- **THEN** it answers with a success status and records it
