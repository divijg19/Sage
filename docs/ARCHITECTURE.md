## Architecture Overview

- **Language:** Go
- **Core Model:** Event sourcing (append-only log)
- **Derived Model:** Planned (rebuildable projections)
- **Storage:** SQLite (WAL, versioned migrations via `user_version`)
- **Interfaces:** CLI (default)
- **Scope:** Global by default (optional project scope)

### 📁 Global Journal

All entries live in a single, local-only store:

```
~/.sage/
├── sage.db
├── config.json
└── templates/*.md
```

The database uses WAL mode and is versioned with SQLite's `user_version`. v0.9 is not backwards compatible with older Sage databases; an incompatible file is rejected with an actionable error rather than rewritten.

`Sage` intentionally avoids:

- mutable global state
- remote sync
- proprietary formats
- opaque inference
