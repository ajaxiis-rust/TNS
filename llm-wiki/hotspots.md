# Hotspots & Risk Symbols

> Symbols here carry the highest change risk.
> Prefer wrapping them in interfaces before modifying.

## Highest Fan-in (most-called)

| Symbol | Callers | File |
|--------|---------|------|
| `writeError` | 291 | internal/webapi/routes.go:45 |
| `(*Handle).QueryRow` | 133 | internal/db/open.go:96 |
| `(*Handle).Exec` | 103 | internal/db/writers.go:157 |
| `(*TooLongError).Error` | 93 | internal/textlimit/textlimit.go:65 |
| `(*BrokenFilesError).Error` | 92 | internal/langpack/manifest.go:38 |
| `(*ExitError).Error` | 92 | internal/birth/birth.go:38 |
| `(*ForeignWriterError).Error` | 92 | internal/db/writers.go:39 |
| `(*ProviderStatusError).Error` | 92 | internal/models/provider.go:266 |
| `(*ValidationError).Error` | 92 | internal/birth/ancketa.go:104 |
| `(fatalErr).Error` | 92 | internal/models/fetch.go:97 |

## Highest Complexity

| Symbol | Score | Severity | File |
|--------|-------|----------|------|
| `TestCharacterCentroids` | 103 | VERY HIGH | internal/deepread/characters_test.go:22 |
| `TestScenes` | 103 | VERY HIGH | internal/deepread/scenes_test.go:22 |
| `TestWorldSchema` | 82 | VERY HIGH | internal/db/world_test.go:13 |
| `TestLiterarySchema` | 80 | VERY HIGH | internal/db/literary_test.go:11 |
| `TestDisputeBudget` | 71 | VERY HIGH | internal/deepread/dispute_test.go:23 |
| `TestDeepreadKey` | 68 | VERY HIGH | internal/deepread/key_test.go:24 |
| `TestLiteraryDeepreadSchema` | 61 | VERY HIGH | internal/db/literary_deepread_test.go:12 |
| `TestStyle` | 61 | VERY HIGH | internal/deepread/style_test.go:49 |
| `TestSalienceBands` | 60 | VERY HIGH | internal/deepread/salience_test.go:24 |
| `runLayers` | 52 | VERY HIGH | internal/deepread/run.go:247 |

## God Object Candidates

| Struct | Methods | Fields | Outgoing calls | Severity |
|--------|---------|--------|----------------|----------|
| `Service` | 0 | 71 | 0 | CRITICAL |
| `Deps` | 0 | 53 | 0 | CRITICAL |
| `TurnState` | 0 | 42 | 0 | HIGH |
| `Config` | 6 | 20 | 3 | MEDIUM |
| `Config` | 6 | 19 | 3 | MEDIUM |
| `Pipeline` | 0 | 19 | 0 | MEDIUM |
| `Ancketa` | 0 | 16 | 0 | MEDIUM |
| `builder` | 0 | 16 | 0 | MEDIUM |
| `settingsResponse` | 0 | 16 | 0 | MEDIUM |
| `child` | 0 | 15 | 0 | LOW |

