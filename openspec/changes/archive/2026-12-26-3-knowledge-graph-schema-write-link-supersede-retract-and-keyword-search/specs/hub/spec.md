## ADDED Requirements

### Requirement: Reading never waits for writing

A call that only reads the hub's database SHALL NOT wait for a call that writes to it, however long that one takes, and SHALL see everything that was written before it began and nothing that is written while it runs (draft ADR 0028). A call that writes SHALL hold up other writes only while it stores what belongs together; what it reads from the disk and looks up for its answer SHALL be done before.

#### Scenario: Search during a write

- **WHEN** a write is going on in one project and a client searches in another one, or in the same one
- **THEN** the search answers before the write ends, and finds what was written before that write

#### Scenario: Read after a write

- **WHEN** a client has the answer to a write and then reads
- **THEN** the read sees what was written

#### Scenario: Write that is refused

- **WHEN** a write is going on, and a client writes a note with a link to a node that does not exist
- **THEN** the hub answers 404 before the first write ends

### Requirement: Requests are limited in size

The hub SHALL answer a request whose body is larger than 10 MB, 10,485,760 bytes, with 413 and an `error` that names the limit, and SHALL store nothing. It is the limit that the owner chose for hook bodies (issue #45, 2026-12-24; daemon requirement "Hook bodies are limited in size"), for the same reason: it protects the daemon's memory, also from an agent in a downloaded folder, which runs as the user and can reach the socket.

#### Scenario: Body over the limit

- **WHEN** a client sends a write, or a request to join a project, of more than 10,485,760 bytes
- **THEN** the hub answers 413 with an `error` that names the limit, and nothing is stored or changed

#### Scenario: Body at the limit

- **WHEN** a client writes a note with a request of exactly 10,485,760 bytes
- **THEN** the note is stored
