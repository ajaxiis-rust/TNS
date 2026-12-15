# Codebase Overview

**Module:** `tns65`

| Packages | Files | Symbols | Import edges | Routes | SQL queries | Env reads |
|----------|-------|---------|--------------|--------|-------------|----------|
| 42 | 543 | 6424 | 3737 | 0 | 770 | 2 |

## Top Hotspots (fan-in)

| Symbol | Callers | File |
|--------|---------|------|
| `writeError` | 291 | internal/webapi/routes.go |
| `(*Handle).QueryRow` | 133 | internal/db/open.go |
| `(*Handle).Exec` | 103 | internal/db/writers.go |
| `(*TooLongError).Error` | 93 | internal/textlimit/textlimit.go |
| `(*BrokenFilesError).Error` | 92 | internal/langpack/manifest.go |

## Package Instability (highest first)

_No coupling data._

## Quick Reference

| Topic | Detail page |
|-------|-------------|
| Architecture & layers | `architecture.md` |
| Exported API surface | `api-surface.md` |
| High-risk symbols | `hotspots.md` |
| Env vars (2) | `env.md` |
| SQL queries (770) | `errors.md` |

