package journal

// Константы имён событий журнала — единственный источник имён.
// Строковые литералы имён событий в коде запрещены (план T-01-03, шаг 2).
const (
	EventDBForeignWriter       = "db.foreign_writer"
	EventNetgateDeny           = "netgate.deny"
	EventPortgateDeny          = "portgate.deny"
	EventChildDegraded         = "child.degraded"
	EventChildOutput           = "child.output"
	EventChildStopped          = "child.stopped"
	EventLemmaFail             = "lemma.fail"
	EventSwarmVersionMismatch  = "swarm.version_mismatch"
	EventWebAccess             = "web.access"
	EventEmbedFail             = "embed.fail"
	EventAnchorForced          = "birth.anchor_forced"
	EventBaseCorrupt           = "birth.base_corrupt"
	EventTurnStage             = "turn.stage"
	EventSawPhaseBreak         = "saw.phase_break"
	EventSlotDegraded          = "slot.degraded"
	EventSlotWiring            = "slot.wiring_fail"
	EventTurnSawRecommendation = "turn.saw_recommendation"
	EventTurnSelectorDecision  = "turn.selector_decision"
	EventTurnPath              = "turn.path"
	EventTurnTrust             = "turn.trust"
	EventTurnLatency           = "turn.latency"
	EventTurnDegraded          = "turn.degraded"
	EventTurnFallback          = "turn.fallback"
	EventTurnComposition       = "turn.composition"
	// Справка по имени для пустой карточки (T-24-04, D-034): сбой чтения
	// литературной базы виден в журнале, а не притворяется «героя нет».
	EventTurnTroupeLookup = "turn.troupe_lookup"
	EventDeepreadCall     = "deepread.call"
	// Слот Редактора и Цензор правок (FIX-5): вызов, принятый ответ и отказ
	// модельного шага видны в журнале станка.
	EventEditorDigestCall   = "editor.digest.call"
	EventEditorDigestReply  = "editor.digest.reply"
	EventEditorDigestRefuse = "editor.digest.refuse"
	EventEditorCensorReject = "editor.censor_reject"
	// Разведка Паганеля (DEC-4, B-14.4): каждый вызов глубокой разведки и
	// оседание её отчёта видны в журнале станка для отладки.
	EventScoutCall   = "scout.call"
	EventScoutReport = "scout.report"
	// Маршруты провайдеров (Э1): выбор провайдера по кругу, откат на
	// следующего и полный отказ цепочки видны в журнале станка.
	EventProviderRotate    = "provider.rotate"
	EventProviderFailover  = "provider.failover"
	EventProviderExhausted = "provider.exhausted"
	// Импорт книг (IMP-8): приёмку, отказ и перекодировку сырья видно в журнале
	// станка с причиной, а не только статусом карточки.
	EventSourceImport      = "source.import"
	EventSourceError       = "source.error"
	EventSourceWarning     = "source.warning"
	EventForgeLaunchFailed = "forge.launch_failed"
	// Стоп ковки (T-23-03): кнопка остановила рой или вернула в очередь
	// застрявшие карточки — в журнале видно, идёт ли ещё ковка.
	EventForgeStop = "forge.stop"
	// Гибридная статика веба (IMP-12): источник фронта (disk|embed) и файлы,
	// чей sha256 разошёлся с манифестом сборки — фронт новее бинарника.
	EventWebStaticSource = "web.static.source"
	EventWebStaticDrift  = "web.static.drift"
	// Карта книги (P12 §5.9): сборка пишет в журнал станка начало ковки карты,
	// итоги Scan и Describe/ChunkRoles, запись строк карты, пропуск повторного
	// прогона по неизменному ключу, ничьи ролей без слота и отказы лемматизатора.
	EventCastStart    = "cast.start"
	EventCastScan     = "cast.scan"
	EventCastDescribe = "cast.describe"
	EventCastWrite    = "cast.write"
	EventCastSkip     = "cast.skip"
	EventCastTie      = "cast.tie"
	EventCastError    = "cast.error"
)

// Имена полей событий, общих для нескольких пакетов.
const (
	// FieldRegistryChanged — дрейф реестра семей в событии turn.composition
	// (FIX-6): текущий реестр разошёлся с отпечатком рождения мира.
	FieldRegistryChanged = "registry_changed"
)

// EventLuckRoll — вид события журнала событий мира: бросок удачи (D-194).
const EventLuckRoll = "luck_roll"
