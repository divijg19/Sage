## Sage CLI

Sage is intentionally editor-centric and calm.

### Add an entry (2-step flow)

Step 1: provide a title (arg or prompt).  
Step 2: your editor opens with a prefilled template (including a `title:` field).  
Save and close to return to the CLI, then confirm to append the entry.

Notes:

- If you don’t explicitly choose record/decision, Sage will ask (in a terminal).
- Exit the editor without saving to cancel.

Non-interactive use (pipes, CI) never waits for a prompt: pass the title as an argument (or `--title`), use `--decision` to choose the kind, `--template <name|id>` instead of `--choose-template`, and `--yes` to confirm the save.

To skip the editor entirely, pass the body:

```bash
sage add --yes --title "Roll out WAL" --tags storage --body "Enabled WAL for concurrent reads."
```

Sage also protects you from accidental noise:

- If you close the editor without making meaningful changes, nothing is saved.
- If the content is semantically empty (headings-only / boilerplate-only), nothing is saved.
- If you accidentally repeat the exact same entry (same kind/title/content/tags), nothing is saved.

```bash
# Record
sage add "Investigate flaky CI on linux"

# Add tags (repeatable or comma-separated)
sage add "Fix OAuth callback" --tags auth,backend
sage add "Refactor DB adapter" --tags db --tags cleanup

# Decision (quick shorthand)
sage add d "Use SQLite WAL mode"

# Or via flag
sage add --decision "Switch to Go toolchain 1.23"
```

**Editor setup**

Sage uses a configurable editor command.

Precedence:

1) `sage editor ...` (stored in `~/.sage/config.json`)
2) `$SAGE_EDITOR`
3) `$EDITOR`

Recommended: set it once via `sage editor`.

For VS Code:

```bash
sage editor code --wait
```

If you use a GUI editor, it must **block until the file is closed** (for `code`, that means `--wait`).

Sage will automatically add `--wait` if your editor is VS Code (`code`/`codium`) and you forgot it, but setting it explicitly is recommended.

### Templates

Templates are loaded from:

```text
~/.sage/templates/*.md
```

Use a template by **name**:

```bash
sage add --template decision "Add structured decision notes"
```

Or by **numeric ID** (1-based, sorted by filename; no quotes needed):

```bash
sage add --template 1 "Use template #1"
```

If you prefer selecting interactively:

```bash
sage add --choose-template "Pick a template"
```

Sage automatically strips YAML front matter (like `title:` / `kind:`) from stored content, and it won’t save entries that are unchanged boilerplate or semantically empty.

### Timeline filtering

```bash
sage timeline --tags auth
sage timeline --tags auth,backend
sage timeline --all
sage timeline --project myapp
sage timeline --since 2026-01-01 --until 2026-02-01
sage timeline --limit 20          # 20 most recent entries
sage timeline --json             # machine-readable output
```

Timeline output includes a **numeric entry ID** (the first bracket). Use it with:

```bash
sage view 42
```

### View past entries

```bash
sage view 42
```

This prints the full entry (timestamp, kind, title, tags, content). Use `--json` for a machine-readable object.

If the entry belongs to a project, `sage view` prints `Project: <name>`.

### Tags

Tags are optional strings used for filtering and finding entries.

```bash
# List tags + counts
sage tag

# Scope by project (optional)
sage tag --project myapp
sage tag --all

# Tag an entry id with a tag (comma-separated supported)
sage tag 42 "auth"
sage tag 42 "auth,backend"

# Show all entries with a tag
sage tag "auth"
```

### State reconstruction

```bash
sage state --at 2026-01-09
sage state --at 2026-01-09T21:30
sage state --at "2026-01-09 21:30"
sage state --at 2026-01-09T23:59:59+05:30
sage state --at 2026-01-09 --project myapp
sage state --at 2026-01-09 --all
```

A date-only `--at` means **the end of that day** (the state after everything that happened on it). Datetimes mean that exact instant.

### Health check

```bash
sage doctor
sage doctor --repo ~/src/myapp
sage doctor --json
```

`doctor` inspects the Sage directory, config, database (integrity, schema version, journal mode), templates, editor resolution, and Git hook status. It never migrates or changes entries, and exits non-zero if a check fails.

### Version and data location

```bash
sage version
sage --version
SAGE_DIR=/tmp/sage sage timeline
```

Data lives in `~/.sage` unless `SAGE_DIR` is set. The directory is created with
`0700` permissions and the database/config files with `0600`.
