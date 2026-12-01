# ADR-002: Database

- **Status:** Accepted
- **Date:** 2026-12-01
- **Revisit when:** more than one central computer must share data, or concurrent write load causes problems

## Context

Laminar stores pupil accounts, questions, answer attempts and misconception tags. It runs on one central school computer, often without internet access and without IT staff.

The database must be easy to install, easy to back up, and safe to keep in place when the application is updated.

## Options considered

### Option 1: PostgreSQL

Pros:
- Powerful, widely used, strong support for concurrent writes.
- Suits a future cloud or multi-school version.

Cons:
- Requires installing and running a separate database server on each school computer.
- Needs configuration, a service account and ongoing administration.
- Heavy for a few dozen pupils on one machine.
- Backups and upgrades require database knowledge the school may not have.

### Option 2: SQLite

Pros:
- No server to install; the database is one file.
- Backing up means copying a file.
- Go can access it directly through `database/sql` with a pure-Go driver (such as `modernc.org/sqlite`), so cross-compiling stays easy.
- Reliable and widely deployed.

Cons:
- Only one writer at a time; heavy concurrent writing would queue.
- Not designed for multiple servers sharing one database.
- Fewer built-in features than PostgreSQL.
- Schema changes need extra care (see below).

## Decision

We will use SQLite for the initial release (Option 2).

Specifics:

1. **One database file** (`laminar.db`) lives on the central school computer.
2. **Only the Go service accesses the database.** The Python analyzer receives data from Go as JSON and never opens the file itself.
3. **Write-ahead logging (WAL) mode** will be enabled to allow reads while a write is in progress.
4. **Schema changes go through numbered migrations** stored in `database/migrations/`, applied in order, so updates never delete existing pupil records.
5. **Backups** will be file copies of the database, taken while the application is idle or using SQLite's safe backup mechanism. Detailed backup design is a separate task.
6. **Seed data** (topics, questions, misconception tags) lives in `database/seeds/`, separate from pupil data.

## Consequences

### Advantages

- Installation requires no database server.
- Backup and restore are simple for non-technical staff.
- The whole system stays within one executable plus a data file.
- Matches the offline, low-maintenance requirement.

### Disadvantages

- If many pupils submit answers at the same moment, writes queue. This should be acceptable for one classroom, but must be tested with realistic numbers before wider rollout.
- SQLite has limited support for altering tables, so migrations must be designed carefully.
- The database file is a single point of failure; backups are essential, not optional.
- Moving to a multi-school central server later would require migrating to a different database.

### Future consideration

If Laminar grows into a hosted, multi-school service, revisit PostgreSQL. Keeping all database access inside one Go package makes that change easier.