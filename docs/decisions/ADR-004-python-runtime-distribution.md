# ADR-004: Python Runtime Distribution

- **Status:** Accepted
- **Date:** 2026-12-01

## Context

Laminar uses Go for its backend services and Python for its learning and analysis logic.

The application will run on one central school computer. Other computers in the school will access it through a local area network (LAN) using web browsers.

Go can be compiled into a standalone executable, but Python requires an interpreter to execute Python source code.

We considered two options:

1. Package Python and its dependencies into an executable using PyInstaller.
2. Install Python directly on the central school computer.

## Decision

We will install Python directly on the central school computer for the initial release.

The Go application will be compiled into a standalone executable. Python will run using the installed Python interpreter.

Pupils' computers will only require a web browser and access to the school network.

Python dependencies will be documented in a requirements.txt file, with versions specified and tested.

We will provide installation instructions and an offline installation bundle for schools without internet access.

## Consequences

### Advantages

- Simpler Python development and deployment.
- Easier dependency management and troubleshooting.
- No need to maintain a separate PyInstaller packaging process.
- Easier to update Python source code.

### Disadvantages

- Python must be installed and configured on the central computer.
- Python dependencies must also be installed.
- Installation instructions must account for the central computer's operating system.

### Future consideration

We may reconsider PyInstaller or another packaging approach if manual Python installation becomes a significant barrier when distributing Laminar to more schools.
