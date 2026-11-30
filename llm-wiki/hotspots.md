# Hotspots & Risk Symbols

> Symbols here carry the highest change risk.
> Prefer wrapping them in interfaces before modifying.

## Highest Fan-in (most-called)

| Symbol | Callers | File |
|--------|---------|------|
| `writeError` | 269 | internal/webapi/routes.go:45 |
| `(*Handle).QueryRow` | 130 | internal/db/open.go:81 |
| `(*Handle).Exec` | 103 | internal/db/writers.go:132 |
| `(*TooLongError).Error` | 88 | internal/textlimit/textlimit.go:65 |
| `(*Tx).Exec` | 88 | internal/db/writers.go:184 |
| `(*BrokenFilesError).Error` | 87 | internal/langpack/manifest.go:34 |
| `(*ExitError).Error` | 87 | internal/birth/birth.go:38 |
| `(*ForeignWriterError).Error` | 87 | internal/db/writers.go:40 |
| `(*Handle).Query` | 87 | internal/db/open.go:76 |
| `(*ValidationError).Error` | 87 | internal/birth/ancketa.go:104 |

## Highest Complexity

| Symbol | Score | Severity | File |
|--------|-------|----------|------|
| `TestCharacterCentroids` | 103 | VERY HIGH | internal/deepread/characters_test.go:22 |
| `TestScenes` | 103 | VERY HIGH | internal/deepread/scenes_test.go:22 |
| `TestWorldSchema` | 82 | VERY HIGH | internal/db/world_test.go:13 |
| `TestLiterarySchema` | 79 | VERY HIGH | internal/db/literary_test.go:11 |
| `TestDisputeBudget` | 71 | VERY HIGH | internal/deepread/dispute_test.go:23 |
| `TestDeepreadKey` | 68 | VERY HIGH | internal/deepread/key_test.go:24 |
| `TestLiteraryDeepreadSchema` | 61 | VERY HIGH | internal/db/literary_deepread_test.go:12 |
| `TestStyle` | 61 | VERY HIGH | internal/deepread/style_test.go:49 |
| `TestSalienceBands` | 60 | VERY HIGH | internal/deepread/salience_test.go:24 |
| `runLayers` | 52 | VERY HIGH | internal/deepread/run.go:242 |

## God Object Candidates

| Struct | Methods | Fields | Outgoing calls | Severity |
|--------|---------|--------|----------------|----------|
| `Service` | 0 | 69 | 0 | CRITICAL |
| `Deps` | 0 | 53 | 0 | CRITICAL |
| `TurnState` | 0 | 40 | 0 | HIGH |
| `Config` | 5 | 19 | 3 | MEDIUM |
| `Pipeline` | 0 | 17 | 0 | MEDIUM |
| `Ancketa` | 0 | 16 | 0 | MEDIUM |
| `settingsResponse` | 0 | 16 | 0 | MEDIUM |
| `builder` | 0 | 15 | 0 | LOW |
| `compFixture` | 7 | 4 | 25 | LOW |
| `sourceManifest` | 0 | 15 | 0 | LOW |

