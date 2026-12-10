# `Sage` (_Chronicle_)

> A local-first, event-sourced developer cognition engine for capturing decisions, reasoning, and meaning over time.

Install the latest release directly:

```bash
curl -fsSL https://raw.githubusercontent.com/divijg19/sage/main/install.sh | sh
```
*<sub>View [install.sh](install.sh) to inspect.</sub>*

The installer places `sage` in `~/.local/bin` by default and reports the installed path, checksum status, and any shell config changes. It supports Linux and macOS on amd64/arm64; Windows amd64 users can use the release zip.

For Bash, Zsh, and Fish, the installer asks whether to configure `chronicle` as a shortcut for `sage tui`. The default is yes, including in unattended installs. If enabled, run the printed `source` command to use `chronicle` in your current shell. Fish uses `~/.config/fish/config.fish` by default and honors `XDG_CONFIG_HOME`.

Use `| sh -s -- --alias` or `| sh -s -- --no-alias` to make the choice explicitly. `--no-alias` leaves any existing shell configuration intact. The installer uses `$SHELL`; pass `--shell fish` to target Fish when it isn't your login shell. Run `sh install.sh --help` for all options, including `--uninstall` to remove the binary and managed shell function.

Sage is a time-aware personal system for developers who want to preserve context, reasoning, and conceptual understanding over time. It records not just _what_ you did, but **why** you did it.

## Why Sage?

Code remembers _changes_. Task managers remember _intent_. Logs remember _events_. **None remember reasoning.**

After weeks or months, developers inevitably ask:

- _Why did we choose this approach?_
- _What problem was this solving?_
- _What alternatives were rejected?_
- _What changed my mind?_

Sage answers those questions locally, permanently, and without friction.

Design principles:

- **Local-first** - no cloud, no accounts, no telemetry.
- **Append-only** - history is immutable.
- **Time-aware** - past state can be reconstructed.
- **Derived meaning** - graphs are projections, not truth.
- **Low-friction** - built for daily use.
- **Human-centric** - built for reasoning, not metrics.

## What You Can Do

- **Capture** records and decisions with `sage add`, through your editor, a template, or `--body`.
- **Organize** entries with tags and optional project scope.
- **Review** history with `sage timeline` and full entries with `sage view <id>`.
- **Time-travel** with `sage state --at <timestamp>` to reconstruct what was known at a point in time.
- **Browse** everything in Chronicle, the keyboard-first TUI (`sage tui`).
- **Automate** with `--json`, `--yes`, `--since/--until/--limit`, and `SAGE_DIR`.
- **Capture commits** automatically with the optional Git `post-commit` hook.

Entries live in one local SQLite event log (`~/.sage/sage.db`); projects are an optional scope, not a separate store.

## Quick Start

```bash
# Install (see above), then:
sage add "Investigate flaky CI on linux"
sage timeline
sage view 1
sage tui
```

Other entry points:

```bash
sage add d "Use SQLite WAL mode" --tags storage
sage state --at 2026-01-09
eval "$(sage projects activate myapp)"   # scope commands to a project
sage hooks install                      # record commits from this repo
sage doctor                             # check config, database, editor, hooks
```

Full command and flag reference: [docs/CLI.md](docs/CLI.md).

## Documentation Map

| Document | What it answers |
|---|---|
| [docs/CLI.md](docs/CLI.md) | Commands, flags, templates, scripting |
| [docs/TUI.md](docs/TUI.md) | Chronicle keys, commands and layout |
| [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) | Event model, storage, scope |
| [docs/PROJECTS.md](docs/PROJECTS.md) | Optional project scoping |
| [docs/HOOKS.md](docs/HOOKS.md) | Git hook capture |
| [docs/CAPABILITIES.md](docs/CAPABILITIES.md) | What Sage does (and will do) |
| [docs/EXAMPLE_EVENT.md](docs/EXAMPLE_EVENT.md) | Stored event shape |
| [ROADMAP.md](ROADMAP.md) | Status and direction |

## Development

Requires Go 1.27 or newer.

```bash
go build ./...
go test ./...
go test -race ./...
```

CI runs gofumpt, `go vet`, staticcheck, golangci-lint, shuffled and race tests, govulncheck, and cross-builds for Linux, macOS and Windows. See [.github/workflows/ci.yml](.github/workflows/ci.yml).

## Known Limits

- **Semantic graph:** derived cognition layers are planned, not shipped.
- **Scale:** timeline and Chronicle load the whole log; fine for personal logs, not millions of entries.
- **Hooks:** best-effort across unusual repo setups; hooks never block commits.
- **Search:** Chronicle search is a case-insensitive substring match, not fuzzy ranking.
- **Database compatibility:** v0.9 does not migrate older Sage databases; move an old `~/.sage/sage.db` aside to start fresh.

## Contributing

Sage is opinionated by design. Understand the local-first philosophy, respect immutability, and avoid feature creep. Open an issue before major changes.

Sage is not a task manager, a note-taking app, a Git replacement, or a cloud service - it complements existing tools rather than replacing them.

---

Built to integrate into my systems.
