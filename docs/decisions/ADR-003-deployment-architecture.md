# ADR-003: Deployment Architecture

- **Status:** Accepted (provisional, to be validated in the first school pilot)
- **Date:** 2026-12-01
- **Revisit when:** the pilot shows the central computer is unreliable, or schools want access from home

## Context

Laminar must work in Nigerian schools where internet access is limited or unreliable, hardware is modest, and technical support is scarce. Teachers need consolidated pupil records, which means the data must be in one place.

## Options considered

### Option 1: Cloud-hosted web application

Pros:
- Nothing to install in schools beyond a browser.
- Updates are instant for everyone.
- Data from all schools is in one place.

Cons:
- Requires reliable internet in every school, which cannot be assumed.
- Ongoing hosting cost and operations burden.
- Pupil data leaves the school, raising privacy and consent questions.

### Option 2: Install a separate copy on every pupil computer

Pros:
- No network required inside the school.

Cons:
- Each computer holds separate records, so teachers cannot see consolidated results.
- Every update must be applied on every computer.
- Backups become many small problems instead of one.

### Option 3: One central school computer serving pupil computers over a LAN

Pros:
- Works with no internet.
- One installation, one database, one backup.
- Teachers see consolidated records.
- Pupil data stays inside the school.
- Pupil computers need only a browser.

Cons:
- The central computer is a single point of failure.
- Needs a working local network and a way for pupils to find the central computer's address.
- The school must keep the central computer on and reasonably secure.

## Decision

We will use Option 3: one central school computer running Laminar, accessed by pupils and teachers through browsers over the school LAN.

Specifics:

1. **The central computer** runs the Go server, the Python analyzer and the SQLite database (see ADR-001, ADR-002 and ADR-004).
2. **Pupil and teacher computers** need only a web browser and a LAN connection.
3. **No internet is required** for normal use.
4. **No synchronisation between schools** in the initial version.
5. **User roles** are pupils and teachers initially. An administrator role is to be decided.
6. **Updates** must preserve existing pupil data. Update and distribution methods (download, USB) are to be designed.

## Consequences

### Advantages

- Fits the offline, low-support reality of target schools.
- Simple data ownership: the school holds its own records.
- Easy to demonstrate and test with one machine plus a few browsers.

### Disadvantages

- If the central computer fails or its disk is lost, the school's data is lost without backups, so a backup strategy is a priority.
- Pupils need a simple way to reach the server (for example a fixed local address or a printed name or IP); this must be designed and tested on real school networks.
- Security on a LAN still matters: teacher pages must require authentication, and passwords or PINs must be stored safely.
- Cannot support learning at home or cross-school analytics without a later redesign.

### Future consideration

If schools want home access or cross-school reporting, consider an optional sync service or a hosted edition, while keeping the offline LAN mode as the default.