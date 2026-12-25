# ADR-011: Events, Check Size and the Next-Step Rules

- **Status:** Accepted (provisional numbers, to be validated in the first pilot)
- **Date:** 2026-12-25
- **Revisit when:** the pilot shows pupils flagged too early or too late, or stuck in loops

## Context

The engine is stateless and reads the pupil's complete history on every call (ADR-009). The flow in ADR-007 and ADR-008 depends on two things that are not in the attempts: whether the lesson and the targeted explanation have been shown, and how many questions make up a check. Without the first, the engine cannot tell a pupil who received targeted help from one who did not. Without the second, a half-finished check looks like a failed check.

## Decision

1. **Events are an append-only list**, passed with the attempts. An event has an event ID, a kind, a tag (only for targeted help) and a time, and a `before_check_no`, the number of the check it comes before (1 or more). Kinds: `lesson_delivered` and `targeted_help_delivered`. Go writes an event when it shows the item. Events are never edited or deleted. Duplicate event IDs count once. An unknown kind, an empty event ID, a targeted help event without a tag, or a `before_check_no` below 1 is an error.
2. **New settings:** `questions_per_pre_check`, `questions_per_check`, `max_failed_checks` (2) and `checks_after_targeted_help` (1). Each is validated only by the function that uses it, and must be at least 1.
3. **A check is complete when it has at least `questions_per_check` attempts** (the pre-check: `questions_per_pre_check`). An incomplete check is never judged as passed or failed.
4. **`NextStep(settings, attempts, events)` returns a step:** an action, a check number, a tag, a retry flag, a flag kind, the ranked patterns and the check results. Actions: `pre_check`, `lesson`, `check`, `targeted_help`, `move_on`, `flag_teacher`. Choosing the actual question is a later task (ADR-010).
5. **The rules, in this order. The first that applies wins:**
   1. The pre-check is missing or incomplete: `pre_check` (check number 0).
   2. No `lesson_delivered` event exists: `lesson`.
   3. No check exists: `check`, check number 1.
   4. The last check is incomplete: `check`, with that check number.
   5. The last check passed: `move_on`.
   6. The last check failed and at least one pattern exists. The top-ranked tag is the target.
      - No `targeted_help_delivered` event exists for the target tag: `targeted_help`, with the tag, and the check number of the next check.
      - Otherwise, count the complete checks numbered at or above that event's `before_check_no`. If the count is at least `checks_after_targeted_help`: `flag_teacher`, kind `pattern`. If not: `check`, with the next check number.
   7. The last check failed and no pattern exists. Count the complete failed checks, with check number 1 or more. If the count is at least `max_failed_checks`: `flag_teacher`, kind `no_clear_pattern`. Otherwise: `check`, with the next check number and the retry flag set, so Go shows a different explanation before the first question.
6. **The flag step carries its evidence:** all ranked patterns, all check results, and the tags for which targeted help was delivered.
7. The pre-check never counts as a failed check, and never causes a flag.

## Consequences

### Advantages

- The engine stays stateless, and a flag can show exactly which help the pupil received.
- A half-finished check is never judged.
- The rules can be replayed over stored history if the settings change.

### Disadvantages

- Go must write an event every time it shows a lesson or targeted help, and it must use the check number the engine returned. A missing event makes the engine repeat the step.
- A pupil whose top-ranked tag changes between checks can receive several targeted explanations before a flag. This is not capped yet.
- Where the check size differs between topics, the setting would need to become per topic.

### Open questions

- Should the number of targeted explanations before a flag be capped?
- How many questions in the pre-check and in a check? (Suggested: 5 each.)
- What does Go do when the pupil leaves in the middle of a lesson or an explanation?
