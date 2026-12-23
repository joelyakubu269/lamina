# ADR-009: Learning Engine in Go, Python Removed

- **Status:** Accepted
- **Date:** 2026-12-11
- **Supersedes:** ADR-004 (Python runtime distribution) in full; the Python rows in ADR-001; decision 7 in ADR-006; decisions 1 and 5 in ADR-008, where they name Python or a subprocess
- **Revisit when:** the learning rules need analysis that is clumsy to write in Go, for example statistical analysis of pilot data

## Context

ADR-008 placed the learning logic in a Python engine, called from Go as a subprocess. That meant installing Python on every school's central computer, keeping two languages, and putting a process launch on the path of every quiz step. Python was also chosen partly so the author could learn it. The author has decided to leave Python out of this project.

## Options considered

### Keep the Python engine (ADR-004 and ADR-008)

- Pros: keeps the original goal of learning Python; rules live apart from the server.
- Cons: Python must be installed on each school computer; a subprocess call per step; two languages to maintain and test; the installation problem in ADR-004 stays open.

### Write the engine in Go, in a separate package

- Pros: one language; one program to install; no subprocess; Go cross-compiles for Windows; simpler tests.
- Cons: no Python learning; the boundary between server and learning rules must be kept by discipline, not by a process boundary.

### Start in Go and add Python later

- Pros: keeps the option open.
- Cons: in practice this is the same as the second option now.

## Decision

1. **The learning engine is a Go package**, `backend/go-service/internal/learning`. It is a set of pure functions. Input: the settings and the pupil's attempt history for a topic. Output: the next step, the ranked patterns, and any teacher flag.
2. **The engine must not import the web server or the database code** (`net/http`, `database/sql` or the project's own handler and store packages). It touches no files except the settings file. This keeps the separation of concerns that the process boundary used to give.
3. **All rules stay as decided** in ADR-006, ADR-007 and ADR-008 (patterns, ranking, flags, checks after targeted help). Only the language and the call mechanism change: a function call replaces the subprocess, and the JSON field names in the test cases file become Go struct fields.
4. **Settings are in one JSON file**, read with `encoding/json`. Nothing is hardcoded.
5. **Standard library only.** Tests use `go test`.
6. **There is no Python in the application or its installation.** `backend/python-engine/` is not created. Python may be used later for offline analysis of pilot data, outside the application.

## Consequences

### Advantages

- Schools need no Python installation, so the offline bundle and version problems from ADR-004 disappear.
- No process launch on each quiz step, so less delay on old computers.
- One language and one build, which cross-compiles for Windows.

### Disadvantages

- The author will not learn Python through this project.
- The engine and the server now share one Go module, so the boundary is kept only by the import rule in decision 2. Check it with `go list -deps ./internal/learning`.
- A coding agent now works in Go, so its permitted folders must be stated precisely: only `internal/learning` and its tests.

### Open questions

- Where the settings file lives, and how it is found at startup.
- The test cases file still describes a JSON command-line contract. Rewrite its contract section for Go types.
