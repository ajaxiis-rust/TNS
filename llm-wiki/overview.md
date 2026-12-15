# Codebase Overview

**Module:** `tns65`

| Packages | Files | Symbols | Import edges | Routes | SQL queries | Env reads |
|----------|-------|---------|--------------|--------|-------------|----------|
| 42 | 558 | 6638 | 3854 | 0 | 817 | 2 |

## Top Hotspots (fan-in)

| Symbol | Callers | File |
|--------|---------|------|
| `writeError` | 304 | internal/webapi/routes.go |
| `(*Handle).QueryRow` | 141 | internal/db/open.go |
| `(*Handle).Exec` | 107 | internal/db/writers.go |
| `(*TooLongError).Error` | 99 | internal/textlimit/textlimit.go |
| `(*BrokenFilesError).Error` | 98 | internal/langpack/manifest.go |

## Package Instability (highest first)

_No coupling data._

## Quick Reference

| Topic | Detail page |
|-------|-------------|
| Architecture & layers | `architecture.md` |
| Exported API surface | `api-surface.md` |
| High-risk symbols | `hotspots.md` |
| Env vars (2) | `env.md` |
| SQL queries (817) | `errors.md` |

