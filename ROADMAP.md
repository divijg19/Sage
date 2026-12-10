# ROADMAP

## Development Status

| Area              | Status |
| ----------------- | ------ |
| Core event model  | ✅     |
| `sage add`        | ✅     |
| Templates         | ✅     |
| Tags              | ✅     |
| Timeline          | ✅     |
| State (`--at`)    | ✅     |
| Semantic graph    | ⏳     |
| TUI               | ✅     |
| Git hooks         | ✅     |
| Projects (scope)  | ✅     |

---

## Roadmap

### v0.1 — Foundation ✅

- append-only event store
- CLI logging & querying
- project scoping
- timeline & time-travel (`state --at`)

### v0.2 — Structure ✅

- stabilize storage + project scoping

### v0.3 — Stabilization ✅

- hardened editor-centric `add` flow (no empty/noisy entries)
- templates by name or numeric id
- clean, trustworthy timeline summaries
- editor config

### v0.4 — Cognition ✅

- sage view
- tags for organization and filtering

### v0.5 - Developer Ergonomics ✅
- git hooks 
- projects (optional scope) 

### v0.6 — UX

- TUI (timeline + graph views)
- fuzzy search
- interactive filtering
- semantic graph projection (derived from events)
- derived projections from concept → decision → artifact relationships

### v0.7–v0.8 — Chronicle & Consolidation ✅

- Chronicle TUI (timeline, filters, inspector, quick entry)
- single global store with legacy per-directory import
- git hook capture, project scope, tags, time-travel state

### v0.9.x — Hardening (current)

- Charmbracelet Bubble Tea / Lip Gloss / Bubbles v2
- UTC-normalized timestamps and a canonical, versioned store schema
- removed the legacy per-directory import and old-schema migrations (no backwards compatibility)
- WAL + busy timeout for concurrent hook/TUI access
- `sage doctor` healthcheck
- constructor-based CLI with shared query JSON output (`--json`, `--since`, `--until`, `--limit`)
- non-interactive capture (`add --body --yes`) and `sage version`
- shared YAML front matter parser for entries and templates
- Chronicle keymap, help overlay, command history, mouse wheel and cached row metrics
- atomic config writes, Windows-safe file replacement and private file permissions
- gofumpt, staticcheck, golangci-lint, govulncheck and cross-build CI gates

### v0.6+ — Augmentation (Optional)

- local AI summarization
- decision embeddings
- knowledge graph export
