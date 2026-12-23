# Laminar: Vision

> This is the original vision. Where it differs from an ADR in `docs/decisions/`, the ADR is newer and wins.

## What Laminar is

Laminar is an open-source mathematics learning platform for Nigerian Primary 6 pupils. It is meant to go beyond teaching mathematics and marking answers. It should help identify how pupils think, recognise recurring mistakes and misconceptions, monitor their progress, and give targeted support to address their weaknesses.

The name comes from laminar flow in fluid mechanics: orderly, progressive learning, with the turbulence smoothed out.

**Users**

- Primary 6 pupils.
- Teachers who need to monitor pupils' learning and performance.
- Potentially school administrators who need an overview of learning progress.

**Environment:** Nigerian primary schools, particularly schools where internet access is unreliable or unavailable.

## The problem

Many digital learning tools present lessons, set exercises, mark answers right or wrong, and record scores. But a wrong answer does not explain why it was wrong.

A pupil may struggle with place value because they:

- do not understand the relationship between units, tens, hundreds and thousands,
- confuse the position of digits,
- understand the concept but make calculation errors, or
- have memorised a procedure without understanding it.

These are different problems and need different help. Laminar should tell them apart, and not only record an incorrect answer.

## The central objective

Build a learning system that can:

1. Assess what a pupil already understands.
2. Identify areas of difficulty.
3. Record mistakes and possible misconceptions.
4. Present appropriate lessons and exercises.
5. Test whether the pupil has understood the material.
6. Track improvement over time.
7. Adapt learning support based on the pupil's performance.

The aim is to help pupils understand mathematics, not to memorise answers.

## Learning philosophy

Laminar draws on evidence-based learning, notably the book *Make It Stick*.

- **Retrieval practice:** pupils actively recall what they learned instead of only rereading lessons.
- **Spaced practice:** important concepts return at suitable intervals.
- **Feedback:** pupils learn why an answer is wrong, not only that it is wrong.
- **Interleaving:** related but different concepts are mixed to strengthen understanding.
- **Progressive difficulty:** questions get harder as understanding grows.

The application should encourage genuine understanding and not dependence on hints or memorised procedures.

## First content and flow

The first version covers Primary 6 mathematics. The first topic under consideration is Number and Numeration.

The early learning flow was proposed as: pre-quiz, lesson, retrieval exercise, hint and remediation. The flow as currently decided is in ADR-007 and ADR-008.

- **Pre-quiz:** a short assessment before the lesson, about four questions, to see what the pupil already knows, to spot gaps, and to give a baseline for measuring improvement.
- **Lesson:** a simple explanation in age-appropriate language, with small steps, practical examples and familiar situations from everyday Nigerian life, without overwhelming the pupil.
- **Retrieval exercise:** questions after the lesson that require the pupil to recall and apply the idea, and not only repeat the lesson.
- **Hint and remediation:** when a pupil struggles, the app gives help without immediately revealing the answer: a hint, an explanation of the underlying concept, a simpler example, or another question on the same skill. Over time this help should respond to the pupil's individual mistakes.

## Mistake tracking and adaptive learning

This is one of the most important parts of Laminar. Over time the application should keep records of questions attempted, answers submitted, whether each was correct, time taken where useful, the topic and skill behind each question, the type of mistake, the hints or remediation given, and later performance.

It should use that history to find recurring patterns. If a pupil repeatedly gets questions about the tens and hundreds positions wrong, Laminar should not just record three wrong answers. It should consider whether the pupil has a place-value misconception, and then suggest a simpler explanation, more examples, targeted exercises and a follow-up retrieval exercise.

**An important distinction.** Not every wrong answer is a conceptual misconception. Some mistakes come from carelessness, misreading a question, calculation errors, or poor understanding of the underlying concept. The system should separate what it has observed from what it only suspects.

Early on, classification of mistakes can be rule-based. Statistical analysis or machine learning can be introduced later, if it adds measurable value.

## Overall vision

Laminar should become more than a digital textbook or an online examination platform. It should help teachers understand where pupils struggle, and help pupils overcome those difficulties through suitable explanations, practice and feedback. Its most important capability should eventually be recognising patterns in how pupils learn and making useful recommendations from them.

Build the simplest reliable version first, test it in a real classroom, learn from how it performs, and improve it step by step.
