# Error and Panic Sites

All indexed `errors.New`, `fmt.Errorf`, sentinel `var` declarations, and `panic` calls.

Total: 1045 error sites.

| Message | Function | File |
|---------|----------|------|
| `tns65 lang: missing command (list, build, rollback, pin)` | `runLang` | cmd/tns65/main.go:437 |
| `tns65 lang list: no arguments expected` | `runLang` | cmd/tns65/main.go:442 |
| `tns65 lang: unknown command %q` | `runLang` | cmd/tns65/main.go:452 |
| `tns65 lang build: нужна версия MAJOR.MINOR.PATCH` | `runLangBuild` | cmd/tns65/main.go:492 |
| `tns65 lang build: нужны файлы-пулы` | `runLangBuild` | cmd/tns65/main.go:496 |
| `tns65 lang rollback: no arguments expected` | `runLangRollback` | cmd/tns65/main.go:525 |
| `tns65 lang pin: пины не совпадают: %d` | `runLangPin` | cmd/tns65/main.go:554 |
| `tns65 world: missing command (birth, list)` | `runWorld` | cmd/tns65/main.go:587 |
| `tns65 world list: no arguments expected` | `runWorld` | cmd/tns65/main.go:594 |
| `tns65 world: unknown command %q` | `runWorld` | cmd/tns65/main.go:598 |
| `tns65 namepool: missing command (fill)` | `runNamePool` | cmd/tns65/main.go:625 |
| `tns65 namepool: unknown command %q` | `runNamePool` | cmd/tns65/main.go:631 |
| `tns65 namepool fill: unexpected argument %q` | `runNamePoolFill` | cmd/tns65/main.go:647 |
| `tns65 namepool fill: флаг --world обязателен` | `runNamePoolFill` | cmd/tns65/main.go:650 |
| `tns65 namepool fill: %w` | `runNamePoolFill` | cmd/tns65/main.go:659 |
| `tns65 namepool fill: %w` | `runNamePoolFill` | cmd/tns65/main.go:665 |
| `tns65 namepool fill: %w` | `runNamePoolFill` | cmd/tns65/main.go:669 |
| `tns65 book: missing command (export)` | `runBook` | cmd/tns65/main.go:678 |
| `tns65 book: unknown command %q` | `runBook` | cmd/tns65/main.go:684 |
| `tns65 book export: unexpected argument %q` | `runBookExport` | cmd/tns65/main.go:700 |
| `tns65 book export: флаг --world обязателен` | `runBookExport` | cmd/tns65/main.go:703 |
| `tns65 book export: %w` | `runBookExport` | cmd/tns65/main.go:713 |
| `tns65 book export: %w` | `runBookExport` | cmd/tns65/main.go:719 |
| `tns65 world birth: флаг --ancketa обязателен` | `runWorldBirth` | cmd/tns65/main.go:739 |
| `tns65 world birth: %w` | `runWorldBirth` | cmd/tns65/main.go:744 |
| `tns65 world birth: чтение анкеты: %w` | `runWorldBirth` | cmd/tns65/main.go:748 |
| `tns65 tunnel: unexpected argument %q` | `runTunnel` | cmd/tns65/main.go:788 |
| `tns65 tunnel: %w` | `runTunnel` | cmd/tns65/main.go:793 |
| `tns65 tunnel: %w` | `runTunnel` | cmd/tns65/main.go:796 |
| `tns65 tunnel: start scripts/tunnel.sh: %w` | `runTunnelScript` | cmd/tns65/main.go:830 |
| `tns65 tunnel: scripts/tunnel.sh: %w` | `runTunnelScript` | cmd/tns65/main.go:845 |
| `tns65 swarm: missing task (forge-card, deepread)` | `runSwarm` | cmd/tns65/main.go:862 |
| `tns65 swarm: unknown task %q` | `runSwarm` | cmd/tns65/main.go:870 |
| `tns65 swarm %s: expected <literary_db> <payload_json>` | `launchSwarmTask` | cmd/tns65/main.go:884 |
| `workshop: заказ ring без мира, forge и сл�...` | `runRingOrder` | cmd/tns65/main.go:1098 |
| `модель недоступна` | `TestRingStep` | cmd/tns65/ring_worker_test.go:125 |
| `serve failed` | `TestAwaitCoreStop` | cmd/tns65/swarm_task_test.go:41 |
| `лог ядра: %w` | `verneLaunchCore` | e2e/verne_test.go:692 |
| `start core: %w` | `verneLaunchCore` | e2e/verne_test.go:701 |
| `ядро на %s завершилось (код %v) до ...` | `verneLaunchCore` | e2e/verne_test.go:720 |
| `ядро на %s завершилось после /api/h...` | `verneLaunchCore` | e2e/verne_test.go:733 |
| `ядро не поднялось на %s\n%s` | `verneLaunchCore` | e2e/verne_test.go:743 |
| `%w: %v > %v` | `(*Bank).PickContext` | internal/bank/bank.go:492 |
| `%w: %v: %v` | `(*Bank).budgetError` | internal/bank/bank.go:506 |
| `%w: %v` | `(*Bank).budgetError` | internal/bank/bank.go:508 |
| `%w: %v > %v` | `(*Bank).PickSceneContext` | internal/bank/bank.go:574 |
| `%w: %v` | `ParseAnalysis` | internal/birth/analysis.go:118 |
| `%w: %v` | `ParseAnalysis` | internal/birth/analysis.go:122 |
| `%w: код %s не сходится со знаками �...` | `ParseAnalysis` | internal/birth/analysis.go:129 |
| `%w: пустое поле voice.%s` | `ParseAnalysis` | internal/birth/analysis.go:141 |
| `%w: нет оси %s` | `validateAnalysisProfile` | internal/birth/analysis.go:168 |
| `%w: ось %s = %v вне [−1,1]` | `validateAnalysisProfile` | internal/birth/analysis.go:171 |
| `%w: осей %d, want %d` | `validateAnalysisProfile` | internal/birth/analysis.go:175 |
| `%w: канон метрик: %v` | `validateAnalysisProfile` | internal/birth/analysis.go:179 |
| `%w: нет метрики %s` | `validateAnalysisProfile` | internal/birth/analysis.go:184 |
| `%w: метрика %s = %v вне [−1,1]` | `validateAnalysisProfile` | internal/birth/analysis.go:187 |
| `%w: метрик %d, want %d` | `validateAnalysisProfile` | internal/birth/analysis.go:191 |
| `%w: пустая категория банка %s` | `validateBankCategory` | internal/birth/analysis.go:210 |
| `%w: категория банка %s: строк %d, пр...` | `validateBankCategory` | internal/birth/analysis.go:213 |
| `birth: нет хэндла мира для разбора...` | `StoreAnalysis` | internal/birth/analysis.go:228 |
| `birth: собрать слой профиля: %w` | `StoreAnalysis` | internal/birth/analysis.go:240 |
| `birth: собрать слой состояния: %w` | `StoreAnalysis` | internal/birth/analysis.go:244 |
| `birth: канон метрик: %v` | `StoreAnalysis` | internal/birth/analysis.go:292 |
| `birth: собрать весовую матрицу: %w` | `StoreAnalysis` | internal/birth/analysis.go:300 |
| `birth: нет хэндла мира для чтения �...` | `ReadProfile` | internal/birth/analysis.go:315 |
| `birth: разобрать слой профиля: %w` | `ReadProfile` | internal/birth/analysis.go:328 |
| `birth: собрать леммы синопсиса: %w` | `writeLemmaMeta` | internal/birth/anchor.go:108 |
| `birth: собрать пересечение лемм с ...` | `writeLemmaMeta` | internal/birth/anchor.go:117 |
| `birth: эмбеддинг синопсиса: %w` | `selectAnchorWithLemmas` | internal/birth/anchor.go:152 |
| `birth: в базе языка base.<lang>.db нет ве�...` | `selectAnchorWithLemmas` | internal/birth/anchor.go:161 |
| `birth: размерность вектора наррат...` | `selectAnchorWithLemmas` | internal/birth/anchor.go:174 |
| `birth: открыть базу языка base.<lang>.db ...` | `readNarrativeTexts` | internal/birth/anchor.go:197 |
| `birth: читать тексты нарративов: %w` | `readNarrativeTexts` | internal/birth/anchor.go:205 |
| `birth: разбор текста нарратива: %w` | `readNarrativeTexts` | internal/birth/anchor.go:214 |
| `birth: открыть базу языка base.<lang>.db ...` | `readNarrativeVectors` | internal/birth/anchor.go:304 |
| `birth: читать векторы нарративов: %w` | `readNarrativeVectors` | internal/birth/anchor.go:310 |
| `birth: разбор вектора нарратива: %w` | `readNarrativeVectors` | internal/birth/anchor.go:319 |
| `birth: вектор нарратива %d: длина %d ...` | `readNarrativeVectors` | internal/birth/anchor.go:322 |
| `нет словаря` | `TestAnchorSynopsisLemmas` | internal/birth/anchor_test.go:433 |
| `birth: открыть базу языка для чтен...` | `(*builder).materializeAnchor` | internal/birth/anchormat.go:36 |
| `якорный нарратив %d не найден в �...` | `(*builder).materializeAnchor` | internal/birth/anchormat.go:43 |
| `birth: читать нарратив-якорь: %w` | `(*builder).materializeAnchor` | internal/birth/anchormat.go:45 |
| `birth: открыть мир для чтения якор...` | `readAnchorNarrativeID` | internal/birth/anchormat.go:71 |
| `birth: читать якорь из world_meta: %w` | `readAnchorNarrativeID` | internal/birth/anchormat.go:77 |
| `birth: значение якоря %q не число: %w` | `readAnchorNarrativeID` | internal/birth/anchormat.go:81 |
| `birth: читать verses якоря: %w` | `anchorVerses` | internal/birth/anchormat.go:91 |
| `birth: разбор verse якоря: %w` | `anchorVerses` | internal/birth/anchormat.go:99 |
| `birth: читать patterns якоря: %w` | `anchorFamilies` | internal/birth/anchormat.go:114 |
| `birth: разбор pattern якоря: %w` | `anchorFamilies` | internal/birth/anchormat.go:122 |
| `birth: маршалинг anchor_name: %w` | `writeAnchorMeta` | internal/birth/anchormat.go:137 |
| `birth: маршалинг anchor_summary: %w` | `writeAnchorMeta` | internal/birth/anchormat.go:141 |
| `birth: маршалинг anchor_verses: %w` | `writeAnchorMeta` | internal/birth/anchormat.go:145 |
| `birth: маршалинг anchor_families: %w` | `writeAnchorMeta` | internal/birth/anchormat.go:149 |
| `%w: %q` | `Birth` | internal/birth/birth.go:170 |
| `%w: %q` | `Birth` | internal/birth/birth.go:175 |
| `birth: убрать остаток каталога %s: %w` | `Birth` | internal/birth/birth.go:178 |
| `birth: проверить каталог мира: %w` | `Birth` | internal/birth/birth.go:181 |
| `birth: создать каталог мира: %w` | `Birth` | internal/birth/birth.go:199 |
| `birth: метка состояния: %w` | `Birth` | internal/birth/birth.go:203 |
| `birth: шаг %q упал (инъекция теста)` | `(*builder).run` | internal/birth/birth.go:335 |
| `birth: шаг %q: %w` | `(*builder).run` | internal/birth/birth.go:338 |
| `birth: вызовов слота прозы %d, ожид�...` | `checkNoProseAtBirth` | internal/birth/birth.go:554 |
| `birth: открыть базу для гвардии пр...` | `checkNoProseAtBirth` | internal/birth/birth.go:558 |
| `birth: проверить %s: %w` | `checkNoProseAtBirth` | internal/birth/birth.go:564 |
| `birth: %s непуста: %d строк` | `checkNoProseAtBirth` | internal/birth/birth.go:567 |
| `birth: маршалинг анкеты: %w` | `ancketaValues` | internal/birth/birth.go:577 |
| `birth: разбор анкеты: %w` | `ancketaValues` | internal/birth/birth.go:581 |
| `birth: ключ %q отсутствует в анкете` | `ancketaValues` | internal/birth/birth.go:593 |
| `%w — заполните синопсис` | `withSynopsisHint` | internal/birth/birth.go:627 |
| `slot down` | `TestBirthLocalPreset` | internal/birth/birth_local_test.go:24 |
| `нет контрольной суммы базы %s` | `VerifyBaseChecksum` | internal/birth/checksum.go:26 |
| `читать базу языка для контроль�...` | `VerifyBaseChecksum` | internal/birth/checksum.go:35 |
| `читать базу языка для контроль�...` | `VerifyBaseChecksum` | internal/birth/checksum.go:41 |
| `фикстурная база пуста` | `copyAndCorrupt` | internal/birth/checksum_test.go:109 |
| `consumers: ключ %q без потребителя` | `CheckConsumers` | internal/birth/consumers.go:58 |
| `consumers: у ключа %q пустой список п�...` | `CheckConsumers` | internal/birth/consumers.go:61 |
| `consumers: ключ %q отсутствует в анке...` | `CheckConsumers` | internal/birth/consumers.go:66 |
| `consumers: мировые поля %v, want %v` | `CheckConsumers` | internal/birth/consumers.go:70 |
| `consumers: поля переигровки %v, want %v` | `CheckConsumers` | internal/birth/consumers.go:73 |
| `разведка вернула статус %d` | `(*liveScoutSlot).Stream` | internal/birth/deep_scout_test.go:42 |
| `birth: стартовый регион пуст` | `(*builder).geoSeed` | internal/birth/geo_seed.go:67 |
| `birth: читать газетир %s: %w` | `(*builder).startRegionFromGazetteer` | internal/birth/geo_seed.go:135 |
| `birth: газетир %s пуст` | `(*builder).startRegionFromGazetteer` | internal/birth/geo_seed.go:138 |
| `%w: %q` | `replayBirth` | internal/birth/isekai.go:42 |
| `birth: открыть мир для переигровк�...` | `replayBirth` | internal/birth/isekai.go:48 |
| `birth: прочитать прошлого героя: %w` | `replayBirth` | internal/birth/isekai.go:56 |
| `birth: переигровка: %w` | `replayBirth` | internal/birth/isekai.go:68 |
| `birth: разбор hero_birth: %w` | `readHeroBirth` | internal/birth/isekai.go:87 |
| `birth: сословий %d, want 6` | `Pack` | internal/birth/pack.go:113 |
| `birth: таблица голосов пуста` | `Pack` | internal/birth/pack.go:121 |
| `birth: таблица внешностей пуста` | `Pack` | internal/birth/pack.go:129 |
| `birth: список архетипов пуст` | `Pack` | internal/birth/pack.go:137 |
| `birth: код психотипа %q: нужно ровн�...` | `ParseCode` | internal/birth/psychotype.go:39 |
| `birth: код психотипа %q: на позиции ...` | `ParseCode` | internal/birth/psychotype.go:47 |
| `birth: полюс %q не принадлежит оси %s` | `axisValue` | internal/birth/psychotype.go:89 |
| `birth: метрика %q ссылается на неиз...` | `ProfileFromCode` | internal/birth/psychotype.go:138 |
| `birth: манифест пакета %s: %w` | `currentPackVersion` | internal/birth/seed.go:136 |
| `birth: пакет %s без версии` | `currentPackVersion` | internal/birth/seed.go:139 |
| `birth: %s: %w` | `readJSONLines` | internal/birth/seed.go:189 |
| `birth: читать каталог миров: %w` | `List` | internal/birth/worlds.go:37 |
| `birth: открыть базу мира %s: %w` | `readMetaTitle` | internal/birth/worlds.go:84 |
| `birth: читать заголовок мира %s: %w` | `readMetaTitle` | internal/birth/worlds.go:90 |
| `birth: разбор заголовка мира %s: %w` | `readMetaTitle` | internal/birth/worlds.go:94 |
| `book: нет лемматизатора для распо...` | `DetectSleep` | internal/book/chapter.go:244 |
| `book: нет лемматизатора для распо...` | `DetectClose` | internal/book/chapter.go:261 |
| `book: нет хэндла мира` | `closeChapter` | internal/book/chapter.go:305 |
| `book: id главы не задан` | `closeChapter` | internal/book/chapter.go:308 |
| `book: id сессии главы не задан` | `closeChapter` | internal/book/chapter.go:311 |
| `book: время закрытия не задано` | `closeChapter` | internal/book/chapter.go:314 |
| `book: нет хэндла мира` | `AutoClose` | internal/book/chapter.go:382 |
| `book: время автозакрытия не разоб...` | `AutoClose` | internal/book/chapter.go:386 |
| `book: нет хэндла мира` | `(Chapter).Text` | internal/book/chapter.go:619 |
| `book: id сессии главы не задан` | `(Chapter).Text` | internal/book/chapter.go:622 |
| `слот недоступен` | `TestAutoCloseWorldNotesSlot` | internal/book/chapter_test.go:555 |
| `%w: %d предложений, нужно %d–%d` | `ValidateClaim` | internal/book/claim.go:73 |
| `book: нет хэндла мира` | `SaveClaim` | internal/book/claim.go:91 |
| `book: эмбеддер не подключён` | `SaveClaim` | internal/book/claim.go:94 |
| `book: статус заявки не задан` | `SaveClaim` | internal/book/claim.go:100 |
| `book: нет хэндла мира` | `ProposeClaim` | internal/book/claim.go:164 |
| `book: слот предложения заявки не �...` | `ProposeClaim` | internal/book/claim.go:167 |
| `book: эмбеддер не подключён` | `ProposeClaim` | internal/book/claim.go:170 |
| `book: нет хэндла мира` | `ApproveClaim` | internal/book/claim.go:212 |
| `book: id заявки не задан` | `ApproveClaim` | internal/book/claim.go:215 |
| `book: нет хэндла мира` | `ApproveClaimText` | internal/book/claim.go:242 |
| `book: id заявки не задан` | `ApproveClaimText` | internal/book/claim.go:245 |
| `book: нет хэндла мира` | `CurrentClaim` | internal/book/claim.go:295 |
| `book: нет хэндла мира` | `pendingClaim` | internal/book/claim.go:317 |
| `book: нет хэндла мира` | `ClaimDrift` | internal/book/claim.go:353 |
| `book: id заявки не задан` | `ClaimDrift` | internal/book/claim.go:356 |
| `book: длина BLOB вектора %d не кратна 4` | `decodeVectorBlob` | internal/book/claim.go:414 |
| `book: вектор заявки пуст` | `claimDrift` | internal/book/claim.go:427 |
| `book: размерность вектора главы %d...` | `claimDrift` | internal/book/claim.go:437 |
| `book: world_meta.synopsis не найден` | `claimSynopsis` | internal/book/claim.go:486 |
| `book: разбор world_meta.synopsis: %w` | `claimSynopsis` | internal/book/claim.go:493 |
| `book: нет хэндла мира` | `DeepRead` | internal/book/deepread.go:130 |
| `book: id главы не задан` | `DeepRead` | internal/book/deepread.go:133 |
| `book: реплика для разбора пуста` | `DeepRead` | internal/book/deepread.go:136 |
| `book: слот разбора не подключён` | `DeepRead` | internal/book/deepread.go:151 |
| `book: выход разбора не JSON: %w` | `DeepRead` | internal/book/deepread.go:168 |
| `book: цитата поля %q не является по...` | `validateDeepRead` | internal/book/deepread.go:224 |
| `book: нет хэндла мира` | `WriteDigest` | internal/book/digest.go:74 |
| `book: id главы не задан` | `WriteDigest` | internal/book/digest.go:77 |
| `book: нет хэндла мира` | `BuildDigest` | internal/book/digest.go:101 |
| `book: id главы не задан` | `BuildDigest` | internal/book/digest.go:104 |
| `book: слот Редактора не подключён` | `BuildDigest` | internal/book/digest.go:107 |
| `book: заказ edit без мира и слота ма�...` | `RunEditOrder` | internal/book/editor_runner.go:20 |
| `book: нет заказа редактуры` | `RunEditOrder` | internal/book/editor_runner.go:23 |
| `book: заказ edit без id главы` | `editOrderChapterID` | internal/book/editor_runner.go:47 |
| `book: payload заказа edit: %w` | `editOrderChapterID` | internal/book/editor_runner.go:51 |
| `book: заказ edit без id главы` | `editOrderChapterID` | internal/book/editor_runner.go:54 |
| `book: нет хэндла мира` | `ApplyPlayerEdits` | internal/book/edits.go:49 |
| `book: id главы не задан` | `ApplyPlayerEdits` | internal/book/edits.go:52 |
| `book: нет хэндла мира` | `SaveChapterText` | internal/book/edits.go:270 |
| `book: id главы не задан` | `SaveChapterText` | internal/book/edits.go:273 |
| `book: пустой текст главы` | `SaveChapterText` | internal/book/edits.go:276 |
| `%w: %s` | `SaveChapterText` | internal/book/edits.go:299 |
| `book: нет хэндла мира` | `SaveEpilogue` | internal/book/epilogue.go:40 |
| `book: заголовок эпилога не задан` | `SaveEpilogue` | internal/book/epilogue.go:43 |
| `book: текст эпилога не задан` | `SaveEpilogue` | internal/book/epilogue.go:46 |
| `book: нет хэндла мира` | `MarkPeak` | internal/book/epilogue.go:81 |
| `book: id главы для метки не задан` | `MarkPeak` | internal/book/epilogue.go:84 |
| `book: пометка пика не задана` | `MarkPeak` | internal/book/epilogue.go:87 |
| `book: время метки не задано` | `MarkPeak` | internal/book/epilogue.go:90 |
| `book: сцена метится по scene_id` | `MarkPeak` | internal/book/epilogue.go:95 |
| `book: вид метки пика не задан` | `MarkPeak` | internal/book/epilogue.go:100 |
| `book: нет хэндла мира` | `ScenePeaks` | internal/book/epilogue.go:128 |
| `book: id сцены не задан` | `ScenePeaks` | internal/book/epilogue.go:131 |
| `%w: %q` | `checkFormat` | internal/book/export.go:35 |
| `book: world_meta.%s не найден` | `worldMetaString` | internal/book/export.go:46 |
| `book: разбор world_meta.%s: %w` | `worldMetaString` | internal/book/export.go:53 |
| `book: нет хэндла мира` | `queryBookChapters` | internal/book/export.go:103 |
| `book: нет хэндла мира` | `ExportChapter` | internal/book/export.go:133 |
| `book: номер главы не задан` | `ExportChapter` | internal/book/export.go:136 |
| `book: нет хэндла мира` | `ExportBook` | internal/book/export.go:177 |
| `book: нет хэндла мира` | `ExportReadyChapter` | internal/book/export.go:324 |
| `book: id главы не задан` | `ExportReadyChapter` | internal/book/export.go:327 |
| `book: глава не найдена` | `ExportReadyChapter` | internal/book/export.go:335 |
| `book: нет хэндла мира` | `ExportReadyAll` | internal/book/export.go:375 |
| `book: нет хэндла мира` | `AssembleChapter` | internal/book/publish.go:34 |
| `book: id главы не задан` | `AssembleChapter` | internal/book/publish.go:37 |
| `book: id сессии главы не задан` | `AssembleChapter` | internal/book/publish.go:40 |
| `book: нет хэндла мира` | `Publish` | internal/book/publish.go:71 |
| `book: id главы не задан` | `Publish` | internal/book/publish.go:74 |
| `book: версия текста не задана` | `Publish` | internal/book/publish.go:77 |
| `book: нет хэндла мира` | `LoadPublished` | internal/book/publish.go:107 |
| `book: id главы не задан` | `LoadPublished` | internal/book/publish.go:110 |
| `book: нет хэндла мира` | `Process` | internal/book/publish_gate.go:98 |
| `book: id главы не задан` | `Process` | internal/book/publish_gate.go:101 |
| `book: эмбеддер не подключён` | `Process` | internal/book/publish_gate.go:104 |
| `book: глава не найдена` | `Process` | internal/book/publish_gate.go:110 |
| `%w: %w` | `Process` | internal/book/publish_gate.go:201 |
| `book: размерность вектора главы %d...` | `chapterVectorBlob` | internal/book/publish_gate.go:210 |
| `book: нет хэндла мира` | `List` | internal/book/toc.go:26 |
| `book: нет хэндла мира` | `OpenChapterText` | internal/book/toc.go:56 |
| `book: id главы не задан` | `OpenChapterText` | internal/book/toc.go:59 |
| `book: нет хэндла мира` | `EnsureSession` | internal/book/wake.go:131 |
| `book: время прихода не задано` | `EnsureSession` | internal/book/wake.go:134 |
| `book: нет хэндла мира` | `OpenChapter` | internal/book/wake.go:161 |
| `book: день главы не задан` | `OpenChapter` | internal/book/wake.go:169 |
| `book: нет хэндла мира` | `PrologueText` | internal/book/wake.go:217 |
| `book: world_meta.prologue не найден` | `PrologueText` | internal/book/wake.go:222 |
| `book: разбор world_meta.prologue: %w` | `PrologueText` | internal/book/wake.go:228 |
| `book: нет хэндла мира` | `EnqueueWakeForge` | internal/book/wake.go:238 |
| `book: id главы для пробуждения не з...` | `EnqueueWakeForge` | internal/book/wake.go:241 |
| `book: нет хэндла мира` | `ForgeWakeup` | internal/book/wake.go:260 |
| `book: id главы для пробуждения не з...` | `ForgeWakeup` | internal/book/wake.go:263 |
| `book: время ковки не задано` | `ForgeWakeup` | internal/book/wake.go:266 |
| `book: нет хэндла мира` | `LoadWakeup` | internal/book/wake.go:282 |
| `book: id главы не задан` | `LoadWakeup` | internal/book/wake.go:285 |
| `book: нет хэндла мира` | `DeliverWakeup` | internal/book/wake.go:311 |
| `book: id главы не задан` | `DeliverWakeup` | internal/book/wake.go:314 |
| `book: нужны часы для пассивного о�...` | `DeliverWakeup` | internal/book/wake.go:322 |
| `book: ковка не готова и нет слота �...` | `serveWakeup` | internal/book/wake.go:341 |
| `book: заказ wakeup без мира и слота м�...` | `RunWakeupOrder` | internal/book/wake.go:381 |
| `book: payload заказа wakeup: %w` | `RunWakeupOrder` | internal/book/wake.go:386 |
| `book: заказ wakeup без id главы` | `RunWakeupOrder` | internal/book/wake.go:390 |
| `book: глава %d для пробуждения не н...` | `loadWakeChapter` | internal/book/wake.go:429 |
| `book: нет хэндла мира` | `OpenWindow` | internal/book/window.go:82 |
| `book: неизвестная точка входа окна` | `OpenWindow` | internal/book/window.go:85 |
| `cast: нет хэндла литературной базы` | `Build` | internal/cast/build.go:120 |
| `cast: карта книги без книги` | `Build` | internal/cast/build.go:123 |
| `cast: карта книги без кусков` | `Build` | internal/cast/build.go:126 |
| `cast: профиль языка %q не найден` | `Build` | internal/cast/build.go:130 |
| `cast: словоформы %q: %w` | `writeCastRow` | internal/cast/build.go:310 |
| `cast: черты %q: %w` | `writeCastRow` | internal/cast/build.go:314 |
| `cast: герой %q: %w` | `writeCastRow` | internal/cast/build.go:331 |
| `cast: упоминание %q в куске %d: %w` | `writeCastRow` | internal/cast/build.go:343 |
| `cast: роль %q в кусках %d-%d: %w` | `writeCastRow` | internal/cast/build.go:350 |
| `cast: очистка карты книги %d: %w` | `clearBookCast` | internal/cast/build.go:392 |
| `cast: очистка карты книги %d: %w` | `clearBookCast` | internal/cast/build.go:396 |
| `cast: журнал сборки книги %d: %w` | `builtByKey` | internal/cast/build.go:408 |
| `cast: журнал сборки книги %d: %w` | `builtByKey` | internal/cast/build.go:415 |
| `cast: журнал сборки книги %d: %w` | `builtByKey` | internal/cast/build.go:426 |
| `cast: запись сборки книги %d: %w` | `writeBuildLog` | internal/cast/build.go:436 |
| `cast: запись сборки книги %d: %w` | `writeBuildLog` | internal/cast/build.go:441 |
| `cast: словарь описаний %s: %w` | `LoadDescriptions` | internal/cast/describe.go:77 |
| `cast: словарь описаний %s: нет осей` | `LoadDescriptions` | internal/cast/describe.go:80 |
| `cast: словарь описаний не задан` | `Describe` | internal/cast/describe.go:152 |
| `cast: нет хэндла литературной базы` | `PromoteTopConfirmed` | internal/cast/promote.go:26 |
| `cast: промоушен без книги` | `PromoteTopConfirmed` | internal/cast/promote.go:29 |
| `cast: словарь ролей не задан` | `ChunkRoles` | internal/cast/roles.go:156 |
| `слот отказал` | `TestRolesDisputedResolver` | internal/cast/roles_test.go:154 |
| `cast: нет хэндла литературной базы` | `InsertChunk` | internal/cast/store.go:80 |
| `cast: кусок без книги или хеша` | `InsertChunk` | internal/cast/store.go:83 |
| `cast: нет хэндла литературной базы` | `InsertCharacter` | internal/cast/store.go:115 |
| `cast: герой без книги или имени` | `InsertCharacter` | internal/cast/store.go:118 |
| `cast: нет хэндла литературной базы` | `InsertMention` | internal/cast/store.go:162 |
| `cast: упоминание без героя или ку�...` | `InsertMention` | internal/cast/store.go:165 |
| `cast: нет хэндла литературной базы` | `InsertRole` | internal/cast/store.go:176 |
| `cast: роль без героя или названия` | `InsertRole` | internal/cast/store.go:179 |
| `лемматизатор недоступен` | `(errLemmatizer).Lemmatize` | internal/censor/censor_test.go:131 |
| `db: bad migration filename %q: %w` | `migrateFS` | internal/db/migrate.go:71 |
| `db: migration %s/%s: %w` | `migrateFS` | internal/db/migrate.go:75 |
| `db: migration %s: %w` | `migrateFS` | internal/db/migrate.go:109 |
| `db: migration %s: %w` | `migrateFS` | internal/db/migrate.go:114 |
| `db: нет хэндла для миграции` | `(*Handle).EnsureMigrated` | internal/db/migrate.go:146 |
| `db: миграции базы %q не определены` | `(*Handle).EnsureMigrated` | internal/db/migrate.go:150 |
| `deepread: режим походов %q вне списк�...` | `MapRole` | internal/deepread/bookmap.go:68 |
| `deepread: карта книги: book_id %d` | `BuildBookMap` | internal/deepread/bookmap.go:151 |
| `deepread: карта книги %d: %w` | `BuildBookMap` | internal/deepread/bookmap.go:176 |
| `deepread: промпт карты книги %d: %w` | `mapPromptText` | internal/deepread/bookmap.go:210 |
| `deepread: карта книги: book_id %d` | `LoadMapSource` | internal/deepread/bookmap.go:222 |
| `deepread: места карты книги %d: %w` | `loadMapPlaces` | internal/deepread/bookmap.go:252 |
| `deepread: места карты книги %d: %w` | `loadMapPlaces` | internal/deepread/bookmap.go:265 |
| `deepread: алиасы места %q: %w` | `loadMapPlaces` | internal/deepread/bookmap.go:276 |
| `deepread: места карты книги %d: %w` | `loadMapPlaces` | internal/deepread/bookmap.go:283 |
| `deepread: сцены мест карты книги %d: %w` | `fillMapSceneCounts` | internal/deepread/bookmap.go:294 |
| `deepread: сцены мест карты книги %d: %w` | `fillMapSceneCounts` | internal/deepread/bookmap.go:304 |
| `deepread: сцены мест карты книги %d: %w` | `fillMapSceneCounts` | internal/deepread/bookmap.go:311 |
| `deepread: сцены карты книги %d: %w` | `loadMapScenes` | internal/deepread/bookmap.go:323 |
| `deepread: сцены карты книги %d: %w` | `loadMapScenes` | internal/deepread/bookmap.go:337 |
| `deepread: участники сцены %d: %w` | `loadMapScenes` | internal/deepread/bookmap.go:351 |
| `deepread: теги сцены %d: %w` | `loadMapScenes` | internal/deepread/bookmap.go:354 |
| `deepread: сцены карты книги %d: %w` | `loadMapScenes` | internal/deepread/bookmap.go:359 |
| `deepread: запись карты книги %d: %w` | `writeBookMap` | internal/deepread/bookmap.go:377 |
| `deepread: запись карты книги %d: %w` | `writeBookMap` | internal/deepread/bookmap.go:386 |
| `providerroute: нет доступного провайд...` | `TestBuildBookMapDegradation` | internal/deepread/bookmap_test.go:273 |
| `deepread: alias_cosine %g вне 0..1` | `validateCharacterConfig` | internal/deepread/characters.go:98 |
| `deepread: alias_min_mentions %d меньше нуля` | `validateCharacterConfig` | internal/deepread/characters.go:101 |
| `deepread: окно: window_chars %d, window_paragraphs %d...` | `validateCharacterConfig` | internal/deepread/characters.go:104 |
| `deepread: detectors_mood.json: %w` | `LoadEmotionDictionary` | internal/deepread/characters.go:130 |
| `deepread: detectors_mood.json: пустая катего�...` | `LoadEmotionDictionary` | internal/deepread/characters.go:135 |
| `deepread: detectors_mood.json: у категории %q �...` | `LoadEmotionDictionary` | internal/deepread/characters.go:146 |
| `deepread: персонаж без id карты` | `MergeCharacters` | internal/deepread/characters.go:291 |
| `deepread: персонаж %d повторяется` | `MergeCharacters` | internal/deepread/characters.go:294 |
| `deepread: персонажи: book_id %d` | `LoadCharacterCandidates` | internal/deepread/characters.go:583 |
| `deepread: словоформы героя %d: %w` | `parseForms` | internal/deepread/characters.go:648 |
| `deepread: векторы окон: book_id %d` | `attachChunkWindowVectors` | internal/deepread/characters.go:684 |
| `deepread: вектор чанка %d: %w` | `chunkVectors` | internal/deepread/characters.go:832 |
| `длина BLOB %d не кратна 4` | `vectorFromBlob` | internal/deepread/characters.go:855 |
| `deepread: центроид: персонаж без id к...` | `writeCharacterCentroids` | internal/deepread/characters.go:953 |
| `deepread: центроид персонажа %d: dim %d,...` | `writeCharacterCentroids` | internal/deepread/characters.go:959 |
| `deepread: вектор персонажа %d: %w` | `writeCharacterCentroids` | internal/deepread/characters.go:966 |
| `deepread: вектор персонажа %d: %w` | `writeCharacterCentroids` | internal/deepread/characters.go:972 |
| `deepread: профиль: персонаж без id ка...` | `writeCharacterProfiles` | internal/deepread/characters.go:1020 |
| `deepread: алиасы персонажа %d: %w` | `writeCharacterProfiles` | internal/deepread/characters.go:1027 |
| `deepread: профиль эмоций персонажа ...` | `writeCharacterProfiles` | internal/deepread/characters.go:1036 |
| `deepread: профиль персонажа %d: %w` | `writeCharacterProfiles` | internal/deepread/characters.go:1045 |
| `deepread: профиль персонажа %d: %w` | `writeCharacterProfiles` | internal/deepread/characters.go:1049 |
| `deepread: профиль: персонаж %d не най...` | `writeCharacterProfiles` | internal/deepread/characters.go:1052 |
| `deepread: thresholds.%s: %w` | `ParseDeepread` | internal/deepread/config.go:107 |
| `deepread: alias_auto_merge: %w` | `(*DeepreadConfig).setFlatKey` | internal/deepread/config.go:131 |
| `deepread: alias_cosine: %w` | `(*DeepreadConfig).setFlatKey` | internal/deepread/config.go:141 |
| `deepread: alias_min_mentions: %w` | `(*DeepreadConfig).setFlatKey` | internal/deepread/config.go:147 |
| `deepread: window_chars: %w` | `(*DeepreadConfig).setFlatKey` | internal/deepread/config.go:153 |
| `deepread: window_paragraphs: %w` | `(*DeepreadConfig).setFlatKey` | internal/deepread/config.go:159 |
| `deepread: slot_budget: %w` | `(*DeepreadConfig).setFlatKey` | internal/deepread/config.go:165 |
| `deepread: slot_batch: %w` | `(*DeepreadConfig).setFlatKey` | internal/deepread/config.go:171 |
| `deepread: slot_min_confidence: %w` | `(*DeepreadConfig).setFlatKey` | internal/deepread/config.go:177 |
| `deepread: senses_margin: %w` | `(*DeepreadConfig).setFlatKey` | internal/deepread/config.go:183 |
| `deepread: senses_embed_weight: %w` | `(*DeepreadConfig).setFlatKey` | internal/deepread/config.go:189 |
| `deepread: staging_cosine: %w` | `(*DeepreadConfig).setFlatKey` | internal/deepread/config.go:195 |
| `deepread: golden_min_precision: %w` | `(*DeepreadConfig).setFlatKey` | internal/deepread/config.go:201 |
| `deepread: rating_16: %w` | `(*DeepreadConfig).setFlatKey` | internal/deepread/config.go:207 |
| `deepread: rating_18: %w` | `(*DeepreadConfig).setFlatKey` | internal/deepread/config.go:213 |
| `deepread: golden_min_precision %g: нужно 0 < p ≤ 1` | `(DeepreadConfig).validate` | internal/deepread/config.go:238 |
| `deepread: ключ %q без значения` | `checkSectionKeys` | internal/deepread/configkeys.go:78 |
| `deepread: неизвестный блок %q` | `checkSectionKeys` | internal/deepread/configkeys.go:80 |
| `deepread: неизвестный ключ %q` | `checkSectionKeys` | internal/deepread/configkeys.go:83 |
| `deepread: thresholds: неизвестное поле %q` | `checkSectionKeys` | internal/deepread/configkeys.go:91 |
| `deepread: у ключа %q нет файла словаря` | `LoadDictionary` | internal/deepread/dicts.go:205 |
| `deepread: %s: %w` | `LoadDictionary` | internal/deepread/dicts.go:213 |
| `deepread: %s: словарь пуст` | `LoadDictionary` | internal/deepread/dicts.go:216 |
| `deepread: %s: пустая лемма` | `LoadDictionary` | internal/deepread/dicts.go:223 |
| `deepread: %s: лемма %q: вес %d вне %d..%d` | `LoadDictionary` | internal/deepread/dicts.go:226 |
| `deepread: %s: лемма %q повторяется` | `LoadDictionary` | internal/deepread/dicts.go:230 |
| `deepread: %s: часть речи задана для л�...` | `LoadDictionary` | internal/deepread/dicts.go:239 |
| `deepread: %s: лемма %q: часть речи %q вн�...` | `LoadDictionary` | internal/deepread/dicts.go:243 |
| `deepread: %s: severity задана для леммы %q ...` | `LoadDictionary` | internal/deepread/dicts.go:256 |
| `deepread: %s: лемма %q: severity %d вне %d..%d` | `LoadDictionary` | internal/deepread/dicts.go:260 |
| `deepread: %s: лемма %q: вес %d не соотве�...` | `LoadDictionary` | internal/deepread/dicts.go:264 |
| `deepread: %s: слой severity покрывает %d л�...` | `LoadDictionary` | internal/deepread/dicts.go:270 |
| `deepread: styles.json: %w` | `LoadStyles` | internal/deepread/dicts.go:301 |
| `deepread: styles.json: канон ярлыков пуст` | `LoadStyles` | internal/deepread/dicts.go:304 |
| `deepread: styles.json: ярлык без имени` | `LoadStyles` | internal/deepread/dicts.go:314 |
| `deepread: styles.json: ярлык %q повторяется` | `LoadStyles` | internal/deepread/dicts.go:317 |
| `deepread: styles.json: ярлык %q: признак %q �...` | `LoadStyles` | internal/deepread/dicts.go:322 |
| `deepread: styles.json: ярлык %q: признак %q �...` | `LoadStyles` | internal/deepread/dicts.go:328 |
| `deepread: styles.json: ярлык %q: признак %q: ...` | `LoadStyles` | internal/deepread/dicts.go:331 |
| `deepread: slot_budget %d < 0` | `validateDisputeConfig` | internal/deepread/dispute.go:143 |
| `deepread: slot_batch %d < 1` | `validateDisputeConfig` | internal/deepread/dispute.go:146 |
| `deepread: slot_min_confidence %g вне 0..1` | `validateDisputeConfig` | internal/deepread/dispute.go:149 |
| `deepread: спор категории: chunk_id %d` | `BuildDisputes` | internal/deepread/dispute.go:233 |
| `deepread: спор слияния: карточки %d/%d` | `BuildDisputes` | internal/deepread/dispute.go:254 |
| `deepread: спор границы: %d→%d` | `BuildDisputes` | internal/deepread/dispute.go:272 |
| `deepread: спор роли: персонаж %d, отр�...` | `BuildDisputes` | internal/deepread/dispute.go:289 |
| `deepread: пустой ответ слота на спо�...` | `parseDisputeAnswers` | internal/deepread/dispute.go:524 |
| `deepread: ответ слота не JSON-массив: %w` | `parseDisputeAnswers` | internal/deepread/dispute.go:530 |
| `deepread: ответ слота не JSON: %w` | `parseDisputeAnswers` | internal/deepread/dispute.go:535 |
| `deepread: ответов %d, вопросов %d` | `parseDisputeAnswers` | internal/deepread/dispute.go:540 |
| `deepread: вопрос %q: значение %q вне к�...` | `parseDisputeAnswers` | internal/deepread/dispute.go:548 |
| `deepread: вопрос %q: confidence %g вне 0..1` | `parseDisputeAnswers` | internal/deepread/dispute.go:551 |
| `deepread: вопрос %q: цитата %q не явля�...` | `parseDisputeAnswers` | internal/deepread/dispute.go:554 |
| `deepread: решение роли: персонаж %d, �...` | `ApplyDecision` | internal/deepread/dispute.go:604 |
| `deepread: роль персонажа %d: %w` | `ApplyDecision` | internal/deepread/dispute.go:614 |
| `deepread: слияние: карточки %d/%d без �...` | `applyMerge` | internal/deepread/dispute.go:634 |
| `deepread: слияние: персонаж %d не най...` | `applyMerge` | internal/deepread/dispute.go:640 |
| `deepread: слияние: алиасы персонажа...` | `applyMerge` | internal/deepread/dispute.go:643 |
| `deepread: слияние: алиасы персонажа...` | `applyMerge` | internal/deepread/dispute.go:647 |
| `deepread: слияние: алиасы персонажа...` | `applyMerge` | internal/deepread/dispute.go:652 |
| `deepread: слияние: персонаж %d: %w` | `applyMerge` | internal/deepread/dispute.go:657 |
| `deepread: слияние: персонаж %d: %w` | `applyMerge` | internal/deepread/dispute.go:661 |
| `deepread: границы: нет набора сцен` | `ApplyBoundaries` | internal/deepread/dispute.go:684 |
| `deepread: граница %d→%d не найдена ср...` | `joinScenes` | internal/deepread/dispute.go:726 |
| `чанк %d: границы абзацев %d..%d вне ...` | `goldenChunkTexts` | internal/deepread/golden_test.go:360 |
| `чанк %d: слов %d, в разметке %d` | `goldenChunkTexts` | internal/deepread/golden_test.go:366 |
| `тегов %d, чанков разметки %d` | `scoreGolden` | internal/deepread/golden_test.go:389 |
| `чанк %d, ключ %s: полоса %q вне confiden...` | `scoreGolden` | internal/deepread/golden_test.go:446 |
| `deepread: версия словарей: %w` | `DictVersion` | internal/deepread/key.go:62 |
| `deepread: версия словарей: %w` | `DictVersion` | internal/deepread/key.go:68 |
| `deepread: модель эмбеддинга: %w` | `NewKey` | internal/deepread/key.go:136 |
| `deepread: ключ разбора неполон: %s` | `FindRun` | internal/deepread/key.go:164 |
| `deepread: журнал разбора: %w` | `FindRun` | internal/deepread/key.go:171 |
| `deepread: журнал разбора: %w` | `FindRun` | internal/deepread/key.go:178 |
| `deepread: журнал разбора: %w` | `FindRun` | internal/deepread/key.go:189 |
| `deepread: ключ разбора неполон: %s` | `WriteRunLog` | internal/deepread/key.go:201 |
| `deepread: число чанков разбора %d` | `WriteRunLog` | internal/deepread/key.go:204 |
| `deepread: запись журнала разбора: %w` | `WriteRunLog` | internal/deepread/key.go:211 |
| `deepread: журнал разбора: %w` | `lastRunRecord` | internal/deepread/key.go:243 |
| `deepread: журнал разбора: %w` | `lastRunRecord` | internal/deepread/key.go:253 |
| `deepread: журнал разбора: %w` | `lastRunRecord` | internal/deepread/key.go:262 |
| `deepread: ключ разбора неполон: %s` | `writeRunMarker` | internal/deepread/key.go:275 |
| `deepread: отметка разбора: %w` | `writeRunMarker` | internal/deepread/key.go:282 |
| `deepread: отметка разбора: %w` | `writeRunMarker` | internal/deepread/key.go:297 |
| `deepread: прогон разбора без функции` | `RunOnce` | internal/deepread/key.go:324 |
| `обрыв разбора` | `TestDeepreadKey` | internal/deepread/key_test.go:280 |
| `deepread: лемматизация строки %d: %w` | `(*Run).lemmatizeText` | internal/deepread/lemmas.go:126 |
| `deepread: пороги рейтинга вне 0..1: rati...` | `validateRatingConfig` | internal/deepread/run.go:145 |
| `deepread: разбор книги: book_id %d` | `RunPipeline` | internal/deepread/run.go:180 |
| `deepread: разбор книги %d: нет чанков` | `RunPipeline` | internal/deepread/run.go:183 |
| `deepread: лемма-слой: %w` | `runLayers` | internal/deepread/run.go:303 |
| `deepread: лемма-слой: %w` | `runLayers` | internal/deepread/run.go:306 |
| `deepread: разбор книги %d: чанк %d без ...` | `resolveChunks` | internal/deepread/run.go:555 |
| `deepread: разбор книги %d: ord %d` | `resolveChunks` | internal/deepread/run.go:558 |
| `deepread: хеш чанка %d/%d: %w` | `chunkRowID` | internal/deepread/run.go:594 |
| `deepread: строка чанка %d/%d: %w` | `chunkRowID` | internal/deepread/run.go:599 |
| `deepread: строка чанка %d/%d: %w` | `chunkRowID` | internal/deepread/run.go:605 |
| `deepread: строка чанка %d/%d: %w` | `chunkRowID` | internal/deepread/run.go:609 |
| `deepread: пак разбора %s: %w` | `resolveRunPaths` | internal/deepread/run.go:642 |
| `deepread: сводка: чанки: %w` | `summarize` | internal/deepread/run.go:811 |
| `deepread: сводка: сцены: %w` | `summarize` | internal/deepread/run.go:814 |
| `deepread: сводка: персонажи: %w` | `summarize` | internal/deepread/run.go:817 |
| `deepread: сводка: staging: %w` | `summarize` | internal/deepread/run.go:820 |
| `deepread: сводка: полосы: %w` | `summarize` | internal/deepread/run.go:827 |
| `deepread: сводка: полосы: %w` | `summarize` | internal/deepread/run.go:834 |
| `deepread: сводка: полосы: %w` | `summarize` | internal/deepread/run.go:844 |
| `deepread: сводка разбора: %w` | `writeSummary` | internal/deepread/run.go:879 |
| `deepread: пороги salience: NaN` | `validateSalienceConfig` | internal/deepread/salience.go:66 |
| `deepread: senses_margin %g: нужно 0 ≤ senses_margi...` | `validateSalienceConfig` | internal/deepread/salience.go:69 |
| `deepread: senses_embed_weight %g: нужно senses_embed...` | `validateSalienceConfig` | internal/deepread/salience.go:72 |
| `deepread: пороги salience: confident %g, reject %g:...` | `validateSalienceConfig` | internal/deepread/salience.go:75 |
| `deepread: нет словарей категорий дл...` | `TagChunksWithSenses` | internal/deepread/salience.go:154 |
| `deepread: словарь ключа %q не загружен` | `TagChunksWithSenses` | internal/deepread/salience.go:160 |
| `deepread: detectors_time.json: %w` | `LoadTimeLexicon` | internal/deepread/scenes.go:62 |
| `deepread: detectors_time.json: нет единиц вре...` | `LoadTimeLexicon` | internal/deepread/scenes.go:76 |
| `deepread: сцены: book_id %d` | `BuildScenes` | internal/deepread/scenes.go:201 |
| `deepread: сцены: нет словаря времен�...` | `BuildScenes` | internal/deepread/scenes.go:204 |
| `deepread: сцены: нет словаря места %q` | `BuildScenes` | internal/deepread/scenes.go:208 |
| `deepread: сцены: чанк без id` | `BuildScenes` | internal/deepread/scenes.go:216 |
| `deepread: сцены: чанк %d повторяется` | `BuildScenes` | internal/deepread/scenes.go:219 |
| `deepread: запись сцен: нет книги` | `WriteScenes` | internal/deepread/scenes.go:658 |
| `deepread: сцены книги %d: %w` | `WriteScenes` | internal/deepread/scenes.go:676 |
| `deepread: места книги %d: %w` | `WriteScenes` | internal/deepread/scenes.go:680 |
| `deepread: алиасы места %q: %w` | `WriteScenes` | internal/deepread/scenes.go:687 |
| `deepread: место %q: %w` | `WriteScenes` | internal/deepread/scenes.go:693 |
| `deepread: место %q: %w` | `WriteScenes` | internal/deepread/scenes.go:697 |
| `deepread: сцена %d: место %q не найдено` | `WriteScenes` | internal/deepread/scenes.go:709 |
| `deepread: сцена %d: участники: %w` | `WriteScenes` | internal/deepread/scenes.go:716 |
| `deepread: сцена %d: теги: %w` | `WriteScenes` | internal/deepread/scenes.go:720 |
| `deepread: сцена %d: эмоции: %w` | `WriteScenes` | internal/deepread/scenes.go:728 |
| `deepread: сцена %d: %w` | `WriteScenes` | internal/deepread/scenes.go:735 |
| `deepread: сцена %d: %w` | `WriteScenes` | internal/deepread/scenes.go:739 |
| `deepread: вектор сцены %d: %w` | `WriteScenes` | internal/deepread/scenes.go:753 |
| `deepread: центроид сцены %d: dim %d, want %d` | `WriteScenes` | internal/deepread/scenes.go:761 |
| `deepread: вектор сцены %d: %w` | `WriteScenes` | internal/deepread/scenes.go:768 |
| `deepread: место без ключа или имени` | `validateScenes` | internal/deepread/scenes.go:780 |
| `deepread: место %q повторяется` | `validateScenes` | internal/deepread/scenes.go:783 |
| `deepread: место %q: диапазон чанков %d...` | `validateScenes` | internal/deepread/scenes.go:787 |
| `deepread: сцена %d: ord %d` | `validateScenes` | internal/deepread/scenes.go:793 |
| `deepread: сцена %d: диапазон чанков %d...` | `validateScenes` | internal/deepread/scenes.go:796 |
| `deepread: сцены %d и %d пересекаются п...` | `validateScenes` | internal/deepread/scenes.go:800 |
| `deepread: сцена %d: место %q не найдено` | `validateScenes` | internal/deepread/scenes.go:804 |
| `deepread: смыслы пака: %s: %w` | `LoadSenseCatalog` | internal/deepread/senses_dispute.go:109 |
| `deepread: смыслы пака: %s: версия схе�...` | `LoadSenseCatalog` | internal/deepread/senses_dispute.go:112 |
| `deepread: спорный смысл: chunk_id %d` | `BuildSenseDisputes` | internal/deepread/senses_dispute.go:171 |
| `deepread: пустой ответ слота на спо�...` | `parseSenseAnswers` | internal/deepread/senses_dispute.go:506 |
| `deepread: ответ слота не JSON-массив: %w` | `parseSenseAnswers` | internal/deepread/senses_dispute.go:512 |
| `deepread: ответ слота не JSON: %w` | `parseSenseAnswers` | internal/deepread/senses_dispute.go:517 |
| `deepread: ответов %d, вопросов %d` | `parseSenseAnswers` | internal/deepread/senses_dispute.go:522 |
| `deepread: вопрос %q: смысл %q вне канона` | `parseSenseAnswers` | internal/deepread/senses_dispute.go:530 |
| `deepread: вопрос %q: confidence %g вне 0..1` | `parseSenseAnswers` | internal/deepread/senses_dispute.go:533 |
| `deepread: вопрос %q: цитата %q не явля�...` | `parseSenseAnswers` | internal/deepread/senses_dispute.go:536 |
| `deepread: журнал спорных смыслов: %w` | `findSenseDisputes` | internal/deepread/senses_dispute.go:643 |
| `deepread: журнал спорных смыслов: %w` | `findSenseDisputes` | internal/deepread/senses_dispute.go:650 |
| `deepread: журнал спорных смыслов: %w` | `findSenseDisputes` | internal/deepread/senses_dispute.go:671 |
| `deepread: запись спорных смыслов: %w` | `writeSenseDisputes` | internal/deepread/senses_dispute.go:691 |
| `deepread: staging_cosine %g вне 0..1` | `validateStagingConfig` | internal/deepread/staging.go:69 |
| `deepread: якорь %q: owner_id %d вне реестр�...` | `WriteDictAnchors` | internal/deepread/staging.go:328 |
| `deepread: якорь %q: dim %d, want %d` | `WriteDictAnchors` | internal/deepread/staging.go:331 |
| `deepread: якорь %q: %w` | `WriteDictAnchors` | internal/deepread/staging.go:338 |
| `deepread: якорь %q: %w` | `WriteDictAnchors` | internal/deepread/staging.go:344 |
| `deepread: staging: book_id %d` | `WriteStagingCandidates` | internal/deepread/staging.go:367 |
| `deepread: staging: ключ %q вне реестра ка...` | `WriteStagingCandidates` | internal/deepread/staging.go:378 |
| `deepread: staging: пустая лемма для клю�...` | `WriteStagingCandidates` | internal/deepread/staging.go:381 |
| `deepread: staging: лемма %q: вес %d вне %d..%d` | `WriteStagingCandidates` | internal/deepread/staging.go:384 |
| `deepread: staging: лемма %q: нет основани...` | `WriteStagingCandidates` | internal/deepread/staging.go:388 |
| `deepread: staging: кандидат (%q, %q) повтор...` | `WriteStagingCandidates` | internal/deepread/staging.go:393 |
| `deepread: staging: лемма %q: %w` | `WriteStagingCandidates` | internal/deepread/staging.go:402 |
| `deepread: staging: лемма %q: %w` | `WriteStagingCandidates` | internal/deepread/staging.go:406 |
| `deepread: staging: лемма %q: %w` | `WriteStagingCandidates` | internal/deepread/staging.go:416 |
| `deepread: staging: book_id %d` | `StageDictionaries` | internal/deepread/staging.go:436 |
| `deepread: staging: нет словарей категор...` | `StageDictionaries` | internal/deepread/staging.go:446 |
| `deepread: тег чанка: chunk_id %d` | `WriteChunkTags` | internal/deepread/store.go:26 |
| `deepread: теги чанка %d: %w` | `WriteChunkTags` | internal/deepread/store.go:30 |
| `deepread: тег чанка %d: пустой ключ` | `WriteChunkTags` | internal/deepread/store.go:36 |
| `deepread: тег чанка %d: ключ %q повтор�...` | `WriteChunkTags` | internal/deepread/store.go:39 |
| `deepread: тег чанка %d: ключ %q: полоса...` | `WriteChunkTags` | internal/deepread/store.go:43 |
| `deepread: тег чанка %d, ключ %q: %w` | `WriteChunkTags` | internal/deepread/store.go:53 |
| `deepread: якоря тега: %w` | `marshalAnchors` | internal/deepread/store.go:78 |
| `deepread: стиль книги: канон styles.json �...` | `BuildBookStyle` | internal/deepread/style.go:95 |
| `deepread: стиль книги: нет лемм прог...` | `BuildBookStyle` | internal/deepread/style.go:98 |
| `deepread: стиль книги: в тексте нет �...` | `BuildBookStyle` | internal/deepread/style.go:102 |
| `deepread: styles.json: ярлык %q вне канона` | `styleLabelsFor` | internal/deepread/style.go:344 |
| `deepread: запись стиля: нет книги` | `WriteBookStyle` | internal/deepread/style.go:377 |
| `deepread: ярлыки стиля: %w` | `WriteBookStyle` | internal/deepread/style.go:393 |
| `deepread: драматичность стиля: %w` | `WriteBookStyle` | internal/deepread/style.go:399 |
| `deepread: стиль книги %d: %w` | `WriteBookStyle` | internal/deepread/style.go:414 |
| `deepread: признаки стиля: %w` | `styleFeaturesJSON` | internal/deepread/style.go:439 |
| `deepread: стиль книги: профиль не за...` | `validateBookStyle` | internal/deepread/style.go:459 |
| `deepread: стиль книги: признак %q вне...` | `validateBookStyle` | internal/deepread/style.go:463 |
| `deepread: стиль книги: признак %q = %g` | `validateBookStyle` | internal/deepread/style.go:466 |
| `deepread: стиль книги: признак %q = %g �...` | `validateBookStyle` | internal/deepread/style.go:469 |
| `deepread: стиль книги: ярлык %q вне к�...` | `validateBookStyle` | internal/deepread/style.go:480 |
| `deepread: стиль книги: ярлык %q повто...` | `validateBookStyle` | internal/deepread/style.go:483 |
| `deepread: стиль книги: корзина %q вне...` | `validateBookStyle` | internal/deepread/style.go:497 |
| `deepread: стиль книги: корзина %q = %d` | `validateBookStyle` | internal/deepread/style.go:500 |
| `deepread: стиль книги: частота част�...` | `validateBookStyle` | internal/deepread/style.go:506 |
| `deepread: стиль книги: драматичност...` | `validateBookStyle` | internal/deepread/style.go:513 |
| `deepread: стиль книги: чанк %d повтор...` | `validateBookStyle` | internal/deepread/style.go:516 |
| `deepread: стиль книги: драматичност...` | `validateBookStyle` | internal/deepread/style.go:520 |
| `слот недоступен` | `TestWindowFallbackChunkVector` | internal/deepread/window_test.go:451 |
| `embedserver: %w` | `checkHealth` | internal/embedserver/embedserver.go:125 |
| `embedserver: bad base url %q` | `checkHealth` | internal/embedserver/embedserver.go:129 |
| `embedserver: пулинг не тот: близкие ф�...` | `checkPooling` | internal/embedserver/embedserver.go:179 |
| `enginepath: рабочий каталог: %w` | `Root` | internal/enginepath/enginepath.go:29 |
| `enginepath: go.mod не найден от %s` | `RootFrom` | internal/enginepath/enginepath.go:47 |
| `geo: dayNormKm %v вне диапазона [%v, %v]` | `CheckDayNorm` | internal/geo/days.go:35 |
| `geo: разбор world_meta.%s: %w` | `ReadDayNorm` | internal/geo/days.go:84 |
| `geo: промпт содержит запретную п�...` | `CheckPrompt` | internal/geo/days.go:107 |
| `langpack: build: %w` | `translatePool` | internal/langpack/build.go:96 |
| `слот вернул %d строк на %d` | `translatePool` | internal/langpack/build.go:111 |
| `langpack: build: %w` | `translatePool` | internal/langpack/build.go:131 |
| `модель недоступна` | `TestBuildTranslateDegrade` | internal/langpack/langpack_test.go:282 |
| `модель недоступна` | `TestBuildBatchTranslateDegrade` | internal/langpack/langpack_test.go:358 |
| `langpack: pin: %s нет в manifest.json` | `Pin` | internal/langpack/pin.go:30 |
| `langpack: pin: %s: %w` | `Pin` | internal/langpack/pin.go:34 |
| `langpack: invalid version %q` | `validateVersion` | internal/langpack/versions.go:19 |
| `langpack: invalid version %q` | `validateVersion` | internal/langpack/versions.go:23 |
| `langpack: invalid version %q` | `validateVersion` | internal/langpack/versions.go:26 |
| `langpack: empty current pointer` | `currentVersion` | internal/langpack/versions.go:66 |
| `langpack: rollback: %w` | `Rollback` | internal/langpack/versions.go:98 |
| `langpack: rollback: no previous version` | `Rollback` | internal/langpack/versions.go:109 |
| `langpack: rollback: verify %s: %w` | `Rollback` | internal/langpack/versions.go:114 |
| `lemmarpc: bad request: %w` | `ReadRequest` | internal/lemmarpc/protocol.go:62 |
| `lemmarpc: bad response: %w` | `ReadResponse` | internal/lemmarpc/protocol.go:80 |
| `models: адрес эмбеддера: %w` | `newClient` | internal/models/embed.go:57 |
| `embedder status %d` | `(*Client).Embed` | internal/models/embed.go:97 |
| `embedder returned dim %d, want %d` | `(*Client).Embed` | internal/models/embed.go:108 |
| `models: загрузка: пустой url` | `DownloadFile` | internal/models/fetch.go:107 |
| `models: загрузка: пустой путь назн�...` | `DownloadFile` | internal/models/fetch.go:111 |
| `models: загрузка: url %q` | `DownloadFile` | internal/models/fetch.go:115 |
| `models: загрузка: каталог назначен...` | `DownloadFile` | internal/models/fetch.go:152 |
| `models: загрузка: каталог отрезков...` | `DownloadFile` | internal/models/fetch.go:156 |
| `models: отрезок %d/%d: %w` | `DownloadFile` | internal/models/fetch.go:186 |
| `models: загрузка: удаление отрезко...` | `DownloadFile` | internal/models/fetch.go:205 |
| `models: загрузка: запрос пробы: %w` | `probeDownload` | internal/models/fetch.go:232 |
| `models: загрузка: проба Range: %w` | `probeDownload` | internal/models/fetch.go:237 |
| `models: загрузка: Content-Range %q` | `probeDownload` | internal/models/fetch.go:246 |
| `models: загрузка: проба Range: статус %d` | `probeDownload` | internal/models/fetch.go:255 |
| `models: формат Content-Range %q` | `parseContentRange` | internal/models/fetch.go:262 |
| `models: формат Content-Range %q` | `parseContentRange` | internal/models/fetch.go:268 |
| `models: формат Content-Range %q` | `parseContentRange` | internal/models/fetch.go:272 |
| `models: формат Content-Range %q` | `parseContentRange` | internal/models/fetch.go:276 |
| `models: формат Content-Range %q` | `parseContentRange` | internal/models/fetch.go:282 |
| `models: частичный файл: %w` | `(*downloader).segment` | internal/models/fetch.go:333 |
| `models: размер отрезка: %w` | `(*downloader).syncFile` | internal/models/fetch.go:375 |
| `models: обрезка отрезка: %w` | `(*downloader).syncFile` | internal/models/fetch.go:383 |
| `models: позиция отрезка: %w` | `(*downloader).syncFile` | internal/models/fetch.go:386 |
| `models: запрос отрезка: %w` | `(*downloader).attempt` | internal/models/fetch.go:395 |
| `models: запрос отрезка: %w` | `(*downloader).attempt` | internal/models/fetch.go:409 |
| `models: отрезок: статус %d` | `(*downloader).attempt` | internal/models/fetch.go:418 |
| `models: отрезок: %w` | `(*downloader).attempt` | internal/models/fetch.go:427 |
| `models: отрезок: начало %d вместо %d` | `(*downloader).attempt` | internal/models/fetch.go:430 |
| `models: отрезок: размер файла %d вме...` | `(*downloader).attempt` | internal/models/fetch.go:433 |
| `models: чтение отрезка: %w` | `(*downloader).attempt` | internal/models/fetch.go:446 |
| `models: отрезок оборван: %d из %d байт` | `(*downloader).attempt` | internal/models/fetch.go:449 |
| `models: слияние: %w` | `mergeParts` | internal/models/fetch.go:525 |
| `models: слияние: %w` | `mergeParts` | internal/models/fetch.go:535 |
| `models: слияние: %w` | `mergeParts` | internal/models/fetch.go:541 |
| `models: слияние: %w` | `mergeParts` | internal/models/fetch.go:545 |
| `models: слияние: отрезок %d: %d из %d б�...` | `mergeParts` | internal/models/fetch.go:549 |
| `models: слияние: %w` | `mergeParts` | internal/models/fetch.go:555 |
| `models: слияние: %w` | `mergeParts` | internal/models/fetch.go:558 |
| `models: адрес провайдера %q` | `NewOpenAIClientTimeout` | internal/models/openai.go:50 |
| `models: адрес провайдера %q` | `ListOpenAIModels` | internal/models/openai.go:245 |
| `%w: status %d` | `ListOpenAIModels` | internal/models/openai.go:262 |
| `%w: list models: status %d` | `ListOpenAIModels` | internal/models/openai.go:264 |
| `%w: %w` | `ListOpenAIModels` | internal/models/openai.go:268 |
| `models: список моделей: %w` | `ListOpenAIModels` | internal/models/openai.go:272 |
| `models: адрес провайдера: %w` | `NewProviderClientTimeout` | internal/models/provider.go:146 |
| `%w: %w` | `classifyDoErr` | internal/models/provider.go:378 |
| `conn refused` | `TestProviderContract` | internal/models/provider_test.go:87 |
| `models: адрес слота прозы: %w` | `NewWeaverTimeout` | internal/models/weaver.go:48 |
| `models: слот прозы status %d` | `(*Weaver).StreamParams` | internal/models/weaver.go:121 |
| `namepool: нет хэндла литературной б...` | `Fill` | internal/namepool/pool.go:46 |
| `paganel: хэндл мира не задан` | `BuildAtlasView` | internal/paganel/atlas_view.go:78 |
| `paganel: читать places: %w` | `readAtlasPlaces` | internal/paganel/atlas_view.go:126 |
| `paganel: разбор места: %w` | `readAtlasPlaces` | internal/paganel/atlas_view.go:134 |
| `paganel: читать places: %w` | `readAtlasPlaces` | internal/paganel/atlas_view.go:145 |
| `paganel: читать paths: %w` | `readAtlasPaths` | internal/paganel/atlas_view.go:162 |
| `paganel: разбор пути: %w` | `readAtlasPaths` | internal/paganel/atlas_view.go:171 |
| `paganel: читать paths: %w` | `readAtlasPaths` | internal/paganel/atlas_view.go:187 |
| `paganel: читать rings: %w` | `readAtlasRings` | internal/paganel/atlas_view.go:196 |
| `paganel: разбор кольца: %w` | `readAtlasRings` | internal/paganel/atlas_view.go:204 |
| `paganel: читать rings: %w` | `readAtlasRings` | internal/paganel/atlas_view.go:209 |
| `paganel: world_meta handle не задан` | `ReadTravelMode` | internal/paganel/calibrate.go:44 |
| `paganel: world_meta.%s отсутствует` | `ReadTravelMode` | internal/paganel/calibrate.go:49 |
| `paganel: читать world_meta.%s: %w` | `ReadTravelMode` | internal/paganel/calibrate.go:52 |
| `paganel: разбор world_meta.%s: %w` | `ReadTravelMode` | internal/paganel/calibrate.go:56 |
| `paganel: режим походов %q вне списка...` | `ReadTravelMode` | internal/paganel/calibrate.go:60 |
| `paganel: фраза %q не называет время �...` | `FictionDistance` | internal/paganel/calibrate.go:89 |
| `paganel: пустая фраза о пути` | `parseNamedTravel` | internal/paganel/calibrate.go:125 |
| `paganel: фраза %q не разобрана как в�...` | `parseNamedTravel` | internal/paganel/calibrate.go:141 |
| `paganel: хэндл ядра не задан` | `RecordCorridor` | internal/paganel/corridor.go:87 |
| `paganel: опорные точки коридора: %w` | `RecordCorridor` | internal/paganel/corridor.go:95 |
| `paganel: остановки коридора: %w` | `RecordCorridor` | internal/paganel/corridor.go:99 |
| `paganel: записать коридор: %w` | `RecordCorridor` | internal/paganel/corridor.go:113 |
| `paganel: id коридора: %w` | `RecordCorridor` | internal/paganel/corridor.go:117 |
| `paganel: остановка коридора %q: %w` | `RecordCorridor` | internal/paganel/corridor.go:137 |
| `paganel: хэндл ядра не задан` | `RecordMoveCorridor` | internal/paganel/corridor.go:159 |
| `paganel: коридор движения без концов` | `RecordMoveCorridor` | internal/paganel/corridor.go:162 |
| `paganel: коридор движения без пере�...` | `RecordMoveCorridor` | internal/paganel/corridor.go:165 |
| `paganel: место %d: %w` | `placeNameByID` | internal/paganel/corridor.go:201 |
| `paganel: читать rings: %w` | `latestRingID` | internal/paganel/corridor.go:210 |
| `paganel: коридор без концов маршрута` | `validateCorridorPlan` | internal/paganel/corridor.go:219 |
| `paganel: коридор без опорных точек` | `validateCorridorPlan` | internal/paganel/corridor.go:222 |
| `paganel: опорная точка %q: день %v вне...` | `validateCorridorPlan` | internal/paganel/corridor.go:226 |
| `paganel: остановка %q: день %v вне доп...` | `validateCorridorPlan` | internal/paganel/corridor.go:231 |
| `paganel: заявленный срок %v вне допу...` | `validateCorridorPlan` | internal/paganel/corridor.go:235 |
| `paganel: сумма дней маршрута %.2f бол...` | `validateCorridorPlan` | internal/paganel/corridor.go:238 |
| `paganel: %w` | `NewDaysCalc` | internal/paganel/days.go:23 |
| `paganel: протокол %q не поддерживае�...` | `newScoutSlot` | internal/paganel/deep_scout.go:362 |
| `разведка вернула статус %d` | `(*liveSlot).Stream` | internal/paganel/deep_scout_test.go:45 |
| `paganel: хэндл ковки не задан` | `(*ForgeRing).Forge` | internal/paganel/forge_ring.go:152 |
| `paganel: слот ковки кольца не подкл...` | `(*ForgeRing).Forge` | internal/paganel/forge_ring.go:155 |
| `paganel: выход ковки кольца не JSON: %w` | `(*ForgeRing).Forge` | internal/paganel/forge_ring.go:178 |
| `paganel: место без имени в выходе к�...` | `validateForgeOutput` | internal/paganel/forge_ring.go:195 |
| `paganel: место %q: distance_days = %v вне доп�...` | `validateForgeOutput` | internal/paganel/forge_ring.go:201 |
| `paganel: путь без концов в выходе к�...` | `validateForgeOutput` | internal/paganel/forge_ring.go:206 |
| `paganel: записать место %q: %w` | `writeDrafts` | internal/paganel/forge_ring.go:236 |
| `paganel: место %q: %w` | `writeDrafts` | internal/paganel/forge_ring.go:240 |
| `paganel: место %q не найдено после к�...` | `writeDrafts` | internal/paganel/forge_ring.go:248 |
| `paganel: id места %q: %w` | `writeDrafts` | internal/paganel/forge_ring.go:258 |
| `paganel: записать путь %q→%q: %w` | `writeDrafts` | internal/paganel/forge_ring.go:274 |
| `paganel: хэндл ковки не задан` | `(*ForgeRing).Promote` | internal/paganel/forge_ring.go:288 |
| `paganel: черновики мест: %w` | `(*ForgeRing).Promote` | internal/paganel/forge_ring.go:307 |
| `paganel: строка черновика места: %w` | `(*ForgeRing).Promote` | internal/paganel/forge_ring.go:321 |
| `paganel: черновики мест: %w` | `(*ForgeRing).Promote` | internal/paganel/forge_ring.go:328 |
| `paganel: продвинуть место %d: %w` | `(*ForgeRing).Promote` | internal/paganel/forge_ring.go:341 |
| `paganel: продвинуть пути: %w` | `(*ForgeRing).Promote` | internal/paganel/forge_ring.go:353 |
| `paganel: читать место %q: %w` | `placeIDByName` | internal/paganel/forge_ring.go:379 |
| `paganel: направление %q вне списка (�...` | `parseBearing` | internal/paganel/forge_ring.go:428 |
| `paganel: тип пути %q вне списка trakt|riv...` | `ValidPathType` | internal/paganel/geomodel.go:39 |
| `paganel: открыть базу мира %s: %w` | `loadGeomodelFromPath` | internal/paganel/geomodel.go:109 |
| `paganel: читать places: %w` | `readPlaces` | internal/paganel/geomodel.go:127 |
| `paganel: разбор места: %w` | `readPlaces` | internal/paganel/geomodel.go:137 |
| `paganel: читать places: %w` | `readPlaces` | internal/paganel/geomodel.go:144 |
| `paganel: читать paths: %w` | `readPaths` | internal/paganel/geomodel.go:153 |
| `paganel: разбор пути: %w` | `readPaths` | internal/paganel/geomodel.go:162 |
| `paganel: путь %d: %w` | `readPaths` | internal/paganel/geomodel.go:165 |
| `paganel: читать paths: %w` | `readPaths` | internal/paganel/geomodel.go:173 |
| `paganel: хэндл ядра не задан` | `MarkPlaceKnown` | internal/paganel/player_map.go:34 |
| `paganel: place_id не задан` | `MarkPlaceKnown` | internal/paganel/player_map.go:37 |
| `paganel: записать player_map: %w` | `MarkPlaceKnown` | internal/paganel/player_map.go:49 |
| `paganel: хэндл ядра не задан` | `MarkTurnPlacesKnown` | internal/paganel/player_map.go:77 |
| `paganel: читать player_map: %w` | `ReadPlayerMap` | internal/paganel/player_map.go:109 |
| `paganel: разбор player_map: %w` | `ReadPlayerMap` | internal/paganel/player_map.go:118 |
| `paganel: читать player_map: %w` | `ReadPlayerMap` | internal/paganel/player_map.go:124 |
| `paganel: читать character_state: %w` | `ReadHeroPosition` | internal/paganel/position.go:44 |
| `paganel: хэндл мира не задан` | `writeHeroPosition` | internal/paganel/position.go:74 |
| `paganel: записать character_state: %w` | `writeHeroPosition` | internal/paganel/position.go:82 |
| `paganel: хэндл мира не задан` | `readPlaceCoords` | internal/paganel/position.go:96 |
| `paganel: место %d не найдено в places` | `readPlaceCoords` | internal/paganel/position.go:103 |
| `paganel: читать places: %w` | `readPlaceCoords` | internal/paganel/position.go:105 |
| `paganel: читать places: %w` | `readKnownPlaceCoords` | internal/paganel/position.go:145 |
| `paganel: разбор places: %w` | `readKnownPlaceCoords` | internal/paganel/position.go:152 |
| `paganel: хэндл мира не задан` | `NewPrefilter` | internal/paganel/prefilter.go:23 |
| `paganel: читать places: %w` | `(*Prefilter).loadPlaces` | internal/paganel/prefilter.go:39 |
| `paganel: разбор места: %w` | `(*Prefilter).loadPlaces` | internal/paganel/prefilter.go:45 |
| `paganel: читать player_map: %w` | `(*Prefilter).loadPlayerMap` | internal/paganel/prefilter.go:56 |
| `paganel: разбор player_map: %w` | `(*Prefilter).loadPlayerMap` | internal/paganel/prefilter.go:62 |
| `paganel: хэндл мира не задан` | `CollectRingJournal` | internal/paganel/ring_journal.go:46 |
| `paganel: журнал колец: %w` | `CollectRingJournal` | internal/paganel/ring_journal.go:52 |
| `paganel: строка журнала колец: %w` | `CollectRingJournal` | internal/paganel/ring_journal.go:61 |
| `paganel: журнал колец: %w` | `CollectRingJournal` | internal/paganel/ring_journal.go:75 |
| `paganel: статистика мест: %w` | `readForgeStats` | internal/paganel/ring_journal.go:96 |
| `paganel: статистика путей: %w` | `readForgeStats` | internal/paganel/ring_journal.go:104 |
| `paganel: хэндл мира не задан` | `EnqueueRing` | internal/paganel/rings.go:54 |
| `paganel: поставить кольцо: %w` | `EnqueueRing` | internal/paganel/rings.go:61 |
| `paganel: id кольца: %w` | `EnqueueRing` | internal/paganel/rings.go:65 |
| `paganel: хэндл мира не задан` | `StartRing` | internal/paganel/rings.go:74 |
| `paganel: запустить кольцо: %w` | `StartRing` | internal/paganel/rings.go:81 |
| `paganel: кольцо %d не в очереди (queued)` | `StartRing` | internal/paganel/rings.go:84 |
| `paganel: хэндл мира не задан` | `FinishRing` | internal/paganel/rings.go:93 |
| `paganel: завершить кольцо: %w` | `FinishRing` | internal/paganel/rings.go:100 |
| `paganel: кольцо %d не в работе (running)` | `FinishRing` | internal/paganel/rings.go:103 |
| `paganel: хэндл мира не задан` | `RequeueRing` | internal/paganel/rings.go:113 |
| `paganel: вернуть кольцо в очередь: %w` | `RequeueRing` | internal/paganel/rings.go:119 |
| `paganel: кольцо %d не в работе (running)` | `RequeueRing` | internal/paganel/rings.go:122 |
| `paganel: хэндл мира не задан` | `UpdateRingCounters` | internal/paganel/rings.go:132 |
| `paganel: счётчики кольца: %w` | `UpdateRingCounters` | internal/paganel/rings.go:137 |
| `paganel: хэндл мира не задан` | `ReadRing` | internal/paganel/rings.go:145 |
| `paganel: кольцо %d не найдено` | `ReadRing` | internal/paganel/rings.go:153 |
| `paganel: читать кольцо: %w` | `ReadRing` | internal/paganel/rings.go:155 |
| `paganel: текущее кольцо: %w` | `CurrentRing` | internal/paganel/rings.go:173 |
| `paganel: очередь колец: %w` | `HasPendingRing` | internal/paganel/rings.go:188 |
| `paganel: следующее кольцо: %w` | `NextQueuedRing` | internal/paganel/rings.go:207 |
| `paganel: режим походов %q вне списка...` | `ScoutTask` | internal/paganel/scout_route.go:26 |
| `paganel: build_budget %q не число` | `parsePaganelSection` | internal/paganel/settings.go:83 |
| `paganel: build_budget %d вне допустимого` | `parsePaganelSection` | internal/paganel/settings.go:86 |
| `portgate: запись ports.whitelist %q: %w` | `validateWhitelist` | internal/portgate/portgate.go:150 |
| `portgate: запись ports.whitelist %q не loopback` | `validateWhitelist` | internal/portgate/portgate.go:153 |
| `portgate: bad local_address` | `parseLocalAddr` | internal/portgate/portgate_linux.go:150 |
| `portgate: bad ip length` | `parseLocalAddr` | internal/portgate/portgate_linux.go:172 |
| `portgate: bad ip hex length` | `decodeHexIP` | internal/portgate/portgate_linux.go:183 |
| `нет /proc/net/tcp` | `TestCollectErrorLogged` | internal/portgate/portgate_test.go:204 |
| `prompts: %s: %w` | `LoadTable` | internal/prompts/prompts.go:45 |
| `prompts: %s: %w` | `LoadTable` | internal/prompts/prompts.go:49 |
| `providerroute: чтение %s: %w` | `readSettingsKeys` | internal/providerroute/route.go:196 |
| `providerroute: %s:%d: строка без знака =` | `readSettingsKeys` | internal/providerroute/route.go:205 |
| `providerroute: провайдер %q не найден в...` | `slotClientFactory` | internal/providerroute/router.go:154 |
| `providerroute: провайдер %q не отдаёт м...` | `slotClientFactory` | internal/providerroute/router.go:165 |
| `нет подставного клиента %q` | `testRouter` | internal/providerroute/router_test.go:101 |
| `%w: status 429` | `TestStatusAndRetryAfterFromField` | internal/providerroute/router_test.go:584 |
| `%w: задача %s` | `(*RoutedProseSlot).StreamParams` | internal/providerroute/slot.go:46 |
| `%w: задача %s: %w` | `(*RoutedProseSlot).StreamParams` | internal/providerroute/slot.go:81 |
| `sediment: лишние данные после JSON-ве�...` | `parseVerdict` | internal/sediment/autocritic.go:196 |
| `sediment: неизвестный вердикт %q` | `parseVerdict` | internal/sediment/autocritic.go:202 |
| `заготовок больше нет` | `(*fakeAutocriticSlot).Generate` | internal/sediment/autocritic_test.go:32 |
| `sediment: идемпотентность: %w` | `(*Pipeline).Run` | internal/sediment/pipeline.go:69 |
| `%w: status=%q` | `(*Pipeline).Run` | internal/sediment/pipeline.go:85 |
| `sediment: очистка: %w` | `(*Pipeline).Run` | internal/sediment/pipeline.go:90 |
| `sediment: дедуп: %w` | `(*Pipeline).Run` | internal/sediment/pipeline.go:98 |
| `sediment: дедуп: %w` | `(*Pipeline).Run` | internal/sediment/pipeline.go:102 |
| `sediment: вектор: %w` | `(*Pipeline).Run` | internal/sediment/pipeline.go:113 |
| `sediment: эмбеддер не задан` | `Vectorize` | internal/sediment/vector.go:17 |
| `sediment: эмбеддинг очищенной запи�...` | `Vectorize` | internal/sediment/vector.go:21 |
| `sediment: размерность вектора %d, want %d` | `Vectorize` | internal/sediment/vector.go:24 |
| `sediment: размерность вектора %d, want %d` | `VectorBlob` | internal/sediment/vector.go:32 |
| `sediment: длина BLOB %d не кратна 4` | `VectorFromBlob` | internal/sediment/vector.go:44 |
| `%w: %s` | `Write` | internal/sediment/write.go:46 |
| `sediment: сериализация slots: %w` | `Write` | internal/sediment/write.go:63 |
| `senses: %s: %w` | `Load` | internal/senses/senses.go:118 |
| `senses: %s: версия схемы %d, ожидалась 1` | `Load` | internal/senses/senses.go:121 |
| `senses: %s: словарь смыслов пуст` | `Load` | internal/senses/senses.go:124 |
| `senses: %s: смысл %d: пустая лемма` | `Load` | internal/senses/senses.go:136 |
| `senses: %s: %s/%s: пустая часть речи` | `Load` | internal/senses/senses.go:139 |
| `senses: %s: %s: пустое имя смысла` | `Load` | internal/senses/senses.go:142 |
| `senses: %s: %s/%s: категория %q вне канона` | `Load` | internal/senses/senses.go:145 |
| `senses: %s: %s/%s: триггеров %d, нужно не...` | `Load` | internal/senses/senses.go:149 |
| `senses: %s: %s/%s: триггер без леммы` | `Load` | internal/senses/senses.go:157 |
| `senses: %s: %s/%s: триггер %q: вес %g вне %g...` | `Load` | internal/senses/senses.go:160 |
| `senses: %s: %s/%s: триггер %q повторяется` | `Load` | internal/senses/senses.go:164 |
| `senses: %s: смысл %s/%s/%s повторяется` | `Load` | internal/senses/senses.go:173 |
| `senses: контексты смыслов без слов...` | `LoadContexts` | internal/senses/vectors.go:57 |
| `senses: %s: %w` | `LoadContexts` | internal/senses/vectors.go:66 |
| `senses: %s: версия схемы %d, ожидалась 1` | `LoadContexts` | internal/senses/vectors.go:69 |
| `senses: %s: контексты смыслов пусты` | `LoadContexts` | internal/senses/vectors.go:72 |
| `senses: %s: контексты %d: пустые лемм�...` | `LoadContexts` | internal/senses/vectors.go:81 |
| `senses: %s: %s/%s/%s: смысла нет в словаре` | `LoadContexts` | internal/senses/vectors.go:84 |
| `senses: %s: контексты смысла %s/%s/%s по...` | `LoadContexts` | internal/senses/vectors.go:88 |
| `senses: %s: %s/%s/%s: контекстов %d, нужно...` | `LoadContexts` | internal/senses/vectors.go:92 |
| `senses: %s: %s/%s/%s: пустой контекст` | `LoadContexts` | internal/senses/vectors.go:100 |
| `senses: %s: %s/%s/%s: контекст %q повторя�...` | `LoadContexts` | internal/senses/vectors.go:103 |
| `senses: %s: %s/%s/%s: имя собственное в к...` | `LoadContexts` | internal/senses/vectors.go:107 |
| `senses: %s: у смысла %s/%s нет контекст...` | `LoadContexts` | internal/senses/vectors.go:119 |
| `эмбеддер недоступен` | `(*failEmbed).Embed` | internal/senses/vectors_test.go:71 |
| `structural: family_primary не указан` | `(Composition).Validate` | internal/structural/composition.go:71 |
| `structural: pattern_secondary %q совпадает с fa...` | `(Composition).Validate` | internal/structural/composition.go:74 |
| `structural: техника %q вне списка` | `(Composition).Validate` | internal/structural/composition.go:77 |
| `structural: моральная позиция %q вне �...` | `(Composition).Validate` | internal/structural/composition.go:80 |
| `structural: нет хэндла мира` | `BumpUsage` | internal/structural/drift.go:46 |
| `structural: область счётчика %q вне ('c...` | `BumpUsage` | internal/structural/drift.go:49 |
| `structural: семейство счётчика не за...` | `BumpUsage` | internal/structural/drift.go:52 |
| `structural: нет хэндла мира` | `Usage` | internal/structural/drift.go:65 |
| `structural: область счётчика %q вне ('c...` | `Usage` | internal/structural/drift.go:68 |
| `structural: нет хэндла мира` | `ResetScope` | internal/structural/drift.go:95 |
| `structural: область счётчика %q вне ('c...` | `ResetScope` | internal/structural/drift.go:98 |
| `structural: read %s: %w` | `LoadFamilies` | internal/structural/family.go:37 |
| `structural: %s: %w` | `LoadFamilies` | internal/structural/family.go:41 |
| `structural: семей %d, want 14` | `LoadFamilies` | internal/structural/family.go:44 |
| `structural: запись %d: пустое имя` | `LoadFamilies` | internal/structural/family.go:49 |
| `structural: запись %d: имя %q не соотве�...` | `LoadFamilies` | internal/structural/family.go:52 |
| `structural: запись %d: резерв %q не явл�...` | `LoadFamilies` | internal/structural/family.go:55 |
| `structural: запись %d: дубль имени %q` | `LoadFamilies` | internal/structural/family.go:58 |
| `structural: семейство %q без ключевых...` | `LoadFamilies` | internal/structural/family.go:62 |
| `structural: w_family %.3f превышает порог %...` | `parseCompositionSection` | internal/structural/score.go:111 |
| `supervisor: health %s: status %d` | `CheckHealth` | internal/supervisor/health.go:35 |
| `supervisor: lock %s: %w` | `Acquire` | internal/supervisor/lock.go:41 |
| `flock: input/output error` | `TestLockErrorNotBusy` | internal/supervisor/lock_test.go:121 |
| `supervisor: port %d is already in use: %w` | `CheckPortFree` | internal/supervisor/port.go:18 |
| `supervisor: child %q not found` | `(*Supervisor).SwitchModel` | internal/supervisor/status.go:51 |
| `supervisor: switch model %q: %w (rolled back)` | `(*Supervisor).SwitchModel` | internal/supervisor/status.go:80 |
| `supervisor: child %q not found` | `(*Supervisor).StopChild` | internal/supervisor/status.go:104 |
| `supervisor: child %q: bad port %q` | `setField` | internal/supervisor/supervisor.go:299 |
| `supervisor: child %q: bad ready_timeout %q` | `setField` | internal/supervisor/supervisor.go:309 |
| `supervisor: child %q: bad poll_interval %q` | `setField` | internal/supervisor/supervisor.go:315 |
| `boom` | `TestRestart` | internal/supervisor/supervisor_test.go:203 |
| `not ready` | `TestNoShortReadyBudget` | internal/supervisor/supervisor_test.go:273 |
| `not ready` | `TestSwitchModelRollback` | internal/supervisor/supervisor_test.go:467 |
| `swarm: task %s: %w` | `LaunchContext` | internal/swarm/launch.go:82 |
| `swarm: task %s: read handshake: %w` | `LaunchContext` | internal/swarm/launch.go:94 |
| `swarm: task %s: %w` | `LaunchContext` | internal/swarm/launch.go:122 |
| `swarm: task %s: read result: %w` | `LaunchContext` | internal/swarm/launch.go:124 |
| `swarm: task %s: %w` | `LaunchContext` | internal/swarm/launch.go:132 |
| `COUNT(vectors): %w` | `assertVectorsEmpty` | internal/turn/cut_test.go:131 |
| `vectors непуста: %d строк, ожидалось 0` | `assertVectorsEmpty` | internal/turn/cut_test.go:134 |
| `turn: открыть базу языка для пула ...` | `PickPoolName` | internal/turn/namepool.go:31 |
| `turn: читать пул имён: %w` | `PickPoolName` | internal/turn/namepool.go:37 |
| `turn: разбор имени пула: %w` | `PickPoolName` | internal/turn/namepool.go:46 |
| `провайдер недоступен` | `TestNewsSceneDegradation` | internal/turn/news_scene_test.go:130 |
| `очередь колец недоступна` | `TestRingQueueHook` | internal/turn/ring_trigger_test.go:54 |
| `провайдер недоступен` | `TestSilenceThreshold` | internal/turn/safety_test.go:99 |
| `turn: неизвестный протокол прова�...` | `ProviderSlotTimeout` | internal/turn/slots.go:254 |
| `turn: нет хэндла мира` | `ChooseFinale` | internal/turn/stages.go:1227 |
| `turn: открытый финал не ждёт выбора` | `ChooseFinale` | internal/turn/stages.go:1234 |
| `turn: неизвестный путь открытого ...` | `ChooseFinale` | internal/turn/stages.go:1258 |
| `turn: инъекция отказа на таблице t...` | `commitTurn` | internal/turn/stopcrane.go:55 |
| `turn: инъекция отказа на таблице s...` | `commitTurn` | internal/turn/stopcrane.go:63 |
| `turn: инъекция отказа на таблице e...` | `commitTurn` | internal/turn/stopcrane.go:70 |
| `turn: инъекция отказа на таблице v...` | `commitTurn` | internal/turn/stopcrane.go:77 |
| `turn: инъекция отказа на таблице t...` | `commitTurn` | internal/turn/stopcrane.go:84 |
| `turn: инъекция отказа на таблице c...` | `commitTurn` | internal/turn/stopcrane.go:91 |
| `turn: вектор хода dim=%d, want %d` | `insertVector` | internal/turn/stopcrane.go:211 |
| `отказ` | `TestWeaverCallJournal` | internal/turn/stream_test.go:411 |
| `turn: карточка лица %d: %w` | `(*Troupe).Spawn` | internal/turn/troupe.go:350 |
| `turn: карточка лица %d: %w` | `(*Troupe).Spawn` | internal/turn/troupe.go:354 |
| `webapi: пачка пуста (нет кодов псих...` | `(*Service).promoteFanficCast` | internal/webapi/handlers_atlas.go:371 |
| `restart boom` | `TestChannelPutRestartErrorWarning` | internal/webapi/handlers_channel_test.go:198 |
| `bad coeffs value: %s must be in [0,1]` | `collectCoeffUpdates` | internal/webapi/handlers_coeffs.go:193 |
| `bad coeffs value: time.night_threshold_min must be >= 1` | `collectCoeffUpdates` | internal/webapi/handlers_coeffs.go:239 |
| `world_meta.source_book_id: %w` | `(*Service).readSourceBookID` | internal/webapi/handlers_forge.go:138 |
| `книга-источник не привязана к п...` | `(*Service).forgeSourceBook` | internal/webapi/handlers_forge.go:171 |
| `файл книги: %w` | `(*Service).forgeSourceBook` | internal/webapi/handlers_forge.go:180 |
| `книга полки %q не найдена` | `(*Service).shelfBookByID` | internal/webapi/handlers_forge.go:215 |
| `нет модели` | `TestAtlasForgeNoModel` | internal/webapi/handlers_forge_test.go:217 |
| `webapi: config.yaml без секции llm` | `(*Service).writeLlamaServerPath` | internal/webapi/handlers_llama_install.go:213 |
| `llama-server not found after install` | `(*Service).handleLlamaInstall` | internal/webapi/handlers_llama_install.go:525 |
| `install script timed out` | `(*Service).runLlamaInstallScript` | internal/webapi/handlers_llama_install.go:575 |
| `%w: %s` | `(*Service).runLlamaInstallScript` | internal/webapi/handlers_llama_install.go:578 |
| `executable path failed` | `(*Service).forgeQueuedBooks` | internal/webapi/handlers_mcp.go:685 |
| `source manifest read failed` | `(*Service).forgeQueuedBooks` | internal/webapi/handlers_mcp.go:690 |
| `source manifest write failed` | `(*Service).forgeQueuedBooks` | internal/webapi/handlers_mcp.go:705 |
| `source manifest write failed` | `(*Service).forgeQueuedBooks` | internal/webapi/handlers_mcp.go:736 |
| `спека ковки без заказа` | `TestSourceReprocess` | internal/webapi/handlers_mcp_test.go:1010 |
| `%w: status %d` | `fetchGeminiModels` | internal/webapi/handlers_provider_models.go:114 |
| `gemini list models: status %d` | `fetchGeminiModels` | internal/webapi/handlers_provider_models.go:116 |
| `%w: status 402` | `TestProviderModelsList` | internal/webapi/handlers_provider_models_test.go:149 |
| `duplicate provider %q` | `validateRoute` | internal/webapi/handlers_settings.go:503 |
| `unknown provider %q` | `validateRoute` | internal/webapi/handlers_settings.go:509 |
| `local must be last` | `validateRoute` | internal/webapi/handlers_settings.go:514 |
| `webapi: config key %s not found` | `updateConfigScalars` | internal/webapi/handlers_settings.go:2329 |
| `webapi: имя модели: %w` | `modelSourceName` | internal/webapi/model_files.go:80 |
| `webapi: имя модели: пустое имя в url %q` | `modelSourceName` | internal/webapi/model_files.go:84 |
| `%w: %q (allowed: 127.0.0.1, localhost)` | `Listen` | internal/webapi/server.go:57 |
| `webapi: server is not listening` | `(*Server).Serve` | internal/webapi/server.go:123 |
| `webapi: response writer does not support hijacking` | `(*statusWriter).Hijack` | internal/webapi/server.go:191 |
| `webapi: bad web.port %q` | `parseWeb` | internal/webapi/server.go:230 |
| `ковка: реестр семей: %w` | `(*Service).applyDefaults` | internal/webapi/service.go:399 |
| `webapi: loopback %s %s: status %d` | `(*TelegramBot).loopbackJSON` | internal/webapi/telegram_commands.go:139 |
| `webapi: forward chat: status %d` | `(*TelegramBot).ForwardChat` | internal/webapi/tunnel.go:408 |
| `webapi: telegram getUpdates: ok=false: %s` | `(*TelegramBot).GetUpdates` | internal/webapi/tunnel.go:477 |
| `webapi: telegram answerCallbackQuery: status %d` | `(*TelegramBot).answerCallback` | internal/webapi/tunnel.go:603 |
| `webapi: telegram sendMessage: status %d` | `(*TelegramBot).sendTelegramMessage` | internal/webapi/tunnel.go:830 |
| `webapi: chat state: status %d` | `(*TelegramBot).turnReply` | internal/webapi/tunnel.go:857 |
| `webapi: неизвестный настраиваемый...` | `writeWorldTunables` | internal/webapi/world_readonly.go:164 |
| `webapi: websocket frame too large` | `readWSFrame` | internal/webapi/wsframe.go:109 |
| `webapi: unmasked client frame` | `readWSFrame` | internal/webapi/wsframe.go:112 |
| `workshop: нет литературной базы для...` | `bankTagsForChunk` | internal/workshop/bank_tags.go:21 |
| `workshop: теги сцены: %w` | `addSceneTags` | internal/workshop/bank_tags.go:85 |
| `workshop: нет литературной базы для...` | `SyncBankTags` | internal/workshop/bank_tags.go:102 |
| `workshop: разбор world_meta.%s: %w` | `ReadForgePlan` | internal/workshop/birth_orders.go:65 |
| `workshop: нет заказа рождения` | `ExecuteBirthOrders` | internal/workshop/birth_orders.go:197 |
| `workshop: заказ рождения без хэндло...` | `ExecuteBirthOrders` | internal/workshop/birth_orders.go:200 |
| `workshop: вид %s не заказ рождения` | `ExecuteBirthOrders` | internal/workshop/birth_orders.go:204 |
| `workshop: у заказа %s нет промпта рож...` | `birthOrderPrompt` | internal/workshop/birth_orders.go:274 |
| `birth: JSON анализа не отвечает конт...` | `TestExecuteBirthOrdersStoreAnalysisFailure` | internal/workshop/birth_orders_test.go:278 |
| `slot down` | `TestExecuteBirthOrdersSlotFailure` | internal/workshop/birth_orders_test.go:333 |
| `workshop: нет хэндла литературной б...` | `InsertBook` | internal/workshop/book.go:36 |
| `workshop: книга без имени, языка или...` | `InsertBook` | internal/workshop/book.go:39 |
| `workshop: нет хэндла мира для чтени�...` | `WorldRating` | internal/workshop/censor_profile.go:40 |
| `workshop: разбор world_meta.%s: %w` | `WorldRating` | internal/workshop/censor_profile.go:52 |
| `workshop: arcs.json: %w` | `LoadArcs` | internal/workshop/complement.go:33 |
| `workshop: слот ковки карточки не по�...` | `RunForgeCard` | internal/workshop/complement.go:271 |
| `workshop: карточка не JSON: %w` | `WriteComplementCard` | internal/workshop/complement.go:318 |
| `workshop: карточка без психотипа ил...` | `WriteComplementCard` | internal/workshop/complement.go:321 |
| `workshop: карточка не JSON: %w` | `WriteComplementCardIfAbsent` | internal/workshop/complement.go:334 |
| `workshop: карточка characters не JSON: %w` | `WriteComplementCardIfAbsent` | internal/workshop/complement.go:349 |
| `workshop: карточка не JSON: %w` | `validateCard` | internal/workshop/complement.go:409 |
| `workshop: карточка без архетипа` | `validateCard` | internal/workshop/complement.go:412 |
| `workshop: карточка без слоёв` | `validateCard` | internal/workshop/complement.go:416 |
| `workshop: здоровье вне 0–100: %d` | `validateCard` | internal/workshop/complement.go:419 |
| `workshop: навыков %d, want 9` | `validateCard` | internal/workshop/complement.go:422 |
| `workshop: параметры памяти не запол...` | `validateCard` | internal/workshop/complement.go:425 |
| `workshop: статов %d, want 6` | `validateCard` | internal/workshop/complement.go:428 |
| `workshop: пороков %d, want 8` | `validateCard` | internal/workshop/complement.go:431 |
| `workshop: гуморов %d, want 4` | `validateCard` | internal/workshop/complement.go:434 |
| `workshop: скрытый слой без психотипа` | `validateCard` | internal/workshop/complement.go:437 |
| `workshop: скрытый слой без мотивов` | `validateCard` | internal/workshop/complement.go:440 |
| `workshop: ковка без origin` | `ForgeComposition` | internal/workshop/compose.go:141 |
| `workshop: семья %q вне реестра` | `validateComposition` | internal/workshop/compose.go:162 |
| `workshop: pattern_secondary %q совпадает с fami...` | `validateComposition` | internal/workshop/compose.go:166 |
| `workshop: pattern_secondary %q вне реестра` | `validateComposition` | internal/workshop/compose.go:169 |
| `workshop: техника %q вне списка` | `validateComposition` | internal/workshop/compose.go:173 |
| `workshop: моральная позиция %q вне с�...` | `validateComposition` | internal/workshop/compose.go:176 |
| `%w: %d предложений, нужно %d–%d` | `ValidateDigest` | internal/workshop/digest_validate.go:53 |
| `workshop: нет хэндла мира для редак�...` | `EditChapter` | internal/workshop/editor.go:67 |
| `workshop: слот Редактора не подключ...` | `EditChapter` | internal/workshop/editor.go:70 |
| `workshop: нет собранной версии глав...` | `readEditorSource` | internal/workshop/editor.go:115 |
| `workshop: Редактор не вернул правки` | `askEditorEdits` | internal/workshop/editor.go:195 |
| `workshop: лишние данные после JSON-пр�...` | `parseEditorEdits` | internal/workshop/editor.go:211 |
| `workshop: пустая сторона правки` | `parseEditorEdits` | internal/workshop/editor.go:215 |
| `workshop: правка «было == стало»` | `parseEditorEdits` | internal/workshop/editor.go:218 |
| `workshop: Редактор не вернул кратко...` | `askEditorSummary` | internal/workshop/editor.go:304 |
| `workshop: лишние данные после JSON-со�...` | `parseEditorSummary` | internal/workshop/editor.go:319 |
| `workshop: пустое краткое содержание` | `parseEditorSummary` | internal/workshop/editor.go:322 |
| `workshop: нет хэндла мира для очере�...` | `EnqueueEditorTask` | internal/workshop/editor_queue.go:33 |
| `workshop: id главы для редактуры не з...` | `EnqueueEditorTask` | internal/workshop/editor_queue.go:36 |
| `workshop: нет хэндла мира для очере�...` | `DequeueEditorTask` | internal/workshop/editor_queue.go:56 |
| `workshop: payload заказа edit: %w` | `DequeueEditorTask` | internal/workshop/editor_queue.go:72 |
| `workshop: заказ edit без id главы` | `DequeueEditorTask` | internal/workshop/editor_queue.go:75 |
| `workshop: нет задачи редактуры для �...` | `RunEditorTask` | internal/workshop/editor_queue.go:91 |
| `слот: тайм-аут` | `TestEditorJournalRefuse` | internal/workshop/editor_test.go:294 |
| `workshop: эпоха не выведена из опис�...` | `ForgeEpoch` | internal/workshop/epoch.go:125 |
| `workshop: слот ковки справочника эп...` | `ForgeEpoch` | internal/workshop/epoch.go:146 |
| `workshop: выход ковки справочника э...` | `ForgeEpoch` | internal/workshop/epoch.go:163 |
| `workshop: авто-критик не провёл рев�...` | `ForgeEpoch` | internal/workshop/epoch.go:169 |
| `%w: %s` | `ForgeEpoch` | internal/workshop/epoch.go:174 |
| `workshop: нет хэндла мира для чтени�...` | `readWorldMetaString` | internal/workshop/epoch.go:298 |
| `workshop: world_meta.%s не найден` | `readWorldMetaString` | internal/workshop/epoch.go:303 |
| `workshop: разбор world_meta.%s: %w` | `readWorldMetaString` | internal/workshop/epoch.go:310 |
| `workshop: теги чанка %d: %w` | `RunForgeBook` | internal/workshop/forge_book.go:118 |
| `workshop: ковка чанка %d: %w` | `RunForgeBook` | internal/workshop/forge_book.go:128 |
| `workshop: карта книги %d: %w` | `RunForgeBook` | internal/workshop/forge_book.go:144 |
| `workshop: разбор книги %d: %w` | `RunForgeBook` | internal/workshop/forge_book.go:161 |
| `workshop: теги банка книги %d: %w` | `RunForgeBook` | internal/workshop/forge_book.go:172 |
| `workshop: пул имён книги %d: %w` | `RunForgeBook` | internal/workshop/forge_book.go:177 |
| `workshop: список имён карты книги: %w` | `buildBookCast` | internal/workshop/forge_book.go:212 |
| `workshop: лемматизатор карты книги: %w` | `buildBookCast` | internal/workshop/forge_book.go:222 |
| `workshop: вектор чанка книги: %w` | `writeBankVector` | internal/workshop/forge_book.go:310 |
| `workshop: вектор чанка книги dim=%d, want %d` | `writeBankVector` | internal/workshop/forge_book.go:313 |
| `workshop: читать вход ковки %s: %w` | `ParseBookInput` | internal/workshop/forge_input.go:73 |
| `%w: %s (принимаются только txt и fb2)` | `unsupportedFormat` | internal/workshop/forge_input.go:173 |
| `workshop: читать вход ковки %s: %w` | `NormalizeBookFile` | internal/workshop/forge_input.go:287 |
| `workshop: писать utf-8 вход ковки %s: %w` | `writeBookUTF8` | internal/workshop/forge_input.go:307 |
| `workshop: заменить вход ковки %s: %w` | `writeBookUTF8` | internal/workshop/forge_input.go:311 |
| `workshop: вход ковки: кодировка %q: %w` | `toUTF8` | internal/workshop/forge_input.go:347 |
| `workshop: вход ковки: кодировка %q не...` | `toUTF8` | internal/workshop/forge_input.go:353 |
| `workshop: вход ковки: кодировка %q: %w` | `toUTF8` | internal/workshop/forge_input.go:357 |
| `%w: кандидатов нет` | `heuristicDecode` | internal/workshop/forge_input.go:391 |
| `%w: %s` | `heuristicDecode` | internal/workshop/forge_input.go:399 |
| `workshop: декодировать вход в utf-8: %w` | `decodeWith` | internal/workshop/forge_input.go:557 |
| `workshop: fb2: кодировка %q не поддерж�...` | `charsetReader` | internal/workshop/forge_input.go:622 |
| `workshop: fb2: %w` | `parseFB2` | internal/workshop/forge_input.go:684 |
| `workshop: делексификация: %w` | `Delexify` | internal/workshop/forge_pipeline.go:60 |
| `workshop: ковка без origin` | `ForgeBankRecord` | internal/workshop/forge_pipeline.go:71 |
| `workshop: sediment_scene %d не найдена` | `RemeltScene` | internal/workshop/forge_pipeline.go:140 |
| `%w: trust_level=%d` | `RemeltScene` | internal/workshop/forge_pipeline.go:146 |
| `workshop: payload заказа %d не JSON: %w` | `queueBlanks` | internal/workshop/forge_plan.go:215 |
| `workshop: payload заготовки не JSON: %w` | `blanksMadeOn` | internal/workshop/forge_plan.go:244 |
| `workshop: payload заказа forge_plan: %w` | `planTargetsFromOrder` | internal/workshop/forge_plan.go:268 |
| `workshop: слот генерации не подключ...` | `ladder` | internal/workshop/generate.go:105 |
| `workshop: payload заказа horoscope не JSON: %w` | `LiveHoroscopeTopic` | internal/workshop/horoscope.go:161 |
| `workshop: слот ковки гороскопа не п�...` | `RunHoroscopeForge` | internal/workshop/horoscope.go:214 |
| `workshop: выход ковки гороскопа не J...` | `RunHoroscopeForge` | internal/workshop/horoscope.go:230 |
| `workshop: Цензор не пропустил ветку...` | `RunHoroscopeForge` | internal/workshop/horoscope.go:242 |
| `workshop: эмбеддер не подключён` | `RunHoroscopeForge` | internal/workshop/horoscope.go:249 |
| `workshop: эмбеддинг ветки гороскоп�...` | `RunHoroscopeForge` | internal/workshop/horoscope.go:261 |
| `workshop: вектор ветки dim=%d, want %d` | `RunHoroscopeForge` | internal/workshop/horoscope.go:264 |
| `workshop: прогноз Пилы вне echo|contrapunt: %q` | `validateHoroscopeOutput` | internal/workshop/horoscope.go:317 |
| `workshop: гороскоп без веток` | `validateHoroscopeOutput` | internal/workshop/horoscope.go:320 |
| `workshop: id ветки вне neg|pos|aside: %q` | `validateHoroscopeOutput` | internal/workshop/horoscope.go:324 |
| `workshop: kind ветки вне bank_ref|weaver_prompt: %q` | `validateHoroscopeOutput` | internal/workshop/horoscope.go:327 |
| `workshop: ветка без probe_text` | `validateHoroscopeOutput` | internal/workshop/horoscope.go:330 |
| `workshop: матчер гороскопа без хэнд...` | `MatchHoroscope` | internal/workshop/horoscope_match.go:71 |
| `workshop: issue_json гороскопа не JSON: %w` | `MatchHoroscope` | internal/workshop/horoscope_match.go:95 |
| `workshop: пустая ветка гороскопа` | `(*HoroscopeMatch).BankText` | internal/workshop/horoscope_match.go:167 |
| `workshop: ветка банка без хэндла ли�...` | `(*HoroscopeMatch).BankText` | internal/workshop/horoscope_match.go:170 |
| `workshop: ссылка ветки %q не bank://<id>` | `(*HoroscopeMatch).BankText` | internal/workshop/horoscope_match.go:177 |
| `workshop: записи банка %d нет` | `(*HoroscopeMatch).BankText` | internal/workshop/horoscope_match.go:182 |
| `workshop: разбор globalLuck: %w` | `(*Luck).Get` | internal/workshop/luck.go:92 |
| `workshop: globalLuck вне диапазона [0,1]: %v` | `(*Luck).Set` | internal/workshop/luck.go:101 |
| `workshop: нет хэндла для записи globalLuck` | `(*Luck).Set` | internal/workshop/luck.go:104 |
| `workshop: нет хэндла для записи сна�...` | `(*Luck).SaveCheckpoint` | internal/workshop/luck.go:195 |
| `workshop: сериализация снапшота ГС�...` | `(*Luck).SaveCheckpoint` | internal/workshop/luck.go:199 |
| `workshop: разбор снапшота ГСЧ: %w` | `(*Luck).LoadCheckpoint` | internal/workshop/luck.go:223 |
| `workshop: нет хэндла журнала событий` | `RecordRollPoint` | internal/workshop/luck.go:248 |
| `workshop: сериализация броска: %w` | `RecordRollPoint` | internal/workshop/luck.go:254 |
| `workshop: разбор события броска: %w` | `LoadRollEvents` | internal/workshop/luck.go:278 |
| `workshop: payload заказа %s: %w` | `orderPayload` | internal/workshop/order_runner.go:83 |
| `workshop: заказ horoscope без хэндлов ми...` | `RunHoroscopeOrder` | internal/workshop/order_runner.go:145 |
| `workshop: заказ pythia без хэндлов мир�...` | `RunPythiaOrder` | internal/workshop/order_runner.go:161 |
| `workshop: заказ pythia без дня прогона` | `RunPythiaOrder` | internal/workshop/order_runner.go:168 |
| `workshop: заказ epoch без хэндлов мира...` | `RunEpochOrder` | internal/workshop/order_runner.go:177 |
| `workshop: заказ style без литературно�...` | `RunStyleOrder` | internal/workshop/order_runner.go:189 |
| `workshop: заказ complement без хэндлов м�...` | `RunComplementOrder` | internal/workshop/order_runner.go:206 |
| `workshop: заказ edit без мира и слота �...` | `RunEditorOrder` | internal/workshop/order_runner.go:234 |
| `workshop: заказ edit без id главы` | `RunEditorOrder` | internal/workshop/order_runner.go:241 |
| `workshop: выход модели без JSON-объекта` | `ParseJSONOutput` | internal/workshop/prompt_json.go:93 |
| `workshop: разбор JSON модели: %w` | `ParseJSONOutput` | internal/workshop/prompt_json.go:97 |
| `workshop: слот Пифии не подключён` | `RunPythia` | internal/workshop/pythia.go:85 |
| `workshop: выход Пифии не JSON: %w` | `RunPythia` | internal/workshop/pythia.go:101 |
| `workshop: world_meta.hero_birth не найден` | `heroBirth` | internal/workshop/pythia.go:150 |
| `workshop: разбор hero_birth: %w` | `heroBirth` | internal/workshop/pythia.go:157 |
| `workshop: карточка героя (characters id 0) �...` | `playerPsychotype` | internal/workshop/pythia.go:170 |
| `workshop: выход Пифии без настроения` | `validatePythiaOutput` | internal/workshop/pythia.go:236 |
| `workshop: выход Пифии без граней ка�...` | `validatePythiaOutput` | internal/workshop/pythia.go:239 |
| `workshop: payload заказа %s: %w` | `enqueueKeyed` | internal/workshop/queue.go:211 |
| `workshop: разбор favorite_books: %w` | `favoriteBooks` | internal/workshop/queue.go:306 |
| `netgate: denied host` | `TestSlotRecorderCountsFailures` | internal/workshop/recorder_test.go:46 |
| `workshop: вид %s без исполнителя` | `(*Scheduler).executor` | internal/workshop/scheduler.go:295 |
| `цензор отказал` | `TestSchedulerSedimentOutcome` | internal/workshop/scheduler_test.go:99 |
| `слот отказал` | `TestSchedulerOrderFailure` | internal/workshop/scheduler_test.go:266 |
| `сбой после чекпойнта` | `TestSchedulerRequeueCheckpoint` | internal/workshop/scheduler_test.go:688 |
| `чекпойнт не прочитан` | `TestSchedulerRequeueCheckpoint` | internal/workshop/scheduler_test.go:691 |
| `workshop: нет хэндла мира для оседа�...` | `RunSedimentOrder` | internal/workshop/sediment_run.go:74 |
| `workshop: нет заказа оседания` | `RunSedimentOrder` | internal/workshop/sediment_run.go:77 |
| `workshop: литературная база без фай...` | `forgeHandle` | internal/workshop/sediment_run.go:151 |
| `workshop: payload заказа sediment: %w` | `loadSceneForSediment` | internal/workshop/sediment_run.go:203 |
| `workshop: заказ sediment без turn_id` | `loadSceneForSediment` | internal/workshop/sediment_run.go:206 |
| `workshop: сцена заказа sediment (turn_id=%d) �...` | `loadSceneForSediment` | internal/workshop/sediment_run.go:214 |
| `workshop: нет хэндла мира для сбора ...` | `CollectSamples` | internal/workshop/style.go:90 |
| `workshop: стилизация без черновика` | `StylizeClassic` | internal/workshop/style.go:243 |
| `workshop: слот стилизации не подклю...` | `StylizeClassic` | internal/workshop/style.go:246 |
| `workshop: пустой выход стилизации` | `StylizeClassic` | internal/workshop/style.go:257 |

