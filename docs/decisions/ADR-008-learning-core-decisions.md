# ADR-008: Learning Core Decisions

- **Status:** Accepted
- **Date:** 2026-12-10
- **Supersedes:** ADR-006 decision 7 (who decides what happens next) and ADR-007 decisions 5 and 6 (when the teacher is flagged), where they differ from this ADR
- **Revisit when:** running the Python engine on a school computer proves too slow or unreliable, or pupils with several patterns are flagged too early or too late

## Context

Three questions were left open when the learning rules were written: where the flow logic lives, what happens when a pattern first appears after the second failed check, and how to order several patterns for one pupil.

## Decision

1. **The flow logic lives in Python, next to the analyzer.** One Python engine decides everything about learning: whether a check is passed, whether a pattern exists, what the pupil does next, and whether the teacher is flagged. It is a set of pure functions. It receives the settings and the pupil's full attempt history for a topic, and returns the next step and any flag. It keeps no state of its own and never touches the database. The Go service stores attempts, calls the engine (JSON in, JSON out, as in ADR-004) and shows the result to the pupil or teacher. The Go service never decides pass or fail, patterns or flags. This replaces ADR-006 decision 7, which gave that role to the Go service.
2. **All patterns are returned, ranked.** Every tag that meets the pattern threshold is returned, whenever it occurred. Tags are ranked by count (highest first), and ties go to the tag with the most recent occurrence. The ranking decides the order of targeted explanations only.
3. **A pupil is flagged for a pattern only after targeted help.** If a pattern first appears after a failed check at which no targeted explanation has been delivered yet (for example, after the 2nd failed check on the no-pattern path), the pupil receives the targeted explanation and then takes one more check before any flag. If that check is passed, the pupil moves on. If it is failed, the teacher is flagged. The number of checks after targeted help is a setting, `checks_after_targeted_help`, currently 1. A pupil with no pattern at the 2nd failed check is still flagged as "no clear pattern" (ADR-007 decision 6). This replaces the "flag with targeted help not delivered" idea in ADR-007's open questions.
4. **Settings stay in one place.** All thresholds (`pattern_min_repeats`, `pattern_min_distinct_questions`, `pass_ratio`, `max_failed_checks`, `checks_after_targeted_help`) are in one settings file read by the engine. Nothing is hardcoded in the Go service.
5. **The engine uses only the Python standard library**, including its tests (the `unittest` module), in line with ADR-004.

## Consequences

### Advantages

- All learning rules are in one language and one place.
- The rules most likely to change during the pilot can be edited without touching the server code.
- Pure functions are easy to test with the cases in `docs/testing/learning-core-test-cases.md`.
- The author learns Python on the part of the project that matters most.

### Disadvantages

- Python is now on the critical path of every quiz step. If Python is missing or fails, pupils cannot continue, so Go must check for it at startup and show a plain-language error (ADR-004).
- Starting a Python process for each step adds delay, which may be noticeable on old school computers. Measure it in the first pilot. If it is too slow, revisit with a long-running local engine process.
- Go must send the pupil's full history on every call. This is small data, but the contract must stay stable.
- A pupil can now take up to 3 checks before being flagged (check 1 fails with no pattern, check 2 fails and a pattern appears, check 3 follows the targeted explanation).
- Go and Python must agree on field names and meanings, so the JSON contract in the test cases file is the single source of truth.

### Open questions

- When a pupil has two ranked patterns, how many targeted explanations are delivered before a flag, and in what order? Suggested starting point: deliver the first-ranked explanation, run the check, and include all patterns and the explanations delivered in the teacher flag.
- A tag with a high count from the pre-check that the pupil has not repeated since the lesson may already be resolved but would still rank first. Watch for this in the pilot.
