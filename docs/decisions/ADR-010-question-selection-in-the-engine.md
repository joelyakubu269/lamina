# ADR-010: Question Selection in the Engine

- **Status:** Accepted (provisional numbers, to be validated in the first pilot)
- **Date:** 2026-12-12
- **Revisit when:** the pilot shows pupils meeting questions that are too hard or too easy, or the mastery rate seems to reward guessing

## Context

The learning engine decides what happens next (ADR-007, ADR-008, ADR-009), but someone must also choose which question the pupil sees. If the Go server chose it, the rule "never serve a harder question before the easier idea is learned" would live outside the tested engine. A pupil who gets a question that needs a concept they have not learned will fail it for the wrong reason, and the engine would record a misconception that is really a missing prerequisite. That would corrupt the pattern data.

## Options considered

### The engine returns criteria and Go chooses the question

- Pros: the engine never sees the question bank.
- Cons: the sequencing rule is split between two codebases and is not covered by the engine's tests.

### The engine chooses from candidates that Go passes in

- Pros: all sequencing rules live in one tested place; Go only loads and serves.
- Cons: Go must pass question metadata on every call.

## Decision

1. **The engine chooses the question.** On each call Go passes the pupil's complete attempt history (ADR-009), the settings, the topic's candidate questions (question ID, skill, difficulty), and the skills with their prerequisites. The engine returns the chosen question ID, or a reason why there is none. Go serves that question and never decides sequencing.
2. **Every question has a skill and a difficulty** (a whole number from 1). Each skill lists its prerequisite skills. The prerequisite graph must have no cycles, and the engine returns an error if it has.
3. **A skill is mastered** when the pupil has taken a check on it with accuracy at least `mastery_ratio` (0.6, which is 3 of 5). This is separate from `pass_ratio` (0.8, which is 4 of 5), which decides whether a topic check is passed. Mastery unlocks dependent skills and harder questions. Passing completes the check.
4. **Selection rules**, applied in this order:
   - Never serve a question whose skill has an unmastered prerequisite. Serve a question from the first unmastered prerequisite instead.
   - Within a skill, never serve difficulty `d` (above 1) until the pupil has mastered the skill at difficulty `d - 1`.
   - Prefer questions the pupil has not seen on this topic. If none is left at the allowed level, reuse the least recently seen one at the same or a lower difficulty. Never serve a harder question as a substitute.
   - A new pupil with no history starts at difficulty 1 of the first skill that has no prerequisites. Ties between skills are broken by skill ID.
5. **If no eligible question exists, the engine says so** and returns a reason. Go reports a content problem. It never serves an ineligible question.
6. The engine stays a pure, stateless function with no database access, as in ADR-009.

## Consequences

### Advantages

- All learning rules, including sequencing, are in one package with tests.
- Prerequisite gaps are separated from misconceptions, so pattern data is cleaner.
- This gives a concrete rule for stepping back to a prerequisite, which ADR-007 left open.

### Disadvantages

- A pupil guessing blindly gets 3 or more of 5 right about 10% of the time with four options, against about 1.6% at 4 of 5. Some guessers will count as having mastered a skill. The setting is adjustable.
- Every question needs a skill and a difficulty, and every skill needs its prerequisites. This is more content work, and a teacher must check it. Mark unchecked labels as DRAFT.
- Go passes more data on each call.
- Attempts that refer to a question that no longer exists must be handled. This is not decided yet.

### Open questions

- Does a check contain questions from one skill only, or several? One skill per check is simpler, because mastery is measured per skill.
- If several prerequisites are unmastered, which comes first? Default: the first by skill ID.
- What does the engine do with an attempt whose question ID is not in the candidate list: return an error, or ignore it?
- What if a skill has fewer questions than a check needs?
