# Laminar

Open-source, offline-first maths learning app for Nigerian Primary 6 pupils. It runs on one central school computer, and pupils use it through browsers on the school network. Stack: Go server, SQLite, plain HTML/CSS/JS. There is no Python (ADR-009).

## Your job and the author's job

- You write the learning engine: the Go package `backend/go-service/internal/learning`, its tests and its settings file. Only when asked, you also write lesson and quiz pages under `frontend/`.
- The author writes the server, database code, API and accounts. Do not edit anything else under `backend/go-service/`, nor `database/`, the ADRs, or `docs/`. If the engine needs something from those parts, describe it and stop.

## Source of truth

- `docs/decisions/ADR-009-learning-engine-in-go.md`, then ADR-008, ADR-007 and ADR-006 for the rules. Where they differ, the newer ADR wins.
- `docs/testing/learning-core-test-cases.md` for the cases. Ignore its JSON command-line contract: per ADR-009 the engine is Go functions, and the JSON field names there become Go struct fields.
- If a rule is not written down, ask. Do not invent it.

## Hard constraints

- Go standard library only. Never run `go get`. Tests use `go test ./internal/learning/...`.
- `internal/learning` must not import `net/http`, `database/sql` or any other package of this project. Check with `go list -deps ./internal/learning`.
- The engine is pure functions. No database, no network, no global state. The only file it reads is the settings file, with `encoding/json`.
- All thresholds come from the settings file. Never hardcode 3, 2, 0.8 or 1 in the logic.
- Attempts are never modified or deleted.
- Invalid input returns an error and never a partial result.
- Pupil-facing text never contains the word "failed" or any failure count.
- Any maths content or misconception tag you draft is marked DRAFT. A teacher must check it.
- Never change a test to make it pass. If a test looks wrong, say so and stop.

## How to work

- Tests first. Show them and stop until the author approves.
- Small tasks. After each one, run `gofmt -l .`, `go vet ./...` and the tests, show the output, and list the files you changed.
- Explain what you wrote in plain language. The author is learning and must be able to explain it.
- Do not run `git commit` or `git push`. The author reviews every change.
