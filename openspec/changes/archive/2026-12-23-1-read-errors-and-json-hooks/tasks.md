# Tasks

- [x] 1. Keep the last parsed entry of a registry file that exists but cannot be read or parsed, and fail the snapshot on any other read error; verify with tests through the real `Source` that no event is written while a file or directory is unreadable or half-written, and with a daemon test that the snapshot is skipped
- [x] 2. Answer 415 to a hook whose `Content-Type` is not `application/json`; verify that such a request is not recorded and that `application/json; charset=utf-8` is accepted
- [x] 3. Document the content type in `docs/daemon.md`
