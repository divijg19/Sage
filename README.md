# `Sage` (_Chronicle_)

> **A local-first, event-sourced developer cognition engine for capturing decisions, reasoning, and meaning over time.**

`Sage` captures not just _what_ you did—but **why** you did it.

It is a time-aware personal system for developers who want to preserve context, reasoning, and conceptual understanding over time.

## Install

The installer supports Linux and macOS on amd64/arm64 and needs `curl`, `tar`
and a SHA-256 tool (`sha256sum`, `shasum` or `openssl`). Windows users can use
the release zip instead.

Review the script, then run it:

```bash
curl -fsSL -o install.sh https://raw.githubusercontent.com/divijg19/sage/main/install.sh
less install.sh
bash install.sh
```

Useful variants:

```bash
# Pin a release and/or choose the install directory
bash install.sh --version v0.8.5 --bin-dir ~/.local/bin

# Add the optional `chronicle` shortcut (runs `sage tui`);
# the rc file defaults to your $SHELL, or pass bash/zsh explicitly
bash install.sh --alias --shell zsh

# Remove the binary and the shortcut block (entries in ~/.sage are kept)
bash install.sh --uninstall
```

The installer verifies the release checksum when `checksums.txt` is available,
installs `sage` into `~/.local/bin` by default, and prints a PATH hint when that
directory is not on your PATH.

---

## Why `Sage`?

Code remembers _changes_.  
Task managers remember _intent_.  
Logs remember _events_.

**None remember reasoning.**

After weeks or months, developers inevitably ask:

- _Why did we choose this approach?_
- _What problem was this solving?_
- _What alternatives were rejected?_
- _What changed my mind?_

`Sage` exists to answer those questions— **locally, permanently, and without friction**.

---

## What Is `Sage`?

`Sage` is a **local-first CLI developer cognition engine** that records work as immutable events.

The CLI is the source of truth today. More derived “cognition layers” (graphs, relationships, projections) are planned later, but the event log remains primary.

Think:

> **Git + journaling + event sourcing + semantic context — for humans.**

---

## Core Principles

- **Local-first** — No cloud, no accounts, no telemetry
- **Append-only** — History is immutable
- **Time-aware** — Past state can be reconstructed
- **Derived meaning** — Graphs are projections, not truth
- **Low-friction** — Designed for daily use
- **Human-centric** — Built for reasoning, not metrics

---

## Testing & CI

Sage is deliberately small; the goal is tight tests around correctness and “no surprises” UX.

- **Unit tests** (fast, pure helpers)
	- tag parsing/normalization
	- project scope precedence (`SAGE_PROJECT`, `--project`, `--all`)
	- timeline/view formatting rules (IDs, timestamps, tag display)
- **Regression tests** (lock in behaviors that must never change)
	- “no-op” editor exits don’t write entries
	- dedupe against latest entry (scoped by project)
	- hook install/uninstall is idempotent and preserves legacy hooks
	- the canonical store schema is created transactionally, and older databases are rejected with an actionable error
	- Chronicle TUI state transitions and rendering snapshots stay stable across breakpoints
- **Integration tests** (realistic IO)
	- sqlite open/schema on temp DB
	- hook script execution in a temp git repo
	- editor invocation via a fake script on PATH
	- Chronicle quick-entry and data-loading flows against a temp global store

This repo includes a GitHub Actions workflow that runs on every push/PR:

- `gofumpt` check
- `go vet ./...`
- `staticcheck ./...`
- `golangci-lint run ./...`
- `go test -shuffle=on ./...`
- `go test -race ./...`
- `govulncheck ./...`
- cross-compilation for linux, darwin and windows

Building from source requires Go 1.27 or newer. See [.github/workflows/ci.yml](.github/workflows/ci.yml).

## Scripting

Every interactive flow has a non-interactive form:

```bash
sage add --yes --title "Roll out WAL" --tags storage --body "Enabled WAL for concurrent reads."
sage timeline --json --since 2026-01-01 --limit 20
sage view 12 --json
sage doctor --json
sage version
```

`SAGE_DIR` overrides the default `~/.sage` data directory.

---

## Philosophy & Non-Goals

`Sage` is **not**:

- a task manager
- a note-taking app
- a Git replacement
- a cloud service

It complements existing tools—it does not replace them.

`Sage` treats **developer cognition** as a first-class artifact.

Code changes, understanding compounds. `Sage` preserves the latter.

Building developer understanding is compounding on your choices, and `Sage` seeks to preserve this.

## Known Limits

Sage is usable daily and the sharp edges below are the honest remaining ones.

- **Semantic graph:** derived cognition layers are still planned, not shipped.
- **Scale:** timeline and Chronicle load the whole log; this is fine for personal logs, not for millions of entries.
- **Hooks:** execution is best-effort across unusual repo setups (detached HEAD, shared `core.hooksPath`, unusual `PWD`); hooks never block commits.
- **Search:** Chronicle search is a simple case-insensitive substring match, not fuzzy ranking.
- **Database compatibility:** v0.9 does not migrate older Sage databases; move an old `~/.sage/sage.db` aside to start fresh.

## Contributing

`Sage` is opinionated by design.

Before contributing:

- understand the local-first philosophy
- respect immutability
- avoid feature creep

Open an issue before major changes.

---

Full documentation has been split into the `docs/` directory. For detailed sections, see:

- [Roadmap](ROADMAP.md)
- [Architecture Overview](docs/ARCHITECTURE.md)
- [CLI](docs/CLI.md)
- [TUI](docs/TUI.md)
- [Key Capabilities](docs/CAPABILITIES.md)
- [Example Event](docs/EXAMPLE_EVENT.md)
- [Projects](docs/PROJECTS.md)
- [Git Hooks](docs/HOOKS.md)

Read the files in `docs/` for the remaining content previously found in this README.

---

Built to integrate into my systems.
