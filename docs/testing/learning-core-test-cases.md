# Learning core: contract and test cases

Source rules: ADR-006 (learning rules) and ADR-007 (lesson flow). Every value marked *provisional* lives in one settings file, so tests read the setting and do not hardcode it.

## Settings (provisional)

| Setting | Value | Source |
|---|---|---|
| `pattern_min_repeats` | 3 | ADR-006 |
| `pattern_min_distinct_questions` | 2 | ADR-006 |
| `pass_ratio` | 0.8 (4 of 5) | ADR-007 |
| `max_failed_checks` | 2 | ADR-007 |
| `checks_after_targeted_help` | 1 | ADR-008 |

## Analyzer contract (draft, to be confirmed)

The analyzer receives the attempts for **one pupil on one topic** and returns a classification. It decides nothing about what the interface shows (ADR-006, decision 7).

Input (JSON on standard input):

```json
{
  "topic_id": "fractions",
  "settings": { "pattern_min_repeats": 3, "pattern_min_distinct_questions": 2 },
  "attempts": [
    {
      "attempt_id": "uuid",
      "question_id": "q1",
      "stage": "pre_check",
      "check_no": 0,
      "correct": false,
      "tag": "adds_tops_and_bottoms",
      "answer_ms": 4200,
      "at": "2026-12-05T09:00:00Z"
    }
  ]
}
```

- `stage` is `pre_check` or `check`. `check_no` is 0 for the pre-check, then 1, 2, and so on.
- `tag` is `null` for correct answers and for wrong options that carry no misconception tag.

Output (JSON on standard output):

```json
{
  "patterns": [ { "tag": "adds_tops_and_bottoms", "count": 3, "distinct_questions": 2, "last_seen": "2026-12-05T09:10:00Z" } ],
  "accuracy_by_check": { "0": 0.4, "1": 0.6 }
}
```

If no pattern: `"patterns": []`. Patterns are ranked by count (highest first), ties by most recent occurrence (ADR-008). Invalid input: the analyzer exits with a non-zero code and a JSON error message, and never prints a partial result.

## A. Pattern detection (analyzer)

| # | Situation | Expected |
|---|---|---|
| A1 | Same tag 3 times, across 3 different questions | pattern found, count 3, distinct questions 3 |
| A2 | Same tag 3 times, across exactly 2 different questions | pattern found |
| A3 | Same tag 3 times, all on one question (for example, the same question retried) | no pattern (needs 2 different questions) |
| A4 | Same tag only 2 times | no pattern |
| A5 | Three different tags, once each | no pattern |
| A6 | Correct answers have no tag | ignored; never counted toward a pattern |
| A7 | Wrong answer with `tag: null` (untagged distractor) | counts toward accuracy, not toward any pattern |
| A8 | Pre-check answers plus check answers add up to 3 of one tag | pattern found (pre-check counts, ADR-007 decision 3) |
| A9 | Two tags both reach the threshold | both returned, ranked by count (highest first), ties by most recent occurrence (ADR-008) |
| A10 | Empty attempts list | no pattern; accuracy empty |
| A11 | Same tag, but answers repeated with identical `attempt_id` | duplicates counted once |
| A12 | Unknown `stage` value, or missing `question_id` | error exit, no partial output |

## B. Accuracy

| # | Situation | Expected |
|---|---|---|
| B1 | A check with 5 questions, 4 correct | accuracy 0.8 for that check |
| B2 | A check with 5 questions, 3 correct | accuracy 0.6 |
| B3 | Pre-check and checks reported separately | one accuracy per `check_no`, so before and after can be compared (ADR-007 decision 11) |
| B4 | A check with 0 answered questions | not reported, no division by zero |

## C. Lesson flow (rules the Python engine applies; the Go service only stores data and shows the result, ADR-008)

| # | Situation | Expected |
|---|---|---|
| C1 | Pupil scores 5 of 5 on the pre-check | still goes to the lesson (no skipping) |
| C2 | Pupil scores 0 of 5 on the pre-check | goes to the lesson; no flag raised |
| C3 | Check scores 4 of 5 | passed; move to next topic |
| C4 | Check scores 3 of 5 | not passed |
| C5 | Check 1 failed, pattern found | adaptive path: targeted explanation for that tag, then check 2 |
| C6 | Check 1 failed, no pattern | normal retry: different explanation, different questions; no flag |
| C7 | Check 1 failed with pattern, adaptive delivered, check 2 passed | move on; no flag |
| C8 | Check 1 failed with pattern, adaptive delivered, check 2 failed | flag teacher: type "pattern", with tag, explanation delivered and both check results |
| C9 | Check 1 failed with no pattern, check 2 failed with no pattern | flag teacher: type "no clear pattern" |
| C10 | Check 1 failed, no pattern; check 2 failed, and a pattern is now found | targeted explanation is delivered, then one more check (check 3). Passed: move on. Failed: flag teacher, type "pattern" (ADR-008) |
| C11 | Pre-check failed, then check 1 failed | not flagged (flag needs 2 failed checks after the lesson) |
| C12 | Pre-check failed only | the pre-check never counts toward `max_failed_checks` |
| C13 | Pupil on retry | questions differ from every earlier check on that topic |
| C14 | Question pool runs out of unseen variants | **open question**: reuse the least recently seen questions |
| C15 | Any message shown to the pupil | contains no "failed" and no failure count (ADR-007 decision 9) |
| C16 | `max_failed_checks` changed to 3 in settings | flag arrives after the 3rd failed check, without code changes |

## D. Rules that apply to everything the agent writes

These aren't test cases, but the agent must follow them (see ADR-001, ADR-005, ADR-006).

- Attempts are only ever inserted. No update or delete anywhere in the learning code.
- Every database query is limited to the signed-in user's school.
- No new dependency without a written justification.
- Python analyzer uses the standard library only, and reads and writes JSON only.
- Teachers see only their own classes' pupils.

## Open questions to settle before the agent starts

1. When a pupil has two ranked patterns, how many targeted explanations are delivered before a flag, and in what order (see ADR-008)?
2. What happens when the pool runs out of unseen questions (C14). Default: reuse the least recently seen questions.

Resolved by ADR-008: tie-break order (A9), a pattern appearing after the 2nd failed check (C10), and where the flow logic lives (Python).
