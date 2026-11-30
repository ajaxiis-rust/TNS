# Codebase Overview

**Module:** `tns65`

| Packages | Files | Symbols | Import edges | Routes | SQL queries | Env reads |
|----------|-------|---------|--------------|--------|-------------|----------|
| 41 | 524 | 6144 | 3584 | 0 | 746 | 2 |

## Top Hotspots (fan-in)

| Symbol | Callers | File |
|--------|---------|------|
| `writeError` | 269 | internal/webapi/routes.go |
| `(*Handle).QueryRow` | 130 | internal/db/open.go |
| `(*Handle).Exec` | 103 | internal/db/writers.go |
| `(*TooLongError).Error` | 88 | internal/textlimit/textlimit.go |
| `(*Tx).Exec` | 88 | internal/db/writers.go |

## Package Instability (highest first)

_No coupling data._

## Quick Reference

| Topic | Detail page |
|-------|-------------|
| Architecture & layers | `architecture.md` |
| Exported API surface | `api-surface.md` |
| High-risk symbols | `hotspots.md` |
| Env vars (2) | `env.md` |
| SQL queries (746) | `errors.md` |

