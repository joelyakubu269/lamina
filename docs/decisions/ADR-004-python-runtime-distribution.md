# ADR-004: Python Runtime Distribution

- **Status:** Accepted
- **Date:** 2026-12-01
- **Revisit when:** manual Python installation becomes a barrier to adoption (see Future consideration)

## Context

Laminar uses Go for its backend services and Python for its learning and analysis logic.

The application will run on one central school computer. Other computers in the school access it through a local area network (LAN) using web browsers.

Go compiles into a standalone executable. Python requires an interpreter to run source code, so we must decide how the interpreter reaches the school computer.

## Options considered

### Option 1: Package the analyzer with PyInstaller

Pros:
- Schools do not need Python installed.
- Single executable, so fewer installation steps.
- Avoids Python version mismatches between schools.

Cons:
- Must be built separately for each operating system (no cross-compilation). A Windows build needs a Windows machine or a CI workflow.
- Windows antivirus software sometimes flags PyInstaller executables as false positives. This is a real risk where schools have no IT support.
- Larger download and slower startup.
- Every Python change requires rebuilding and redistributing the executable.
- Adds a packaging step to every release, which slows early development.

### Option 2: Install Python on the central computer

Pros:
- Simpler development and debugging.
- Python source can be updated directly.
- No packaging pipeline to maintain.

Cons:
- Python must be installed and configured on each school's central computer.
- Installation steps depend on the operating system and the school's setup.
- The command that launches Python differs by system (`python3` on Linux and macOS, usually `python` or `py` on Windows).

## Decision

We will install Python directly on the central school computer for the initial release (Option 2).

We chose Option 2 because the priority for the initial release is validating the learning model with real pupils and teachers, not optimising distribution. Packaging is a distribution problem, and we will solve it once the pupil-to-teacher flow is proven.

Specifics:

1. **Go is compiled** into a standalone executable.
2. **Python version is pinned** to a single minor version (3.12.x). Development, testing and school installs all use the same minor version.
3. **The analyzer uses only the Python standard library** wherever possible. `requirements.txt` will exist, with pinned versions, but we aim to keep it empty or minimal. This keeps the offline installation bundle down to the Python installer alone.
4. **The interpreter path is configurable.** Go will not hardcode `python3`. It reads the interpreter command from configuration (for example an environment variable `LAMINAR_PYTHON`) and defaults to a sensible value for the host operating system.
5. **Go and Python communicate through a subprocess.** Go runs the analyzer script, sends JSON on standard input, and reads JSON from standard output. Because the interface is JSON in and JSON out, the analyzer can later be packaged with PyInstaller or moved to a local service without changing the Go side.
6. **Pupils' computers** need only a web browser and access to the school network.

## Consequences

### Advantages

- Simpler Python development, debugging and deployment during the MVP.
- No packaging pipeline to maintain yet.
- Python source can be updated and tested directly.
- A standard-library-only analyzer makes offline installation straightforward.

### Disadvantages

- Python 3.12.x must be installed on the central computer before Laminar runs.
- Installation instructions must cover the central computer's operating system (Windows first).
- A wrong interpreter command or missing Python install is a likely first-run failure, so Go must detect it and show a clear error message.
- Very old school machines may not support the pinned Python version. Operating system versions in target schools must be checked before deployment.

### Required before first school deployment (not before MVP)

- Written installation instructions for Windows.
- An offline installation bundle containing the Python installer and the Laminar release, for schools without internet access.
- A startup check that verifies the Python interpreter and version, with a plain-language error if it fails.

### Future consideration

We will reconsider PyInstaller or another packaging approach if manual Python installation becomes a significant barrier when distributing Laminar to more schools. At that point, we would evaluate:

- Whether Windows antivirus software flags the packaged analyzer.
- Whether a GitHub Actions workflow can build the Windows executable on each release.
- Whether the added release complexity is justified by the number of schools installing Laminar.