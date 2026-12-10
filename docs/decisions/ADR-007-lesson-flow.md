# ADR-007: Lesson Flow (Mastery Learning)

- **Status:** Accepted, revised (provisional numbers, to be validated in the first pilot). Decisions 5 and 6 are partly superseded by ADR-008.
- **Date:** 2026-12-05
- **Revisit when:** pilot data shows pupils stuck in loops, passing by guessing, or flags arriving too early, too late or never

## Context

Laminar teaches one topic at a time (for example, fractions). A pupil should not move on until they have understood the topic. A pupil who still cannot pass after the app has found their specific misconception and tried a targeted approach needs a person, not more repetition.

This ADR builds on ADR-006, which defines misconception patterns and the weak-topic signal.

## Options considered

### Fixed path: every pupil takes every lesson once, then moves on

- Pros: simple.
- Cons: leaves behind pupils who did not understand.

### Mastery learning with a pre-check, skipping the lesson when the pupil passes it

- Pros: saves time for pupils who already know the topic.
- Cons: a lucky pass on the pre-check skips teaching; removes the "before" and "after" comparison on the same path.

### Mastery learning where every pupil takes the lesson and quiz

- Pros: no pupil skips teaching by luck; every pupil has a before (pre-check) and after (check) result, which is the evidence needed to measure improvement; simpler rules.
- Cons: pupils who already know the topic repeat material, so the lesson and check should be short.

## Decision

The flow for each topic is:

```
Pre-check (not counted, answers and tags stored)
   ↓   (every pupil continues, whatever the score)
Lesson
   ↓
Check
 ├─ Passed → move on to the next topic
 └─ Not passed → look for a pattern (ADR-006)
        ├─ Pattern found → adaptive approach: targeted explanation → Check again
        │        ├─ Passed → move on
        │        └─ Not passed → FLAG TEACHER
        └─ No pattern → normal path: retry with a different explanation and different
                        questions
                 ├─ Passed → move on
                 └─ 2nd failed check on this topic → FLAG TEACHER ("no clear pattern")
```

1. **A pre-check comes before every lesson, and every pupil takes the lesson and quiz** whatever they score on the pre-check. The pre-check never skips teaching.
2. **The pre-check never triggers a flag.** The pupil has not been taught yet. Its answers are stored with misconception tags and count towards pattern detection together with later checks.
3. **A failed check does not flag the teacher by itself.** After a failed check the app looks for a pattern using ADR-006's rule (the same tag at least 3 times across at least 2 different questions, counting the pre-check and all checks on the topic).
4. **When a pattern is found, the adaptive approach starts**: the pupil sees the targeted explanation for that misconception, then takes another check.
5. **The teacher is flagged only when a pupil fails a check after the adaptive approach has been delivered.** A pupil who fails the pre-check and then the first check is not flagged.
6. **When no pattern is found, the pupil continues on the normal path.** The retry shows a different explanation or a simpler example, with different questions. The absence of a pattern is not itself a reason to flag. However, **after the 2nd failed check on the same topic with no pattern, the teacher is flagged** as "no clear pattern, needs a person". This is the same limit as for pupils on the adaptive path (decision 5), so every pupil is flagged after their second failed check, whichever path they are on. The limit of 2 is provisional and is stored as one adjustable setting. Failed checks are counted after the lesson only, never the pre-check. If a pattern appears after the first failed check, the pupil moves to the adaptive path in decision 4.
7. **Passing a check means at least 4 out of 5 correct.** With four options per question, blind guessing passes about 1.6% of the time.
8. **Each check uses different questions** from earlier checks on the same topic, drawn from a pool of variants, so pupils cannot pass by memorising answers.
9. **The pupil never sees the word "failed" or any failure count.** Messages use wording such as "let's look at this another way".
10. **The teacher flag shows** the pupil, the topic, the misconception tag, which targeted explanation was delivered, and the check results, so the teacher can step in with context.
11. **Pre-check and check results are kept for every pupil**, so improvement on a topic can be measured as the difference between the pre-check and the final check.

## Consequences

### Advantages

- No pupil skips teaching by a lucky pre-check.
- Teachers are flagged only after the app has tried a targeted approach, so flags are credible and arrive with context.
- Pupils are never flagged before being taught.
- Every pupil has a before and after result, which supports measuring whether Laminar helps pupils improve.

### Disadvantages

- Each topic needs a pre-check, a lesson, a targeted explanation per misconception, and a pool of question variants. This is a lot of content to write.
- Flagging after only 2 failed checks may flag pupils who would have passed on a third attempt, and in a large class many flags may arrive at once. The number 2 is a guess and must be adjustable.
- Pupils who already know a topic repeat the lesson, so lessons and checks must be short.
- The pass mark (4 out of 5) is a guess and may be too strict or too lenient for Primary 6 pupils.
- The flow depends on pattern detection working. If pupils' mistakes are mostly scattered (see the validation plan in ADR-006), most struggling pupils will take the "no pattern" path.

### Open questions

- Is 2 failed checks the right limit, and should the limit differ between pupils with a pattern and pupils without one? Both currently use the same setting.
- If a pattern first appears only after the 2nd failed check, the pupil is flagged before any targeted explanation was delivered. Should the flag say so, or should the pupil get a targeted check first?
- If the targeted explanation is delivered and the pupil fails again, does the pupil also step back to a prerequisite topic, or only wait for the teacher?
- How many questions in the pre-check, and does it share a question pool with the checks?
- What does the pupil see after the flag, while waiting for the teacher?
- Can one pupil receive several different targeted explanations for different misconceptions on the same topic, and in what order?
- How are spaced retrieval and revisiting old topics handled? Planned for a later version.
