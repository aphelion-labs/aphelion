# Spec Delta

## MODIFIED Requirements

### Requirement: Hook receiver never makes a decision

The daemon SHALL receive Claude Code `http` hooks and answer each with an empty success response that carries no decision, so a hook can never change what a session does. A request without a session id or event name SHALL be rejected and not recorded. Owner decision (2026-12-23, issue #1): the receiver listens on `127.0.0.1:18787` with no authentication.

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
