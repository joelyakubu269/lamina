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

