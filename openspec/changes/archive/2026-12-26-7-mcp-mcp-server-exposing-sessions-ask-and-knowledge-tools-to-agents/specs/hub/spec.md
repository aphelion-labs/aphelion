## ADDED Requirements

### Requirement: Clients can fetch the sessions of one project

The hub SHALL answer `GET /sessions?folder=<absolute path>` with the sessions whose `cwd` is in the same project as that folder (requirement "Every folder belongs to one project"; draft ADR 0049), in the same form as a fetch of every session. A `folder` that cannot be used SHALL be answered with 400 and an `error`, as by the knowledge calls; a session whose `cwd` cannot be used SHALL be left out. Without `folder` the answer SHALL hold every session, as before.

#### Scenario: Two repositories of one project

- **WHEN** `shop-web` and `shop-api` are in the project `shop`, the hub lists a session in each and one in `/home/ana/notes`, and a client fetches with the folder of `shop-web`
- **THEN** the answer's `sessions` holds the two sessions of `shop`

#### Scenario: Subfolder and worktree

- **WHEN** a session works in a worktree of `shop-api` and a client fetches with a subfolder of `shop-api`'s main folder
- **THEN** the answer holds that session

#### Scenario: Downloaded folder

- **WHEN** a client fetches with a downloaded folder that is a project of its own and holds a `.git` file pointing to the git directory of `shop-api`
- **THEN** the answer holds only sessions of the downloaded folder

#### Scenario: Folder without git

- **WHEN** a session works in `/home/ana/notes`, which has no git, and a client fetches with that folder
- **THEN** the answer holds that session

#### Scenario: Session in a deleted folder

- **WHEN** the hub lists a session in `shop-api` and an ended one whose folder was deleted, and a client fetches with the folder of `shop-api`
- **THEN** the answer holds the session in `shop-api` and not the other, and is no error

#### Scenario: Folder that cannot be used

- **WHEN** a client fetches with a relative path
- **THEN** the hub answers 400 with an `error` that says so

#### Scenario: Without folder

- **WHEN** a client fetches without `folder`
- **THEN** the answer holds every session, as before
