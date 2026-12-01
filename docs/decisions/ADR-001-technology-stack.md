# ADR-001: Technology Stack

- **Status:** Accepted
- **Date:** 2026-12-01
- **Revisit when:** the no-frameworks constraint starts costing more than it teaches, or the frontend outgrows plain JavaScript

## Context

Laminar is an open-source, offline-first mathematics learning app for Nigerian Primary 6 pupils. It must run on modest school hardware, work without internet, and be maintainable by a small team of volunteers.

The project has two goals: build a useful product, and build the author's software engineering skills. Early on, understanding fundamentals matters more than development speed.

## Options considered

### Option 1: Mainstream framework stack (e.g. React frontend, Node or Django backend)

Pros:
- Faster to build common features.
- Large ecosystems and tutorials.

Cons:
- Hides fundamentals the author wants to learn.
- Heavier tooling (build steps, package managers, large dependency trees).
- Dependency trees are harder to bundle and update on offline school machines.
- Frameworks change; long-term maintenance cost rises.

### Option 2: Plain web technologies with a small set of focused languages

Pros:
- Teaches how the web, HTTP and databases actually work.
- Minimal dependencies, so installation and offline distribution stay simple.
- Browsers are already present on every school computer.

Cons:
- More code to write by hand (routing, form handling, state).
- Slower early progress on common features.
- Fewer ready-made solutions for security and accessibility, which we must handle deliberately.

## Decision

We will use Option 2.

| Technology | Purpose | Reason |
|---|---|---|
| HTML5 | Page structure | Universal, runs in any browser |
| CSS3 | Styling and responsive design | No framework needed for a small interface |
| Vanilla JavaScript | Frontend interactions | Learn the fundamentals; no build step |
| Go | Web server, APIs, database access | Compiles to one standalone executable; strong standard library (`net/http`, `database/sql`); easy to cross-compile |
| Python | Learning analysis and recommendation logic | The author wants to learn Python; well suited to data and analysis logic that will grow over time |

Constraint: no frontend frameworks, backend frameworks, CSS frameworks or ORMs initially. Standard library first. Any third-party dependency requires a short written justification.

Go and Python communicate as described in ADR-004.

## Consequences

### Advantages

- Small dependency footprint, which helps offline installation and long-term maintenance.
- No frontend build step; pupils' browsers load files directly.
- The author learns HTTP, SQL, JSON and the browser model directly.
- Go produces one executable for the server, which simplifies deployment.

### Disadvantages

- More hand-written code and slower early development.
- Two backend languages increase complexity (see ADR-004 for runtime distribution).
- Security basics (input validation, session handling, protection against injection) must be implemented and tested deliberately, not inherited from a framework.
- Plain JavaScript may become hard to manage if the interface grows significantly.

### Future consideration

If the frontend becomes complex enough that hand-written state management slows progress, reconsider a lightweight approach for the frontend only. The constraint applies "initially", not forever.