# Laminar

Open-source, offline-first maths learning app for Nigerian Primary 6 pupils. It runs on one central school computer, and pupils use it through browsers on the school network. Stack: Go server, Python learning engine, SQLite, plain HTML/CSS/JS.

## Your job and the author's job

- You build the Python learning engine in `backend/python-engine/`, its tests, and (only when asked) the lesson and quiz pages under `frontend/`.
- The author writes the Go server, SQLite code, API plumbing and account screens. Do not edit `backend/go-service/` or `database/`. If the engine needs something from Go, describe it and stop.

## Source of truth

@docs/decisions/ADR-008-learning-core-decisions.md
@docs/testing/learning-core-test-cases.md

Also read when relevant: ADR-006 (learning rules), ADR-007 (lesson flow), ADR-004 (how Go and Python communicate), ADR-005 (school isolation). Where ADRs differ, the newer one wins. If a rule is not written down, ask. Do not invent it.

## Hard constraints

- Python standard library only. No pip installs. Tests use `unittest` and run with `python3 -m unittest discover`.
- The engine is pure functions: JSON in on stdin, JSON out on stdout. No database, no network, no file access except the settings file.
- All thresholds come from `backend/python-engine/settings.json`. Never hardcode 3, 2, 0.8 or 1 in logic.
- Attempts are never modified or deleted. Only added.
- Invalid input: exit non-zero with a JSON error. Never print partial output.
- No frameworks or third-party dependencies, in Python or in frontend code.
- Pupil-facing text never contains the word "failed" or any failure count.
- Any maths content or misconception tags you draft are marked DRAFT. A teacher must check them.
- Do not edit ADRs or the test cases file. Propose changes and wait.

## How to work

- Small tasks. Confirm the tests first, then write the code. Never change a test to make it pass. If a test looks wrong, say so and stop.
- After each task: run all tests, show the results, and list the files you changed.
- Explain what you wrote in plain language. The author is learning and must be able to explain it.
- Do not run `git commit` or `git push`. The author reviews every change and commits.
