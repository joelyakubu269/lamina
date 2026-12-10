# ADR-006: Learning Rules

- **Status:** Accepted (provisional thresholds, to be validated in the first pilot). Decision 7 is partly superseded by ADR-008.
- **Date:** 2026-12-05
- **Revisit when:** the pilot shows the analyzer almost never flags anyone, flags too many pupils, or teachers say flags are wrong

## Context

Laminar adapts to each pupil by detecting recurring mistakes. Each wrong answer option carries a misconception tag, and the Python analyzer decides when a pupil's answers show a pattern.

A wrong answer has several possible causes: a real misconception (the same wrong rule, repeated), a slip (misreading or rushing), guessing, or a gap in an earlier topic. Only the first is something the app can target. If the app treats every wrong answer as a misconception, it will label children wrongly and show teachers false flags.

## Options considered

### Flag after any wrong answer

- Pros: simple; fast response.
- Cons: a single slip becomes a label; many false flags; teachers stop trusting the app.

### Flag only when a clear pattern exists

- Pros: flags carry real evidence; fewer false labels; teachers can trust them.
- Cons: some pupils are never flagged because their mistakes are scattered, so the app needs another way to help them.

### Always try to assign a "best guess" misconception

- Pros: every pupil gets a targeted response.
- Cons: invents patterns where none exist; targeted help may be wrong.

## Decision

1. **A misconception flag appears only when a clear pattern exists.** A pattern means the same misconception tag appears at least 3 times for a pupil, across at least 2 different questions. The threshold is provisional.
2. **When there is no clear pattern, the app behaves normally.** The pupil follows the standard path (usual difficulty, advancing when they do well). Nothing is shown to the pupil, and the absence of a pattern is never flagged to the teacher by itself. A pupil who keeps failing with no pattern is flagged only through the repeated-failure rule in ADR-007 (after 2 failed checks on a topic).
3. **There are two separate signals:**
   - **Misconception flag:** needs a pattern. Triggers targeted help for that pupil.
   - **Weak-topic signal:** low accuracy on a topic, with no pattern needed. The pupil stays on easier practice and does not advance, and the teacher can see the topic is weak.
4. **Every attempt stores** the question, the option chosen, its misconception tag, whether it was correct, the answer time, and a timestamp. Attempts are never edited or deleted, only added.
5. **"No pattern" is not logged as a separate event.** It is the absence of a repeated tag and can be worked out from the stored attempts whenever needed, for example to measure how common random mistakes are during the pilot.
6. **Teacher flags are evidence-based.** A class-level flag states the count (for example "7 of 24 pupils"), not only a percentage, and lists only pupils in that teacher's own classes.
7. **The analyzer returns a simple result per pupil and topic:** either "pattern found" (with the tag and how many times) or "no pattern", plus accuracy for the weak-topic signal. It decides nothing about what the interface shows. The Go service does that.

## Consequences

### Advantages

- Flags are credible, so teachers are more likely to act on them.
- Pupils with a one-off slip are not labelled.
- Pupils whose mistakes are scattered still get help through the weak-topic signal.
- The stored attempts are enough to evaluate the rules later without extra logging.

### Disadvantages

- A pupil with real but inconsistent difficulties gets no targeted help from the misconception flag, only the weak-topic signal and a teacher's attention.
- The threshold of 3 repeats is a guess. Too high and the analyzer rarely fires. Too low and it flags slips.
- Detection needs enough questions per misconception. Each misconception should be tested by at least 3 different questions, which means more content to write.
- Weak-topic and misconception signals could disagree, and the interface must show them clearly without confusing the teacher.

### Open questions

- What accuracy level counts as a weak topic, and over how many questions?
- Should very fast answers (probably guesses) count less toward a pattern? If so, what time limit?
- Should a pattern expire (for example, ignore mistakes older than a few weeks)?
- When a topic gives scattered errors, should the app test the prerequisite topics automatically?
- What does the pupil see when a flag is raised, and what does the teacher see?

### Validation plan

Before building more, test the pattern assumption with a paper diagnostic: at least 3 questions per misconception, given to one class. Write the pass mark first (for example: at least half of pupils who pick a tagged wrong answer once pick the same tag again on a different question). If most pupils' mistakes are inconsistent, revisit this ADR before building the analyzer.
