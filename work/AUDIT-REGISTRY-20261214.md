# Реестр механик: писатель → читатель → прод-вызов

> Полная карта «заявлено против работающего» по аудиту цепочки данных,
> 2026-12-14. Метод: для каждой заявленной механики проверены шесть звеньев —
> сущность/таблица, писатель, читатель, вызов из прод-пути (вне `*_test.go`),
> наблюдение (внешний эффект), честность теста (не создаёт ли зелёный тест
> руками состояние, которого прод не производит).
> Вердикты: **работает** (цепочка живая) / **формально** (тип или таблица
> есть, прод-потребителя нет) / **отсутствует** (нет писателя или исполнения) /
> **расхождение** (документ и код противоречат).
> Проверка по коду дерева `b0c75ba` (main, 2026-12-14). При расхождении
> реестра с кодом источником истины является код.
> Исполнители: секция 0 — оркестратор (Grok); секции 1–12 — субагенты
> MiMo 2.6 Pro, каждый вердикт с file:line. Ключевые отрицательные вердикты
> перепроверены оркестратором; подтверждённые мёртвые механики зарегистрированы
> записями D-190…D-211 в `digest/90-DEBT.md`.
> Повторный прогон: те же группы, тот же метод; изменения кода между прогонами
> меняют строки-свидетельства, не метод.

## Сводка

| Секция | Область | работает | формально | отсутствует | расхождение |
|---|---|---:|---:|---:|---:|
| 0 | проверено оркестратором | 0 | 7 | 2 | 6 |
| 1 | стадии анализа хода | 10 | 5 | 1 | 3 |
| 2 | стадии решения хода | 9 | 0 | 2 | 4 |
| 3 | стадии записи мира | 9 | 2 | 0 | 3 |
| 4 | банк и смыслы | 8 | 2 | 0 | 2 |
| 5 | мастерская: очередь и конвейеры | 5 | 4 | 0 | 5 |
| 6 | оседание и книга | 11 | 1 | 0 | 4 |
| 7 | рождение и периферия | 11 | 1 | 0 | 2 |
| 8 | геомодель мира | 5 | 4 | 3 | 2 |
| 9 | глубокий разбор и драматургия | 11 | 4 | 0 | 4 |
| 10 | LLM-слой | 11 | 0 | 0 | 4 |
| 11 | веб-интерфейс и каналы | 13 | 0 | 1 | 2 |
| 12 | инфраструктура станции | 9 | 1 | 0 | 2 |
| | **итого (195 механик)** | **112** | **31** | **9** | **43** |

Главные цепочки долга: живые сцены никогда не закрываются → каждый заказ
оседания падает на гейте статуса; сигнал границы сцены и арка пишутся без
потребителя; цензор отсутствует на выдаче живого хода; версия игрока книги
пишется в обход Цензора правок.

## 0. Проверено оркестратором

#### Граница сцены: состав участников
- Заявлено: GLOSSARY.md:18 — «Сцена … граница — смена места, времени или участников»
- Писатель: engine/internal/turn/scene.go:79 (sceneSignOf) — в Participants кладётся весь ростер; engine/internal/turn/troupe.go:288 (LoadRoster) — SELECT id, name, card_json FROM characters ORDER BY id
- Читатель: engine/internal/selector/sceneboundary.go:50 (Check) — сравнение наборов
- Прод-вызов: да — стадия scene в конвейере хода
- Наблюдение: ухода нет — «Гаврила ушёл» не убирает лицо из набора, ветка Participants срабатывает только при появлении новой строки characters
- Тест: компаратор покрыт юнит-тестом на рукотворных SceneSign (sceneboundary_test.go:34), вход из живого ростера не проверяется
- Вердикт: формально

#### Граница сцены: намерение перемещения
- Заявлено: engine/internal/selector/sceneboundary.go:16 — комментарий «смена места — это намерение "перемещение" из лексикона намерений (глаголы движения)»
- Писатель: engine/internal/turn/scene.go:76 — Move заполняется только при Intent.Name == «перемещение»
- Читатель: sceneboundary.go:57 (Check)
- Прод-вызов: да
- Наблюдение: лексикон packs/ru/lexicon_intents.jsonl — lemmas [идти, ехать, плыть, бежать] + verbs [двигаться, отправиться]; «вышли / прошли / перешли / проехали» отсутствуют
- Тест: живой для четырёх канонических глаголов
- Вердикт: формально (узкий вход)

#### Сигнал границы сцены (SceneBoundary) без потребителей
- Заявлено: engine/internal/turn/stages.go:75 — «итог датчика границы сцены (D-156)»
- Писатель: engine/internal/turn/scene.go:41 — st.SceneBoundary = b
- Читатель: нет — grep по internal/ даёт только объявление stages.go:77 и запись scene.go:41; селектор, коммит, webapi, фронт не читают
- Прод-вызов: стадия пишет, дальше никто
- Наблюдение: значение исчезает в TurnState после хода
- Тест: turn-тест читает поле (scene_test.go:170-180), прод-потребителя это не создаёт
- Вердикт: формально

#### Арка сцены (scene_arc) без читателя
- Заявлено: GLOSSARY.md:79 — «Арка сцены … обнуляется на границе и растёт заново, отдельный сигнал»
- Писатель: engine/internal/turn/scene.go:49-58 — NewSceneArc/Grow/Reset пишут таблицу scene_arc
- Читатель: нет — вызовов .Value() вне тестов не существует (grep по internal/ пуст)
- Прод-вызов: да (стадия scene)
- Наблюдение: таблица scene_arc обновляется, значение никто не потребляет
- Тест: юнит-тесты арки есть, потребления нет
- Вердикт: формально

#### Закрытие сцены отсутствует
- Заявлено: GLOSSARY.md:53 — «Оседание — переработка удачных живых сцен в банки» (замысел требует закрытую сцену); инвариант конвейера pipeline.go:84 — status='closed'
- Писатель: нет — прод-код всегда вставляет sceneStatusOpen: engine/internal/turn/stopcrane.go:26,137; digest.go:200; engine/internal/book/chapter.go:463
- Читатель: engine/internal/sediment/pipeline.go:84 — гейт требует closed
- Прод-вызов: UPDATE scenes SET status в прод-коде отсутствует (grep пуст)
- Наблюдение: сцены в базе навсегда open
- Тест: e2e/int12_workshop_test.go:194-196 — тест сам ставит closed руками («Живой ход оставляет сцены open (дефект)» — комментарий теста, int12:173)
- Вердикт: отсутствует (маскируется тестом)

#### Оседание живых сцен всегда падает
- Заявлено: GLOSSARY.md:53; DOCS/04-WORKSHOP.md:97 — «оседание — третий источник пряжи»
- Писатель: engine/internal/turn/stages.go:1246 и stream.go:150 — живой ход ставит заказы sediment
- Читатель: engine/internal/workshop/sediment_run.go:72 (RunSedimentOrder) → internal/sediment/pipeline.go:84
- Прод-вызов: да — планировщик берёт заказ после простоя
- Наблюдение: pipeline.go:84 возвращает ErrNotFullScene на open-сцене → scheduler.go:261 закрывает заказ failed
- Тест: e2e ставит closed руками (int12:194) — маскирует
- Вердикт: отсутствует (живой путь)

#### Смена места только при скачке времени
- Заявлено: engine/internal/selector/sceneboundary.go:16 — «смена места … или сдвиг положения кодом (T-03-15)»
- Писатель: engine/internal/turn/timejump.go:261-303 — PositionShift заполняется только в timejumpStage при найденной длительности и намерении «перемещение»
- Читатель: engine/internal/turn/position.go:43-50 — применяет готовый сдвиг
- Прод-вызов: да, но единственный вход — timejump
- Наблюдение: «иду в дом» без «шёл весь день» место не меняет
- Тест: живой для timejump-пути
- Вердикт: формально (канонический пример не покрыт)

#### Удача мира: библиотека без вызова
- Заявлено: DOCS/MECHANICS.md:177 — «Удача — вероятностные веса … Weight … globalLuck в world_meta, ГСЧ засеян от слага мира»
- Писатель: engine/internal/workshop/luck.go — Weight/Roll/RecordRoll/ReplayRolls готовы
- Читатель: нет — NewLuck и Roll не вызываются ни из одного прод-места (grep пуст)
- Прод-вызов: только UI пишет globalLuck в world_meta (handlers_settings.go:248,2217)
- Наблюдение: настройка в UI есть, на события не влияет
- Тест: юнит-тесты библиотеки есть, вызова нет
- Вердикт: формально

#### Мёртвые виды очереди: ring и pythia
- Заявлено: engine/internal/workshop/queue.go:41-42 — оба вида в CHECK-реестре очереди
- Писатель: нет — постановщиков заказов ring/pythia не существует (grep по cmd/, webapi/, turn/ пуст)
- Читатель: order_runner.go:46 — у pythia есть runner (RunPythiaOrder), у ring исполнителя нет
- Прод-вызов: pythia работает напрямую ночным прогоном (pythia.go:134), мимо очереди; кольца живут в таблице rings у Паганеля
- Наблюдение: виды объявлены «чтобы было», пути нет
- Тест: нет теста на постановку живым кодом
- Вердикт: формально

#### Документация: «Движок создаёт три базы»
- Заявлено: DOCS/00-START-HERE.md:17 — «Движок создаёт три базы данных»
- Факт кода: engine/internal/birth/birth.go:345,350 — создаются <slug>.db и literary.db; base.db поставляется готовой
- Вердикт: расхождение
- Исправлено (T-37-17): DOCS/00-START-HERE.md — движок создаёт две базы (`<slug>.db` и `literary.db`), `base.db` поставляется готовой

#### Документация: «GLOSSARY.md — единственный словарь»
- Заявлено: DOCS/00-START-HERE.md:69 — «это единственный словарь, вторых определений в документах нет»
- Факт: в репозитории 4 файла — GLOSSARY.md, dev/GLOSSARY.md, fine/04-spec/00-glossary.md, work/GLOSSARY-ANCHOR-DRAFT-20261121.md
- Вердикт: расхождение
- Исправлено (T-37-17): DOCS/00-START-HERE.md — перечислены четыре файла словаря, якорь — `GLOSSARY.md`

#### Документация: «Живой ход пишет только в world(name).db»
- Заявлено: DOCS/00-START-HERE.md:75, DOCS/01-PARADIGM.md:317, DOCS/02-ARCHITECTURE.md:40
- Факт кода: engine/internal/bank/bank.go:610 — UPDATE bank_pool SET usage_count (literary.db) при каждой выдаче банка в живом ходе
- Вердикт: расхождение
- Исправлено (T-37-17): DOCS/00-START-HERE.md, DOCS/01-PARADIGM.md, DOCS/02-ARCHITECTURE.md, DOCS/MECHANICS.md — живой ход пишет в `world(name).db`, а в `literary.db` обновляет только `bank_pool.usage_count` (D-113)

#### Документация: «глава — игровой день» против словаря
- Заявлено: DOCS/MECHANICS.md:851 (цитата владельца) — «глава — это игровой день игрока»; GLOSSARY.md:16 — «Лог сессии … одна сессия — одна глава, даже при нескольких игровых днях»; README.md:9 — «Когда сессия заканчивается — у тебя готовая глава»
- Вердикт: расхождение (два определения в каноне)
- Исправлено (T-37-17): DOCS/00-START-HERE.md, DOCS/01-PARADIGM.md, DOCS/MECHANICS.md — глава = лог сессии, одна сессия — одна глава; цитата владельца в MECHANICS.md помечена примечанием

#### Документация: 5.6 ток/с — «канон» или «рабочее»
- Заявлено: DOCS/00-START-HERE.md:9 и DOCS/01-PARADIGM.md:79 — «(канон)»; DOCS/03-LIVE-TURN.md:315 и DOCS/09-QUICK-REFERENCE.md:109 — «рабочее значение»; замера в репозитории нет
- Вердикт: расхождение
- Исправлено (T-37-17): 5.6 ток/с помечено «рабочее значение (замера в репозитории нет)» в DOCS/00-START-HERE.md, DOCS/01-PARADIGM.md, DOCS/MECHANICS.md, DOCS/03-LIVE-TURN.md, DOCS/09-QUICK-REFERENCE.md

#### Документация: MECHANICS.md вне карты DOCS/00
- Заявлено: DOCS/00-START-HERE.md — карта разделов не включает DOCS/MECHANICS.md (481+ строк канона)
- Вердикт: расхождение
- Исправлено (T-37-17): DOCS/MECHANICS.md добавлен в таблицу разделов DOCS/00-START-HERE.md

## 1. Стадии анализа хода — internal/turn (return, cut, troupe, secret, tools, prepath, confirm)

#### Продвижение мира в отсутствие (AbsenceReport{FatesAdvanced,DeferredFired}, AbsentFor)
- Заявлено: DOCS/03-LIVE-TURN.md:266 — «дайджест возврата „пока тебя не было“: собирается, если сработало отложенное событие или молчание превысило порог ночи (8 ч)»; digest/modules/M-38-internal-turn.md:50 — инвариант 6 «пауза не замораживает мир, а продвигает его кодом»; M-38:15 — «жизнь мира без игрока».
- Писатель: engine/internal/turn/absence.go:40-79 (`advanceAbsence` → `AbsenceReport`; FatesAdvanced=absence.go:63, DeferredFired=absence.go:69); `AbsentFor` — engine/internal/turn/stages.go:236 (returnStage).
- Читатель: engine/internal/turn/digest.go:49-64 (`buildDigest(report, absentFor, …)`: DeferredFired=52, FatesAdvanced=61 → вести, AbsentMin=51 → порог ночи); digest.go:123 (`st.Absence`, `st.AbsentFor`).
- Прод-вызов: да — POST /api/turn (engine/internal/webapi/routes.go:73) → handlers_chat.go:216 `Pipeline.Run` → stages.go:175 `returnStage` → stages.go:227-236; `LastActive` проводится handlers_chat.go:228 (`chatLastActiveAt`).
- Наблюдение: события `events` kind=digest/news (digest.go:83-98), префикс ответа «Пока тебя не было…» (digest.go:33, 133-137), GET /api/state `return_summary`/`return_news` (handlers_chat.go:440-441), `character_state.status='в игре'` (absence.go:89-93).
- Тест: маскирует engine/internal/turn/absence_test.go:31-37 (прямой INSERT в `deferred_events` — прод-постановщик недостижим, см. следующую запись; без тестовой вставки `DeferredFired` в проде всегда 0).
- Вердикт: работает

#### Отложенные события (deferred_events: постановка и исполнение)
- Заявлено: DOCS/03-LIVE-TURN.md:266 — «если сработало отложенное событие…»; digest/modules/M-38-internal-turn.md:33 (absence.go — «отложенные события»), M-38:83 (таблица `deferred_events` в данных хода), M-38:66 (`FireDeferred`).
- Писатель: постановки — engine/internal/paganel/corridor.go:134-136 (`RecordCorridor` → INSERT `deferred_events`); исполнения — engine/internal/turn/absence.go:99-148 (`fireDeferred`: UPDATE status + INSERT `events` kind=deferred_fired), экспорт absence.go:154-156 (`FireDeferred`).
- Читатель: engine/internal/turn/digest.go:52,58 (DeferredFired → сводка); engine/internal/book/chapter.go:505 (`worldFacts` читает status='fired' для фактов простоя).
- Прод-вызов: постановка — только тесты (`RecordCorridor` зовут лишь engine/internal/paganel/corridor_test.go:61; grep по webapi/cmd/workshop/selector — пусто); исполнение — да (stages.go:227 `advanceAbsence`; engine/internal/webapi/e2e_clock.go:66 — e2e-часы).
- Наблюдение: `deferred_events.status='fired'` (absence.go:129-130), событие `deferred_fired` в `events` (absence.go:141-145), сводка возврата (digest.go:58-59).
- Тест: маскирует absence_test.go:31-37, 163-164, 192-193; digest_test.go:238-239; engine/e2e/int2_pause_test.go:126-127 — INSERT в `deferred_events` руками, минуя единственного прод-писателя (`RecordCorridor` без прод-вызова).
- Вердикт: расхождение

#### Резка реплики (Cut.Segments, Cut.Whole)
- Заявлено: DOCS/03-LIVE-TURN.md:27-44 — «Реплику режут на предложения… лемматизация… векторизация (:5002)»; digest/modules/M-38-internal-turn.md:10 («Резка реплики: сегменты по знакам, леммы, векторы»), M-38:24 (cut.go).
- Писатель: engine/internal/turn/stages.go:298-356 (`cutStage.Run` → `st.Cut`); engine/internal/turn/cut.go:55-70 (`cutReplica`), cut.go:38-43 (тип `Cut`).
- Читатель: engine/internal/turn/confirm.go:111-118 (`collectLemmas(st.Cut)` — словарный голос; `st.Cut.Whole` — косинус); stopcrane.go:160-169 (`writeVectors`: Whole + векторы сегментов → `vectors`); scenetags.go:82-86 (`st.Cut.Segments` → теги сцены для Челнока).
- Прод-вызов: да — реестр стадий stages.go:177 (`cutStage`) → handlers_chat.go:216.
- Наблюдение: таблица `vectors` (stopcrane.go:173-185), выбор записи банка по тегам (stages.go:855-866).
- Тест: живой (cut_test.go:22-81; подмена лемматизатора/эмбеддера — заявленный шов cut.go:11-13 «в тестах подменяется»).
- Вердикт: работает

#### Ранние векторы слов и номер хода (Cut.Words, Cut.TurnID)
- Заявлено: engine/internal/turn/cut.go:28-29 — «ранний вектор слова (шаг 3)… промежуточный вектор коммит не снимает»; cut.go:35-37 — «все векторы хода связаны TurnID в памяти хода»; digest/modules/M-38-internal-turn.md:10.
- Писатель: engine/internal/turn/stages.go:344-352 (`cut.Words`), stages.go:303-306 (`Cut{TurnID: st.TurnID}`).
- Читатель: нет — grep `\.Words` в проде даёт только stages.go:350 (запись); `Cut.TurnID` не читается (для заказов оседания используется `st.TurnID` — stages.go:838, 872); `MatchSceneHoroscope` считает ранние векторы заново через `EarlyVectors` (stream.go:120-140), а не читает `Cut.Words`.
- Прод-вызов: писатель жив (тот же cutStage), но прод-потребителя полей нет.
- Наблюдение: нет — `writeVectors` пишет только Whole и сегменты (stopcrane.go:158-169), ранние слова никуда не попадают.
- Тест: живой по вычислению (cut_test.go:100-110 проверяет `st.Cut.Words`), но ни один тест и прод-код не читает поле дальше.
- Вердикт: формально

#### Деградация эмбеддера в cut (TurnState.Degraded) — видимость игроку
- Заявлено: digest/modules/M-38-internal-turn.md:48-49 — инвариант 5 «путь помечается `fallback`, событие `turn.degraded` пишется в журнал» (формулировка про слот); отдельного заявления о видимости деградации эмбеддера игроку в DOCS/03-LIVE-TURN.md, M-38 и GLOSSARY.md нет (DOCS/03:44 — только штатная векторизация).
- Писатель: engine/internal/turn/stages.go:359-368 (`cutStage.degrade`: `st.Degraded`, `DegradeReason`, журнал `embed.fail`).
- Читатель: engine/internal/turn/audit.go:38-39 (журнал `turn.degraded`); stopcrane.go:111-117 (столбец `turns.degraded`); pipeline.go:124 (`TurnOutput.Degraded`).
- Прод-вызов: да для пометки (stages.go:177), но видимость игроку отсутствует: handlers_chat.go:216 отбрасывает `TurnOutput` (`_, err = (…).Run(…)`); `turns.degraded` нигде не читается (grep — только запись); единственный потребитель — админ-мониторинг (engine/internal/webapi/handlers_monitor.go:44-51, 279-295 по журналу `turn.degraded`).
- Наблюдение: журнал `embed.fail`/`turn.degraded`, строка `turns.degraded`; игроку — ничего (ответ и WS-чанки не меняются).
- Тест: маскирует engine/internal/turn/audit_test.go:122 (`st.Degraded = true` вручную в обход cutStage.degrade; ни один тест не роняет эмбеддер в cut — у testkit.FakeEmbed нет режима отказа).
- Вердикт: формально

#### Труппа (Roster) — потребители
- Заявлено: GLOSSARY.md:56 — «Труппа | Механизм персонажей: NPC — актёры одной Труппы… | `internal/turn/troupe.go`; `characters`»; digest/modules/M-38-internal-turn.md:28 («лица мира, идиолект и табу речи, память реакций, ружья»); DOCS/03-LIVE-TURN.md:92 («Плюс подставленные слоты… Ткач не видит дырок в промпте»).
- Писатель: engine/internal/turn/troupe.go:288-315 (`Troupe.LoadRoster` из `characters`); stages.go:390-400 (`troupeStage.Run` → `st.Roster`).
- Читатель: engine/internal/turn/slots.go:108-152 (`Bind` по `*st.Roster` из stages.go:471-487 → `Prepath.Prompt` → stages.go:915 `BuildPrompt` → проза Ткача); bankbinder.go:62 (форма Челнока); news_scene.go:82-119 и digest.go:143-148 (сцена вести с НПС); scene.go:78-80 (состав участников — вне перепроверки границы сцены).
- Прод-вызов: да — stages.go:178 (`troupeStage`) → handlers_chat.go:216.
- Наблюдение: проза ответа (закрытые слоты в промпте), `scenes.prose` сцены вести (digest.go:198-205), `token_bindings`.
- Тест: живой (troupe_test.go:17-58 `Spawn`; INSERT в `characters` — фикстура состояния, которое birth пишет в проде; troupe_pool_test.go:152 `UPDATE characters SET name` — занятое имя для проверки пула).
- Вердикт: работает

#### Ружьё (событие gun_registered, NextElement)
- Заявлено: GLOSSARY.md:55 — «Ружьё | Показанный игроку элемент, зарегистрированный в мире; Селектор сначала ищет незаряженное | событие `gun_registered`».
- Писатель: engine/internal/turn/troupe.go:450-458 (`RegisterGun` → `events` kind=gun_registered), troupe.go:493-512 (`NextElement`: сначала `FirstUnfiredGun`, потом новый).
- Читатель: troupe.go:464-486 (`FirstUnfiredGun`) → stages.go:904-913 (`elementInstruction` → инструкция в промпт Ткача).
- Прод-вызов: да — `executeStage.weaverReply` (stages.go:900-915) → handlers_chat.go:216.
- Наблюдение: строки `events` kind=gun_registered (обновление `payload_json` при выстреле — troupe.go:500-507), строка плана в промпте → проза ответа.
- Тест: живой (troupe_test.go:89-123: RegisterGun/NextElement/FirstUnfiredGun по настоящим функциям).
- Вердикт: работает

#### Полотно тайн (Secrets.Assign, TurnState.Secrets []AssignedSecret)
- Заявлено: GLOSSARY.md:54 — «Полотно тайн | Заранее выкованный набор тайн; тайна назначается позже, когда драматургически выгодно | `internal/turn/secrets.go`; `character_layers`»; digest/modules/M-38-internal-turn.md:76-77 — «тайны назначаются `secrets.Assign` (stages.go:713)».
- Писатель: engine/internal/turn/secrets.go:63-78 (`Secrets.Assign` → `character_layers` layer='secret'); stages.go:685-720 (`selectStage.assignSecret` → `st.Secrets`).
- Читатель: engine/internal/turn/stages.go:413-430 (`secretStage` → `st.Secrets` в память хода); stages.go:690-692 — только дедуп уже занятённых имён внутри assignSecret. Флаги `Hint`/`Reveal` не читаются нигде (grep `\.Hint|\.Reveal` — только определения полотна secrets.go:36-38).
- Прод-вызов: да (stages.go:179 `secretStage`, :185 `selectStage` → handlers_chat.go:216) — но цепочка замыкается дедупом: на прозу, сцены и ответ игрока тайна не влияет.
- Наблюдение: строка `character_layers` (таблица); игрок и текст хода секретов не видят.
- Тест: живой по записи (death_test.go:19-31, 68-100 — настоящие `Secrets.Assign`/`secretStage`), но эффекта на игру нет и в тестах.
- Вердикт: формально

#### Инструменты героя (HeroTools.Tools, Frame.HeroTools)
- Заявлено: digest/modules/M-38-internal-turn.md:35 («tools.go — … инструменты»), M-38:16 («инструменты-опоры» в состоянии героя); engine/internal/turn/prepath.go:679-681 — «HeroTools — инструменты героя (T-19-09): именованные опоры как фактор сцены; допустимость действий и опоры сцены считаются по ним».
- Писатель: engine/internal/turn/tools.go:128-155 (`toolsStage.Run`: стартовый набор из `hero_birth` + `writeHeroTools` → `character_layers` layer='tools'); stages.go:583-586 (`assembleFrame` → `Frame.HeroTools`).
- Читатель: нет — `Frame.HeroTools` после заполнения не читается (grep `\.HeroTools`: только присваивания tools.go:154, stages.go:585 и поле prepath.go:681); веб-стата читает только слой 'state' (handlers_chat.go:851).
- Прод-вызов: да для записи (stages.go:180 `toolsStage` → handlers_chat.go:216), далее тупик: ни промпт, ни решения, ни ответ набором не пользуются.
- Наблюдение: строка `character_layers` (таблица); игроку не показывается.
- Тест: маскирует tools_test.go:63-64 (INSERT события `hero_tools` вручную — см. следующую запись); стартовый набор — живой (tools_test.go:20-50).
- Вердикт: формально

#### События мира hero_tools (HeroTools.LastEventID)
- Заявлено: engine/internal/turn/tools.go:41-46 — «LastEventID — номер последнего применённого события мира: события с меньшим или равным номером повторно не применяются»; tools.go:23-24 (`toolEventKind = "hero_tools"`), tools.go:238-241 («применяет события мира к набору»).
- Писатель: отсутствует в проде — grep `hero_tools|toolEventKind` по всему engine: только определение и SELECT (tools.go:247); никто не пишет `events` с kind='hero_tools'.
- Читатель: engine/internal/turn/tools.go:241-271 (`applyHeroToolEvents` — ожидает события, в проде всегда пусто).
- Прод-вызов: только тесты (tools_test.go:63-64).
- Наблюдение: нет.
- Тест: маскирует tools_test.go:63-64 («событие мира меняет набор» зелёный только благодаря руками вставленному событию, которого прод не производит).
- Вердикт: отсутствует

#### Предпуть: Intent и Mood (Prepath.Intent, Prepath.Mood)
- Заявлено: DOCS/03-LIVE-TURN.md:52-54 — «Гипотеза намерения — по лексикону языкового пакета… Настроение уходит в Пилу»; GLOSSARY.md:81 (Предвыбор, `internal/turn/prepath.go`); digest/modules/M-38-internal-turn.md:26 («словари намерений и настроения»).
- Писатель: engine/internal/turn/stages.go:474-505 (`prepathStage.Run`: `hypothesizeIntent`/`detectMood` → `st.Prepath`).
- Читатель: Intent — scene.go:75-76 (знак сцены с Move), timejump.go:278 (скачок при «перемещение»), bankbinder.go:49 (`SceneType` банка), composition.go:294-295, scenetags.go:64-65, stages.go:770, 779 (`isEmotional`/`isRepeatable` → решение Селектора); Mood — position.go:97, 103 (`character_state.mood`), composition.go:78, 291, 297-298, scenetags.go:67-68, stages.go:767, scene.go:169.
- Прод-вызов: да — stages.go:181 (`prepathStage`) → handlers_chat.go:216.
- Наблюдение: `character_state.mood` (position.go:97-103), решение Селектора в `turns.selector_decision` (stages.go:671-673, stopcrane.go:117), теги выбора банка, композиция промпта.
- Тест: живой (prepath_test.go:53-120; prepath_mood_test.go:107).
- Вердикт: работает

#### Предпуть: рамка места (Prepath.Frame.HeroPlaceID/HeroPlaceName)
- Заявлено: DOCS/03-LIVE-TURN.md:46 — «Рамка сцены из механики (код читает `world(name).db`…): где герой (двор), кто рядом… Слова игрока на рамку не влияют»; digest/modules/M-38-internal-turn.md:26 («рамка сцены»).
- Писатель: engine/internal/turn/stages.go:573-587 (`assembleFrame`: место и имя из `character_state`/`places`).
- Читатель: stopcrane.go:137 (`scenes.place_id` на коммите), digest.go:200 (место сцены вести), scene.go:72 (рамка сцены), stages.go:1251 (`queueRingTriggers`), bankbinder.go:48, 59 (закрытие `[PLACE]`).
- Прод-вызов: да (stages.go:181 → handlers_chat.go:216).
- Наблюдение: `scenes.place_id`, `token_bindings`, проза (подставленный топоним).
- Тест: живой (prepath_test.go:53+; stopcrane_test.go:138-145 — `token_bindings` после подтверждения).
- Вердикт: работает
- Примечание: `Frame.HeroMood` пишется (stages.go:579), но читателя нет (grep `HeroMood` — только определение и Scan); отдельного эффекта не даёт.

#### Предпуть: Preselect и Template (Prepath.Preselect, Prepath.Template)
- Заявлено: GLOSSARY.md:81 — «Предвыбор | Шаг алгоритма хода: выбор банки или преднабор промпта Ткача до подтверждения смысла»; DOCS/03-LIVE-TURN.md:56-61 — «Предвыбор — код заранее готовит **оба варианта**: вариант из банка… промпт для Ткача… Предвыбор снимает сборку с критического пути».
- Писатель: engine/internal/turn/stages.go:483-505 (`preselect()` prepath.go:717-722 и `promptTemplate()` prepath.go:726-729 → `Prepath.Preselect`, `Prepath.Template`).
- Читатель: нет — grep `\.Preselect` и `\.Template` вне определений пуст; `Preselect` используется только до записи (выбор шаблона), `Template` живёт в `Prompt` через `binder.Bind` (stages.go:487) и дальше не читается.
- Прод-вызов: да для вычисления (stages.go:181), но «оба варианта» не готовятся: шаблон ровно один (prepath.go:717-729), а фразу банка Челнок подбирает уже после решения Селектора (stages.go:855-866) — вопреки DOCS/03:56-61 («готовить оба варианта до решения»).
- Наблюдение: нет отдельного (поле-результат не потребляется).
- Тест: живой по выбору шаблона (prepath_test.go), но мёртвые поля тесты не замечают.
- Вердикт: расхождение

#### Предпуть: Prompt (Prepath.Prompt)
- Заявлено: DOCS/03-LIVE-TURN.md:59 — «промпт для Ткача: собрать факты и инструкции»; engine/internal/turn/prepath.go:709-711 — «Prompt — закрытый биндером текст без заменителей»; M-38:46-47 (инвариант 4: «Промпт генерации не содержит незакрытых токенов»).
- Писатель: engine/internal/turn/stages.go:487-505 (`binder.Bind` → `Prepath.Prompt`).
- Читатель: stages.go:915 (`models.BuildPrompt(st.Prepath.Prompt, instruction)` — промпт Ткача), stream.go:41-44 (`firstSentence(st.Prepath.Prompt)` — описание шота подкладки).
- Прод-вызов: да (stages.go:181 → :188 `executeStage` → handlers_chat.go:216).
- Наблюдение: проза ответа (WS-черновики `broadcastTurnDraft`, handlers_chat.go:235-237), `turns.reply_text`.
- Тест: живой (prepath_test.go:331-348; stopcrane_test.go:41-66 — цепочка cut→prepath→confirm→execute→commit).
- Вердикт: работает

#### Детекторы издёвки и флирта (Prepath.Sarcasm, Prepath.Flirt)
- Заявлено: digest/modules/M-38-internal-turn.md:26 («флирт и сарказм» в назначении prepath.go), M-38:74-75 — «детекторы издёвки и флирта зовутся стадией предпути (stages.go:476)».
- Писатель: engine/internal/turn/stages.go:476-477 (`lex.DetectSarcasm`/`DetectFlirt` → `Prepath.Sarcasm`, `Prepath.Flirt`).
- Читатель: нет — grep `Prepath.Sarcasm|Prepath.Flirt` в проде: только инициализация (stages.go:476-477, 501-502) и определения (prepath.go:704-707); вердикты ни на решение, ни на промпт, ни на ответ не влияют.
- Прод-вызов: да для вызова детекторов (stages.go:181), вердикты — тупик.
- Наблюдение: нет.
- Тест: живой по детекторам (sarcasm_test.go:70-117; prepath_test.go:302-306 проверяет запись вердиктов), но потребителей нет и в тестах.
- Вердикт: формально

#### Гипотеза смысла (TurnState.HypothesisLemmas)
- Заявлено: DOCS/03-LIVE-TURN.md:117-122 — «подтверждение смысла… 1. словарь (леммы) не противоречит гипотезе намерения; 2. вектор реплики подтверждает гипотезу»; DOCS/03:52 (гипотеза по лексикону); M-38:13.
- Писатель: engine/internal/turn/stages.go:511 (`intentLemmas` → `st.HypothesisLemmas`).
- Читатель: engine/internal/turn/confirm.go:112 (`dictMatch(st.HypothesisLemmas, …)`), confirm.go:116-118 (вектор гипотезы → косинус).
- Прод-вызов: да — stages.go:184 (`confirmStage`) → handlers_chat.go:216.
- Наблюдение: `turns.trust_level` (stopcrane.go:117), переспрос игроку (stages.go:810-813, `reaskReply` stages.go:152), наличие/отсутствие записи `turns`.
- Тест: живой (confirm_test.go:53-80 — настоящая функция `confirm()` с подменой эмбеддера как шва).
- Вердикт: работает

#### Биндер слотов (Bindings → token_bindings)
- Заявлено: GLOSSARY.md:82 — «Биндер слотов | Подстановка лиц и мест в токены-заменители арок на предвыборе; код без LLM | `internal/turn/slots.go`; `token_bindings`»; DOCS/03-LIVE-TURN.md:186-191 — «1. поиск NPC в Труппе и пачке по тегам (география, сословие, пол); 2. склонение имени — лемматизатор пакета + карточка NPC (род, падежи): „Надсмотрщику“, а не „Надсмотрщик“; 3. привязка пишется в `world(name).db` и живёт сцену или главу; 4. одинаковый токен в двух арках одной главы — разные лица (код сравнивает номера привязок)».
- Писатель: engine/internal/turn/slots.go:108-152 (`Bind` → `[]Binding`), stages.go:512 (`st.Bindings`), stopcrane.go:196-206 (`writeBindings` → `token_bindings`).
- Читатель: engine/internal/workshop/sediment_run.go:232 (`SELECT token, character_id FROM token_bindings WHERE scene_id = ?` — оседание, вне перепроверки); в живом ходе подстановка идёт в `Prepath.Prompt` (stages.go:487).
- Прод-вызов: да (stages.go:181 prepath → stopcrane.go:42 коммит) → handlers_chat.go:216.
- Наблюдение: таблица `token_bindings` (stopcrane.go:200-202).
- Тест: живой (slots_test.go; bankbinder_test.go:43-87).
- Вердикт: расхождение
- Противоречия: (1) склонение не реализовано — `NameActive`/`NamePassive` не заполняются никем (grep NameActive — только slots.go:17, 31, 132; карточка `card` troupe.go:25-33 без падежных полей; LoadRoster troupe.go:303-310 ставит только `Name`), токены получают именительный падеж; (2) выбор лица — по упоминанию имени в реплике (slots.go:86-105 `DetectMentions`), а не «по тегам (география, сословие, пол)» (DOCS/03:188); (3) привязка живёт только сцене — `Bind` вызывается с `chapterID=0` (stages.go:487) и `token_bindings.chapter_id` всегда 0 (stopcrane.go:201-202), «или главу» не реализовано; (4) сравнения номеров привязок в коде нет (grep — только `b.seq++` slots.go:117), номера начинаются с 1 в каждом ходе (новый биндер stages.go:471-476).

#### Закрытие главы репликой (TurnState.ChapterClosed)
- Заявлено: GLOSSARY.md:16 — «Глава | … сон закрывает главу и сессию»; digest/modules/M-38-internal-turn.md:25 («23 стадии хода, смерть, открытый финал, коммит»); engine/internal/turn/stages.go:123-125 (D-019: «реплика закрывает главу сном или обмороком»).
- Писатель: engine/internal/turn/stages.go:517-533 (`closeChapterOnSleep`: `book.DetectClose` → `st.ChapterClosed`, короткий ответ).
- Читатель: stages.go:628-630 (confirmStage форсирует `DecisionConfirmed`), stages.go:686 (assignSecret пропускается), stages.go:806-808 (исполнение пути пропускается), stages.go:1233-1238 (`closeChapterAfterCommit` → `book.Chapter.Close`).
- Прод-вызов: да — stages.go:181 (prepath) и :193 (commit) → handlers_chat.go:216.
- Наблюдение: `book_chapters` в closed (`ch.Close`, stages.go:1263-1276), `turns.reply_text` = «Ты засыпаешь. День закончен…» (stages.go:448-451).
- Тест: живой (prepath_test.go:215-233 — реальная цепочка prepath→confirm→execute, ответ не перетирается).
- Вердикт: работает

#### Подтверждение смысла и стоп-кран (Confirmation{Decision,DictMatch,Cosine,Disagreement})
- Заявлено: DOCS/03-LIVE-TURN.md:115-126 — «Перед записью в мир — подтверждение смысла… Спорное правило: словарь главнее вектора… Согласие есть → ответ коммитится в `world(name).db`»; DOCS/03:69 («Стоп-кран: до шага 6 в мир ничего не пишется»); GLOSSARY.md:80 (Стоп-кран); M-38:30, M-38:42-43 (инвариант 2).
- Писатель: engine/internal/turn/confirm.go:97-140 (`confirm()`: DictMatch=112, Cosine=118, таблица решений 128-138); stages.go:612-631 (`confirmStage.Run` → `st.Confirm`).
- Читатель: stopcrane.go:99-106 (`shouldCommit` → stopcrane.go:42 `commitTurn` пишет только подтверждённое), stages.go:662 (`Stop` в Селектор при `DecisionReask`), stages.go:810-813 (переспрос без генерации), audit.go:35 и stopcrane.go:117 (`trust_level`).
- Прод-вызов: да — stages.go:184 (`confirmStage`) в реестре Pipeline → handlers_chat.go:216 (POST /api/turn).
- Наблюдение: `turns.trust_level` (stopcrane.go:117); при reask — ответ «Я не уверен, что верно понял тебя. Скажи иначе.» (stages.go:152, 811) и отсутствие записей в `turns`/`scenes`/`vectors`/`token_bindings` (stopcrane_test.go:96-106).
- Тест: живой (confirm_test.go:53-110 — настоящий `confirm()`; stopcrane_test.go:41-66, 96-106 — «неподтверждённый ход не пишет»); замечание: чужие стадии в тестах подставляют `Confirmation{Decision: confirmed}` вручную (audit_test.go:22, position_test.go:113, feedback_test.go:45, ring_trigger_test.go:21) — изоляция стадий, сама механика тестируется честно.
- Вердикт: работает

работает 10 / формально 5 / отсутствует 1 / расхождение 3

## 2. Стадии решения хода — internal/turn (composition, select, feedback) и internal/selector

#### composition: выбранная композиция (Composition{FamilyPrimary,…}) и инвариант w_family ≤ 0.30
- Заявлено: digest/modules/M-38-internal-turn.md:29 — «выбор драматической композиции и счётчики дрейфа семей»; M-38-internal-turn.md:54 — «нет кандидатов — композиция нулевая»; инвариант w_family ≤ 0.30 объявлен контрактом расчёта (engine/internal/turn/composition.go:127, engine/internal/structural/score.go:75-76)
- Писатель: engine/internal/turn/composition.go:53-82 (compositionStage.Run → st.Composition; пустая композиция — без отказа, :74-76); порог веса — engine/internal/structural/score.go:55-56, 110-111 (w_family > 0.30 → ошибка конфига, composition.go:128-133 откатывается на DefaultConfig)
- Читатель: engine/internal/turn/stages.go:892 (compositionGuide → инструкция Ткача, composition.go:467-478); engine/internal/turn/scenetags.go:70-72 (тег сцены); engine/internal/turn/stages.go:1241 (счётчики дрейфа)
- Прод-вызов: да: webapi handleChatTurn (engine/internal/webapi/handlers_chat.go:129, конвейер :216) → Pipeline.Run → stages() (engine/internal/turn/stages.go:183)
- Наблюдение: журнал turn.composition (composition.go:433-450); приём/позиция/слом ожидания в промпте Ткача
- Тест: живой — engine/internal/turn/composition_test.go:291-357 (полный p.Run), инвариант — engine/internal/structural/score_test.go:90-95
- Вердикт: работает

#### счётчик дрейфа приёмов (family_usage)
- Заявлено: digest/modules/M-38-internal-turn.md:29, :82-84 (таблица family_usage); GLOSSARY.md:72 — Дрейф: `internal/structural/drift.go`; `family_usage`
- Писатель: engine/internal/turn/stages.go:1241 → engine/internal/turn/composition.go:484-496 (commitCompositionUsage) → structural.BumpUsage (engine/internal/structural/drift.go:44); gograph_callers(commitCompositionUsage, no_tests) → (*commitStage).Run, stages.go:1241
- Читатель: engine/internal/turn/composition.go:186-194 (readUsage chapter/book при выборе), :190 (seq = сумма book-счётчиков + 1), :399-409 (запрет семьи при usage_chapter ≥ 3 — engine/internal/structural/drift.go:28)
- Прод-вызов: да: тот же конвейер, путь от handlers_chat.go:216
- Наблюдение: таблица family_usage (upsert scope chapter/book)
- Тест: живой — composition_test.go:326-327, 356-357 (счётчики после p.Run); сид composition_test.go:181-187 накручивает только читаемую сторону, писатель проверен отдельно
- Вердикт: работает

#### select: Path и SelectorDecision
- Заявлено: digest/modules/M-31-internal-selector.md:9-10 (пять путей), :24-25 (`Decision.Encode` пишет в turns.selector_decision); GLOSSARY.md:26 — Селектор
- Писатель: engine/internal/turn/stages.go:669-672 (selectStage.Run: selector.Select → st.Path, st.SawRecommendation, st.SelectorDecision)
- Читатель: engine/internal/turn/stages.go:821 (executeStage: st.Path == pathWeaver), :852-858 (ветка Челнока); engine/internal/turn/stopcrane.go:116-117 (turns.path, turns.selector_decision); engine/internal/turn/audit.go:28-31 (журнал)
- Прод-вызов: да: handlers_chat.go:216 → stages() (stages.go:185 selectStage → :187 executeStage → :199 commitStage)
- Наблюдение: таблица turns (path, selector_decision), ответ игроку (HTTP/WS)
- Тест: живой — engine/internal/selector/selector_test.go:13-128; engine/internal/turn/will_test.go:88-127 (через selectStage)
- Вердикт: работает

#### WillHook (завещание героя)
- Заявлено: digest/modules/M-38-internal-turn.md:16-17 («состояние героя: … тайны, завещание, порог смерти»); правило заялено контрактом прод-кода engine/internal/turn/stages.go:127-128 («завещание — крючок следующей сцены»)
- Писатель: engine/internal/turn/stages.go:1007-1010 (deathStage.Run → saveWill), engine/internal/turn/secrets.go:200-215 (character_layers, слой `will`)
- Читатель: engine/internal/turn/stages.go:653-657 (readWill → st.WillHook, secrets.go:220-238); исполнение: stages.go:664-665 (Repeatable && !WillHook; Emotional || WillHook → правило 5 «5 emotion», selector.go:96-97 → PathWeaver)
- Прод-вызов: да: handlers_chat.go:216 → stages() (stages.go:194 deathStage, :185 selectStage)
- Наблюдение: character_layers (will); turns.selector_decision='5 emotion', turns.path='weaver'
- Тест: живой — will_test.go:12-86 (deathStage пишет завещание), will_test.go:88-127 (selectStage читает и уводит в weaver); пишет прод-функция saveWill, не INSERT
- Вердикт: работает

#### совет Пилы (SawRecommendation → правило 6 Селектора)
- Заявлено: DOCS/03-LIVE-TURN.md:65-67 («Пила советует… Исполнитель совета — код», «Селектор вправе проигнорировать совет»); digest/modules/M-31-internal-selector.md:11-12, 32-34; GLOSSARY.md:27
- Писатель: engine/internal/turn/stages.go:726-748 (selectStage.recommendation → saw.Step), :671 (st.SawRecommendation = RecommendationCode)
- Читатель: engine/internal/selector/selector.go:98-101 (правило 6; его опережают правила 4-5, selector.go:94-97 — «советник, не судья»); engine/internal/turn/stopcrane.go:116-117 (turns.saw_recommendation); engine/internal/turn/audit.go:28-29
- Прод-вызов: да: gograph_callers(Saw.Step, no_tests) → (*selectStage).recommendation, stages.go:738; вход handlers_chat.go:216 → stages.go:173 (NewSaw) → :185 (selectStage{saw: saw})
- Наблюдение: turns.saw_recommendation (0/1/2), turns.path при срабатывании правила 6; журнал turn.saw_recommendation
- Тест: живой — engine/internal/selector/selector_test.go:13-128 (таблица правил, в том числе Saw), engine/internal/selector/saw_test.go:48-220
- Вердикт: работает

#### saw_state: рост/спад/пороги из config.yaml:saw
- Заявлено: digest/modules/M-31-internal-selector.md:29-32 (прирост RiseMin+(RiseMax−RiseMin)·K, пик 0.8, разрядка ×0.35), :16 (чтение секции `saw`); DOCS/03-LIVE-TURN.md:229-231 («нагнетание медленное, разрядка резкая»)
- Писатель: engine/internal/selector/saw.go:255-264 (persist → upsert saw_state), рост и разрядка — saw.go:190-207
- Читатель: engine/internal/selector/saw.go:166-183 (loadThreads при NewSaw — возобновление после перезапуска), :242-251 (recommend: Total против Peak/Flat); пороги — saw.go:50-68 (LoadSawConfig) через engine/internal/turn/scene.go:136-141; дубль чтения для UI — engine/internal/webapi/handlers_coeffs.go:142
- Прод-вызов: да: NewSaw на каждом ходе (stages.go:173), Step → recommend → Select
- Наблюдение: таблица saw_state (character_id, thread_id, value), косвенно turns.saw_recommendation/path
- Тест: живой — saw_test.go:48-220 (рост, пороги, писатель), saw_test.go:225-249 (resume из saw_state через сам писатель, не INSERT)
- Вердикт: работает

#### нить отношений (sawThreadOf) и связь настроения (sawLinkOf)
- Заявлено: DOCS/03-LIVE-TURN.md:233 («эхо… контрапункт; когда какое — решает психотип»), :235 («своя у каждой связи, общая — сумма»); digest/modules/M-31-internal-selector.md:29-31 (множители 1.25/0.75)
- Писатель: engine/internal/turn/scene.go:146-161 (sawThreadOf: нить = названное в реплике лицо, иначе первое именованное), :168-179 (sawLinkOf: expressiveness из psychotype_matrix ≥ 0.5 → эхо)
- Читатель: engine/internal/turn/stages.go:732-736 (selectStage.recommendation → saw.Step(thread, link, mult))
- Прод-вызов: да: та же цепочка, вызов saw.Step — stages.go:738
- Наблюдение: saw_state.thread_id = id NPC; множитель наклона роста Пилы
- Тест: живой — engine/internal/turn/scene_test.go:204-233 (обе функции), saw_test.go:265-300 (множители)
- Вердикт: работает

#### feedback: FeedbackPlan{Level,Streak,SceneID,Reason,Rollback} — мягкая регенерация и откат
- Заявлено: DOCS/03-LIVE-TURN.md:283-284 (1-й дизлайк — мягкая регенерация, на рутине перевыбор; 2-й — откат к сырому ходу), :288; digest/modules/M-38-internal-turn.md:37 (feedback.go — «дизлайки»); GLOSSARY.md:91
- Писатель: engine/internal/turn/feedback.go:79-95 (feedbackStage.Run → st.Feedback), разбор — feedback.go:113-158
- Читатель: engine/internal/turn/stages.go:815-818 (откат: st.Reply = сырой ход игрока), :855-858 (перевыбор банка с тегом «перевыбор», feedback.go:23), :895-899 (regenerationInstruction, feedback.go:62-67, в промпт Ткача)
- Прод-вызов: да: handlers_chat.go:216 → stages() (stages.go:186 feedbackStage → :187 executeStage); gograph_callers(readFeedback, no_tests) → feedbackStage.Run, feedback.go:83
- Наблюдение: журнал turn.feedback (feedback.go:91-94); turns.reply_text = сырой ход при откате; иная фраза/промпт при регенерации
- Тест: живой — feedback_test.go:74-140 (регенерация новым промптом и откат через feedbackStage+executeStage); фикстура истории — INSERT feedback_test.go:16-36 в turns/scenes/scene_signals, чьи прод-писатели живут в stopcrane.go:116 и handlers_chat.go:499-501; перевыбор банка (stages.go:855-858) тестами не покрыт
- Вердикт: работает

#### дизлайки: эскалация при повторных отказах
- Заявлено: DOCS/03-LIVE-TURN.md:283-286 (1-й → регенерация, 2-й → откат, «второй отказ — стоп»), :290; GLOSSARY.md:91
- Писатель: engine/internal/sediment/signal.go:65-88 (DislikeStreak — серию обрывают лайк и пауза; Escalation: ≥2 — rollback); сигнал кладёт webapi engine/internal/webapi/handlers_chat.go:457-506 (POST /api/scene/{id}/signal, INSERT scene_signals :499-501)
- Читатель: engine/internal/turn/feedback.go:142-149 (kinds → Streak → Level)
- Прод-вызов: да: HTTP-сигнал → scene_signals → следующий ход (feedbackStage) → executeStage (stages.go:815-818)
- Наблюдение: журнал turn.feedback level=1/2; ответ отката = реплика игрока
- Тест: живой — feedback_test.go:74-140 (два дизлайка → level 1 и 2), :142-158 (лайк обрывает серию)
- Вердикт: работает

#### Селектор: выбор типа действия (квест через NPC / мелкое происшествие / иное)
- Заявлено: DOCS/03-LIVE-TURN.md:251 («Селектор (бывший Драматург) выбирает тип действия: квест через NPC / мелкое происшествие…»); GLOSSARY.md:26 («планировщик хода: выбирает тип действия…»)
- Писатель: нет — selector.Select выбирает только путь текста (engine/internal/selector/selector.go:86-108); тип действия нигде не вычисляется
- Читатель: нет (grep -rn --include='*.go' «происшеств|квест через» по engine/internal/{turn,selector} без _test — 0 совпадений)
- Прод-вызов: только тесты / отсутствует
- Наблюдение: нет
- Тест: нет
- Вердикт: расхождение

#### Лайк: сдвиг литературных параметров ±15% (шаг 0.02) и толчок сцены к оседанию
- Заявлено: DOCS/03-LIVE-TURN.md:282, :290, :320; GLOSSARY.md:90 («поправка литературных параметров и сигнал оседания»)
- Писатель: нет — handleChatSignal только пишет scene_signals (engine/internal/webapi/handlers_chat.go:499-501); сдвига параметров ±15%/0.02 в коде нет (grep 0.15 / 0.02 / «шагом» по engine — совпадений механики нет)
- Читатель: лайк читается лишь как обрыв серии дизлайков (engine/internal/sediment/signal.go:67-76); на очередь оседания он не влияет — engine/internal/sediment/signal.go:12 («like порядок очереди не меняет»), SignalGate signal.go:92-100 отклоняет только dislike; оседание идёт по закрытию сцены (engine/internal/turn/stages.go:1245-1248)
- Прод-вызов: нет (заявленного эффекта)
- Наблюдение: только строка scene_signals
- Тест: нет (только обрыв серии — feedback_test.go:142-158)
- Вердикт: расхождение

#### Пила как «план варки»: к назревающему пику мастерская готовит сцену заранее
- Заявлено: DOCS/03-LIVE-TURN.md:235 («Пила ещё и план варки…»), :239 («подготовка сцены к пику — мастерская»)
- Писатель: нет от Пилы — заказ гороскопа несёт «прогноз Пилы» константой chatHoroscopeForecast = "echo" (engine/internal/webapi/handlers_chat.go:650-652, :685-689)
- Читатель: нет — значения saw_state/Total мастерская не читает (grep saw_state без _test: только engine/internal/selector/saw.go:170, :260 и карта писателей engine/internal/db/writers.go:111)
- Прод-вызов: только тесты / отсутствует
- Наблюдение: нет («пики Пилы» в ForgePlanEntry.Peaks идут из LLM-гороскопа, engine/internal/workshop/forge_plan.go:42-47, а не из Пилы)
- Тест: нет
- Вердикт: отсутствует

#### Сбой фазы Пилы событием мира (PhaseBreak, событие saw.phase_break)
- Заявлено: DOCS/03-LIVE-TURN.md:231 («События мира иногда сбивают фазу извне»); digest/modules/M-31-internal-selector.md:34-35 (PhaseBreak: все нити пополам и событие saw.phase_break)
- Писатель: engine/internal/selector/saw.go:226-238 (сам метод)
- Читатель: нет — gograph_callers(PhaseBreak, no_tests=true) пуст; grep -rn --include='*.go' без _test: только объявление в saw.go
- Прод-вызов: только тесты (engine/internal/selector/saw_test.go:251)
- Наблюдение: событие saw.phase_break в проде не возникает
- Тест: только тесты вызывают
- Вердикт: отсутствует

#### Заявка M-31: «Пила не подключена к ходу» (selectStage без saw, правило 6 недостижимо, saw_state не читаются)
- Заявлено: digest/modules/M-31-internal-selector.md:60-65 (и :57-59 — «продакшн вызывает две функции»)
- Писатель/Читатель: код противоречит дайджесту — Пила строится и передаётся стадии: engine/internal/turn/stages.go:173 (selector.NewSaw), :185 (selectStage{saw: saw}); saw_state читается при старте (engine/internal/selector/saw.go:170); LoadSawConfig зовут и в проде webapi (engine/internal/webapi/handlers_coeffs.go:142)
- Прод-вызов: да (см. «совет Пилы»)
- Наблюдение: turns.saw_recommendation ненулевой, правило 6 достижимо (selector.go:98-101)
- Тест: живой (saw_test.go:48-249)
- Вердикт: расхождение

#### Модуляция Пилы психотипом: «амплитуду и период модулирует юнгианский психотип (14 метрик)»
- Заявлено: DOCS/03-LIVE-TURN.md:231; ср. digest/modules/M-31-internal-selector.md:29-31 (K = среднее экстраверсии и рациональности) — источники расходятся между собой
- Писатель: engine/internal/selector/saw.go:28-31 (K — только extraversion и rationality из профиля)
- Читатель: saw.go:190-196 (K влияет лишь на наклон роста; амплитуда и период не модулируются — Fall фиксирован saw.go:44, пороги из конфига)
- Прод-вызов: да (цепочка жива), но эффект уже, чем заявлено
- Наблюдение: косвенно saw_state
- Тест: живой (saw_test.go:265-300)
- Вердикт: расхождение

работает 9 / формально 0 / отсутствует 2 / расхождение 4

## 3. Стадии записи мира — internal/turn (timejump, safety, digest, death, finale, commit, body_stats, psychotype, audit)

#### Ночной порог молчания (480 мин)
- Заявлено: DOCS/03-LIVE-TURN.md:266 — «молчание превысило порог ночи (8 ч)» → дайджест возврата «пока тебя не было»; DOCS/MECHANICS.md:691 — «отсутствие не короче порога ночи (480 минут, `NightThresholdMin`)»; DOCS/10-STATION-SETTINGS.md:96 — `time.night_threshold_min` = 480.
- Писатель: engine/internal/turn/timejump.go:26 (`const NightThresholdMin = 480`); решение о сводке — engine/internal/turn/digest.go:49-58 (`buildDigest`: `AbsentMin >= night`).
- Читатель: engine/internal/turn/digest.go:121-127 (`digestStage.Run`); engine/internal/webapi/handlers_chat.go:565-576 (`chatReturnSummary`, независимая сводка для GET /api/state).
- Прод-вызов: да — main → engine/internal/webapi/handlers_chat.go:236 (`Pipeline.Run` из `handleChatTurn`) → стадия `digest` (engine/internal/turn/stages.go:190); GET /api/state → handlers_chat.go:440 (`chatReturnSummary`).
- Наблюдение: событие `events` kind=`digest` (digest.go:73-86), префикс `st.Reply` (digest.go:134-136), поле `return_summary` GET /api/state (handlers_chat.go:121) → engine/web/static/chat.js:542.
- Тест: живой — engine/internal/turn/digest_test.go:146-180 (ночное отсутствие 9 ч даёт сводку и событие digest, короткое — нет).
- Вердикт: работает

#### Коэффициент time.night_threshold_min
- Заявлено: DOCS/10-STATION-SETTINGS.md:96 — «MCP → Коэффициенты | `config.yaml` | `480` | порог ночи, минуты».
- Писатель: engine/internal/webapi/handlers_coeffs.go:237-241 (обновление `time.night_threshold_min` в config.yaml; в engine/config.yaml:176 значение есть).
- Читатель: нет в проде — `LoadTimeConfig` зовут только тесты (engine/internal/turn/timejump_test.go:218, engine/internal/turn/confirm_test.go:185); `digestStage.cfg` не выставляется реестром (engine/internal/turn/stages.go:190), webapi берёт константу (handlers_chat.go:572).
- Прод-вызов: только тесты (парсер timejump.go:400-418); живой путь хода конфиг не читает.
- Наблюдение: config.yaml и ответ GET коэффициентов (handlers_coeffs.go:353-355); поведение порога не меняется — везде константа 480.
- Тест: нет теста прод-эффекта (только парсер, timejump_test.go:218).
- Вердикт: формально

#### Страховочный ответ при отказе слотов (safety/fallback)
- Заявлено: DOCS/03-LIVE-TURN.md:138-140 — «порог молчания (60 секунд, канон)… Челнок подаёт запасную версию… ход доставляется всегда»; digest/modules/M-38-internal-turn.md:41,47,49 — пустой ответ заменяется `fallbackReply`, отказ/незакрытый токен → путь `fallback` и событие `turn.degraded`.
- Писатель: engine/internal/turn/safety.go:16-20 (`safetyStage.Run`: пустой ответ → `fallbackReply`); путь Ткача — engine/internal/turn/stages.go:878, 890-896 (`st.Degraded`, `st.Path = "fallback"`), engine/internal/turn/stream.go:78 и engine/internal/turn/weaver_path.go:55 (`SilenceThreshold = 60s`).
- Читатель: engine/internal/turn/pipeline.go:121-124 (`TurnOutput.ReplyText`) → ответ хода (WS-стрим `turn.stream` и `turns.reply_text`, handlers_chat.go:112) → engine/web/static/chat.js:573-600.
- Прод-вызов: да — main → handlers_chat.go:236 (`Pipeline.Run`) → `executeStage`/`safetyStage` (stages.go:187, 189).
- Наблюдение: непустой ответ игроку всегда, `turns.path='fallback'`/`degraded`, события `turn.degraded`/`turn.fallback` (engine/internal/turn/audit.go:42-45) → экран мониторинга (engine/internal/webapi/handlers_monitor.go:50-57).
- Тест: живой — engine/internal/turn/safety_test.go:67-125 (молчание >60 с и отказ слота дают `fallbackReply` и degraded).
- Вердикт: работает

#### Весть «пока тебя не было» (NewsScene)
- Заявлено: DOCS/03-LIVE-TURN.md:266 — сводка «пока тебя не было», остальное — запаздывающими вестями; DOCS/MECHANICS.md:691 — «выбранная весть может быть подана сценой с диалогом НПС (слот недоступен — весть остаётся текстом)»; DOCS/07-THEATER-AND-WORLD.md:103 — «Весть приходит двумя формами».
- Писатель: engine/internal/turn/digest.go:121-152 (`digestStage.Run`: события `digest`/`news` в events, текст вести в `st.Reply`); сцена вести — engine/internal/turn/news_scene.go:180-215 (`makeNewsScene`: INSERT в `scenes`), вызов digest.go:145-151.
- Читатель: engine/internal/webapi/handlers_chat.go:582-606 (`readChatReturnNews` → `return_news` GET /api/state, handlers_chat.go:441); текст вести — в ответе хода (`st.Reply`) → chat.js. Поле `return_news` UI не рендерит (chat.js:542 — только `return_summary`).
- Прод-вызов: да — handlers_chat.go:236 → стадия `digest` (stages.go:190, сцена включена `DefaultNewsSceneConfig`, news_scene.go:48-50); GET /api/state → `readChatReturnNews`.
- Наблюдение: `events` kind=`news`/`digest`, строка `scenes` (news_scene.go:124-127), суффикс/замена текста в ответе хода → чат UI.
- Тест: живой — engine/internal/turn/digest_test.go:129-235, engine/internal/turn/news_scene_test.go:53+, engine/internal/webapi/handlers_chat_test.go:514-559 (`TestChatStateReturnNewsAfterAbsence`, полный ход); handlers_chat_test.go:460,499 подмешивает события INSERT'ом мимо писателя (читателю, писателя не подменяет).
- Вердикт: работает

#### Пробуждение главы (wakeups)
- Заявлено: GLOSSARY.md:17 — «Пробуждение | Заранее выкованный утренний пакет открытия главы… `wakeups`; `internal/book/wake.go`»; DOCS/03-LIVE-TURN.md:263-264 — две ветки открытия: игрок пишет сразу → «мир отвечает откованным пробуждением», игрок молчит → «таймер 30 секунд, потом день открывается сам, откованным пробуждением»; DOCS/MECHANICS.md:231 («таймер 30 с»).
- Писатель: engine/internal/book/wake.go:237-252 (`EnqueueWakeForge`: INSERT `wakeups` forging + заказ), 259-276 (`ForgeWakeup` → ready); ковку ведёт runner `workshop.KindWakeup` (engine/cmd/tns65/main.go:1172 → `book.RunWakeupOrder`, wake.go:380).
- Читатель: engine/internal/book/wake.go:310-334 (`DeliverWakeup`/`serveWakeup`) → engine/internal/webapi/handlers_chat.go:370-386 (`chelnokWakeup`) → `handleChelnok` (handlers_chat.go:279) → engine/web/static/chat.js:440-455 (`fireChelnok`).
- Прод-вызов: да, но только ветка тишины: main → webapi `handleChelnok` (POST /api/chelnok) → `book.DeliverWakeup`. Ветка «игрок пишет сразу → мир отвечает откованным пробуждением» не выдаёт пробуждение: `handleChatTurn` лишь открывает главу (handlers_chat.go:181) и отвечает обычным конвейером; `DeliverWakeup` из хода не зовётся (grep по engine/internal/turn — пусто). Таймер UI — 60 с (chat.js:36 `CHELNOK_DELAY_MS = 60000`), не 30 с.
- Наблюдение: таблица `wakeups`, текст ответа POST /api/chelnok в чате.
- Тест: живой — engine/internal/book/wake_test.go:79 (`TestWake`), 328 (`TestOpenChapterEnqueuesWakeForge`), 376 (`TestRunWakeupOrder`).
- Вердикт: расхождение

#### Смерть героя: порог 2% и сцена прощания
- Заявлено: DOCS/07-THEATER-AND-WORLD.md:31,35 — «Здоровье героя падает до 2% (рабочее значение)… движок гарантирует сцену прощания»; GLOSSARY.md:89 — «Порог смерти… `internal/turn/secrets.go` (`deathHealthThreshold`)».
- Писатель: engine/internal/turn/secrets.go:106,112 (`deathHealthThreshold = 2`, `deathThresholdHit`); engine/internal/turn/stages.go:998-1026 (`deathStage.Run`: `saveWill` + `saveFinale` + `farewellReply`).
- Читатель: engine/internal/turn/stages.go:1080-1088 (`finaleStage` читает `readFinale`), engine/internal/turn/stages.go:652-658 (`selectStage` читает `readWill` → `WillHook` — крючок сцены); здоровье читает `readHeroHealth` (secrets.go:180).
- Прод-вызов: да — handlers_chat.go:236 (`Pipeline.Run`) → стадия `death` (stages.go:192).
- Наблюдение: ответ хода «Настало время прощания…» (`farewellReply`, secrets.go:108-110) через WS-стрим и `turns.reply_text` → chat.js; слои `character_layers` `will`/`finale`.
- Тест: живой — engine/internal/turn/death_test.go:150-182; сид `seedHeroHealth` (death_test.go:186-197) пишет слой `state`, который прод производит рождением (engine/internal/birth/analysis.go:263-272).
- Вердикт: работает

#### Меню смерти/финала — доставка в UI
- Заявлено: DOCS/07-THEATER-AND-WORLD.md:133 — «Мир спрашивает один раз и ждёт: принять как финал / переиграть / новый мир» (игрок видит меню и выбирает).
- Писатель: engine/internal/turn/stages.go:1034-1036 (`finaleMenuReply`), 1088-1094 (`st.Reply = finaleMenuReply`, `st.Finale`); `farewellReply` — stages.go:1023-1025.
- Читатель: текст — engine/web/static/chat.js:526-540 (`rebuildLog` по `turns.reply_text`); структурированное меню `FinaleMenu` — нет: `TurnOutput` его не несёт (engine/internal/turn/pipeline.go:121-125), GET /api/state не отдаёт (handlers_chat.go:117-125), в engine/web нет упоминаний finale (grep "finale" по engine/web — пусто).
- Прод-вызов: текст меню — да (POST /api/turn → ответ хода); интерактивный выбор — только HTTP POST /api/turn/finale (engine/internal/webapi/routes.go:74 → handlers_finale.go:36), UI этот маршрут не вызывает.
- Наблюдение: текст «Герой завершил путь. Мир спрашивает однажды: …» в чате; состояние меню — только слой `character_layers.finale`.
- Тест: живой по тексту — engine/internal/turn/finale_test.go:15-46 (`st.Reply == finaleMenuReply`).
- Вердикт: формально

#### Финал: принятие / переигровка / новый мир (ChooseFinale)
- Заявлено: DOCS/07-THEATER-AND-WORLD.md:133 — «принять как финал / переиграть / новый мир»; digest/modules/M-38-internal-turn.md:65 — `ChooseFinale` (`internal/webapi/handlers_finale.go:67`, меню финала).
- Писатель: engine/internal/turn/stages.go:1104-1147 (`ChooseFinale`: accept → `book.SaveEpilogue`+`MarkPeak`, replay → `recordPastHeroDeath`, new_world → закрытие меню); 1149-1164 (`recordPastHeroDeath` → `events` kind=`past_hero`).
- Читатель: engine/internal/webapi/handlers_finale.go:36-79 (`handleFinale` → `turn.ChooseFinale`); UI — нет (см. выше), переигровку UI делает иным маршрутом `/api/atlas/worlds/replay` → `birth.Birth` (engine/internal/webapi/handlers_atlas.go:273-287).
- Прод-вызов: да — main → routes.go:74 (POST /api/turn/finale) → `handleFinale` → `ChooseFinale`; открытый финал ставится живым ходом (stages.go:193 `finaleStage`).
- Наблюдение: `book_chapters` (эпилог, kind=epilogue), `book_peaks`, `events` kind=`past_hero`, `character_layers.finale`.
- Тест: живой — engine/internal/turn/finale_test.go:13-120 (цепочка death→finale живьём; пути выбора — с сидом `seedFinaleOpen`, engine/internal/webapi/handlers_finale_test.go:22).
- Вердикт: работает

#### Переигровка «мир-который-помнит»: труп, легенда, ружьё, тайна
- Заявлено: DOCS/07-THEATER-AND-WORLD.md:133 — «прошлый герой остаётся в истории мира: труп или легенда, ружьё и тайна».
- Писатель: engine/internal/turn/stages.go:1149-1164 (`recordPastHeroDeath`: payload только `reason`+`previous_hero`); engine/internal/birth/isekai.go:28-33, 92-103 (`pastHeroPayload` — те же два поля, `recordPastHero`).
- Читатель: нет — никто не читает `past_hero` ради тела/легенды/ружья/тайны (grep `past_hero` — только писатели, birth/isekai.go и stages.go); тайны и ружья (`secrets.Assign`, `RegisterGun`) с прошлой жизнью не связываются.
- Прод-вызов: да для самого события (ChooseFinale replay / atlas replay), но потребителя следа «труп/легенда/ружьё/тайна» нет.
- Наблюдение: только строка `events` kind=`past_hero` с `previous_hero` (строка рождения героя).
- Тест: engine/internal/turn/finale_test.go:104+ («переигровка оставляет прошлого героя в истории мира») проверяет лишь событие past_hero — маскирует отсутствие тела/легенды/ружья/тайны.
- Вердикт: расхождение

#### Коммит хода транзакцией и token_bindings
- Заявлено: digest/modules/M-38-internal-turn.md:42-45 — «В мир пишет только стадия коммита… Коммит — одна транзакция: `turns`, `scenes`, `events`, `vectors`, `token_bindings`, `character_state` — всё или ничего»; GLOSSARY.md:82 — биндер слотов, `token_bindings`.
- Писатель: engine/internal/turn/stopcrane.go:41-92 (`commitTurn`, `h.BeginTx` … всё или ничего), 197-207 (`writeBindings`: INSERT `token_bindings`); стадия — engine/internal/turn/stages.go:194 (`commitStage`).
- Читатель: engine/internal/workshop/sediment_run.go:220-232 (`loadSceneBindings`: `SELECT token, character_id FROM token_bindings WHERE scene_id = ?`) — привязки уходят в оседание; тип потребителя — engine/internal/sediment/clean.go:32 (`Binding`).
- Прод-вызов: да — handlers_chat.go:236 → `commitStage` (stages.go:194) → `commitTurn`; чтение — воркер мастерской → engine/internal/workshop/sediment_run.go:64,72 (`RunSedimentOrder`).
- Наблюдение: строки `turns`/`scenes`/`events`/`vectors`/`token_bindings`/`character_state` одной транзакции; откат проверяется крючком `failTable` (stopcrane.go:52-88).
- Тест: живой — engine/internal/turn/stopcrane_test.go:88 (`TestStopCrane` — откат по каждой таблице), 182, 327, 365.
- Вердикт: работает

#### Кандидаты оседания (SedimentCandidate)
- Заявлено: DOCS/03-LIVE-TURN.md:248,257 — «неиспользованные ветки не выбрасываются — кандидаты в оседание… согласившаяся ветка не выброшена, она кандидат в оседание».
- Писатель: engine/internal/turn/stages.go:837-840 и 871-874 (`st.Candidates` — невошедшие ветки bank/weaver), engine/internal/turn/stream.go:148-150 (промах гороскопа); постановка — engine/internal/turn/stream.go:162-168 (`queueSedimentCandidates` → `workshop.Enqueue` kind=`sediment`).
- Читатель: engine/internal/workshop/sediment_run.go:72 (`RunSedimentOrder`; падение заказов уже проверено другим аудитом) — кандидат существует только строкой `workshop_queue` (stream.go:94-96).
- Прод-вызов: да — handlers_chat.go:236 → `commitStage` → `queueSedimentCandidates` (stages.go:1252) и handlers_chat.go:248 → `turn.MatchSceneHoroscope` (stream.go:152).
- Наблюдение: строки `workshop_queue` kind=`sediment` (payload — `SedimentCandidate` с тегами сцены).
- Тест: живой — engine/internal/turn/stream_test.go:259-311 (полный конвейер → заказ в `workshop_queue` с тегами).
- Вердикт: работает

#### Статы тела героя (body_stats)
- Заявлено: DOCS/MECHANICS.md:747 — «восемь статов тела… двигаются по часам мира стадией `bodyStatsStage`… Падение здоровья на 15 и больше… пишет событие `body_stats`… здоровье ниже 50 или усталость от 60 — строку телесного состояния в `TurnState.BodyState` для рамки сцены».
- Писатель: engine/internal/turn/body_stats_move.go:112-134 (`bodyStatsStage.Run`), 224-239 (`writeHeroStateMove` — слой `state`), 242-258 (`writeBodyStatsEvent` — `events` kind=`body_stats`).
- Читатель: здоровье — engine/internal/turn/secrets.go:180 (`readHeroHealth`) → `deathStage` (stages.go:999) и engine/internal/webapi/handlers_chat.go:832-854 (`readChatHero` → GET /api/state, telegram engine/internal/webapi/telegram_commands.go:221); остальные семь статов и `TurnState.BodyState` — нет: `BodyState` только заполняется (body_stats_move.go:124,131, поле stages.go:141-143) и нигде не читается (grep `BodyState` по engine — только эти места), рамка сцены `SceneFrame` статов не несёт (engine/internal/turn/prepath.go:673-683).
- Прод-вызов: да для движения и события — handlers_chat.go:236 → стадия `body_stats` (stages.go:195); заявленного потребителя «для рамки сцены» нет.
- Наблюдение: слой `character_layers.state` (с `applied_min`), событие `body_stats` при падении здоровья ≥15 (body_stats_move.go:133), здоровье в GET /api/state (`health`).
- Тест: движение — живой (engine/internal/turn/body_stats_move_test.go:195-212, `seedBodyState` сеет слой `state`, который прод пишет рождением, birth/analysis.go:263-272); строка `BodyState` в рамку сцены не тестировалась нигде.
- Вердикт: расхождение

#### Дрейф психотипа (EMA) → Пила
- Заявлено: DOCS/MECHANICS.md:163 — «Подстройка психотипа (механика №39)… EMA `m' = m·0.75 + s·0.25` со сдвигом не больше ±0.10… за ход — 1–2 метрики (`engine/internal/turn/psychotype_drift.go`)»; связь с Пилой — DOCS/03-LIVE-TURN.md:231 («амплитуду и период модулирует юнгианский психотип») и DOCS/MECHANICS.md:163 (множитель наклона по весу `expressiveness`).
- Писатель: engine/internal/turn/psychotype_drift.go:106-125 (`psychotypeDriftStage.Run`), 214-235 (`writeProfileMetrics` — `character_layers.profile`), 237-255 (`writePsychotypeMatrix` — `world_meta.psychotype_matrix`).
- Читатель: engine/internal/turn/pipeline.go:146 (`psychotype.Read`) → engine/internal/turn/scene.go:168-176 (`sawLinkOf`: вес `expressiveness` → тип связи и множитель) → engine/internal/turn/stages.go:736-738 (`saw.Step(thread, link, mult)` в `selectStage`); канал в K(profile) (engine/internal/selector/saw.go:33-37) дрейф не питает — K берёт `extraversion`/`rationality`, их дрейф не двигает.
- Прод-вызов: да — handlers_chat.go:236 → стадия `psychotype` (stages.go:196) на каждом ходе; потребление — та же цепочка `selectStage` → Пила → `turns.saw_recommendation`/`selector_decision`.
- Наблюдение: `character_layers.profile` (метрики), `world_meta.psychotype_matrix`; сдвиг влияет на рекомендацию Пилы и выбор пути (записи `turns`, аудит).
- Тест: живой — engine/internal/turn/psychotype_drift_test.go:88-110 (прогон через `Pipeline.Run`, метрики читаются из слоя); сид профиля INSERT'ом — слой, который прод пишет рождением (engine/internal/birth/analysis.go:255-260).
- Вердикт: работает

#### Аудит хода (audit)
- Заявлено: digest/modules/M-38-internal-turn.md:18 — «Наблюдаемость: событие на каждую стадию и строка аудита на каждый ход»; engine/internal/turn/audit.go:5-8 (рекомендация Пилы, решение Селектора, путь, доверие, латентность; `turn.degraded`, `turn.fallback`).
- Писатель: engine/internal/turn/audit.go:24-45 (`auditStage.Run` → `journal.Logger.Event`); стадия — engine/internal/turn/stages.go:197.
- Читатель: engine/internal/webapi/handlers_monitor.go:48-58 (`bindMonitorJournal`: `turn.degraded` → WS-топик `monitor`) и handlers_monitor.go:98,296-308 (`readMonitorJournal` → `journal_tail`/`degradations` GET /api/monitor); файл журнала `state/journal/engine.log` (engine/cmd/tns65/main.go:160).
- Прод-вызов: да — handlers_chat.go:236 → `auditStage` на каждом ходе; чтение — GET /api/monitor (engine/internal/webapi/routes.go:135 → `handleMonitor`) → экран «Настройки» (engine/web/static/app.js:2911).
- Наблюдение: JSON-строки событий `turn.*` в `state/journal/engine.log`, блок `journal_tail` и WS-события мониторинга; поля хода в `turns` пишет коммит (stopcrane.go:98-105).
- Тест: живой — engine/internal/turn/audit_test.go:78-110 (журнал содержит все события аудита, поля `turns` заполнены).
- Вердикт: работает

работает 9 / формально 2 / отсутствует 0 / расхождение 3

## 4. Банк и смыслы — internal/bank, internal/senses

#### Выбор записи банка по тегам сцены без LLM (бюджет 100 мс)
- Заявлено: DOCS/03-LIVE-TURN.md:58 — «вариант из банка: подобрать фразу надсмотрщика с тегами»; DOCS/03-LIVE-TURN.md:130-133 — строка с тегами, 0 вызовов модели, миллисекунды; digest/modules/M-06-internal-bank.md:9-11 — выбор по наибольшему числу совпавших тегов, при равенстве меньший id; digest/modules/M-06-internal-bank.md:18-19 — бюджет 100 мс, превышение — ошибка и заглушка.
- Писатель: engine/internal/bank/bank.go:620 (selectRecord), engine/internal/bank/bank.go:657 (selectRecordSQL), engine/internal/bank/bank.go:468-497 (PickContext: дедлайн Budget и проверка elapsed), Budget — engine/internal/bank/bank.go:38.
- Читатель: engine/internal/turn/stages.go:858-864 (executeStage → PickContext/PickSceneContext), engine/internal/webapi/handlers_chat.go:317-319 (chelnokText → Pick).
- Прод-вызов: да: engine/cmd/tns65/main.go:235 (webapi.New) → engine/internal/webapi/routes.go:73 (POST /api/turn) → engine/internal/webapi/handlers_chat.go:221-235 (turn.Pipeline.Run) → engine/internal/turn/stages.go:843-864; и routes.go:75 (POST /api/chelnok) → handlers_chat.go:279-298.
- Наблюдение: turns.path='bank' и turns.reply_text в world(name).db; HTTP POST /api/chelnok — JSON {text, source:"bank"}; перебитие бюджета → ErrBudget → заглушка engine/internal/turn/stages.go:878.
- Тест: живой — engine/e2e/int5_routine_test.go:21-92 (реальный бинарь, path=bank, ноль внешних вызовов слота, latency < 2000 мс); engine/internal/bank/bank_test.go:86; бюджет — engine/internal/bank/state_test.go:191.
- Вердикт: работает

#### Виды записей bank_pool: routine / drama / fallback
- Заявлено: digest/modules/M-06-internal-bank.md:69 — kind ∈ routine/drama/fallback; DOCS/03-LIVE-TURN.md:163-168 — банки двойной природы: рутина (готовые фразы) и драма-формы (слоты заполняет Ткач).
- Писатель: routine — engine/internal/birth/seed.go:96, engine/internal/workshop/forge_book.go:122, engine/internal/workshop/epoch.go:21; drama — engine/internal/workshop/style.go:23,273, engine/internal/workshop/forge_pipeline.go:23,163,193; fallback — писателя нет (grep "'fallback'" по прод-коду: только путь Селектора engine/internal/selector/selector.go:16 и compose-лог engine/internal/workshop/compose.go:131).
- Читатель: engine/internal/bank/bank.go:699 (selectDefault различает только routine против остальных); иного учёта kind нет.
- Прод-вызов: да — ковка (main → workshop/forge) и выбор (см. «Выбор записи банка»).
- Наблюдение: bank_pool.kind (CHECK — engine/internal/db/schema/literary/0001_init.sql:3); роль «заглушки fallback» играет константа engine/internal/turn/stages.go:148 (fallbackReply) в обход bank_pool.
- Тест: живой для routine/drama (engine/internal/bank/bank_test.go:65); fallback не проверяется — нет писателя.
- Вердикт: формально

#### Уровни доверия 0–2 и их влияние на выбор записи
- Заявлено: engine/internal/db/schema/literary/0001_init.sql:7-8 — trust_level 0 (снятый) / 1 (непроверенный, оседание) / 2 (проверенный); DOCS/04-WORKSHOP.md:95 — «Высокий уровень … пускает осевшее во все три роли сразу. Низкий уровень … напрямую игроку никогда»; digest/modules/M-06-internal-bank.md:70 — trust_level среди полей bank_pool.
- Писатель: все INSERT bank_pool пишут trust_level=2 — engine/internal/birth/seed.go:96, engine/internal/workshop/epoch.go:213, engine/internal/workshop/style.go:274, engine/internal/workshop/forge_pipeline.go:164 (RemeltScene: оседание trust=1 сразу «поднимается» до 2), :194; уровень 1 живёт только в sediment_scene (engine/internal/sediment/write.go:66-67).
- Читатель: на выбор банка — нет: selectRecord/selectRecordSQL/selectDefault (engine/internal/bank/bank.go:620-707) trust_level не читают; единственный читатель — engine/internal/workshop/epoch.go:250 (ReadEpochReference), и его поле TrustLevel в прод-коде не потребляется (только engine/internal/workshop/epoch_test.go:117).
- Прод-вызов: запись — да (ковка); влияния на выбор записи банка — нет.
- Наблюдение: колонка bank_pool.trust_level (на практике всегда 2, шкала мертва).
- Тест: нет (все фикстуры *_test пишут trust=2; влияние уровня на выбор не проверяется).
- Вердикт: формально

#### usage_count: рост при выдаче и влияние на следующий выбор
- Заявлено: digest/modules/M-06-internal-bank.md:12-13 — дефолт сцены без совпадений: рутина с наименьшим счётчиком применений; digest/modules/M-06-internal-bank.md:88-89 — долг «мёртвый счётчик применений» (устарел: D-113 реализован).
- Писатель: engine/internal/bank/bank.go:605-611 (recordUsage: UPDATE bank_pool SET usage_count = usage_count + 1), включение — bank.go:440-444 (WithUsageWriter); прод-хэндлы писателя — engine/internal/turn/stages.go:167 (p.BankWriter ← engine/internal/webapi/handlers_chat.go:205-221, OpenWriterAs(..., db.WriterForge)) и engine/internal/webapi/handlers_chat.go:307-314; вызовы роста — bank.go:488, 568.
- Читатель: engine/internal/bank/bank.go:695-707 (selectDefault: ORDER BY usage_count ASC) — влияет только на дефолт без пересечения тегов.
- Прод-вызов: да: POST /api/turn → executeStage → PickContext/PickSceneContext → recordUsage; POST /api/chelnok → Pick → recordUsage.
- Наблюдение: bank_pool.usage_count растёт; следующий дефолт берёт наименее использованную рутину.
- Тест: живой — engine/internal/bank/state_test.go:104-138 (рост через Pick+WithUsageWriter, затем дефолт берёт запись с usage_count=0); engine/internal/bank/bank_test.go:110 подставляет usage_count=5 прямым UPDATE — вход выбора, не подмена эффекта механики.
- Вердикт: работает

#### Кэш узоров сцен: построение и потребление
- Заявлено: digest/modules/M-06-internal-bank.md:16-17 — кэш узоров отдаёт повторный запрос без обращения к базе (PickScene), :29 — pattern_test.go; digest/modules/M-06-internal-bank.md:56-59 помечает кэш «тёмным» без прод-вызовов — это утверждение устарело и кодом опровергнуто.
- Писатель: engine/internal/bank/bank.go:539-568 (PickSceneContext: промах → pickForm → Remember), bank.go:176-192 (Remember с вытеснением по числу попаданий, D-115).
- Читатель: engine/internal/bank/bank.go:544-552 (Lookup при повторе, рост счётчика), engine/internal/turn/bankbinder.go:71-79 (PatternKnown && PatternHits → repeatable) → engine/internal/turn/stages.go:664 (Repeatable в решение Селектора).
- Прод-вызов: да: POST /api/turn → Pipeline.Run → engine/internal/turn/stages.go:862 (PickSceneContext на пути Челнока) и stages.go:664 (решение «Ткач или Челнок»).
- Наблюдение: повторная сцена отдаёт ту же форму без чтения пула (turns.reply_text), Селектор берёт путь bank без слота генерации.
- Тест: живой — engine/internal/bank/pattern_test.go:41-110, engine/internal/bank/state_test.go:39-66, engine/internal/turn/bankbinder_test.go:113.
- Вердикт: работает

#### Окно недавних тегов против повторов (recentWindow = 3)
- Заявлено: digest/modules/M-06-internal-bank.md:14-15 — тот же набор тегов в окне последних выборов отдаёт ту же запись без чтения базы, recentWindow = 3.
- Писатель: engine/internal/bank/bank.go:255-266 (Recent.remember с обрезкой до recentWindow), bank.go:515-525 (pickForm: lookup → selectRecord → remember); константа — bank.go:42.
- Читатель: engine/internal/bank/bank.go:517-519 (lookup в начале выбора) — окно внутреннее, внешних читателей нет.
- Прод-вызов: да: PickContext (engine/internal/turn/stages.go:858,864; engine/internal/webapi/handlers_chat.go:317) → pick → pickForm.
- Наблюдение: повторный ход с теми же тегами отдаёт тот же текст (engine/e2e/int5_routine_test.go:67-73 — same_record=true; turns.reply_text).
- Тест: живой — engine/internal/bank/state_test.go:71-100 (окно общее на процесс, отдаёт форму без чтения базы), engine/e2e/int5_routine_test.go:67-73.
- Вердикт: работает

#### Биндер слотов: подстановка фактов мира (имена, цены, места) в заготовку
- Заявлено: DOCS/03-LIVE-TURN.md:170-172 — чтение банка и подстановку фактов ведёт код (Челнок, биндер слотов), имя торговца и цена подставлены из мира; DOCS/03-LIVE-TURN.md:176-181 — таблица токенов [NPCname]/[PLACE]/…; GLOSSARY.md:82 — «Биндер слотов: подстановка лиц и мест … код без LLM»; digest/modules/M-06-internal-bank.md:20-21 — форма против фактов. Противоположное утверждение digest/modules/M-06-internal-bank.md:61-63 («в продакшне нет ни одной реализации Binder») устарело.
- Писатель: engine/internal/turn/bankbinder.go:36-42 (BankBinder.Bind → SlotBinder.Bind / stripUnboundTokens), engine/internal/turn/slots.go:108 (SlotBinder.Bind), engine/internal/bank/bank.go:711-716 (bind при каждой отдаче; кэш хранит форму без фактов).
- Читатель: engine/internal/turn/stages.go:867 (st.Reply = rec.Text), engine/internal/webapi/handlers_chat.go:317-319 (HTTP-текст Челнока).
- Прод-вызов: да: POST /api/turn → stages.go:862 bankScene (bankbinder.go:56-65 Attach: труппа реплики + место героя) → bind; POST /api/chelnok → handlers_chat.go:324-348 (chelnokBinder: труппа и место из world(name).db) → Pick → bind.
- Наблюдение: текст ответа с закрытыми токенами (turns.reply_text, chelnokResponse.text); привязки записей банка не сохраняются (bankbinder.go:40 передаёт 0,0 и отбрасывает Binding), арки пишут token_bindings на коммите — engine/internal/turn/stopcrane.go:200-201.
- Тест: живой — engine/internal/turn/bankbinder_test.go:12-67, engine/internal/webapi/handlers_chat_test.go:1323-1382.
- Вердикт: работает

#### Выдача пробуждения главы (wakeup) при пустом банке
- Заявлено: DOCS/03-LIVE-TURN.md:263-264 — мир отвечает откованным пробуждением, при пассивности таймер 30 с открывает день тем же текстом; DOCS/03-LIVE-TURN.md:274 — выдача кодом, без генерации; GLOSSARY.md:17 — пробуждение как заранее выкованный пакет открытия главы. Ветка «именно при пустом банке» заявлена комментарием кода engine/internal/webapi/handlers_chat.go:44-47,276-277 (п.13, CB-01.3).
- Писатель: engine/internal/webapi/handlers_chat.go:301-321 (chelnokText: банк не дал записи → chelnokWakeup), handlers_chat.go:366-385 (chelnokWakeup → book.DeliverWakeup).
- Читатель: engine/internal/webapi/handlers_chat.go:279-298 (handleChelnok отдаёт chelnokResponse{Text, Source:"wakeup"}).
- Прод-вызов: да: engine/cmd/tns65/main.go:235 → engine/internal/webapi/routes.go:75 (POST /api/chelnok) → handleChelnok → chelnokText → chelnokWakeup → engine/internal/book/wake.go:310 (DeliverWakeup).
- Наблюдение: HTTP JSON source="wakeup"; текст заготовки главы из world(name).db (писатель ковки — engine/internal/book/wake.go:259 ForgeWakeup).
- Тест: живой — engine/internal/webapi/handlers_chat_test.go:1387-1415 (без банка и без заготовки — source=wakeup и пустой текст; после book.ForgeWakeup — текст отдаётся).
- Вердикт: работает

#### senses: разбор омонимов по словарю с окном ±12 токенов и потребители результата
- Заявлено: digest/modules/M-32-internal-senses.md:26-32 — окно ±12 токенов (WindowRadius) в пределах абзаца, триггерный счёт + вектор, решение при MinScore 1.0 и MinMargin 0.5; digest/modules/M-32-internal-senses.md:65-66 — Resolve/ResolveWithVectors зовутся из deepread; DOCS/03-LIVE-TURN.md:210 — словарь главнее вектора при расхождении.
- Писатель: engine/internal/senses/senses.go:186-204 (Resolve/resolve → decide), senses.go:212-225 (window: ±WindowRadius по строке Line, сам омоним исключён), senses.go:24 (WindowRadius = 12), senses.go:270-273 (пороги MinScore/MinMargin); векторный вклад — engine/internal/senses/vectors.go:212-241 (ResolveWithVectors, centroidOf).
- Читатель: engine/internal/deepread/senses.go:139 (senseMarks → ResolveWithVectors), engine/internal/deepread/senses_dispute.go:178 (BuildSenseDisputes → Resolve), engine/internal/deepread/salience.go:177,187 (senseAllows снимает вклад омонима, решённого в другую категорию) → engine/internal/turn/scenetags.go:100 (TagChunksWithSenses → теги сцены) → выбор банка (engine/internal/turn/stages.go:858-864).
- Прод-вызов: да, два: живой ход — engine/cmd/tns65/main.go:235 → routes.go:73 (POST /api/turn) → engine/internal/turn/stages.go:984-985 (sceneTags) → scenetags.go:80-117 → deepread → senses (теги питают выбор bank_pool); разбор книги — engine/internal/workshop/forge_book.go:152 (deepread.RunPipeline) → engine/internal/deepread/run.go:323 (BuildSenseDisputes).
- Наблюдение: теги сцены и выбор записи (turns.path/reply_text); итог спорных смыслов — forge_log kind='deepread_sense' (engine/internal/deepread/senses_dispute.go:679,698).
- Тест: живой — engine/internal/senses/senses_test.go:108,212, engine/internal/turn/scenetags_test.go.
- Вердикт: работает

#### Перевыбор другой фразы из банка при дизлайке на рутине
- Заявлено: DOCS/03-LIVE-TURN.md:283 — «дизлайк, 1-й подряд … на рутине — мгновенный перевыбор другой фразы из банка»; DOCS/03-LIVE-TURN.md:288-290 — перевыбор на рутине ведёт Челнок, 0 LLM.
- Писатель: engine/internal/turn/stages.go:855-858 (Feedback.Regenerating() → PickContext с тегом feedbackTag), engine/internal/turn/feedback.go:21-23 (feedbackTag «перевыбор» меняет ключ окна повторяемости), feedback.go:53-60 (Regenerating).
- Читатель: engine/internal/turn/stages.go:867 (st.Reply = rec.Text) → коммит и ответ игроку.
- Прод-вызов: да: engine/internal/webapi/routes.go:73 (POST /api/turn) → feedbackStage (engine/internal/turn/feedback.go:74-90, читает scene_signals) → executeStage (stages.go:855).
- Наблюдение: turns.reply_text с иной фразой, путь bank; событие журнала turn.feedback (feedback.go:17,83-87).
- Тест: нет (grep 'перевыбор' по engine/**/*_test.go — пусто; engine/internal/turn/feedback_test.go проверяет только план эскалации).
- Вердикт: работает

#### Страховка молчания Ткача записью из банка
- Заявлено: DOCS/03-LIVE-TURN.md:138-140 — «Ткач не ответил или упал внешний слот → Челнок подаёт запасную версию сцены из банка страховок»; DOCS/MECHANICS.md:21 — «Ткач молчит дольше порога → Челнок подаёт запасную версию».
- Писатель: записи из bank_pool никто не выбирает; отдаётся константа engine/internal/turn/stages.go:148 (fallbackReply «Мир слушает, но пока не находит ответа…»).
- Читатель: engine/internal/turn/weaver_path.go:79-105 (streamWeaver: молчание/отказ слота → return fallback) и engine/internal/turn/stages.go:828-839 (degraded → st.Reply = константа, Path=fallback); путь Челнока при этом не вызывается (банк в этом контуре не участвует).
- Прод-вызов: да, но мимо банка: POST /api/turn → executeStage (path=weaver) → weaverReply → streamScene (engine/internal/turn/stream.go:67-88) → streamWeaver.
- Наблюдение: turns.reply_text = константа, turns.path = 'fallback' (stages.go:836-838), событие turn.slot_degraded (stages.go:833).
- Тест: маскирует engine/internal/turn/safety_test.go:78-174 — закрепляет отдачу переданной константы вместо записи банка страховок.
- Вердикт: расхождение

#### Мгновенная подкладка «заготовка сенсорики из банка»
- Заявлено: DOCS/03-LIVE-TURN.md:103-105 — «заготовка сенсорики из банка, 0 LLM, выдана мгновенно»; DOCS/03-LIVE-TURN.md:113 — заготовки из банка держат внимание игрока под живой генерацией.
- Писатель: engine/internal/turn/stream.go:36-51 (underlayPortions: первое предложение закрытого промпта сцены + константа underlayHook); bank_pool не читается вообще.
- Читатель: engine/internal/turn/stream.go:71 (streamScene отдаёт порции underlay), engine/internal/turn/stages.go:922-933 (weaverReply копит underlay и склеивает с живым текстом).
- Прод-вызов: да: POST /api/turn → executeStage (path=weaver) → weaverReply → streamScene.
- Наблюдение: черновики WS-топика turn.stream (handlers_chat.go:233-235 OnChunk) и текст ответа (underlay + проза).
- Тест: живой для кода подкладки (engine/internal/turn/stream_test.go), но закрепляет источник «промпт + константа», а не банк.
- Вердикт: расхождение

работает 8 / формально 2 / отсутствует 0 / расхождение 2

## 5. Мастерская: очередь и конвейеры — internal/workshop

#### Очередь workshop_queue: жизнь заказа (дедуп по ключу, not_before, attempts, чекпойнт исхода)
- Заявлено: DOCS/04-WORKSHOP.md:34-36 — работа режется на шаги и живёт в очереди; digest/modules/M-41-internal-workshop.md:10-11 — постановка только queued, привязка вида к слоту; M-41:14-15 — воркер раз в минуту берёт один допустимый заказ, исполняет и закрывает исходом; M-41:50 — «снаружи заказ создаётся только queued»
- Писатель: engine/internal/workshop/queue.go:201-220 (enqueueKeyed: INSERT queued, attempts=0, key, not_before=now+kindDelay; ON CONFLICT(key) WHERE status IN ('queued','running') DO NOTHING + частичный UNIQUE engine/internal/db/schema/world/0016_workshop_queue_fields.sql:14-15); engine/internal/workshop/scheduler.go:299-308 (markRunning: running, attempts+1), scheduler.go:312-330 (markFinished: done/failed + checkpoint_json); engine/internal/workshop/queue.go:228-234 (Cancel → cancelled); scheduler.go:192-209 (Prune: удаление done/failed старше 7 суток)
- Читатель: engine/internal/workshop/scheduler.go:127-166 (next: SELECT queued по not_before<=(now) ORDER BY not_before, created_at, id — единственный порядок выбора); payload читают engine/internal/workshop/forge_plan.go:241-262, engine/internal/workshop/horoscope.go:146-170, engine/internal/webapi/handlers_chat.go:707-720
- Прод-вызов: да: engine/cmd/tns65/main.go:965 (тик 1 мин) → main.go:1007 tick → main.go:1029 w.sched.Run → engine/internal/workshop/scheduler.go:212 runOne → executor (scheduler.go:236-300) → markRunning/markFinished; путь от входа — воркер мастерской ядра (main.go:987 run)
- Наблюдение: таблица world.db workshop_queue (status, attempts, started_at/finished_at, checkpoint_json), world.db model_bindings (bindSlot queue.go:316-328); событие журнала workshop.order_failed (scheduler.go:333-342)
- Тест: живой — engine/internal/workshop/queue_test.go, scheduler_test.go (прямые INSERT в workshop_queue повторяют состояние Enqueue, прод-производимое)
- Вердикт: работает

#### Очередь: приоритеты видов и возобновление шагов
- Заявлено: DOCS/04-WORKSHOP.md:38-44 — «Приоритеты в очереди заданы конструктивно: 1. Пробуждение… 2. Сцены к пикам… 3. Гороскоп… 4. Пополнение банков последним»; DOCS/04-WORKSHOP.md:36 — «Каждая работа продолжается с места остановки… следующий шаг ставится в очередь до следующей паузы… работа, не умеющая продолжаться с места остановки, в очередь не ставится»; digest/modules/M-41-internal-workshop.md:10 — «приоритеты видов»
- Писатель: приоритета нет вовсе — колонки priority и step удалены миграцией engine/internal/db/schema/world/0017_workshop_queue_drop.sql:5-6 («Порядок очереди задаёт not_before, а ступень паузы — вид заказа (min_idle)»); resumable=0 на каждой постановке (engine/internal/workshop/queue.go:208, engine/internal/workshop/editor_queue.go:43-44); checkpoint_json только пишется (engine/internal/workshop/scheduler.go:327)
- Читатель: нет — Order.Checkpoint загружается (scheduler.go:134,154), но ни один исполнитель его не читает; RequeueAllowed (scheduler.go:54) не имеет вызовов; grep -rn --include='*.go' 'checkpoint_json|RequeueAllowed' — только определения и запись/чтение в scheduler.go
- Прод-вызов: только тесты (функции возобновления не зовутся); порядок — FIFO (scheduler.go:138-140), приоритет пробуждения ничем не обеспечен
- Наблюдение: нет внешнего эффекта приоритета/возобновления; заказ исполняется за один прогон (runOne scheduler.go:212-233), возврат игрока не прерывает исполнение (MarkActive scheduler.go:104-106 лишь сбрасывает таймер)
- Тест: маскирует engine/internal/workshop/forge_plan_test.go:201-222 (заказы с targets/шагами вставляются руками, прод их не производит)
- Вердикт: расхождение

#### Пороги простоя 10 мин / 1 ч / 3 ч (и ночь 8 ч)
- Заявлено: DOCS/04-WORKSHOP.md:21-26 — ступени: ≥10 мин — «механика без прозы: план варки, векторы, коллизии, выбор из банков, преднабор промптов», >1 ч — «более сложная ковка», >3 ч — «проработка новых NPC, глубокие заготовки», >8 ч после конца главы — ночь; digest/modules/M-41-internal-workshop.md:12-13 — «допустимость заказа решают вес (light/heavy) и признак прозы»; GLOSSARY.md:13-14 — Пауза/Ночь (кодовый идентификатор `PauseNight` — в коде такого нет, есть NightWindow)
- Писатель: engine/internal/workshop/scheduler.go:22-25 — kindMinIdle: KindForgePlan=10 мин (строка 23), KindStyle=1 ч (строка 24); scheduler.go:28 — defaultMinIdle=3 ч на остальные 9 видов; engine/internal/workshop/pause.go:11-14 (nightWindowIdle=8 ч, heavyWindowIdle=3 ч), pause.go:17-24 (NightWindow/HeavyWindow)
- Читатель: engine/internal/workshop/scheduler.go:158-160 (idle < minIdle(vida) → заказ пропускается); engine/cmd/tns65/main.go:1016-1020 (night/heavy окна тика)
- Прод-вызов: да: путь от main.go:1029 sched.Run; распределение видов: 10 мин — только forge_plan; 1 ч — только style; 3 ч — analysis, complement, horoscope, pythia, edit, epoch, sediment, ring, wakeup; весов light/heavy и признака прозы в коде нет (grep light|heavy|prose|weight по internal/workshop — только heavyWindow для постановки complement, complement.go:50-52)
- Наблюдение: допуск/пропуск строк workshop_queue (status меняется только у допущенных)
- Тест: живой — engine/internal/workshop/scheduler_test.go (гейт min_idle), pause_test.go
- Вердикт: расхождение

#### forge_plan: план ковки книги и цели заготовок (~10 мин)
- Заявлено: DOCS/04-WORKSHOP.md:23 — «план варки» на ступени 10 мин; DOCS/04-WORKSHOP.md:45 — «день варит вечер, ночь варит утро и завтра… Спрос на заготовки — 2–5 в день… Дальнюю заготовку варят только при свободной очереди»; digest/modules/M-41-internal-workshop.md:33 — «analysis и forge_plan рождения, запись в world_meta»; M-41:37 — «суточный план ковки и снятие лишних заготовок»; DOCS/04-WORKSHOP.md:135 — «гороскопы… кормят очередь ковки» (темы и пики плана)
- Писатель: постановка — engine/internal/workshop/queue.go:251-280 (EnqueueBirthOrders, дедуп-ключ queue.go:238) из engine/internal/birth/birth.go:546 при рождении; исполнение — engine/internal/workshop/birth_orders.go:61-94 (ExecuteBirthOrders: промпт forgePlanPrompt birth_orders.go:159-176 → слот → INSERT world_meta 'forge_plan' birth_orders.go:81-82); план окна — engine/internal/workshop/forge_plan.go:137-169 (ApplyForgePlan, вызов engine/cmd/tns65/main.go:1026)
- Читатель: нет — ключ world_meta 'forge_plan' не читается (grep -rn --include='*.go' 'MetaKeyForgePlan|"forge_plan"' — только определения birth_orders.go:18,49); planTargetsFromOrder (forge_plan.go:241-262) читает payload заказа forge_plan, но прод-постановка кладёт {"kind":"forge_plan"} без targets (queue.go:262-275) → restrict() ничего не сужает; заготовок с ForgeBlank.Target в проде никто не ставит (grep '"target"|ForgeBlank' вне forge_plan.go — пусто) → Admit/Cancel (forge_plan.go:97-105,163) не срабатывают
- Прод-вызов: да по цепочке постановки/исполнения (birth.go:546 → main.go:1029 → ExecuteBirthOrders), но результат — мёртвый груз; ApplyForgePlan зовётся на пустом наборе заготовок
- Наблюдение: строка world.db world_meta('forge_plan'); журнал forge_log не пишется
- Тест: маскирует engine/internal/workshop/forge_plan_test.go:201-222 (INSERT заказов с targets, которых прод не производит)
- Вердикт: формально

#### Судьбы всех видов реестра workshop_queue
- Заявлено: digest/modules/M-41-internal-workshop.md:29 (реестр видов в queue.go), M-41:65-70 (живые подсистемы), M-41:76-77 — «Стиль и справочник эпохи: исполнители зарегистрированы, но заказы KindStyle и KindEpoch никто не ставит»; M-41:81-82 — «WriteComplementCard… карточка доковки в characters не пишется»
- Писатель: реестр видов — engine/internal/workshop/queue.go:24-43 (11 видов); судьбы: analysis — ставит EnqueueBirthOrders (queue.go:251) и engine/internal/turn/timejump.go:369 (скачок времени, jumpOrderKind=KindAnalysis timejump.go:31), исполняет ExecuteBirthOrders (birth_orders.go:61); forge_plan — ставит EnqueueBirthOrders (queue.go:251), исполняет ExecuteBirthOrders → world_meta (без потребителя); complement — ставит EnsureComplementDemand (complement.go:86 из main.go:1048), исполняет RunComplementOrder (order_runner.go:191); horoscope — ставит EnsureHoroscopeOrder (horoscope.go:103 из engine/internal/webapi/handlers_chat.go:685), исполняет RunHoroscopeOrder (order_runner.go:130); pythia — постановщика в очереди нет (прогон идёт прямым вызовом main.go:1053); edit — ставит EnqueueEditorTask (editor_queue.go:31 из engine/internal/book/chapter.go:297,412), исполняет book.RunEditOrder (engine/internal/book/editor_runner.go:18, реестр main.go:1173); epoch — ставит EnsureEpochDemand (order_runner.go:94 из main.go:1064), исполняет RunEpochOrder (order_runner.go:162); style — ставит EnsureStyleDemand (order_runner.go:110 из main.go:1067), исполняет RunStyleOrder (order_runner.go:174); sediment — ставят engine/internal/turn/stream.go:164 и turn/stages.go:839,873, исполняет NewSedimentRunner (main.go:1192); ring — постановщика нет (шаг кольца идёт мимо очереди, main.go:1074); wakeup — ставит EnqueueWakeForge (engine/internal/book/wake.go:237 из wake.go:209), исполняет book.RunWakeupOrder (wake.go:380, реестр main.go:1172)
- Читатель: complement — hasCardForArc (complement.go:204) и пачка characters; edit — writeEditorResult (editor.go:62 → book_text/book_chapters.digest) + гейт публикации book.Process (editor_runner.go:36); wakeup — DeliverWakeup (wake.go:310); epoch — ReadEpochReference (epoch.go:249) без прод-вызовов; style — нет; forge_plan — нет; analysis — birth.StoreAnalysis (engine/internal/birth/analysis.go:226)
- Прод-вызов: да — живые пути от main.go:1007 (tick воркера) и engine/internal/webapi/handlers_chat.go (horoscope, edit/wakeup через закрытие/открытие главы); постановщик и исполнитель в проде есть у analysis, forge_plan, complement, horoscope, edit, epoch, style, sediment, wakeup; нет у pythia и ring (см. предыдущий аудит)
- Наблюдение: world.db workshop_queue (все виды), world.db characters (complement), world.db wakeups (wakeup), literary.db bank_pool (epoch/style), world.db world_meta (analysis/forge_plan)
- Тест: живой по большинству видов (queue_test.go, order-тесты по пакам); см. отдельные записи про маскировки forge_plan_test.go и sediment_run_test.go
- Вердикт: расхождение

#### Заказ complement — доковка пачки карточками персонажей
- Заявлено: DOCS/04-WORKSHOP.md:75 — «доковка персонажей пачки по требованию (ступень 3 паузы)»; DOCS/04-WORKSHOP.md:150 — «доковка новых карточек в паузу»; digest/modules/M-41-internal-workshop.md:21-22,69 — доукомплектация EnsureComplementDemand; M-41:81-82 — «WriteComplementCard… карточка доковки в characters не пишется» (устарело: см. писателя)
- Писатель: engine/internal/workshop/complement.go:86-108 (EnsureComplementDemand: тяжёлое окно + открытая сцена + арка без карточки → Enqueue complement.go:75) из engine/cmd/tns65/main.go:1048; исполнение — engine/internal/workshop/order_runner.go:191-216 (RunComplementOrder → RunForgeCard complement.go:269 → WriteComplementCardIfAbsent order_runner.go:205 → WriteComplementCard complement.go:315-326 INSERT characters; ReconcileComplement order_runner.go:212 → complement.go:113-… снятие закрытого спроса)
- Читатель: engine/internal/workshop/complement.go:204-212 (hasCardForArc — сверка спроса), далее строки characters потребляет живой ход (пачка/Труппа)
- Прод-вызов: да: main.go:1007 tick → main.go:1048 ensureComplementDemand → main.go:1029 sched.Run → runOne → RunComplementOrder (реестр main.go:1171, order_runner.go:49)
- Наблюдение: world.db characters (card_json), literary.db forge_log kind='forge-card' (complement.go:296-302), статусы workshop_queue
- Тест: живой — engine/internal/workshop/complement_test.go (INSERT characters test-суррогатом WriteComplementCard — состояние прод-производимое)
- Вердикт: работает

#### Заказ edit — пакетная редактура главы
- Заявлено: digest/modules/M-41-internal-workshop.md:18-19,39,67 — «Литературная обработка главы: пакетная правка… постановка в очередь», «правка (Validate, EnqueueEditorTask)»; GLOSSARY.md:32 — Редактор
- Писатель: постановка — engine/internal/workshop/editor_queue.go:31-49 (EnqueueEditorTask, INSERT queued) из engine/internal/book/chapter.go:297 (Close главы) и chapter.go:412 (автозакрытие); исполнение — engine/internal/book/editor_runner.go:18-40 (RunEditOrder, реестр main.go:1173) → engine/internal/workshop/editor_queue.go:89-103 (RunEditorTask) → engine/internal/workshop/editor.go:62-103 (EditChapter: правки с Цензором правок + дайджест) → writeEditorResult (book_text edited_by='editor', book_chapters.digest)
- Читатель: book.Process (editor_runner.go:36, гейт публикации с эмбеддером), далее отредактированную версию читают экспорт/UI (internal/book/export.go:148,203)
- Прод-вызов: да: закрытие главы (internal/turn путь хода → book.Chapter.Close) → очередь → main.go:1029 sched.Run → RunEditOrder
- Наблюдение: world.db book_text (новая версия), book_chapters.digest, статусы workshop_queue
- Тест: живой — engine/internal/workshop/editor_test.go, editor_queue_test.go, internal/book/edits_test.go
- Вердикт: работает

#### Заказ wakeup — ковка пробуждения главы
- Заявлено: GLOSSARY.md:17 — «Пробуждение — заранее выкованный утренний пакет открытия главы»; DOCS/04-WORKSHOP.md:13 — «первым сообщением видит откованное пробуждение — без ожидания генерации»; DOCS/04-WORKSHOP.md:40 — «Пробуждение следующей главы — высший приоритет, дедлайн утро. Не успело — срабатывает запасной путь: живая генерация»; DOCS/04-WORKSHOP.md:47 — «в 22:40… пробуждение уже отковано»
- Писатель: постановка — engine/internal/book/wake.go:237-253 (EnqueueWakeForge: wakeups status='forging' + Enqueue KindWakeup) из wake.go:209 — при открытии главы (OpenChapter wake.go:160), не в вечернем окне; исполнение — engine/internal/book/wake.go:380-412 (RunWakeupOrder, реестр main.go:1172) → ForgeWakeup (wake.go:259, гейт HasHooks) → wakeups ready
- Читатель: engine/internal/book/wake.go:332-360 (serveWakeup: готовое — из wakeups, непрогретое — живая генерация слотом) из DeliverWakeup (wake.go:310) ← engine/internal/webapi/handlers_chat.go:381 (chelnokWakeup)
- Прод-вызов: да, но тайминг ломает заявленное: постановка идёт при открытии главы (wake.go:209), порог простоя wakeup — 3 ч (scheduler.go:28 defaultMinIdle), а подача — через ~1 мин тишины (handlers_chat.go:277,367-385) живым запасным путём; ночью следующая глава ещё не создана, ковать заранее нечего; «высший приоритет» не обеспечен (см. запись о приоритетах)
- Наблюдение: world.db wakeups (status forging→ready, delivered_at), ответ UI/чата с текстом пробуждения
- Тест: живой — engine/internal/book/wake_test.go (обе подачи через ForgeWakeup/DeliverWakeup), но сценарий «заранее выкованного пробуждения» тестами не покрыт
- Вердикт: расхождение

#### Заказ epoch — справочник эпохи
- Заявлено: DOCS/04-WORKSHOP.md:75 — «справочник эпохи» в работе Гефеста; DOCS/04-WORKSHOP.md:77 — «Словарная цензура стоит только на выходе гороскопа (W-13.9) и справочника эпохи (W-19)»; digest/modules/M-41-internal-workshop.md:42,76-77 — «Стиль и справочник эпохи: исполнители зарегистрированы, но заказы KindStyle и KindEpoch никто не ставит»
- Писатель: engine/internal/workshop/order_runner.go:94-104 (EnsureEpochDemand: эпоха из описания мира, дедуп-ключ queue.go:239 → Enqueue) из engine/cmd/tns65/main.go:1064; исполнение — order_runner.go:162-171 (RunEpochOrder) → engine/internal/workshop/epoch.go:119 (ForgeEpoch) → writeEpochRecord epoch.go:208-218 (INSERT bank_pool kind=epoch, tags='epoch', trust_level=2)
- Читатель: нет — engine/internal/workshop/epoch.go:249-266 (ReadEpochReference, «вход для Летописца») не имеет прод-вызовов (grep -rn ReadEpochReference — только определение; gograph_callers — пусто); тег 'epoch' не является сценическим тегом выбора Челнока (internal/bank/bank.go:83-89)
- Прод-вызов: да до записи (main.go:1007 tick → main.go:1064 → sched.Run → RunEpochOrder → bank_pool), но потребления результата нет; против digest M-41:76-77 — заказ ставится
- Наблюдение: literary.db bank_pool (tags='epoch')
- Тест: живой — engine/internal/workshop/epoch_test.go (INSERT world_meta 'description' — состояние, производимое рождением)
- Вердикт: формально

#### Заказ style — фоновая стилизация
- Заявлено: digest/modules/M-41-internal-workshop.md:42 — «complement.go, epoch.go, style.go | доковка карточки, эпоха, стиль»; M-41:76-77 — исполнитель зарегистрирован, «заказы KindStyle никто не ставит»; смежное — DOCS/04-WORKSHOP.md:95 «средний слой стилизаций на ровных участках»
- Писатель: engine/internal/workshop/order_runner.go:110-127 (EnsureStyleDemand: черновик из world_meta prologue/description, дедуп-ключ queue.go:240 → Enqueue) из engine/cmd/tns65/main.go:1067; исполнение — order_runner.go:174-187 (RunStyleOrder) → engine/internal/workshop/style.go:238 (StylizeClassic) → writeStyleRecord style.go:265-280 (INSERT bank_pool tags='style', trust_level=2)
- Читатель: нет — тег 'style' не входит в теги сцены выбора банка (internal/bank/bank.go:83-89), иных читателей bank_pool по tags='style' нет (grep '"style"' по internal/bank, internal/turn, internal/selector — пусто)
- Прод-вызов: да до записи (main.go:1067 → RunStyleOrder → bank_pool), потребления нет; против digest M-41:76-77 — заказ ставится
- Наблюдение: literary.db bank_pool (tags='style')
- Тест: живой — engine/internal/workshop/style_test.go
- Вердикт: формально

#### Гороскоп: issue → ветки → сверка при живом ходе → подача
- Заявлено: DOCS/04-WORKSHOP.md:129 — гороскоп Пифии: «ветки ответа, прогноз Пилы, темы варки», живёт до смены темы; DOCS/04-WORKSHOP.md:131 — «ранние векторы набора сверяются с гороскопом, совпало — готовая ветка подаётся мгновенно»; DOCS/04-WORKSHOP.md:133 — «провалился — не форсировать… та идёт в кандидаты оседания», «Гороскоп куёт Гефест по заказу Пифии»; DOCS/04-WORKSHOP.md:137 — пример: ветка «игрок уходит — ветка преследования» «подается мгновенно»; GLOSSARY.md:69 — Гороскоп; digest/modules/M-41-internal-workshop.md:20,40,68
- Писатель: постановка — engine/internal/webapi/handlers_chat.go:673-691 (ensureHoroscopeOrder при смене темы сцены; payload: карта игрока chatPythiaMap handlers_chat.go:655-669, прогноз всегда echo handlers_chat.go:650-652 — «контрапункт ставит планировщик» нигде не ставится); исполнение — engine/internal/workshop/order_runner.go:130-143 (RunHoroscopeOrder) → engine/internal/workshop/horoscope.go:203-295 (RunHoroscopeForge: слот + цензура W-13.9 + векторы probe_text) → INSERT horoscope_issue + forge_log + vectors (horoscope.go:249-286)
- Читатель: engine/internal/turn/stream.go:134-158 (MatchSceneHoroscope: HasHoroscope → EarlyVectors → MatchHoroscope engine/internal/workshop/horoscope_match.go:69-140 → BankText horoscope_match.go:165-188) ← engine/internal/webapi/handlers_chat.go:250-258 (broadcastTurnChunk — WS-ответ); промах — queueSedimentCandidates (stream.go:155-160)
- Прод-вызов: да: webapi handleChat → handlers_chat.go:250 (сверка на живом ходе) и :265 (постановка заказа); исполнение — main.go:1029 sched.Run → RunHoroscopeOrder
- Наблюдение: literary.db horoscope_issue, world.db vectors (owner_table='horoscope_issue'), WS-чанки готовой bank_ref-ветки; событие журнала workshop.horoscope_match (handlers_chat.go:251-254)
- Тест: живой — engine/internal/workshop/horoscope_test.go, horoscope_match_test.go:111,164 (INSERT horoscope_issue/bank_pool повторяет писателя RunHoroscopeForge — состояние прод-производимое); непотребление веток weaver_prompt тестами не ловится
- Вердикт: расхождение

#### Ночной профиль игрока (Пифия): player_atlas
- Заявлено: DOCS/04-WORKSHOP.md:129,135 — «карта игрока — атлас… копится ночами из паттернов», «Карта игрока живёт в world(name).db»; GLOSSARY.md:67 — Карта игрока (player_atlas, pythia.go); digest/modules/M-41-internal-workshop.md:21,41,68 — «Ночная карта игрока (Пифия), детект манипуляции», «Пифия (RunNightPythia)»
- Писатель: engine/internal/workshop/pythia.go:123-133 (RunNightPythia: только в ночном окне, день = MAX(book_chapters.day)) из engine/cmd/tns65/main.go:1053 (тик воркера); RunPythia pythia.go:61-117 (слот + детект манипуляции) → writePlayerAtlas pythia.go:244-280 (INSERT player_atlas) + writePythiaLog/writeManipulationLog pythia.go:283-303 (forge_log)
- Читатель: engine/internal/webapi/handlers_chat.go:655-669 (chatPythiaMap → payload гороскопа), engine/internal/turn/composition.go:323-329 (readPlayerInterest), engine/internal/book/claim.go:394-396
- Прод-вызов: да: main.go:1007 tick → main.go:1053 RunNightPythia (ночное окно NightWindow pause.go:17) → player_atlas (вне очереди; вид KindPythia не используется — см. предыдущий аудит)
- Наблюдение: world.db player_atlas (day, theme, mood, interest, psychotype, habits), literary.db forge_log kind='pythia' и 'manipulation'
- Тест: живой — engine/internal/workshop/pythia_test.go (world_meta.hero_birth и characters id 0 пишутся как при рождении — состояние прод-производимое)
- Вердикт: работает

#### Гефест: переплавка осадка trust 1→2 в bank_pool (теги сцены)
- Заявлено: DOCS/04-WORKSHOP.md:75 — «переплавка оседших сцен в формы со слотами»; DOCS/04-WORKSHOP.md:81 — «Форма ложится в literary.db без цензуры… банк хранит форму, мир хранит факты»; GLOSSARY.md:30 — Гефест (forge.go: банки, переплавка осевшего, гороскопы); GLOSSARY.md:53 — Оседание
- Писатель: engine/internal/workshop/forge_pipeline.go:131-175 (RemeltScene: принимает sediment_scene с trust_level=1, пишет bank_pool kind='drama', trust_level=2, origin='sediment:<id>', tags из аргумента); вызов — engine/internal/workshop/sediment_run.go:106-115 (только при исходе SedimentWrite и вердикте clean) → remeltSedimented sediment_run.go:133-139 (отдельный хэндл forge, теги из payload заказа D-080)
- Читатель: запись банка с тегами сцены читает Челнок (internal/bank/bank.go:344,408-…) и bank_ref-ветки гороскопа (engine/internal/workshop/horoscope_match.go:175-182); теги кладёт живой ход — engine/internal/turn/stages.go:839,847 (sceneTags)
- Прод-вызов: цепочка подключена (заказ sediment из turn/stages.go:839 → main.go:1029 → sedimentRunner main.go:1192 → RunSedimentOrder), но срабатывает только на исходе «write» конвейера оседания; конвейер отбивает сцену статусом open (internal/sediment/pipeline.go:84-86), и по установленному аудитом факту заказы sediment в проде падают на status='open' — переплавка не выполняется
- Наблюдение: literary.db bank_pool (trust_level=2, tags); при отказе — событие журнала workshop.remelt (sediment_run.go:107-114)
- Тест: маскирует engine/internal/workshop/sediment_run_test.go:30 (сцена руками INSERT со status='closed' — прод такого состояния на момент заказа не даёт) и engine/internal/workshop/forge_pipeline_test.go:183-193 (sediment_scene с trust_level=1 вставляется прямым INSERT в обход конвейера)
- Вердикт: формально

#### Конвейер ковки: делексификация → проверка фактов → запись банка
- Заявлено: digest/modules/M-41-internal-workshop.md:36 — «forge_pipeline.go | делексификация, факты, запись банка, переплавка»; GLOSSARY.md:49 — Ковка (forge.go, forge_pipeline.go); DOCS/04-WORKSHOP.md:89-95 — конвейер «очистка от фактов → дедуп → авто-критик → уровень доверия» (оседание), DOCS/04-WORKSHOP.md:77-81 — вырезание имён/цен в слоты при переплавке
- Писатель: engine/internal/workshop/forge_pipeline.go:52-63 (Delexify → sediment.Clean), :69-92 (ForgeBankRecord: идемпотентность по origin → Delexify:82 → FactCheck:87 → writeBankRecord:91), :97-123 (FactCheck: имена по characters, места по places, расхождения → forge_log task='fact_check'), :181-206 (writeBankRecord: INSERT bank_pool trust_level=2 с шестью колонками композиции)
- Читатель: выкованные записи bank_pool читает Челнок (internal/bank/bank.go) и композицию — internal/turn/composition.go:219
- Прод-вызов: да: engine/internal/webapi/handlers_mcp.go:707 (ForgeBookSpec → swarm.LaunchContext) → engine/cmd/tns65/main.go:1408-1409 (swarm-task forge-book) → main.go:1445-1524 (runForgeBookTask) → engine/internal/workshop/forge_book.go:69-135 (RunForgeBook) → compose.go:139-155 (ForgeComposition) → ForgeBankRecord; все ступени (делексификация, факты, запись) вызываются на этом пути; ступень «переплавка» — см. запись «Гефест» (в проде не срабатывает)
- Наблюдение: literary.db bank_pool (origin='forge-book:<id>:<n>'), book_chunk/book_scene, vectors (owner_table='bank_pool'); forge_log kind='forge-book', task='fact_check', status='mismatch' (forge_pipeline.go:240-251)
- Тест: живой — engine/internal/workshop/forge_pipeline_test.go, forge_book_test.go (персонажи/места пишутся как прод-писателем; маскировка относится только к переплавке, см. выше)
- Вердикт: работает

работает 5 / формально 4 / отсутствует 0 / расхождение 5

## 6. Оседание и книга — internal/sediment, internal/book

#### Префильтр сцен (W-04.7)
- Заявлено: DOCS/04-WORKSHOP.md:146 — «Оседание | источник пряжи; Паганель — префильтр»; digest/modules/M-30-internal-sediment.md:68-70 — «Префильтр Паганеля не подключён… исход prefiltered недостижим» (устарело, см. прод-вызов); критерий отсева — engine/internal/paganel/prefilter.go:13-14 (только география: места из places и player_map, без смысловой оценки).
- Писатель: engine/internal/paganel/prefilter.go:80 (`Keep`: пропуск, если хоть одно известное место есть в прозе, иначе отсев), сбор множества мест — paganel/prefilter.go:21-71; точка вызова — engine/internal/sediment/pipeline.go:78.
- Читатель: engine/internal/sediment/pipeline.go:78-81 (первая ступень конвейера, отсев до очистки); исход заказа — engine/internal/workshop/sediment_run.go:38-42 (`SedimentPrefiltered`).
- Прод-вызов: да: engine/cmd/tns65/main.go:1315 (`buildWorldPrefilter` → `paganel.NewPrefilter`) → main.go:1190 (`sediment.NewPipeline(..., prefilter)`) → main.go:1193 (`SetSedimentRunner`) → engine/internal/workshop/scheduler.go:254-263 → engine/internal/workshop/sediment_run.go:68 (`RunSedimentOrder`) → pipeline.go:78.
- Наблюдение: событие журнала `sediment.prefiltered` (engine/internal/sediment/journal.go:10, pipeline.go:79), исход `prefiltered` в журнале заказа (sediment_run.go:107-111); строка `sediment_scene` не создаётся.
- Тест: живой (engine/internal/sediment/prefilter_test.go:25-109).
- Вердикт: работает

#### Очистка от имён ({NAME}-слоты)
- Заявлено: DOCS/04-WORKSHOP.md:95 — «вырезает значения, подставленные движком (имена, вещи, цены, места), и ставит на их место слоты»; digest/modules/M-30-internal-sediment.md:13-14 — заполнители из закрытого набора; GLOSSARY.md:46 — слот-токены оседания.
- Писатель: engine/internal/sediment/clean.go:44 (`Clean`), реестр токенов `{NAME}/{THING}/{PRICE}/{PLACE}` — engine/internal/sediment/slots.go:9-13, соответствие биндеру — slots.go:28-33; длинные значения раньше коротких — clean.go:68-72, замена по границам слова — clean.go:93-117.
- Читатель: engine/internal/sediment/pipeline.go:88 (конвейер оседания); engine/internal/workshop/forge_pipeline.go:51 (`Delexify` при ковке банка).
- Прод-вызов: да: main.go:1190-1193 → scheduler → sediment_run.go:98 (`pipeline.Run`) → pipeline.go:88; ветка ковки — engine/internal/workshop/forge_pipeline.go:91 (`ForgeBankRecord` → `Delexify`).
- Наблюдение: `sediment_scene.cleaned_text` и `slots` (engine/internal/sediment/write.go:66), текст `bank_pool` при переплавке/ковке (forge_pipeline.go:163,193).
- Тест: живой (engine/internal/sediment/golden_clean_test.go, clean_test.go — золотые образцы testdata/golden).
- Вердикт: работает

#### Авто-критик LLM: вердикт и влияние на доверие
- Заявлено: DOCS/04-WORKSHOP.md:95 — «Вердикт авто-критика — уровень доверия. Высокий уровень (проверки чисты, лайк или без замечаний) пускает осевшее во все три роли сразу. Низкий уровень… оставляет только черновик для Ткача»; DOCS/04-WORKSHOP.md:97 — три роли (страховка, стилизация, черновик); digest/modules/M-30-internal-sediment.md:15,42-43.
- Писатель: engine/internal/sediment/autocritic.go:122 (`Autocritic`; вердикты clean/issues/degraded — autocritic.go:26-30, строгий разбор autocritic.go:205-221); вердикт пишется колонкой `sediment_scene.verdict` (engine/internal/sediment/write.go:66), уровень доверия пишется тем же вызовом как константа 1 (write.go:68).
- Читатель: engine/internal/workshop/sediment_run.go:110 (`ws.Verdict == VerdictClean` → переплавка Гефестом, sediment_run.go:110-118); других читателей вердикта нет (grep `verdict` по turn/workshop/webapi — только эта строка).
- Прод-вызов: да: путь оседания (main.go:1193 → scheduler → sediment_run.go:98 → pipeline.go:94 → write.go:66; гейт переплавки — sediment_run.go:110).
- Наблюдение: журнал `sediment.autocritic.verdict|degraded` (journal.go:12-13); при clean — строка `bank_pool` trust_level=2 (forge_pipeline.go:163-164).
- Тест: живой (engine/internal/sediment/autocritic_test.go, pipeline_test.go с fakeAutocriticSlot).
- Вердикт: расхождение — вердикт не задаёт уровень доверия (`trust_level` всегда 1, write.go:68), «три роли» и «черновик для Ткача» не реализованы: переплавка даёт одну строку `bank_pool` kind='drama' без `family_primary` (forge_pipeline.go:23,163-164), которую отбор композиции не берёт (engine/internal/turn/composition.go:220), а при вердикте issues строка `sediment_scene` остаётся без единого читателя.

#### Дедупликация по смыслу (cos ≥ 0.85)
- Заявлено: DOCS/04-WORKSHOP.md:95 — «Дедуп по смыслу не принимает сцену, говорящую то же, что уже лежит по ключу» (порядок «очистка → дедуп → авто-критик» там же против кода «очистка → авто-критик → дедуп»); digest/modules/M-30-internal-sediment.md:16 — порог косинусной близости; там же :63-64,91-92 — «дедуп фактически выключен (вектор не сохраняется)… порог из конфигурации не читается» (устарело, см. прод-вызов).
- Писатель: engine/internal/sediment/dedup.go:38 (`IsDuplicate`, cosine ≥ threshold), порог 0.85 — dedup.go:16-19, из config.yaml — dedup.go:22-34 + engine/cmd/tns65/main.go:1333-1338 (`wireSedimentSettings`); сам вектор пишется в `vectors` — engine/internal/sediment/pipeline.go:154-167 (`writeVector`).
- Читатель: engine/internal/sediment/pipeline.go:105 — сравнение против `loadExistingVectors` (pipeline.go:181-207: все векторы `owner_table='sediment_scene'`).
- Прод-вызов: да: путь оседания (pipeline.go:96-107, запись вектора pipeline.go:111).
- Наблюдение: журнал `sediment.dedup`/`sediment.dup_skip` (journal.go:14-15); дубль — строки `sediment_scene` нет (ErrDuplicate, pipeline.go:106-108).
- Тест: живой (e2e/int12_workshop_test.go:208,272-316; engine/internal/sediment/pipeline_test.go:80-104 засевает вектор вручную — состояние прод-производимо через `writeVector`).
- Вердикт: работает

#### Цензор осадка
- Заявлено: digest/modules/M-30-internal-sediment.md:7-8 — «пропускает через словарный фильтр»; M-30:52 (инвариант 7: «Цензор стоит перед вставкой; отказ — ErrCensorReject, строка не создаётся»); GLOSSARY.md:33 — Цензор.
- Писатель: engine/internal/sediment/write.go:40-47 (`Write`: `cen.Check` → `ErrCensorReject`); прод-чекер — engine/cmd/tns65/main.go:1296-1302 (`packCensor` → `censor.Check` по словарю пакета языка мира).
- Читатель: engine/internal/sediment/pipeline.go:118-123 (отказ: откат вектора + журнал).
- Прод-вызов: да: путь оседания (pipeline.go:118).
- Наблюдение: строка `sediment_scene` не создаётся; событие `sediment.censor_reject` (journal.go:16, pipeline.go:120-121).
- Тест: нет — ветка отказа не покрыта: все тесты internal/sediment идут с `fakeCensor{ok:true}` (engine/internal/sediment/write_test.go:54,89,109,133,155; pipeline_test.go:136).
- Вердикт: работает

#### Уровень доверия: запись 1 и подъём до 2
- Заявлено: digest/modules/M-30-internal-sediment.md:50-51 (инвариант 6: писатель оседания ставит `TrustLevelUnchecked` (1), `TrustLevelVerified` (2) выставить не может); DOCS/04-WORKSHOP.md:79 — «Запись идёт через уровни доверия»; шкала — engine/internal/sediment/write.go:15-17 (0 снятый, 1 непроверенный, 2 проверенный «сид и подъём Гефестом»).
- Писатель: engine/internal/sediment/write.go:45-49 (`ErrTrustEscalation` при trust=2 в записи), write.go:66,68 (всегда 1); подъём делает Гефест — engine/internal/workshop/forge_pipeline.go:131-167 (`RemeltScene`: новая строка `bank_pool` с `trust_level=2`, forge_pipeline.go:163-164; сама строка `sediment_scene` остаётся 1 — UPDATE trust_level в коде нет).
- Читатель: engine/internal/workshop/sediment_run.go:110-118 (переплавляется только trust=1; иначе `ErrRemeltNotUnchecked`, forge_pipeline.go:146-148).
- Прод-вызов: да: pipeline.go:118 (`Write`) → sediment_run.go:110 → `remeltSedimented` (sediment_run.go:132-140) → `RemeltScene`; вызов `NewSedimentRunner` — main.go:1193.
- Наблюдение: `sediment_scene.trust_level=1` (write.go:66); `bank_pool.trust_level=2` при вердикте clean (forge_pipeline.go:163-164).
- Тест: живой (engine/internal/sediment/write_test.go:109-118 — ErrTrustEscalation; engine/internal/workshop/forge_pipeline_test.go:180-199 засевает `sediment_scene` вручную — состояние прод-производимо).
- Вердикт: работает («подъём» — копией в `bank_pool`, не обновлением строки оседания)

#### Сигналы игрока и дизлайк-гейт
- Заявлено: digest/modules/M-30-internal-sediment.md:17-18 — «дизлайк — отказ до очистки, серия дизлайков — уровни эскалации».
- Писатель: engine/internal/sediment/signal.go:94 (`SignalGate`), :67 (`DislikeStreak`), :80 (`Escalation`); сами сигналы пишет core (signal.go:26-27 — оседание только читает `scene_signals`).
- Читатель: engine/internal/workshop/sediment_run.go:87-96 (отказ до конвейера); эскалацию читает engine/internal/turn/feedback.go:147-150.
- Прод-вызов: да: путь оседания (sediment_run.go:87-96) и стадия обратной связи хода (feedback.go:147-150, журнал turn.feedback — feedback.go:18-19).
- Наблюдение: исход заказа `workshop.sediment` (sediment_run.go:107-111), событие `turn.feedback`; строка `sediment_scene` при дизлайке не создаётся.
- Тест: живой (engine/internal/sediment/signal_test.go, signal_escalation_test.go).
- Вердикт: работает

#### Жизненный цикл главы и закрытие по сну
- Заявлено: GLOSSARY.md:16 — «сон закрывает главу и сессию»; DOCS/04-WORKSHOP.md:13 — «завершает главу репликой сна»; digest/modules/M-08-internal-book.md:49-53 (инварианты: публикация после закрытия; молчание не закрывает — 20 ч); M-08:68-69 называет `Chapter.Close`/`DetectClose` тёмными (устарело, см. прод-вызов). Реальный ход статусов: open → closed → processing → published (M-08:13; engine/internal/book/publish_gate.go:146-149,182-185).
- Писатель: engine/internal/book/chapter.go:259 (`DetectClose`: сон/обморок по лексикону), :285 (`Close`: closed + сессия + сборка версии 1 + заказ редактуры, chapter.go:285-298), :372 (`AutoClose`, лимит 20 ч — chapter.go:354-356).
- Читатель: engine/internal/turn/stages.go:519-536 (`closeChapterOnSleep` → флаг `ChapterClosed` и короткий ответ), :1232-1236 и :1272-1281 (закрытие после коммита хода); engine/internal/webapi/handlers_chat.go:168 (`AutoClose` до прихода игрока).
- Прод-вызов: да: POST /api/turn → стадия prepath (stages.go:461) → `DetectClose` (stages.go:523) → commitStage (stages.go:1234) → `ch.Close` (stages.go:1281).
- Наблюдение: `book_chapters.status` open→closed (chapter.go:320-322), `sessions.ended_at`, `book_text` версия 1, заказ edit в `workshop_queue` (chapter.go:296).
- Тест: живой (engine/internal/turn/prepath_test.go:204-248; engine/internal/book/chapter_test.go:143-158,283-288).
- Вердикт: работает

#### Дайджест главы (5–6 предложений)
- Заявлено: digest/modules/M-08-internal-book.md:15,32,54 — «дайджест 5–6 предложений»; GLOSSARY.md:92.
- Писатель: engine/internal/workshop/editor.go:127-138 (`writeEditorResult`: `book_chapters.digest` после проверки 5–6, editor.go:128; сплиттер/проверка — engine/internal/workshop/digest_validate.go:50); дублирующий путь `book.BuildDigest`/`WriteDigest` (engine/internal/book/digest.go:96,72) в прод не зовётся.
- Читатель: engine/internal/book/publish_gate.go:77 (условие гейта), engine/internal/book/window.go:139-155 (полоса дайджеста окна), engine/internal/webapi/handlers_book.go:164 (GET /api/book/digest).
- Прод-вызов: да: закрытие главы ставит заказ edit (chapter.go:296) → main.go:1173 (`runners[KindEdit]=book.RunEditOrder`) → engine/internal/book/editor_runner.go:18-38 (`workshop.RunEditorTask` → `EditChapter` editor.go:62 → `askEditorSummary` editor.go:284 → `writeEditorResult`).
- Наблюдение: `book_chapters.digest`; HTTP-ответ GET /api/book/digest.
- Тест: живой по прод-пути (engine/internal/workshop/editor_test.go); engine/internal/book/digest_test.go тренирует тёмную ветку `book.BuildDigest`.
- Вердикт: работает

#### Пробуждение (wake): утренний текст и доставка
- Заявлено: GLOSSARY.md:17 — «утренний пакет открытия главы: три последних хода, статы, портрет, положение»; digest/modules/M-08-internal-book.md:20-21,30,52 — заранее выкованный нейтральный текст, таймер пассивного открытия, запрет крючков; DOCS/04-WORKSHOP.md:13,40 — откованное пробуждение, приоритет 1 и живой запасной путь.
- Писатель: engine/internal/book/wake.go:259 (`ForgeWakeup`, гейт крючков `HasHooks` wake.go:62-66), :380 (`RunWakeupOrder`), :237 (`EnqueueWakeForge`, ставится при открытии главы — wake.go:207-210).
- Читатель: engine/internal/book/wake.go:331-360 (`serveWakeup`), :310 (`DeliverWakeup`) ← engine/internal/webapi/handlers_chat.go:381 (`chelnokWakeup`).
- Прод-вызов: да, частично: ковка — main.go:1172 (`runners[KindWakeup]`) → `RunWakeupOrder`; подача — POST /api/chelnok → handlers_chat.go:381 (пассивное открытие Челноком; таймер 30 с обходится `chelnokClock`, handlers_chat.go:50-58). При реплике игрока глава открывается без подачи пробуждения (handlers_chat.go:176-184).
- Наблюдение: таблица `wakeups` (text/status/delivered_at), HTTP-ответ /api/chelnok.
- Тест: живой (engine/internal/book/wake_test.go:376-408).
- Вердикт: расхождение — состав из GLOSSARY.md:17 не собирается (промпт несёт только id и день главы, wake.go:369-373), а ветка `DeliverWakeup` с репликой игрока (мгновенная подача при открытии) в прод не вызывается — подача только на пассивном пути Челнока.

#### Публикационный гейт: четыре условия, вызов после редактуры
- Заявлено: digest/modules/M-08-internal-book.md:49-50 (инвариант 3: «закрыта, обработана Редактором, правки прошли Цензора, дайджест непустой»), :13-14; вызов после редактуры — M-08:62 и engine/internal/book/editor_runner.go:13-16.
- Писатель: engine/internal/book/publish_gate.go:43-80 (`CanPublish`: не эпилог :53, не open :58, версия editor :63, версия player :68, дайджест :77) и :91-208 (`Process`: closed→processing :146-149, действующая версия :172-180, processing→published :182-185, вектор главы :156-165).
- Читатель: engine/internal/book/editor_runner.go:37 (после редактуры), engine/internal/book/edits.go:128-130 (после правок игрока).
- Прод-вызов: да: main.go:1173 → заказ edit в scheduler → editor_runner.go:18-38 (`RunEditorTask`, затем `Process`); POST /api/book/edits → engine/internal/webapi/handlers_book.go:326 → `ApplyPlayerEdits` → `Process`.
- Наблюдение: `book_chapters.status`, `book_text.published=1`, `vectors` (owner_table='book_chapters'), выгрузка ready/ (publish_gate.go:205-208).
- Тест: маскирует engine/internal/book/publish_gate_test.go:26-40 (`insertPlayerVersion`/`setChapterDigest` вставляют версию игрока и digest в обход `ApplyPlayerEdits` и Цензора, комментируя её «прошедшей Цензора»).
- Вердикт: расхождение — условие «правки прошли Цензора» проверяется как существование строки `edited_by='player'` (publish_gate.go:68), а POST /api/book/save пишет её без Цензора (engine/internal/webapi/handlers_workspace.go:208 → engine/internal/book/edits.go:260-283).

#### Эпилог и метки пиков
- Заявлено: digest/modules/M-08-internal-book.md:22,51 — «эпилог пишется сразу published с day = 0; движок его не обрабатывает»; GLOSSARY.md:95 — «единственная глава чистого авторства игрока с авторской разметкой пиков».
- Писатель: engine/internal/book/epilogue.go:38 (`SaveEpilogue`: `book_chapters` kind='epilogue', status='published', day=0 + `book_text` edited_by='player', published=1), :79 (`MarkPeak` → `book_peaks`).
- Читатель: engine/internal/book/export.go:84-86 (эпилоги в сборке книги), engine/internal/book/toc.go:31-34 (отдельная строка в конце содержания); `CanPublish`/`Process` его исключают (publish_gate.go:53,116).
- Прод-вызов: да: POST /api/finale → engine/internal/webapi/handlers_finale.go:67 → engine/internal/turn/stages.go:1104-1127 (`SaveEpilogue` :1117, `MarkPeak` :1125).
- Наблюдение: `book_chapters` (kind='epilogue', day=0), `book_text` (published=1), `book_peaks`.
- Тест: живой (engine/internal/book/epilogue_test.go).
- Вердикт: работает (замечание: правки игрока через POST /api/book/edits на эпилог возможны — `editSource` edits.go:138-144 берёт published=1; автоматически редактор и цензор эпилог не трогают)

#### Правки 1:1 и защита имён/чисел
- Заявлено: digest/modules/M-08-internal-book.md:16-17 — «правки игрока «было → стало» только по орфографии и пунктуации, через проверку Цензора»; DOCS/05-DATABASES.md:121 — «Редактор правит грамматику, Цензор проверяет правки».
- Писатель: engine/internal/book/edits.go:46 (`ApplyPlayerEdits`: правка применяется только при `strings.Count==1`, edits.go:96-99; Цензор — engine/internal/workshop/editcensor.go:114-139 `Validate`, выравнивание слов 1:1 — editcensor.go:248-273); защита несущих слов — editcensor.go:331-343 (имя меняется только опечаткой ≤2 букв, число — никогда); тот же Цензор на правках Редактора — engine/internal/workshop/editor.go:218-233 (`applyEdits`).
- Читатель: engine/internal/webapi/handlers_book.go:279-330 (POST /api/book/edits); отклонённые — `book_cuts` → окно (engine/internal/book/window.go:157-171).
- Прод-вызов: да: handlers_book.go:326 → `ApplyPlayerEdits` → `workshop.Validate` (edits.go:84); редактура — editor_runner.go:30-32 → `EditChapter` → `applyEdits`.
- Наблюдение: `book_text` версия edited_by='player' (edits.go:327-331), `book_cuts` (отклонённые), `world_lexicon` (кандидаты), журнал отказа Цензора правок.
- Тест: живой (engine/internal/book/edits_test.go; engine/internal/workshop/editcensor_test.go).
- Вердикт: расхождение — «только «было → стало»» нарушается: POST /api/book/save пишет полный текст главы версией игрока в обход 1:1 и Цензора (engine/internal/webapi/handlers_workspace.go:208 → engine/internal/book/edits.go:260-283).

#### Оглавление (toc)
- Заявлено: digest/modules/M-08-internal-book.md:38 — «содержание книги и переход к главе».
- Писатель: нет (механика только читает): engine/internal/book/toc.go:24 (`List` — только опубликованные главы), :54 (`OpenChapterText` — действующая издательская версия).
- Читатель: engine/internal/book/window.go:82 (окно «Моя книга»), engine/internal/webapi/handlers_workspace.go:92 (GET /api/book/toc), :163 (GET /api/book/chapter).
- Прод-вызов: да: маршруты engine/internal/webapi/routes.go:83-84 → handlers_workspace.go:92,163.
- Наблюдение: HTTP-ответ со списком опубликованных глав и текстом главы.
- Тест: живой (engine/internal/book/toc_test.go:27-45; главы засеваются руками, состояние прод-производимо через `Process`).
- Вердикт: работает

#### Заявка книги (claim)
- Заявлено: digest/modules/M-08-internal-book.md:18-19,31,54 — «1–3 предложения плюс вектор смысла, предложение модели после трёх сессий, зазор «заявка ↔ книга»»; GLOSSARY.md:73; DOCS/05-DATABASES.md:55.
- Писатель: engine/internal/book/claim.go:158 (`ProposeClaim` → `SaveClaim` claim.go:85: `book_claim` + `vectors`), утверждение — claim.go:209 (`ApproveClaim`), дрейф — claim.go:287 (`ClaimDrift`).
- Читатель: engine/internal/book/window.go:124-131 (`ClaimDrift` для полосы дайджеста), engine/internal/book/export.go:66-72 (аннотация книги).
- Прод-вызов: частично: предложение — да, engine/cmd/tns65/main.go:1041 (тик воркера, порог трёх сессий claim.go:187-191); утверждение/заявка игрока (`ApproveClaim`, `SaveClaim` со статусом approved) — «нет» (grep `ApproveClaim|SaveClaim`: только claim.go и *_test.go; роутов webapi нет), поэтому `CurrentClaim` в проде всегда ErrNoClaim и заявленный «зазор» не вычисляется.
- Наблюдение: `book_claim` (status='proposed') и вектор в `vectors`; статус approved и дрейф в окне недостижимы.
- Тест: живой по писателям (engine/internal/book/claim_test.go), но утверждение зовётся тестом напрямую — прод-входа нет.
- Вердикт: формально

#### Экспорт книги (Markdown)
- Заявлено: digest/modules/M-08-internal-book.md:23,39,55 — «Markdown-файлы книги, каталоги export/ и ready/; экспорт только читает опубликованное и в базы не пишет».
- Писатель: нет в базы (только файлы): engine/internal/book/export.go:128 (`ExportChapter`), :172 (`ExportBook`), :373 (`ExportReadyAll`).
- Читатель: engine/internal/webapi/handlers_book.go:255-257 (GET /api/book/export), engine/internal/book/publish_gate.go:205-208 (ready/ после публикации), engine/cmd/tns65/main.go:716 (пере-экспорт ready/).
- Прод-вызов: да: engine/internal/webapi/routes.go:81 → handlers_book.go:255-257; `Process` → `ExportReadyChapter` (publish_gate.go:205-208).
- Наблюдение: файлы `worlds/<slug>/export` и `worlds/<slug>/ready` (Markdown, имена из слага мира).
- Тест: живой (engine/internal/book/export_test.go:82,213).
- Вердикт: работает

работает 11 / формально 1 / отсутствует 0 / расхождение 4

## 7. Рождение и литературная периферия — internal/birth, cast, namepool, langpack, library

#### Рождение мира из анкеты: базы и пачка 96
- Заявлено: DOCS/00-START-HERE.md:17 — «Движок создаёт три базы данных, насыпает в мир пачку персонажей (96 заготовок)»; digest/modules/M-07-internal-birth.md:14-17 — цепочка из 10 шагов, стартовый состав из 96 карточек
- Писатель: engine/internal/birth/birth.go:130 (`Birth`, шаги birth.go:317-330); базы — birth.go:346 (`createWorldDB`), birth.go:354 (`ensureSharedLiteraryDB`); пачка — birth.go:498-530 (INSERT characters birth.go:522) ← engine/internal/birth/pack.go:107 (`Pack`)
- Читатель: engine/internal/turn/troupe.go:292-307 (`LoadRoster` читает card_json: архетип, голос, внешность, идиолект); engine/internal/webapi/handlers_atlas.go:214 (счётчики characters)
- Прод-вызов: да: CLI `tns65 world birth` engine/cmd/tns65/main.go:729-763 → Birth; webapi POST /api/atlas/worlds/birth engine/internal/webapi/handlers_atlas.go:254-265
- Наблюдение: worlds/<slug>/<slug>.db (world_meta, characters=96), worlds/literary.db; «три базы» с оговоркой — создаются две (birth.go:346,354), base.<lang>.db только проверяется на установленность (birth/langbase.go:65-107)
- Тест: живой — engine/e2e/int1_birth_test.go:24 (TestINT1: реальный бинарник `world birth`, characters=96), engine/internal/birth/pack_test.go:13
- Вердикт: работает

#### Анкета рождения: «четыре поля»
- Заявлено: DOCS/00-START-HERE.md:17 — «Игрок заполняет анкету из четырёх полей: синопсис книги, описание мира, рождение героя, рейтинг 16+/18+/+21»
- Писатель: engine/internal/birth/ancketa.go:20-36 (`Fields` — 16 ключей), ancketa.go:44-61 (`Ancketa` — 16 полей; сама M-07:12 заявляет «16 полей»)
- Читатель: engine/internal/webapi/handlers_atlas.go:236-241 (`decodeAncketa`), engine/internal/birth/birth.go:574-598 (`ancketaValues` — 16 ключей в world_meta)
- Прод-вызов: да (тот же вход рождения, что выше)
- Наблюдение: world_meta получает 16 ключей; обязательны slug, synopsis, social_order (ancketa.go:170-221); форма UI несёт все поля (interface/worlds.html:199-230) — «четыре поля» не существует ни в коде, ни в форме
- Тест: нет (тестов на «четыре поля» нет; проверяется только 16-польная валидация — birth/birth_test.go)
- Вердикт: расхождение
- Исправлено (T-37-17): DOCS/00-START-HERE.md — анкета рождения из 16 полей

#### Подбор якоря по синопсису (векторная близость)
- Заявлено: DOCS/00-START-HERE.md:17 — «подбирает якорь — большую сюжетную дугу, ближайшую к синопсису»; GLOSSARY.md:70 — «Нарратив из base.db, выбранный из сценарной рамки ближайшим к синопсису»; digest/modules/M-07-internal-birth.md:28 — «подбор якоря по векторам и леммам, порог 0.65, пометка forced»
- Писатель: engine/internal/birth/anchor.go:49-63 (шаг `anchor`, world_meta.anchor_narrative_id); выбор — anchor.go:146-191 (косинус вектора синопсиса к векторам нарративов base.<lang>.db, порог 0.65 anchor.go:37, ниже порога — ближайший с forced); материал якоря — anchormat.go:28-63
- Читатель: engine/internal/turn/composition.go:306-320 (`readAnchorFamilies` anchor_families) → engine/internal/structural/score.go:203-208 (бонус семье якоря); сам anchor_narrative_id читает anchormat.go:68-84 (следующий шаг того же пакета); ключи anchor_name/anchor_summary/anchor_verses (anchormat.go:19-21) прод-читателя не имеют
- Прод-вызов: да: Birth → шаг anchor — CLI engine/cmd/tns65/main.go:763 / webapi engine/internal/webapi/handlers_atlas.go:259
- Наблюдение: world_meta (anchor_narrative_id, anchor_name/summary/verses/families), событие журнала birth.anchor_forced (anchor.go:126-135, journal/events.go:16)
- Тест: живой — birth/anchor_test.go (selectAnchorWithLemmas с фейковым эмбеддером и фикстурой base.db), e2e/int1_birth_test.go:47-51 (anchors=1)
- Вердикт: работает

#### Запрет прозы при рождении
- Заявлено: DOCS/00-START-HERE.md:17 — «Проза при рождении не пишется: мир должен расти по ходу игры»; digest/modules/M-07-internal-birth.md:48-49 — «таблицы scenes, turns, book_text пусты, слот прозы не вызывался»
- Писатель: гвардия engine/internal/birth/birth.go:552-573 (`checkNoProseAtBirth`), вызов birth.go:342 после всех шагов цепочки
- Читатель: нет (гвардия сама читает COUNT(*) по scenes/turns/book_text и счётчик вызовов слота)
- Прод-вызов: да — на каждом рождении (birth.go:342)
- Наблюдение: пустые scenes/turns/book_text; ноль вызовов слота прозы (e2e-репорт llm_calls, int1_birth_test.go:52-58)
- Тест: живой — birth/birth_test.go:313 (негативный: строка в scenes → отказ рождения), e2e/int1_birth_test.go шаг 4
- Вердикт: работает

#### Психотип персонажей при рождении
- Заявлено: digest/modules/M-07-internal-birth.md:27 — «стартовый состав: 16 кодов × 6 сословий = 96 карточек»; M-07:43-44; DOCS/07-THEATER-AND-WORLD.md:39 — «96 карточек (16 психотипов × 6 сословий, канон)»
- Писатель: engine/internal/birth/pack.go:146-162 (Card.Psychotype = code из `AllCodes` — birth/psychotype.go:56) → birth.go:498-530 (INSERT characters birth.go:522)
- Читатель: нет живого — engine/internal/workshop/pythia.go:159-168 (`SELECT psychotype FROM characters WHERE id = 0`) в мёртвой очереди pythia; webapi/handlers_atlas.go:365-370 берёт `AllCodes` для новых карточек; Труппа разбирает card_json без поля psychotype (turn/troupe.go:23-30)
- Прод-вызов: да (Birth→pack выполняется), но значение психотипа нигде в живом контуре не потребляется
- Наблюдение: колонка characters.psychotype и card_json (birth.go:522)
- Тест: живой — birth/pack_test.go:13 (96 уникальных пар «код — сословие»), e2e/int1_birth_test.go:38-41
- Вердикт: формально

#### Переигровка (isekai)
- Заявлено: digest/modules/M-07-internal-birth.md:18 — «Переигровка (isekai): новая жизнь героя в готовом мире без пересборки»; M-07:33 — «событие past_hero, новая сессия и первая глава»; M-07:52-53 — «только для мира с меткой ready, не пересобирает пачку и замороженные ключи»
- Писатель: engine/internal/birth/isekai.go:39-79 (`replayBirth`): событие events past_hero isekai.go:93-103, сессия isekai.go:105-111, глава isekai.go:113-119; ветка вызова birth.go:159-161; готовность проверяется isekai.go:40-42
- Читатель: sessions/book_chapters — engine/internal/book/wake.go:139,186 и engine/internal/turn/stages.go:275; событие past_hero читателя не имеет (grep previous_hero — только писатели birth/isekai.go:92, turn/stages.go:1147)
- Прод-вызов: да — webapi POST /api/atlas/worlds/replay engine/internal/webapi/handlers_atlas.go:275-288 (birth.Birth с Isekai=true, handlers_atlas.go:280)
- Наблюдение: events (kind='past_hero'), sessions (mode='isekai'), book_chapters («Глава 1»); пачка и замороженные ключи world_meta не изменяются
- Тест: живой — birth/isekai_test.go:10 (реальный Birth + переигровка, без ручных INSERT в таблицы прод-писателя)
- Вердикт: работает

#### Скан книги FB2/TXT: персонажи, роли по чанкам, дедуп по хэшу (cast)
- Заявлено: digest/modules/M-09-internal-cast.md:3-5,9-17 — чтение текста книги, поиск героев, роли по отрезкам, запись карты в литературную базу; M-09:41-42 — «повтор по тому же тексту и версии словаря карту не пересчитывает: ключ buildKey в forge_log kind='cast'»; M-09:45 — «в book_chunk только номер, глава и хеш текста»
- Писатель: разбор txt/fb2 — engine/internal/workshop/forge_input.go:70 (`ParseBookInput`), :648 (`parseFB2`); карта — workshop/forge_book.go:73 (`RunForgeBook`) → :187-233 (`buildBookCast`, вызов :143) → engine/internal/cast/build.go:117 (`Build`): скан cast/scan.go:158, роли cast/roles.go:154 (`ChunkRoles`) и :312 (`MergeRoles`), запись build.go:306 (`writeCastRow`), :360 (`ensureChunks` — без текста, только хеш); дедуп — build.go:133-137 (ключ `buildKey` c chunksHash build.go:464), build.go:403-431 (`builtByKey` по forge_log), build.go:433-446 (`writeBuildLog`)
- Читатель: engine/internal/webapi/handlers_library.go:168 (cast.BookCast — cast/bookcast.go:19), engine/internal/turn/troupe.go:367 (cast.DescriptionByName), engine/internal/webapi/handlers_atlas.go:361 (cast.PromoteTopConfirmed)
- Прод-вызов: да — POST /api/mcp/forge engine/internal/webapi/handlers_mcp.go:636-661 → forgeQueuedBooks:682 → workshop.ForgeBookSpec:707 → `swarm-task forge-book` engine/cmd/tns65/main.go:1409,1445-1524; и POST /api/atlas/worlds/forge engine/internal/webapi/handlers_forge.go:77-118 → forgeSourceBook:146-199
- Наблюдение: literary.db book_chunk/book_character/book_character_mention/book_character_role (build.go:306-383), forge_log kind='cast'; HTTP-ответ /api/library с картой героев
- Тест: живой — cast/build_test.go:135 (Build целиком, ключ пересчёта), cast/store_test.go
- Вердикт: работает

#### Пул имён (namepool)
- Заявлено: DOCS/05-DATABASES.md:37 — «Пул наполняет мастерская, живой ход только читает его: имя лицу мира namepool.Pick выбирает по культуре мира и рейтингу описания, герои с полным описанием идут раньше кратких; пул исчерпан — имя назначается позже»; DOCS/02-ARCHITECTURE.md:143 — «собирает имена героев выкованных книг в pool_names … детерминированно, без модели»
- Писатель: engine/internal/namepool/pool.go:44-85 (`Fill`: INSERT pool_names с ON CONFLICT(character_id) DO UPDATE — идемпотентно); зовут workshop/forge_book.go:176 и CLI engine/cmd/tns65/main.go:666 (`namepool fill`)
- Читатель: engine/internal/namepool/pick.go:13 (`Pick`: ORDER BY desc_rating DESC — полное описание раньше краткого) ← engine/internal/turn/troupe.go:383-417 (`assignPoolName`, Pick на :397, имя пишется в characters.name); культура мира — namepool/culture.go:146 ← turn/pipeline.go:192
- Прод-вызов: да — ковка книги наполняет пул (forge_book.go:176), живой ход читает (troupe.go:397); пустой пул — имя остаётся пустым (troupe.go:405-407)
- Наблюдение: literary.db.pool_names (строка на персонажа книги), characters.name у NPC
- Тест: живой — namepool/pool_test.go:106 (Fill идемпотентен, :148 обновление строки), pick_test.go:11 (Fill→Pick, культура и рейтинг)
- Вердикт: работает

#### Языковые пакеты: манифесты sha256, pin, откат
- Заявлено: digest/modules/M-17-internal-langpack.md:14-17 — «манифест … карта «файл → sha256», проверка целостности, версии, откат»; DOCS/06-MODELS-AND-SEED.md:217 (шаг 6) — «упаковка пакета: … версии, контроль целостности, откат»; GLOSSARY.md:84 — «Языковой пакет — сменный слой: лемматизатор, лексикон намерений, запрет-списки, детекторы; первый — русский»
- Писатель: engine/internal/langpack/manifest.go:43 (`LoadManifest`), :59 (`verifyFiles`), :84 (`sha256File`); pin.go:13 (`Pin` — пересчёт пинов); versions.go:72 (`writeCurrent`), :95 (`Rollback`); build.go:180 (`Build` — каталог версии + манифест версии)
- Читатель: engine/internal/birth/seed.go:134, engine/internal/censor/censor.go:253, engine/internal/workshop/editcensor.go:98 (LoadManifest); `Open` (проверка сумм) — versions.go:113 (Rollback)
- Прод-вызов: да — CLI `tns65 lang build|rollback|pin|list` engine/cmd/tns65/main.go:434-570 (Build :507, Rollback :526, Pin :544, List :570); заявление M-17:62-68 о том, что Build/Open/Rollback «тёмные», устарело
- Наблюдение: engine/packs/ru/manifest.json (карта sha256), каталог versions/<v>/, файл current; битые суммы — `BrokenFilesError` (manifest.go:34)
- Тест: живой — langpack_test.go:34 (манифест/суммы), :151 (Rollback), :419 (Pin)
- Вердикт: работает

#### Перевод пулов при сборке пакета (Толмач)
- Заявлено: GLOSSARY.md:34 — «Толмач … осталась разовой операцией сборки языкового пакета (translateSeed)»; DOCS/06-MODELS-AND-SEED.md:182 — «базовые банки сида переводятся на язык пакета одним голосом»; M-17:32-34 — «Сборка (Build) … прогоняет каждую строку пула через слот перевода»
- Писатель: engine/internal/langpack/build.go:55 (`translateSeed`), вызов build.go:127 из `translatePool` ← `Build` (build.go:203)
- Читатель: нет — результат — файлы версии; слот перевода (Translate/BatchTranslate) не подключён ни одним прод-вызовом (grep по engine без _test — только определения в build.go)
- Прод-вызов: только тесты; единственный прод-вход `tns65 lang build` идёт passthrough без слота (engine/cmd/tns65/main.go:478-510, opts без Translate) — строки остаются как есть с пометкой журнала (build.go:59-62)
- Наблюдение: файлы версии пишутся без перевода; в журнал сборки идёт «слот перевода недоступен: строка оставлена как есть»
- Тест: маскирует engine/internal/langpack/langpack_test.go:236 (TestBuildTranslateSlot — слот перевода подставляется только тестом; зелёный тест показывает перевод, которого прод не производит)
- Вердикт: расхождение

#### Полка книг (library): импорт txt/fb2, манифест, статусы
- Заявлено: DOCS/05-DATABASES.md:230 — «сырьё txt/fb2 лежит файлами в world_db/library/books/<id>/, а манифест world_db/library/library.json описывает книги и статусы (imported / parsing / queued / forging / ready / error / player)»
- Писатель: engine/internal/library/library.go:141 (`Import` — только txt/fb2, статус imported :173, манифест save :105); статусы forging/ready — webapi/handlers_forge.go:221-230 (`updateShelfForge`, вызовы :183-197)
- Читатель: engine/internal/birth/birth.go:468-485 (`resolveSourceBook` — книга-источник фанфика), webapi/handlers_library.go:61-70 (Load → ответ /api/library), handlers_forge.go:205-216
- Прод-вызов: да — POST /api/library/import engine/internal/webapi/handlers_library.go:73-106 (Import :90), GET /api/library :61, DELETE /api/library/books/ :185
- Наблюдение: world_db/library/books/<id>/ и library.json; HTTP-ответ полки с картой героев (handlers_library.go:109-118 → cast.BookCast); статусы parsing/queued/error продом не выставляются (пишутся только imported/forging/ready — library.go:173, handlers_forge.go:183-197)
- Тест: живой — library_test.go:29 (Import кладёт файл и запись), :174 (Update статуса через прод-API)
- Вердикт: работает

#### Промоушен героев книги в персонажей мира-фанфика
- Заявлено: digest/modules/M-09-internal-cast.md:16-17 — «промоушен лучших подтверждённых героев в персонажей мира-фанфика»; M-09:47 — «порог подтверждения — 3 упоминания; … промоушен — 16»
- Писатель: engine/internal/webapi/handlers_atlas.go:348-401 (`promoteFanficCast`, INSERT characters :391-395) на основе cast/promote.go:24 (`PromoteTopConfirmed`; порог confirmMentions=3 — cast/build.go:61, лимит 16 — handlers_atlas.go:340-343)
- Читатель: engine/internal/turn/troupe.go:292-307 (именные герои попадают в труппу мира)
- Прод-вызов: да — POST /api/atlas/worlds/forge engine/internal/webapi/handlers_forge.go:77-118 (promoteFanficCast :106 после forgeSourceBook)
- Наблюдение: строки characters с именами (DELETE+INSERT одной транзакцией, handlers_atlas.go:385-396); счётчики сущностей в GET /api/atlas/worlds
- Тест: живой — cast/promote_test.go:12 (через cast.InsertCharacter — прод-писатель карты книги)
- Вердикт: работает

#### Сид литературного банка при рождении
- Заявлено: digest/modules/M-07-internal-birth.md:16,30 — «затравка (сид) литературного банка из языкового пакета, идемпотентно по forge_log»; GLOSSARY.md:48 — «сид пакета — наполнение literary.db … internal/birth/seed.go»
- Писатель: engine/internal/birth/seed.go:52-116 (`seedLiteraryBase`: INSERT bank_pool и lit_template, отметка forge_log kind='seed'), шаг цепочки birth.go:327
- Читатель: engine/internal/turn/composition.go:220 (bank_pool kind='drama' при сборе композиции), engine/internal/bank/bank.go:673-698 (выдача фраз банка)
- Прод-вызов: да — шаг seed каждого рождения (birth.go:327 ← Birth)
- Наблюдение: literary.db bank_pool/lit_template (trust_level=2), forge_log kind='seed'; идемпотентность — seed.go:118-125 (`hasSeedRecord`)
- Тест: живой — birth/seed_test.go:12
- Вердикт: работает

#### Список готовых миров
- Заявлено: digest/modules/M-07-internal-birth.md:19 — «Список готовых миров для CLI и интерфейса»
- Писатель: engine/internal/birth/birth.go:532 (`markReady` — метка state ready), engine/internal/birth/worlds.go:27 (`List` — скан worlds/*)
- Читатель: engine/cmd/tns65/main.go:604 (CLI), engine/internal/webapi/handlers_atlas.go:106,188 (GET /api/atlas/worlds)
- Прод-вызов: да — CLI `world list` и webapi-список миров (handlers_atlas.go:183-203)
- Наблюдение: HTTP-ответ карточек миров (slug, счётчики characters/places/paths/sessions — handlers_atlas.go:210-217)
- Тест: живой — birth/worlds_test.go:48 (TestWorldList)
- Вердикт: работает

работает 11 / формально 1 / отсутствует 0 / расхождение 2

## 8. Геомодель мира — internal/paganel, internal/geo

#### Кольца карты (рост карты: очередь rings и ковка)
- Заявлено: digest/modules/M-24-internal-paganel.md:15-16 — при герое ближе 2 дней пути до края или месте за краем порция карты встаёт в очередь rings; :41 «Кольцо строится между ходами»; DOCS/01-PARADIGM.md:269 — кольцо радиусом ~неделя пути, пишет в world(name).db статусом draft; digest/modules/M-24-internal-paganel.md:52-55 утверждает, что подсистема «к живому ходу не подключена» — устарело (см. прод-вызов).
- Писатель: engine/internal/paganel/rings.go:49 (EnqueueRing, INSERT rings status='queued'); статусы engine/internal/paganel/rings.go:72,91,111,130 (StartRing/FinishRing/RequeueRing/UpdateRingCounters); триггеры engine/internal/paganel/threshold.go:50,75 (EnsureRingOnEdge/EnsureRingForPlace, порог 2 дня — :13); ковка мест/путей engine/internal/paganel/forge_ring.go:226-278 (writeDrafts: INSERT places/paths status='draft') и :286-363 (Promote: draft→baked/reforge).
- Читатель: engine/internal/paganel/atlas_view.go:195-212 (readAtlasRings → JSON карты), engine/internal/paganel/ring_journal.go:44 (CollectRingJournal), engine/internal/webapi/handlers_mcp.go:315 (progress running-кольца).
- Прод-вызов: да. Постановка: реплика → коммит хода engine/internal/turn/stages.go:1251 (queueRingTriggers) → хук engine/cmd/tns65/main.go:917-923 (wireRingHook, включается на main.go:217) → engine/internal/paganel/threshold.go:100 (QueueRingTriggers) → EnqueueRing. Исполнение: воркер мастерской engine/cmd/tns65/main.go:299 → tick :1059 → ringStep :1077-1111 (NextQueuedRing→StartRing→Forge→Promote→UpdateRingCounters→FinishRing). Гейты: paganel.enabled (threshold.go:65 → rings.go:50-52) и слот ковки (main.go:1078-1080, иначе событие workshop.ring_unwired :1113-1122).
- Наблюдение: таблица rings (queued→running→done, progress, счётчики), места/пути origin='paganel' в places/paths; вкладка MCP «Кольца Паганеля» (engine/web/static/app.js:2342, 2387-2395, GET /api/mcp/rings — handlers_mcp.go:1285-1305); поля rings в JSON карты (handlers_map.go:89-99; на canvas map.js кольца очереди не рисуются — только кольцо героя map.js:187).
- Тест: живой (engine/internal/paganel/rings_test.go:58-… через EnqueueRing/StartRing/FinishRing, threshold_test.go через EnsureRingOnEdge; e2e колец нет).
- Вердикт: работает

#### Бюджет ковки кольца (rings.budget_used, paganel.build_budget)
- Заявлено: DOCS/01-PARADIGM.md:269 «Бюджет: ~10 вызовов LLM на кольцо»; engine/internal/paganel/corridor.go:15-17 (BuildBudgetDefault ~10 вызовов на кольцо), DOCS/10-STATION-SETTINGS.md:89 (budget достройки кольца/коридора).
- Писатель: нет. budget_used пишется 0 при постановке (engine/internal/paganel/rings.go:57) и нигде не растёт; бюджет-счётчик engine/internal/paganel/corridor.go:207-267 (NewBudget/BuildSpend/BuildRing) в прод не вызывается (gograph_callers BuildRing: 0).
- Читатель: нет (budget_used только пересканивается в scanRingRow, engine/internal/paganel/rings.go:216).
- Прод-вызов: только тесты; живой шаг ковки делает ровно один вызов модели на кольцо (engine/cmd/tns65/main.go:1092 Forge) без учёта бюджета.
- Наблюдение: колонка rings.budget_used всегда 0.
- Тест: живой (engine/internal/paganel/corridor_test.go — Budget/BuildSpend, forge_ring_test.go — ковка).
- Вердикт: расхождение

#### Коридоры (corridors и остановки deferred_events)
- Заявлено: DOCS/04-WORKSHOP.md:117 — коридор пути-обещания: опорные точки, отрезки с временем, остановки «сразу отложенные события»; DOCS/01-PARADIGM.md:269-273; DOCS/05-DATABASES.md:117 «Паганель печёт кольца и коридоры»; digest/modules/M-24-internal-paganel.md:52-53, 60-61 (таблицы corridors, deferred_events «остановки коридоров»).
- Писатель: engine/internal/paganel/corridor.go:85-141 (RecordCorridor: INSERT corridors :107-114, INSERT deferred_events kind='corridor_stop' :132-138).
- Читатель: нет (grep 'FROM corridors' по engine: только engine/internal/paganel/corridor_test.go:28 и engine/internal/db/world_test.go:481).
- Прод-вызов: только тесты (gograph_callers RecordCorridor: 0; вне paganel — лишь карта писателей engine/internal/db/writers.go:106).
- Наблюдение: нет — таблицы corridors и deferred_events не заполняются.
- Тест: живой (engine/internal/paganel/corridor_test.go:61,123 — через RecordCorridor, без прямых INSERT в corridors).
- Вердикт: отсутствует

#### Внешняя разведка при рождении (deep_scout: бюджет и тайм-аут вызовов)
- Заявлено: digest/modules/M-24-internal-paganel.md:18-19 — фактические справки по темам через внешнюю модель с бюджетом вызовов и тайм-аутом; :42 — пропуск не блокирует рождение; :50-51 — «LoadDeepScout (разведка при рождении)» (устарело: в проде LoadRoutedScout, сам LoadDeepScout не вызывается — engine/internal/paganel/deep_scout.go:296, gograph: 0).
- Писатель: engine/internal/paganel/deep_scout.go:105-125 (Run), :127-134 (takeBudget), :139-154 (call с WithTimeout), :186-212 (record → models.AppendCall), :255 (событие журнала EventScoutCall); маршрут по режиму походов engine/internal/paganel/scout_route.go:17-27 и :105-151 (LoadRoutedScout: scout_real|scout_fiction|scout_mixed).
- Читатель: engine/internal/birth/deep_scout.go:51-71 (runDeepScout) → :90-107 (writeScoutReport); см. следующую механику.
- Прод-вызов: да. POST /api/atlas/worlds/birth (engine/internal/webapi/handlers_atlas.go:258) → :236 atlasBirthConfig → engine/internal/webapi/scout_wiring.go:14-20 (LoadRoutedScout + BirthScout) → engine/internal/birth/birth.go:277 (runDeepScout); также CLI `world birth` engine/cmd/tns65/main.go:756-758. Бюджет/тайм-аут — config.yaml paganel.scout_budget/scout_timeout (engine/internal/paganel/settings.go:95-103; дефолты 3 вызова/30 с — settings.go:11,14).
- Наблюдение: журнал вызовов (role=scout, deep_scout.go:186-212), события журнала scout.call (deep_scout.go:255) и birth scout.report (birth/deep_scout.go:119), строка world_meta.
- Тест: живой (engine/internal/paganel/deep_scout_test.go:59 — liveSlot-заглушка слота; engine/internal/birth/deep_scout_test.go:168-190 — countingScout, отчёт пишется механизмом).
- Вердикт: работает

#### Результат разведки (world_meta.scout_report)
- Заявлено: digest/modules/M-24-internal-paganel.md:18-19 — «фактические справки по темам».
- Писатель: engine/internal/birth/deep_scout.go:90-107 (writeScoutReport: INSERT OR REPLACE world_meta 'scout_report').
- Читатель: нет, кроме собственного дедупа писателя (engine/internal/birth/deep_scout.go:55, 74-86 hasScoutReport); grep 'scout_report' по engine — только birth/deep_scout.go: в промпты хода, UI и телеграм отчёт не попадает.
- Прод-вызов: да (см. разведку при рождении), но данные дальше world_meta не идут.
- Наблюдение: ключ world_meta.scout_report (таблица world_meta).
- Тест: живой (engine/internal/birth/deep_scout_test.go:168-190 — отчёт создаётся писателем).
- Вердикт: формально

#### Разведка пути в ходе (RoutedScout.Fetch — прицельный вызов)
- Заявлено: DOCS/MECHANICS.md:433-435 — «разведка пути (единственное место рядом с ходом)»: механическая проверка «герой у края?» и один прицельный вызов ~30 с; DOCS/04-WORKSHOP.md:123 — «в живом ходе срабатывает разведка пути … село появляется в world(name).db»; DOCS/01-PARADIGM.md:273.
- Писатель: engine/internal/paganel/scout_route.go:54-70 (RoutedScout.Run/Fetch) — реализация есть.
- Читатель: нет.
- Прод-вызов: только тесты (gograph_callers RoutedScout.Fetch: 0; вне тестов LoadRoutedScout используется только для рождения — main.go:756, scout_wiring.go:15).
- Наблюдение: нет.
- Тест: живой (engine/internal/paganel/scout_route_test.go:78,199 — прогон через API со слотом-заглушкой).
- Вердикт: отсутствует

#### Калибровка режимов передвижения (TravelReal/TravelFiction/TravelMixed)
- Заявлено: GLOSSARY.md:35-37 — Летописец/Картограф/Штурман = TravelReal/TravelFiction/TravelMixed из calibrate.go («направление уточняется, вымышленное встраивается в реальное»); DOCS/01-PARADIGM.md:269 — режимы походов, Штурман «точное направление».
- Писатель: режим — engine/internal/birth/birth.go:371-374 (writeWorldMeta, ключ travel_mode); функции калибровки engine/internal/paganel/calibrate.go:78 (FictionDistance), :156 (RealDays), :171 (ShiftMixedCanvas).
- Читатель: engine/internal/paganel/calibrate.go:42 (ReadTravelMode) → engine/cmd/tns65/main.go:1663 (buildBookMap, CLI deepread) и engine/internal/paganel/scout_route.go:65 (Fetch — только тесты); режим также выбирает стартовую землю engine/internal/birth/geo_seed.go:121 и задачу маршрута scout (scout_route.go:17-27). Функции FictionDistance/RealDays/ShiftMixedCanvas — нет (gograph: 0 вызовов).
- Прод-вызов: частично: режим живёт в проде (main.go:1650-1677 buildBookMap; birth → geo_seed.go:121); сами калибровки — только тесты.
- Наблюдение: world_meta.travel_mode (показ: engine/internal/webapi/telegram_commands.go:215, webapi/world_readonly.go:29), выбор роли картографа книги.
- Тест: живой (engine/internal/paganel/calibrate_test.go:20-60, 135-142; фикстура world_meta той же формы, что пишет birth).
- Вердикт: формально

#### Travel-time между местами по типу пути (трение 1.0/0.7/0.5)
- Заявлено: digest/modules/M-24-internal-paganel.md:8-11 — типы пути тракт/река/море с трением 1.0/0.7/0.5, дни считаются на лету из расстояния, нормы дня (20–30 км/день) и трения, в базе не хранятся; инвариант 1 — :36.
- Писатель: engine/internal/paganel/days.go:40-47 (DaysCalc.Days: length_km/(норма·трение)), константы трения engine/internal/paganel/geomodel.go:23-25,44; та же формула в engine/internal/paganel/atlas_view.go:181 (дни пути) и :141 (дни до места — без трения).
- Читатель: в ходе — нет (в engine/internal/turn дни не считаются: grep friction/days по turn/workshop пуст; timejump берёт лишь geo.Distance и норму дня — engine/internal/turn/timejump.go:289-296, вне аудита PositionShift). Живой потребитель — вьюпорт карты engine/internal/webapi/handlers_map.go:75 (JSON days/friction), engine/web/static/map.js их не показывает.
- Прод-вызов: DaysCalc — только тесты (gograph: 0); формула в atlas_view — да (GET /api/atlas/worlds/map).
- Наблюдение: поля days/friction в HTTP-ответе карты; колонок дней в таблицах нет.
- Тест: маскирует engine/internal/paganel/days_test.go:113 (UPDATE paths SET friction = 3.0 — прод пишет только трение типов 1.0/0.7/0.5: forge_ring.go:273, geomodel.go:23-25).
- Вердикт: формально

#### Дни в пути (контракт geo.Geo.Days / CeilDays / TravelPrompt)
- Заявлено: digest/modules/M-24-internal-paganel.md:10-11, 36 — дни всегда считаются на лету, модель дни не считает (W-20.2; запретные подстроки engine/internal/geo/days.go:95-100).
- Писатель: engine/internal/geo/days.go:61-66 (Geo.Days), :93 (CeilDays), :115-124 (TravelPrompt).
- Читатель: нет: Geo.Days зовётся только мёртвым DaysCalc (engine/internal/paganel/days.go:44-46), CeilDays и TravelPrompt — ни одного прод-вызова (grep по engine — только определения). Живое из geo: CheckPrompt (engine/internal/turn/stages.go:921 — промпт-гейт хода), Distance+ReadDayNorm (engine/internal/turn/timejump.go:289-293, paganel, birth).
- Прод-вызов: только тесты для Days/CeilDays/TravelPrompt; CheckPrompt — да (стадия коммита/промпта turn).
- Наблюдение: дни в базу не пишутся (инвариант держится); готовые дни — только в ответе карты.
- Тест: живой (engine/internal/geo/geo_test.go; engine/internal/paganel/days_test.go:19 — через API расчёта).
- Вердикт: формально

#### Позиция героя на карте (character_state)
- Заявлено: digest/modules/M-24-internal-paganel.md:12-13, 39-40 — положение героя в character_state, единственный источник истины; DOCS/11-ATLAS.md:43 — «кольцо вокруг положения героя» на карте.
- Писатель: engine/internal/birth/geo_seed.go:111-113 (INSERT стартового места при рождении); engine/internal/turn/position.go:91-104 (writeHeroPosition из коммита — engine/internal/turn/stopcrane.go:86: place_id рамки и mood, x/y — только при сдвиге события). API paganel SetHeroPlace/ShiftHeroPosition (engine/internal/paganel/position.go:52,62) в прод не вызываются (gograph: 0).
- Читатель: engine/internal/paganel/atlas_view.go:81-85 (герой вьюпорта), engine/internal/webapi/handlers_chat.go:842 (панель чата), engine/internal/turn/stages.go:578 (рамка сцены), engine/internal/paganel/threshold.go:31 и forge_ring.go:157 (триггеры/ковка).
- Прод-вызов: да: реплика → коммит хода (turn/stopcrane.go:86); чтение — GET /api/atlas/worlds/map (handlers_map.go:75) и панель чата.
- Наблюдение: таблица character_state; кольцо героя на canvas (engine/web/static/map.js:184-193).
- Тест: живой (engine/internal/paganel/position_test.go:86 через SetHeroPlace; фикстуры character_state :146,160 — состояние производимо продом).
- Вердикт: работает

#### Вид атласа (AtlasView)
- Заявлено: digest/modules/M-24-internal-paganel.md:20-21 — данные для отрисовки карты в браузере, рисует браузер; DOCS/11-ATLAS.md:43,63 — GET /api/atlas/worlds/map отдаёт места, пути, героя, кольца; :56 — пустые состояния карты.
- Писатель: engine/internal/paganel/atlas_view.go:75-110 (BuildAtlasView — только чтение, ничего не пишет).
- Читатель: engine/internal/webapi/handlers_map.go:59-101 (handleMapViewport), engine/web/static/map.js:137-193 (рендер мест/путей/героя).
- Прод-вызов: да: webapi GET /api/atlas/worlds/map → BuildAtlasView (gograph: handlers_map.go:75).
- Наблюдение: HTTP-ответ вьюпорта (places/paths/hero/rings), canvas вкладки «Карта».
- Тест: маскирует engine/internal/paganel/atlas_view_test.go:25-33 (прямые INSERT в places/paths/character_state/player_map/rings; строки player_map прод не производит — см. карту игрока).
- Вердикт: работает

#### Карта игрока: известность мест (player_map)
- Заявлено: GLOSSARY.md:68 — «Карта мира игрока: … места, известные игроку, с днём знакомства и прорисовкой» (player_map); DOCS/11-ATLAS.md:43 — «известные — заливкой, неизвестные — контуром»; digest/modules/M-24-internal-paganel.md:20-21.
- Писатель: engine/internal/paganel/player_map.go:28-48 (MarkPlaceKnown), :53-65 (MarkHeroPlaceKnown) — прод-вызовов нет (gograph: MarkHeroPlaceKnown — 0, MarkPlaceKnown — только MarkHeroPlaceKnown).
- Читатель: engine/internal/paganel/atlas_view.go:116-122 (known-флаг мест), engine/internal/paganel/prefilter.go:54.
- Прод-вызов: только тесты.
- Наблюдение: таблица player_map остаётся пустой — на карте все места «неизвестные» контуром (engine/web/static/map.js:169-175).
- Тест: маскирует engine/internal/paganel/atlas_view_test.go:31 (прямой INSERT в player_map — прод такие строки не пишет) и engine/internal/paganel/player_map_test.go:66,101 (ручной вызов писателя вне прод-цепочки).
- Вердикт: отсутствует

#### Префильтр географии (Prefilter конвейера оседания)
- Заявлено: digest/modules/M-24-internal-paganel.md:52-53 — префильтр «построен и покрыт тестами, но к живому ходу не подключён» — противоречит коду (см. прод-вызов); правило отсева — engine/internal/paganel/prefilter.go:12-14, 78-79.
- Писатель: данных не пишет — engine/internal/paganel/prefilter.go:21-33 (NewPrefilter, читает places/player_map) и :80-91 (Keep).
- Читатель: engine/internal/sediment/pipeline.go:78-80 (отсев сцены → ErrPrefiltered).
- Прод-вызов: да: воркер мастерской engine/cmd/tns65/main.go:1186-1190 (buildWorldPrefilter → sediment.NewPipeline; сборка :1311-1315) на тике оседания.
- Наблюдение: событие журнала конвейера prefiltered (engine/internal/sediment/pipeline.go:79), сцена не оседает.
- Тест: живой (engine/internal/paganel/prefilter_test.go:77-143 через NewPrefilter/Keep).
- Вердикт: работает

#### Уникальность имён мест (D-005)
- Заявлено: digest/modules/M-24-internal-paganel.md:43-44 — «Уникальность имён мест держится проверкой кода; индекса UNIQUE в схеме нет (долг D-005)».
- Писатель: engine/internal/paganel/forge_ring.go:232-233 (INSERT places … ON CONFLICT(name) DO NOTHING), продвижение статуса :339-343.
- Читатель: engine/internal/paganel/forge_ring.go:380-390 (placeIDByName).
- Прод-вызов: да (в шаге ковки кольца: engine/cmd/tns65/main.go:1092 → forge_ring.go:226-278).
- Наблюдение: в схеме мира индекс есть — engine/internal/db/schema/world/0015_places_name_unique.sql:58 (CREATE UNIQUE INDEX places_name_unique_idx ON places (name)); вставка на него опирается.
- Тест: живой (engine/internal/paganel/forge_ring_test.go:261-285 — повторная ковка существующего имени).
- Вердикт: расхождение

работает 5 / формально 4 / отсутствует 3 / расхождение 2
## 9. Глубокий разбор и драматургия — internal/deepread, internal/structural

#### Чанкование импортированной книги и лемматизация
- Заявлено: DOCS/04-WORKSHOP.md:77 — вход fb2 вставкой перед чанкером, «тело отдаётся существующему чанкеру»; digest/modules/M-13-internal-deepread.md:10-11 — «лемматизация резидентом — один процесс на прогон, леммы только в памяти».
- Писатель: internal/workshop/forge_input.go:70 (ParseBookInput), :194 (chunkByChapters), :87 (limitChunks, потолок MaxChunkRunes=4000 :66), :648 (parseFB2); строки book_chunk — internal/cast/store.go:85-86 (только text_hash) и internal/deepread/run.go:607-613 (chunkRowID); леммы — internal/deepread/lemmas.go:54 (OpenRun), :84 (ChunkLemmas), только в память (run.go:296-300).
- Читатель: internal/deepread/run.go:300-306 (леммы → salience/персонажи/стиль), internal/deepread/salience.go:243 (chunkParses), internal/deepread/characters.go:875 (AttachWindowLemmas), internal/deepread/style.go:310 (posFrequencies).
- Прод-вызов: да: `tns65 swarm-task forge-book` (cmd/tns65/main.go:861, :1408) → main.go:1524 workshop.RunForgeBook → internal/workshop/forge_book.go:73 (ParseBookInput, чанки в bank и deepread.RunPipeline :154); задача `deepread` (main.go:1406, :1625); веб-путь internal/webapi/service.go:401 (ForgeBookRun, без Deepread — только чанки и банк).
- Наблюдение: literary.db `book_chunk` (hash без текста), bank_pool с векторами чанков (forge_book.go:133), фазы/прогресс книги в карточке MCP (main.go:1532-1538).
- Тест: живой — internal/workshop/forge_input_test.go; internal/deepread/run_test.go:24 (TestRunPipeline с настоящим резидентом лемматизатора).
- Вердикт: работает

#### Salience-скоринг (теги кусков: IDF, полосы, якоря)
- Заявлено: digest/modules/M-13-internal-deepread.md:12-13 — «Теги кусков: IDF по книге, скор категории, полосы confident/uncertain/reject, до трёх цитат-якорей»; engine/config.yaml:197-200 (пороги confident 0.6 / reject 0.15).
- Писатель: internal/deepread/salience.go:106 (IDF), :146 (TagChunksWithSenses), :230 (bandFor), :310 (chunkAnchors; maxAnchors=3 :25); запись — internal/deepread/store.go:19 (WriteChunkTags → book_chunk_tag, run.go:337-346).
- Читатель: internal/workshop/bank_tags.go:43 (addChunkTagKeys — ключи без полосы reject идут в теги bank_pool :53); internal/deepread/style.go:134 (DramaScore по salience), internal/deepread/staging.go:115 (якоря из confident-тегов); живой ход пересчитывает те же словари на сегментах реплики — internal/turn/scenetags.go:100 → сопоставление с банком (internal/turn/stages.go:985).
- Прод-вызов: да: запись — задачи forge-book/deepread (см. п.1, run.go:337); чтение — каждый ход (stages.go:985) и SyncBankTags (forge_book.go:171 → bank_tags.go:100).
- Наблюдение: literary.db `book_chunk_tag`; bank_pool.tags (bank_tags.go:106); полосы в сводке forge_log kind='deepread' (run.go:800-837).
- Тест: живой — internal/deepread/golden_test.go:80 (прогон salience по золотым отрывкам), internal/deepread/salience_test.go.
- Вердикт: работает

#### Извлечение персонажей (окна, центроиды, слияние алиасов, эмоции)
- Заявлено: digest/modules/M-13-internal-deepread.md:16 — «Герои: окна упоминаний, центроиды, слияние алиасов, профиль эмоций»; M-13:74-75 — `AttachWindowVectors` только при `alias_auto_merge: true` (в config.yaml:203 false).
- Писатель: строки карты — internal/cast/store.go:133 (book_character, через internal/workshop/forge_book.go:187 buildBookCast); слои разбора — internal/deepread/characters.go:277 (MergeCharacters), :939 (WriteCharacterCentroids → vectors owner_table='book_character'), :1009 (WriteCharacterProfiles → book_character), :1061 (WriteCharacterLayers); окна — internal/deepread/window.go:25.
- Читатель: internal/namepool/pool.go:44-48 (Fill — пул имён из book_character) → живой ход internal/turn/troupe.go:397 (namepool.Pick, internal/namepool/pick.go:13); internal/cast/bookcast.go:19 (BookCast) → internal/webapi/handlers_library.go:167 (карточка полки в UI).
- Прод-вызов: да: forge-book (main.go:1524 → forge_book.go:187 и RunPipeline run.go:352-373) и задача deepread (main.go:1625); чтение — каждый ход (тропа имён NPC) и HTTP полки.
- Наблюдение: literary.db `book_character` (aliases/mentions/emotion_profile), `vectors` (owner_table='book_character'); карточки героев в UI полки; события журнала спорных слияний (см. «Спорные места»).
- Тест: живой — internal/deepread/characters_test.go; internal/deepread/run_test.go:24 (строки карты ставит фикстура cast-таблиц, сами слои пишет прогон). Замечание: косинусный подрежим (characters.go:658 AttachWindowVectors) при прод-конфиге `alias_auto_merge: false` не вызывается, спорные пары уходят слоту (MergeCharacters :352-365).
- Вердикт: работает

#### Извлечение сцен и мест из книги
- Заявлено: digest/modules/M-13-internal-deepread.md:17 — «Места и сцены: границы по смене места, времени и состава, профиль сцены»; M-13:55-56 — инвариант `validateScenes` (сцены по ord без пропусков, ключи мест уникальны).
- Писатель: internal/deepread/scenes.go:196 (BuildScenes), :653 (WriteScenes → book_place :689, book_scene :730, vectors сцен), :776 (validateScenes).
- Читатель: internal/workshop/bank_tags.go:66 (addSceneTags → теги bank_pool), internal/deepread/bookmap.go:222 (LoadMapSource), internal/webapi/handlers_mcp.go:1105-1106 (снимок/очистка книги).
- Прод-вызов: да: run.go:379-396 в задачах forge-book/deepread; дальше SyncBankTags (forge_book.go:171) насыщает теги банка, Челнок сверяет их с тегами сцены хода (turn/stages.go:985).
- Наблюдение: literary.db `book_place`, `book_scene`; теги в bank_pool; снимок MCP.
- Тест: живой — internal/deepread/scenes_test.go; internal/deepread/run_test.go:24 (строки book_place/book_scene на месте).
- Вердикт: работает

#### Стиль, драматичность и предложенный рейтинг 16+/18+
- Заявлено: digest/modules/M-13-internal-deepread.md:18 — «Стиль, драматичность кусков, автор, предложенный рейтинг 16+/18+»; engine/config.yaml:212-213 (rating_16: 0.05, rating_18: 0.15).
- Писатель: internal/deepread/style.go:93 (BuildBookStyle), :134 (DramaScore), :372 (WriteBookStyle → book_style upsert); рейтинг — internal/deepread/run.go:857 (ratingFor) и :870 (writeSummary → forge_log).
- Читатель: нет — book_style читают только снимок и очистка MCP (internal/webapi/handlers_mcp.go:1107, :1197); SuggestedRating уходит в stdout задачи (cmd/tns65/main.go:1643).
- Прод-вызов: да по исполнению (слой в run.go:406-421 на каждой ковке книги), но цепочка потребления обрывается на писателе.
- Наблюдение: literary.db `book_style`; сводка с рейтингом в forge_log kind='deepread'.
- Тест: живой — internal/deepread/style_test.go; internal/deepread/run_test.go:24 (ровно строка book_style).
- Вердикт: формально

#### Смыслы омонимов (senses) и смысловые споры
- Заявлено: digest/modules/M-13-internal-deepread.md:14-15 — «Смыслы омонимов из senses.json и векторного счёта контекстов; нерешённое уходит вопросом модели»; M-13:32-33 (senses.go, senses_dispute.go); engine/config.yaml:205-206 (senses_margin, senses_embed_weight).
- Писатель: internal/deepread/senses.go:51 (LoadSenseLayer), internal/deepread/senses_dispute.go:162 (BuildSenseDisputes), :312 (AskSenseDisputesContext — отдельный вызов LLM с цитатами), :573 (SenseDictionaries — решения правят словари), :679 (writeSenseDisputes → forge_log kind='deepread_sense').
- Читатель: internal/deepread/run.go:337 (решения → теги чанков); живой ход — internal/turn/scenetags.go:142 (LoadSenseLayer: слой снимает вклад омонима при тегах сцены, scenetags.go:76-107).
- Прод-вызов: да: разбор книги (run.go:323-334) и каждый ход (scenetags.go:80).
- Наблюдение: forge_log kind='deepread_sense' (кэш ответов по ключу прогона), события журнала deepread.slot.
- Тест: живой — internal/deepread/senses_test.go, internal/deepread/senses_dispute_test.go:18 (фейк-слот, настоящие парсер и применение).
- Вердикт: работает

#### Спорные места (dispute) — отдельный вызов LLM, разрешение и результат
- Заявлено: digest/modules/M-13-internal-deepread.md:20-21 — «Спорные вопросы модели: очередь, бюджет, батчи, проверка, применение решений»; M-13:48-51 — варианты закрыты, цитата — подстрока окна, ≤3 попыток, один бюджет со смыслами.
- Писатель: internal/deepread/dispute.go:218 (BuildDisputes: role/category/merge/boundary), :353 (ResolveDisputesContext — батчи слоту с проверкой цитат, disputeRetries=2 :47), :593 (ApplyDecision → INSERT book_character_role :609, applyMerge), :682 (ApplyBoundaries → book_scene); категория — internal/deepread/run.go:746 (applyCategoryDecisions → перезапись тегов :465-468).
- Читатель: вне писателя — book_character_role читает internal/cast/bookcast.go:25-26 (карта героев UI), book_scene — internal/workshop/bank_tags.go:66; остальное применяется самим прогоном (run.go:461-477).
- Прод-вызов: да: задачи deepread/forge-book (run.go:442-461), слот маршрута sources (cmd/tns65/main.go:1616-1622), роль 'deepread.dispute' (dispute.go:33).
- Наблюдение: журнал deepread.slot (dispute.go:457) и deepread.dispute (dispute.go:414-435, включая причину неприменения); строки book_character_role; обновлённые теги и границы сцен.
- Тест: живой — internal/deepread/dispute_test.go:23 (бюджет), :362 (порог слияния): фейк-слот, но ApplyDecision/WriteChunkTags/WriteScenes — продовые.
- Вердикт: работает

#### Гейты качества («золотые» отрывки)
- Заявлено: engine/config.yaml:211 — «golden_min_precision: 0.7 # гейт золотых отрывков»; internal/deepread/configkeys.go:31 («читает гейт золотых отрывков (T-14-06)»); критерии — internal/deepread/golden_test.go:56-78 (precision confident-тегов против разметки fine/golden/ru*/).
- Писатель: internal/deepread/config.go:19, :198-204 (разбор и валидация ключа в DeepreadConfig.GoldenMinPrecision).
- Читатель: нет в проде — значение читает только тест internal/deepread/golden_test.go:86 (из config.yaml).
- Прод-вызов: только тесты (TestGoldenPrecision, golden_test.go:80; провал при precision < порога :161-163).
- Наблюдение: внешнего эффекта нет — только красный/зелёный тест.
- Тест: живой (гейт и есть тест: нарезка excerpt.txt по разметке, прогон salience, сверка).
- Вердикт: формально

#### Кандидаты в словари (dict_staging) и якоря категорий (dict_anchor)
- Заявлено: digest/modules/M-13-internal-deepread.md:19 — «Кандидаты в словари (`dict_staging`) и карта книги-источника»; M-13:75-76 — BuildDictAnchors/BuildStagingCandidates исполняются только через StageDictionaries; engine/config.yaml:208 (staging_cosine: 0.8).
- Писатель: internal/deepread/staging.go:431 (StageDictionaries), :319 (WriteDictAnchors → vectors owner_table='dict_anchor'), :362 (WriteStagingCandidates → dict_staging, статус только candidate :27-28); вызов — internal/deepread/run.go:427.
- Читатель: нет — кроме подсчёта в сводке (internal/deepread/run.go:819) никто не читает dict_staging; в снимке/очистке MCP таблицы нет (internal/webapi/handlers_mcp.go:1101-1111).
- Прод-вызов: да по исполнению (слой на каждой ковке книги), но цепочка дальше сводки не идёт.
- Наблюдение: строки literary.db `dict_staging`, `vectors(dict_anchor)`; число кандидатов в сводке forge_log.
- Тест: живой — internal/deepread/staging_test.go; internal/deepread/run_test.go:24 (dict_staging непуст).
- Вердикт: формально

#### Ключ пересчёта и сводка прогона (forge_log kind='deepread')
- Заявлено: digest/modules/M-13-internal-deepread.md:20-21 («ключ пересчёта и сводка в forge_log»), M-13:46-47 — «Ключ пересчёта — хеш текста, версия манифеста пака, модель эмбеддинга; неизменный ключ пропускает прогон».
- Писатель: internal/deepread/key.go:129 (NewKey: DictVersion :59, TextHash :75, LoadEmbedModel :82), :322 (RunOnce — строки running/done в forge_log), internal/deepread/run.go:870 (writeSummary → forge_log kind='deepread').
- Читатель: сам конвейер — internal/deepread/run.go:216-222 (пропуск по неизменному ключу, докрутка по слоям run.go:247-262); internal/webapi/handlers_mcp.go:1068-1087 (TextHash и ключ строки разбора при очистке книги).
- Прод-вызов: да: RunPipeline (run.go:175) на задачах forge-book (forge_book.go:154) и deepread (main.go:1625).
- Наблюдение: forge_log kind='deepread' (сводка: чанки/сцены/персонажи/staging/полосы/рейтинг), stdout задачи (main.go:1640-1643).
- Тест: живой — internal/deepread/key_test.go:24; internal/deepread/run_test.go:500 (TestRunPipelineRelayersOnKey — докрутка/перезапись по ключу).
- Вердикт: работает

#### Карта книги-источника (bookmap)
- Заявлено: digest/modules/M-13-internal-deepread.md:6, :40 («Проход картографа по местам и сценам»), :76-77 — «карта книги строится лишь задачей deepread (мёртвый экспорт LoadBookMap удалён в T-27-01, D-046)».
- Писатель: internal/deepread/bookmap.go:146 (BuildBookMap), :374 (writeBookMap → forge_log kind='book_map' :24); LLM-вызов картографа — bookmap.go:172 (Slot.Generate, маршрут sources_map: cmd/tns65/main.go:1675-1678).
- Читатель: нет — LoadBookMap удалён (M-13:77); содержимое карты (Places/Scenes/Text) не читает ни один прод-модуль, только очистка книги по book_id (internal/webapi/handlers_mcp.go:1038-1073) и печать счётчиков (main.go:1650).
- Прод-вызов: да: только задача `tns65 swarm-task deepread` → main.go:1649 buildBookMap → BuildBookMap; ковка forge-book карту не строит; пропуск прохода не отменяет разбор (main.go:1649-1651).
- Наблюдение: строка forge_log kind='book_map' (JSON), stdout задачи.
- Тест: живой — internal/deepread/bookmap_test.go:108, :158 (фикстуры book_place/book_scene, фейк-слот картографа).
- Вердикт: формально

#### Реестр сюжетных архетипов (base/archetypes.json) при рождении и композиции
- Заявлено: digest/modules/M-33-internal-structural.md:11-12 — «Реестр 14 семей драмы… источник — `engine/base/archetypes.json`, порядок записей канонический»; M-33:20, :47-48 (отпечаток sha256; ровно 14 семей).
- Писатель: файл поставки; чтение — internal/structural/family.go:24 (FamiliesPath), :41 (LoadFamilies), :69 (RegistrySHA256); отпечаток в world_meta пишет рождение мира — internal/birth/birth.go:394-396 (ключ family_registry_sha256 :104), anchor_families — internal/birth/anchormat.go:156.
- Читатель: internal/turn/composition.go:107 (loadCompositionFamilies — стадия композиции хода), :296 (readAnchorFamilies → слагаемое запроса скоринга), :455 (registryChanged → поле registry_changed события turn.composition); internal/workshop/compose.go:139 (ForgeComposition — классификация семьи кодом); cmd/tns65/main.go:1491 и internal/webapi/service.go:387 (загрузка реестра для ковки книги).
- Прод-вызов: да: рождение мира (internal/birth), каждый ход (internal/turn/stages.go:183 compositionStage), ковка книги (main.go:1491 → RunForgeBook → ForgeComposition).
- Наблюдение: world_meta (anchor_families, family_registry_sha256), bank_pool.family_primary, журнал turn.composition (включая registry_changed).
- Тест: живой — internal/structural/family_test.go (инварианты 14 семей); internal/turn/composition_test.go:174 (сверка отпечатка).
- Вердикт: работает

#### Техники и моральные позиции сцен — потребление
- Заявлено: digest/modules/M-33-internal-structural.md:13-16 — «Тип композиции: … техника, моральная позиция… закрытые списки: 10 техник и 6 моральных позиций; значение вне списка — ошибка валидации»; M-33:72 — ValidTechnique/ValidMoralStance на ковке (internal/workshop/compose.go).
- Писатель: internal/workshop/compose.go:87 (Compose — LLM извлекает поля, закрытые списки в промпте :193), :116-121 (сборка Composition), internal/workshop/forge_pipeline.go:195 (INSERT bank_pool kind='drama' с technique/moral_stance/inversion_flag); канон списков — internal/structural/composition.go:26-52 (techniques, moralStances).
- Читатель: internal/turn/composition.go:375 (structural.Score: techniqueFit internal/structural/score.go:248, moralStanceFit :259 — при незаполненных Query.Techniques/MoralStances дают 0.5 за заданное поле), :469 (compositionGuide → инструкция Ткачу, internal/turn/stages.go:892); журнал turn.composition (composition.go:440-443).
- Прод-вызов: да: ковка книги (forge-book → ForgeComposition → Compose со слотом провайдера) и каждый ход (стадия composition + путь Ткача weaverReply).
- Наблюдение: bank_pool (technique, moral_stance, inversion_flag), строка руководства в промпте Ткача, событие turn.composition (technique/moral_stance).
- Тест: живой — internal/workshop/compose_test.go:20 (TestForgeComposition), :191 (вне закрытых списков); internal/structural/composition_test.go.
- Вердикт: работает

#### Валидация композиции — вызов и исход
- Заявлено: digest/modules/M-33-internal-structural.md:51-53 — «family_primary обязателен, pattern_secondary не равен family_primary, техника и моральная позиция — только из закрытых списков (Composition.Validate)»; M-33:73-74 — «им отбраковываются битые строки банка при выборке кандидатов».
- Писатель: internal/structural/composition.go:63 (Composition.Validate); на ковке — internal/workshop/compose.go:160 (validateComposition: :166 совпадение secondary, :172-176 закрытые списки), исход провала — ≤2 повтора, затем family-only fallback и строка forge_log (compose.go:94-135, :229).
- Читатель: internal/turn/composition.go:247 (c.Validate() — битые строки bank_pool пропускаются при выборке кандидатов).
- Прод-вызов: да: ковка (internal/workshop/compose.go:87, :139) и каждый ход (internal/turn/composition.go:213 readDramaCandidates).
- Наблюдение: forge_log шага compose (fallback/family_mismatch), отсутствие битых строк в выборе хода; непрошедшие значения не попадают в bank_pool.
- Тест: живой — internal/workshop/compose_test.go:191; internal/turn/composition_test.go (фильтр битых кандидатов).
- Вердикт: работает

#### Скоринг композиции и веса из конфигурации
- Заявлено: digest/modules/M-33-internal-structural.md:17, :31-37 — «Скоринг кандидатов: детерминированная сумма слагаемых, без модели» (7 слагаемых, 3 жёстких правила, веса 0.28/0.18/0.15/0.12/0.10/0.10/0.07, withDefaults); но M-33:76-79 — «Тёмные подсистемы — чтение весов из конфигурации: LoadCompositionConfig и её parseCompositionSection не зовёт продакшн, стадия строится без весов (internal/turn/stages.go:167), поэтому секция composition: в engine/config.yaml до хода не доезжает».
- Писатель: internal/structural/score.go:140 (Score), :60 (DefaultConfig), :77 (LoadCompositionConfig), :88 (parseCompositionSection; инвариант w_family ≤ 0.30 :110-112).
- Читатель: internal/turn/composition.go:375 (Score при выборе кандидата), :128-132 (compositionConfig → LoadCompositionConfig("config.yaml")); internal/turn/stages.go:183 (cfg: p.compositionConfig() — веса реально передаются стадии).
- Прод-вызов: да: каждый ход — стадия composition (stages.go:183 → compositionStage.Run → pickComposition composition.go:177); секция composition: engine/config.yaml:161-171 до хода доезжает.
- Наблюдение: score в событии turn.composition (composition.go:441); выбор композиции влияет на промпт Ткача и счётчики дрейфа.
- Тест: живой — internal/structural/score_test.go; internal/turn/composition_test.go:596 (разбор секции конфигурации).
- Вердикт: расхождение (M-33:76-79 объявляет чтение весов тёмной подсистемой и ссылается на stages.go:167 «без весов»; код internal/turn/stages.go:183 передаёт cfg из LoadCompositionConfig, internal/turn/composition.go:124 — фикс D-168)

#### Дрейф приёмов (счётчики family_usage)
- Заявлено: digest/modules/M-33-internal-structural.md:18-19 — «Дрейф (счётчики использования семей): сколько раз семья выпала в текущей главе и за всю книгу»; M-33:39-43 — ResetScope из internal/book/wake.go:181, пороги «почти запрещает» 3 (DefaultDriftForbidAfter) и «периодически обязана» каждые 5 (DefaultForceEvery).
- Писатель: internal/structural/drift.go:36 (BumpUsage), :88 (ResetScope); прод-вызов записи — internal/turn/composition.go:484-496 (commitCompositionUsage, транзакция core) из стадии коммита internal/turn/stages.go:1241; сброс chapter-счётчиков — internal/book/wake.go:180 (ResetScope(ScopeChapter)).
- Читатель: internal/turn/composition.go:186-187 (readUsage → structural.Usage, drift.go:62), :400 (порог DefaultDriftForbidAfter=3 исключает семью при чужом кандидате), :202 (seq % DefaultForceEvery == 0 → forceCompositionPick :394).
- Прод-вызов: да: каждый ход (стадия composition читает, стадия коммита пишет), открытие главы (wake.go:180 сбрасывает chapter-область).
- Наблюдение: таблица мира `family_usage` (scope chapter/book, миграция internal/db/schema/world/0012_structural_drift.sql), поле seq в событии turn.composition.
- Тест: живой — internal/structural/drift_test.go:57-119 (BumpUsage и ErrForeignWriter чужому хэндлу); internal/turn/composition_test.go:326-357 (счётчики выросли после хода, порог/форс); фикстура seedBookUsage (composition_test.go:181) — только для читателя, писатель проверен отдельно.
- Вердикт: работает

#### Запись счётчиков дрейфа (BumpUsage) — заявленное мёртвым
- Заявлено: digest/modules/M-33-internal-structural.md:80-81 — «`BumpUsage` мёртв: живой ход пишет счётчики собственным SQL в транзакции».
- Писатель: internal/structural/drift.go:36 (BumpUsage) — единственный писатель family_usage в проде.
- Читатель: internal/turn/composition.go:490 (structural.BumpUsage(tx, ...) — живой ход зовёт именно его; собственного SQL в ходе нет).
- Прод-вызов: да: internal/turn/stages.go:1241 → commitCompositionUsage (composition.go:484).
- Наблюдение: family_usage (см. «Дрейф приёмов»).
- Тест: живой — internal/structural/drift_test.go:57; internal/turn/composition_test.go:326 (рост счётчиков после коммита хода).
- Вердикт: расхождение (док объявляет BumpUsage мёртвым и «собственный SQL» хода; код хода зовёт BumpUsage, комментарий composition.go:482-483 — фикс D-169)

#### Термин «Дрейф» в GLOSSARY
- Заявлено: GLOSSARY.md:72 — «Дрейф | Числовое расхождение вектора общего намерения по главам с якорем; меряется ночью | `internal/structural/drift.go`; `family_usage`».
- Писатель: формулировке сущности соответствует internal/book/claim.go:287 (ClaimDrift = 1 − cos(вектор заявки, центроид векторов глав)), а указанные кодовые идентификаторы — счётчики дрейфа приёмов internal/structural/drift.go:36 (совсем другая механика, см. «Дрейф приёмов»).
- Читатель: ClaimDrift — internal/book (полоса дайджеста, claim_test.go:174); family_usage — internal/turn/composition.go:186.
- Прод-вызов: обе механики живые, но это разные механики с разными таблицами (book_claim/векторы глав против family_usage).
- Наблюдение: дрейф заявки — число в дайджесте/полосе; дрейф приёмов — таблица family_usage.
- Тест: живой для ClaimDrift — internal/book/claim_test.go:77 (TestClaim, :174); для счётчиков — drift_test.go:57.
- Вердикт: расхождение (определение глоссария описывает дрейф заявки книги, кодовый идентификатор указывает на счётчики дрейфа приёмов)

#### Привязка термина «Глубокий разбор» к internal/deepread
- Заявлено: GLOSSARY.md:85 — «Глубокий разбор | Один дешёвый вызов LLM на первую реплику главы: намерение, план, предчувствие, тема с цитатами | `internal/book/deepread.go`; `internal/deepread`».
- Писатель: сущности соответствует internal/book/deepread.go:42-44 (DeepReadResult: intent/plan/foreboding/open_thread с цитатами, запись в deep_reads :182-184) — пакет internal/deepread тут не участвует; сам internal/deepread разбирает книгу, а не первую реплику (run.go:175).
- Читатель: поля разбора реплики читают Ткач и Пифия (internal/book/deepread.go:57-59, citations_json :64-76); к internal/deepread эта механика не обращается — импорта `tns65/internal/deepread` в internal/book/deepread.go нет (список импортов :3-16).
- Прод-вызов: механика первой реплики живёт в internal/book (свой путь живого хода); internal/deepread вызывается задачами разбора книги (см. п.1).
- Наблюдение: таблица deep_reads; события deepread.call (internal/book/deepread.go:20, :126) против forge_log разбора книги.
- Тест: internal/book/deepread_test.go:24 (TestDeepRead) — для первой реплики; тестов, связывающих internal/deepread с этой механикой, нет.
- Вердикт: расхождение (глоссарный кодовый идентификатор `internal/deepread` относится к разбору книги, а не к разбору первой реплики)

## 10. LLM-слой — internal/models, providerroute, llmparams, prompts, lemmarpc, embedserver, providercfg

#### Ткач: локальная генерация прозы (слот weaver) — стрим и финальный текст
- Заявлено: GLOSSARY.md:24 — «Ткач: живая модель, пишущая прозу сцены, модель сменная»; DOCS/06-MODELS-AND-SEED.md:159 — слот Ткача заполняется локальной моделью или внешним API-провайдером; digest/modules/M-21-internal-models.md:3 — «локальная генерация на порту :5001 (Ткач)»
- Писатель: engine/internal/models/weaver.go:95 (StreamParams → POST /completion, канал чанков); финальный текст накапливает engine/internal/turn/weaver_path.go:79 (streamWeaver, порог тишины engine/internal/turn/weaver_path.go:55)
- Читатель: engine/internal/turn/stages.go:927 (streamScene → reply хода), engine/internal/webapi/handlers_chat.go:233 (OnChunk → broadcastTurnDraft в WS)
- Прод-вызов: да: engine/cmd/tns65/main.go:189 (providerroute.DefaultChatWeaver → deps.Weaver) → engine/internal/webapi/handlers_chat.go:217 (turn.Pipeline.Run) → engine/internal/turn/stages.go:886 (weaverReply) → engine/internal/turn/stream.go:67 → engine/internal/turn/weaver_path.go:79
- Наблюдение: реплика хода в HTTP/WS-ответе чата (черновик по чанкам + финальный текст), строка вызова в state/usage.jsonl
- Тест: живой (engine/internal/models/weaver_test.go:41, engine/internal/providerroute/slot_test.go:80)
- Вердикт: работает

#### Внешние провайдеры: OpenAI-совместимый и Gemini — вызов, парсинг
- Заявлено: DOCS/10-STATION-SETTINGS.md:258 — протокол `openai`: POST `<base_url>/chat/completions`, чтение SSE (`delta.content`); протокол `gemini` — родной `generateContent`; digest/modules/M-21-internal-models.md:10-12 — четыре HTTP-клиента за контрактами Chat/Embedder
- Писатель: engine/internal/models/provider.go:318 (StreamParams: `/v1beta/models/…:streamGenerateContent`, разбор JSON-потока emitGeminiJSON engine/internal/models/provider.go:435, geminiStreamTexts engine/internal/models/provider.go:472); engine/internal/models/openai.go:131 (StreamParams: SSE → openAIChunkText engine/internal/models/openai.go:203)
- Читатель: engine/internal/providerroute/slot.go:53 (client.StreamParams), engine/internal/turn/slots.go:239,246 (ProviderSlotTimeout)
- Прод-вызов: да: чат — engine/cmd/tns65/main.go:189 → engine/internal/providerroute/slot.go:53; мастерская — engine/cmd/tns65/main.go:948 → engine/internal/workshop/routed_slot.go:98; разведка — engine/internal/paganel/scout_route.go:139 → engine/internal/paganel/deep_scout.go:341,348
- Наблюдение: проза в ответах чата/глав; usage.jsonl (поле `provider`); события `provider.failover`/`provider.exhausted` (engine/internal/providerroute/slot.go:66-80)
- Тест: живой (engine/internal/models/provider_test.go:151, engine/internal/models/openai_test.go:14)
- Вердикт: работает

#### Список моделей провайдера («Список»)
- Заявлено: DOCS/10-STATION-SETTINGS.md:261 — «Список» вызывает `GET /api/providers/models?provider=<имя>`: курируемый `models = […]` без сети, иначе Gemini `/v1beta_models` или OpenAI `/models`; ключ не попадает в URL
- Писатель: engine/internal/models/openai.go:241 (ListOpenAIModels), engine/internal/webapi/handlers_provider_models.go:86 (fetchGeminiModels)
- Читатель: engine/internal/webapi/handlers_provider_models.go:236 (handleProviderModels → JSON интерфейса)
- Прод-вызов: да: engine/internal/webapi/routes.go:133 (GET /api/providers/models) → handleProviderModels
- Наблюдение: JSON-ответ списка моделей карточки «Провайдеры»; 409 «provider key is not set» / «provider key rejected» (engine/internal/webapi/handlers_provider_models.go:249-262)
- Тест: живой (engine/internal/models/openai_test.go:82; engine/internal/webapi/handlers_provider_models_test.go — подмена сетевой функции ListGeminiModels, хэндл реальный)
- Вердикт: работает

#### Скачивание GGUF (fetch) и установка модели — от UI до диска
- Заявлено: DOCS/06-MODELS-AND-SEED.md:20-22 — «Скачивание моделей — штатная функция web-сервера (UI): установить или заменить модель роли, прогресс загрузки, контроль целостности, откат»; DOCS/06-MODELS-AND-SEED.md:41-45 — параллельные Range-отрезки, докачка от размера отрезка, слияние, sha256 при слиянии, события `model.download.start|done|fail`; DOCS/10-STATION-SETTINGS.md:209,215 — большие GGUF качает браузер (adopt), движок подключает готовый файл
- Писатель: engine/internal/models/fetch.go:104 (DownloadFile; прогресс — engine/internal/models/fetch.go:469-510; sha256 при слиянии — engine/internal/models/fetch.go:522-558); установка в манифест — engine/internal/webapi/model_files.go:185 (installModelFile)
- Читатель: engine/internal/webapi/handlers_settings.go:1816-1824 (Progress → setModelJob) и GET /api/settings/models/status (engine/internal/webapi/routes.go:121); файл модели читает ребёнок роли — engine/internal/webapi/handlers_settings.go:1642 (startInstalledModelChild)
- Прод-вызов: да: POST /api/settings/models/install (engine/internal/webapi/routes.go:119) → engine/internal/webapi/handlers_settings.go:1757 → engine/internal/webapi/service.go:409 (`sv.FetchModelToFile = models.DownloadFile`)
- Наблюдение: файлы world_db/models/<роль>/ и manifest.json, события журнала `model.download.start|done|fail`, прогресс задания в /api/settings/models/status
- Тест: живой (engine/internal/models/fetch_test.go:137,212; частичный отрезок для докачки тест создаёт как состояние обрыва — то же, что оставляет прод-запись engine/internal/models/fetch.go:392)
- Вердикт: работает

#### Журнал вызовов CallRecord → state/usage.jsonl
- Заявлено: DOCS/10-STATION-SETTINGS.md:167 — «выбор провайдера … виден в журнале вызовов `engine/state/usage.jsonl` (поле `provider`)»; digest/modules/M-21-internal-models.md:15,43 — строки JSON через AppendCall/ReadCalls, журнал — снимок, не источник истины
- Писатель: engine/internal/turn/weaver_path.go:33-50 (recordCall → models.AppendCall), engine/internal/paganel/deep_scout.go:213-226; сам AppendCall — engine/internal/models/provider.go:558
- Читатель: engine/internal/webapi/handlers_monitor.go:161,186 (ReadCalls → GET /api/monitor, роли/ошибки/время/лимиты), engine/internal/webapi/handlers_providers.go:51 (readUsageTotals → квоты и деньги карточек)
- Прод-вызов: да: ход чата engine/internal/turn/stages.go:935 (s.recordCall) → файл → engine/internal/webapi/routes.go:135 (GET /api/monitor → engine/internal/webapi/handlers_monitor.go:97)
- Наблюдение: файл state/usage.jsonl; экран монитора; квоты карточек «Провайдеры»
- Тест: маскирует engine/internal/webapi/handlers_providers_test.go:57 (writeProviderUsage пишет строки журнала напрямую os.WriteFile, минуя models.AppendCall, — включая `cost_millis` и роли `editor`/`gemini-*`, которых прод-писатели не производят: engine/internal/turn/weaver_path.go:38-45 пишет только role=weaver без tokens/cost, поле `cost_millis` не пишет никто)
- Вердикт: работает

#### Маршрутизация чата (route_chat): ротация, карантин отказавших, локальная запаска
- Заявлено: DOCS/10-STATION-SETTINGS.md:266-267 — «порядок в списке — ротация», ошибка до первого чанка уходит следующему, 429 — карантин 10 минут (`Retry-After` главнее), 401/403 — до перезапуска, `local` разрешён последним, пустой список — `slots.default`; digest/modules/M-28-internal-providerroute.md:44-52
- Писатель: engine/internal/providerroute/router.go:180 (candidates — круг ротации `calls(task) % len(alive)`), engine/internal/providerroute/router.go:226 (markFailure — карантин 429/Retry-After, выбывание 401/403/402), engine/internal/providerroute/router.go:293 (failoverAllowed); откат до первого чанка — engine/internal/providerroute/slot.go:37; запасные пути — engine/internal/providerroute/route.go:111 (RouteFor), engine/internal/providerroute/route.go:128 (normalizeRoute, local в конец)
- Читатель: engine/internal/providerroute/slot.go:53 (клиенты выбранного провайдера), engine/internal/turn/weaver_path.go:79 (Stream слота чата)
- Прод-вызов: да: engine/cmd/tns65/main.go:189 (DefaultChatWeaver, engine/internal/providerroute/chat_weaver.go:19) → ход чата
- Наблюдение: события `provider.failover`/`provider.exhausted` (engine/internal/providerroute/slot.go:66-80), `slot.wiring_fail` (engine/internal/providerroute/chat_weaver.go:48); usage.jsonl (провайдер последнего вызова); ответ чата
- Тест: живой (engine/internal/providerroute/router_test.go:200,287,530; engine/internal/providerroute/slot_test.go:80)
- Вердикт: работает

#### Маршрутизация мастерской (route_sources / route_editor / route_sources_map)
- Заявлено: DOCS/10-STATION-SETTINGS.md:268-270 — варка книги по `route_sources`, литературная обработка главы по `route_editor`, карта книги по `route_sources_map` с каскадом на `route_sources` и `slots.default`; ротация между запросами, промпт и температура остаются у роли
- Писатель: engine/internal/providerroute/router.go:180,226 (общий роутер) + engine/internal/workshop/routed_slot.go:87 (GenerateParams: один запрос на кусок, поток одной модели собирается в строку)
- Читатель: engine/internal/workshop/generate.go:136 (slotGenerate), engine/internal/book/digest.go:66 (editor_digest), engine/internal/deepread/bookmap.go:203 (bookmap)
- Прод-вызов: да: engine/cmd/tns65/main.go:936-951 (wireWorkshopSlot: Slot(TaskSources) + RouteRoles(Slot(TaskEditor), EditorRoles)) → workshop.SetSlot; engine/cmd/tns65/main.go:1667-1674 (buildBookMap: Slot(TaskSourcesMap))
- Наблюдение: forge_log (в т.ч. `kind='book_map'`), тексты глав/дайджестов, события failover/exhausted
- Тест: живой (engine/internal/providerroute/router_test.go:226 TestRouterForwardsParams, engine/internal/providerroute/route_test.go:94 TestRouteForFallbacks)
- Вердикт: работает

#### Маршрутизация разведки (route_scout_real/fiction/mixed)
- Заявлено: DOCS/10-STATION-SETTINGS.md:266 — «Разведка Паганеля в игре выбирает маршрут по режиму походов активного мира (`travel_mode` из `world_meta`) … без ключей разведка пропускается и ход не блокируется»; digest/modules/M-28-internal-providerroute.md:11-12 — семь задач маршрутизации, включая TaskScout*
- Писатель: engine/internal/paganel/scout_route.go:105 (LoadRoutedScout: BuildRoute engine/internal/paganel/scout_route.go:126 + router.Slot engine/internal/paganel/scout_route.go:139), строка usage.jsonl разведки — engine/internal/paganel/deep_scout.go:213-226
- Читатель: engine/internal/paganel/scout_route.go:64 (RoutedScout.Fetch читает travel_mode из world_meta) — прод-вызова нет; живой потребитель — BirthScout engine/internal/paganel/scout_route.go:76 → engine/internal/birth/deep_scout.go:51 (runDeepScout)
- Прод-вызов: да только при рождении мира: engine/cmd/tns65/main.go:756 и engine/internal/webapi/handlers_atlas.go:236 → engine/internal/webapi/scout_wiring.go:15; «в игре» по travel_mode мира (Fetch) — только тесты
- Наблюдение: usage.jsonl (роль scout), журнал разведки (logCall engine/internal/paganel/deep_scout.go:228), фоновые темы рождения мира
- Тест: маскирует engine/internal/paganel/scout_route_test.go:129 (зовёт RoutedScout.Fetch — точку входа, которой прод не вызывает; живой контур — только BirthScout)
- Вердикт: расхождение (док описывает игровой выбор маршрута по travel_mode мира, прод-контур — только рождение; digest/modules/M-28-internal-providerroute.md:84-86 утверждает обратное — что LoadRoutedScout тёмный, а LoadDeepScout живой: в коде LoadDeepScout зовут только тесты engine/internal/paganel/deep_scout_test.go:236)

#### Параметры запросов из настроек (llmparams): температура, потолок токенов, таймауты
- Заявлено: DOCS/10-STATION-SETTINGS.md:99 — «Параметры `llm.gen_*` доходят до тела запроса генерации: `gen_max_tokens` → `n_predict` … `gen_temperature` → `temperature` … Температура роли из `world_meta` главнее станковой»; DOCS/10-STATION-SETTINGS.md:36-40
- Писатель: engine/internal/llmparams/llmparams.go:215 (Resolve), engine/internal/llmparams/llmparams.go:261 (Params); тела запросов — engine/internal/models/weaver.go:76-83 (`n_predict`/`temperature`/`top_p`/`top_k`/`reasoning_budget`), engine/internal/models/openai.go:88-97 (`max_tokens`/…/`reasoning_effort`), engine/internal/models/provider.go:218 (geminiConfig); таймауты — engine/internal/llmparams/llmparams.go:109 → engine/internal/providerroute/route.go:101 → engine/internal/turn/slots.go:227-246
- Читатель: engine/internal/workshop/generate.go:127-131 (paramsFor → llmparams.Params) → engine/internal/workshop/routed_slot.go:87 → engine/internal/providerroute/slot.go:53; экран настроек — engine/internal/webapi/handlers_settings.go:969-988; составы ролей world_meta — engine/internal/llmparams/llmparams.go:73 ← engine/cmd/tns65/main.go:1345-1346
- Прод-вызов: да для мастерской (route_sources/editor/deepread) и для таймаутов всех слотов; НЕТ для чата/Ткача: путь идёт через `ProseSlot.Stream(ctx, prompt)` без параметров (engine/internal/turn/weaver_path.go:60-63, вызов engine/internal/turn/weaver_path.go:85) → engine/internal/providerroute/slot.go:32 отдаёт пустые GenerateParams
- Наблюдение: поля генерации видны в телах workshop-запросов; запрос Ткача уходит с дефолтом модели; обрыв по `llm.gen_timeout`
- Тест: живой для клиентов (engine/internal/models/params_test.go:43,98,163) и Resolve (engine/internal/llmparams/llmparams_test.go:99); сквозного «конфиг → тело запроса чата» нет, и он не пройдёт: чатский путь параметры не несёт
- Вердикт: расхождение

#### Таблица промптов по ролям (prompts)
- Заявлено: DOCS/10-STATION-SETTINGS.md:16 — «`packs/ru/prompts.json` … файл читается при старте ядра, правка доезжает до запросов модели без пересборки»; DOCS/10-STATION-SETTINGS.md:18 — «правка роли `role.<роль>.prompts` в `world_meta` главнее файла»
- Писатель: engine/internal/prompts/prompts.go:60 (Load — prompts.json пакета), engine/internal/prompts/prompts.go:107 (ForRole: override из llmparams.Prompts engine/internal/prompts/prompts.go:111), engine/internal/prompts/prompts.go:155 (Render)
- Читатель: engine/internal/turn/stages.go:891 (инструкция Ткача), engine/internal/turn/prepath.go:728, engine/internal/workshop/compose.go:200, engine/internal/deepread/bookmap.go:203, engine/internal/book/chapter.go:598 и др.
- Прод-вызов: да: engine/cmd/tns65/main.go:1338 (prompts.Load при открытии мира) → ход engine/internal/turn/stages.go:891 → промпт модели (engine/internal/models/weaver.go:61)
- Наблюдение: текст промпта в запросе модели и в прозе ответа; правка world_meta перекрывает файл
- Тест: живой (engine/internal/prompts/prompts_test.go:27,147)
- Вердикт: работает

#### Клиент лемматизатора (lemmarpc): stdio-json, вызов из хода
- Заявлено: DOCS/06-MODELS-AND-SEED.md:15 — «лемматизатор пакета … контракт stdio/JSON (лемма, часть речи, метки)»; GLOSSARY.md:83 — «Лемматизатор пакета … `internal/lemmarpc`; `cmd/tns65-lemmaru`»
- Писатель: engine/internal/lemmarpc/client.go:84 (Lemmatize: запрос/ответ stdio-JSON через engine/internal/lemmarpc/protocol.go:50,68); сервер — engine/cmd/tns65-lemmaru/main.go:52-59
- Читатель: engine/internal/turn/stages.go:324 (леммы сегментов реплики), engine/internal/censor/censor.go:64, engine/internal/deepread/lemmas.go:124
- Прод-вызов: да: engine/cmd/tns65/main.go:184 (deps.Lemmatizer = webapi.DefaultPackLemmatizer, engine/internal/webapi/chat_lemmatizer_pack.go:16 → lemmarpc.NewClient) → engine/internal/webapi/handlers_chat.go:228 → engine/internal/turn/stages.go:324
- Наблюдение: леммы в разрезе реплики (cut), словарная цензура реплик; событие `lemma.fail`
- Тест: живой (engine/internal/lemmarpc/client_test.go:117; engine/internal/lemmarpc/golden_test.go:45 — золотой прогон реального tns65-lemmaru)
- Вердикт: работает

#### Локальный эмбеддер как дочерний процесс (embedserver): запуск и health-check
- Заявлено: DOCS/06-MODELS-AND-SEED.md:143-152 — «`llama-server` на :5001/:5002 … ребёнком ядра-надзирателя … для эмбеддера health дополняется косинус-проверкой пулинга»; DOCS/10-STATION-SETTINGS.md:231 — строка станции «вектор смысла (health и пулинг)»
- Писатель: engine/internal/embedserver/embedserver.go:53 (Args — `--embeddings --pooling cls`, батчи = контексту), engine/internal/embedserver/embedserver.go:72 (Child → supervisor.Config), engine/internal/embedserver/embedserver.go:96 (Check), engine/internal/embedserver/embedserver.go:105 (StatusOf)
- Читатель: engine/internal/webapi/handlers_settings.go:1497 (ModelChildren → Spec.Child engine/internal/webapi/handlers_settings.go:1590), engine/internal/webapi/handlers_settings.go:360 (readEmbedderStatus), engine/internal/webapi/handlers_settings.go:1697 (Check при установке/перезапуске)
- Прод-вызов: да: engine/cmd/tns65/main.go:271-280 (supervisor.Load + appendModelChildren(webapi.ModelChildren(svc)) → ребёнок :5002); карточка станции — GET /api/settings (engine/internal/webapi/handlers_settings.go:1121)
- Наблюдение: процесс llama-server :5002; строки «Что сейчас работает» (`station`); откат манифеста при провале Check
- Тест: живой (engine/internal/embedserver/embedserver_test.go:88,102,115)
- Вердикт: работает

#### Реестр провайдеров (providercfg): чтение providers.toml
- Заявлено: DOCS/10-STATION-SETTINGS.md:11 — «Справочник внешних провайдеров `engine/providers.toml` … читается при каждом запросе, правка не требует пересборки»; DOCS/10-STATION-SETTINGS.md:253-260 — формат `[[providers]]`/`[[models]]`, битые строки пропускаются, файла нет — встроенный минимум
- Писатель: engine/internal/providercfg/providercfg.go:84 (Load), engine/internal/providercfg/providercfg.go:107 (Parse), engine/internal/providercfg/providercfg.go:247 (defaultProviders)
- Читатель: engine/internal/providerroute/router.go:67 (NewRouter), engine/internal/webapi/providers_catalog.go:14 (readProviderCatalog) → engine/internal/webapi/handlers_providers.go:77, engine/internal/webapi/handlers_provider_models.go:236, engine/internal/paganel/scout_route.go:115
- Прод-вызов: да: engine/cmd/tns65/main.go:948 (NewRouter(providercfg.Load("providers.toml"))); GET /api/providers (engine/internal/webapi/handlers_providers.go:109)
- Наблюдение: карточки «Провайдеры» (модель, цена, квота), валидация маршрутов (PUT /api/providers/routes, engine/internal/webapi/handlers_settings.go:519)
- Тест: живой (engine/internal/providercfg/providercfg_test.go:172 TestShippedProvidersFile — реальный engine/providers.toml)
- Вердикт: работает

#### Пресеты реестра (DOCS/10: «код workshop.Presets()»)
- Заявлено: DOCS/10-STATION-SETTINGS.md:54 — «Провайдеры — пресеты реестра … код `workshop.Presets()` … `local`/`gemini-flash`/`gemini-pro`; выбор пресета — `slots.default`»
- Писатель: заявленный — engine/internal/workshop/queue.go:84 (Presets) — не зовётся ниоткуда (grep по репозиторию: только определение); фактический список экрана собирает engine/internal/webapi/handlers_settings.go:403 (buildSettingsPresets из providers.toml)
- Читатель: engine/internal/webapi/handlers_settings.go:305-336 (поле `presets` ответа настроек)
- Прод-вызов: да у webapi-сборщика (GET /api/settings); у заявленного workshop.Presets — ни прод, ни тесты
- Наблюдение: поле `presets` в GET /api/settings
- Тест: нет на заявленный писатель (workshop.Presets)
- Вердикт: расхождение (док называет источником пресетов код workshop.Presets(), экран берёт их из webapi/providers.toml)

#### Тёмные символы models из digest M-21 (AppendUsage, CompleteChat/degradeChat/fallbackChat, ProviderPresets/ResetProvider)
- Заявлено: digest/modules/M-21-internal-models.md:15 — «Журнал вызовов станка: строки JSON через `AppendCall`, `AppendUsage`, `ReadCalls`»; digest/modules/M-21-internal-models.md:65-70 — «Тёмные подсистемы: деградация на локальную запаску — `CompleteChat`, `degradeChat`, `fallbackChat`, константа `PathFallback` … счётчики `Usage` и `AppendUsage` … заводские пресеты `ProviderPresets`, `ResetProvider`»
- Писатель: нет — в engine/internal/models перечисленных символов нет (grep по пакету находит только ProviderByName, engine/internal/models/provider.go:51)
- Читатель: нет
- Прод-вызов: только тесты — нет даже их: grep по всему engine даёт ноль совпадений по AppendUsage/CompleteChat/degradeChat/fallbackChat/ProviderPresets/ResetProvider
- Наблюдение: нет; деградацию слота фактически делает internal/turn событием `slot.degraded` (engine/internal/turn/stages.go:831)
- Тест: нет
- Вердикт: расхождение (digest описывает существующие, но «тёмные» символы; в коде их нет — видимо, удалены; утверждение digest о их наличии коду противоречит)

работает 11 / формально 0 / отсутствует 0 / расхождение 4

## 11. Веб-интерфейс и каналы — internal/webapi, web

#### Таблица маршрутов /api/* (ROUTES.md ↔ роутер)
- Заявлено: engine/internal/webapi/ROUTES.md:1-3 — «Единственный эталон маршрутов веба игрока… список ниже обязан совпадать с роутером дословно»; digest/modules/M-40-internal-webapi.md:57-58 — «Маршрут существует только через таблицу маршрутов; ROUTES.md и тест сверяют её дословно»
- Писатель: engine/internal/webapi/routes.go:65-141 (`routeSpecs`: 72 маршрута + e2e-строка, routes.go:140)
- Читатель: engine/internal/webapi/routes.go:170-187 (`router.ServeHTTP`: 405/404 по контракту, коды routes.go:11-17)
- Прод-вызов: да: engine/cmd/tns65/main.go:235 (`webapi.New`) → main.go:237-246 (`Listen`/`Serve`) → engine/internal/webapi/service.go:271 (`accessLog(sv.newRouter())`)
- Наблюдение: HTTP-ответы :8720 по каждому пути; блок ```routes``` (ROUTES.md:124-196) равен роутеру построчно
- Тест: живой — engine/internal/webapi/server_test.go:176 (`TestRouteTable`, DeepEqual routeLines ↔ ROUTES.md); handlers_routes_test.go:157 (док→роутер), :183 (пути app.js → таблица)
- Вердикт: работает

#### WebSocket-стрим ответа (OnChunk → порции → chat.js)
- Заявлено: engine/internal/webapi/ROUTES.md:200-212 — топик `turn.stream`, фрейм `{"event_type":"chunk","payload":{"stream_id","text"}}`; digest/modules/M-40-internal-webapi.md:13-14 — «ответ стримится порциями по топикам WebSocket (OnChunk)»
- Писатель: engine/internal/webapi/handlers_chat.go:233-235 (`OnChunk` конвейера → `broadcastTurnDraft`), :768-779 (рассылка в `Hub.Broadcast`, ws.go:60-70); черновики генерации — engine/internal/turn/stages.go:927 (`streamScene` → `onChunk`)
- Читатель: engine/web/static/chat.js:598-621 (подписка `{"type":"subscribe","topics":["turn.stream"]}`, `ws.onmessage`), :576-593 (`onChunk` дописывает текст в DOM-лист чата)
- Прод-вызов: да: main.go:235 → POST /api/turn (routes.go:73) → handlers_chat.go:129-242 → turn.Pipeline.Run → Hub → client.send (ws.go:176-187)
- Наблюдение: WS-фреймы топика `turn.stream` и текст на экране чата (DOM)
- Тест: живой — engine/internal/webapi/handlers_chat_test.go:733 (`TestTurnStream`: реальный /ws-хаб, POST /api/turn, гейтовый слот Ткача; чанки до конца POST)
- Вердикт: работает

#### Telegram-канал (long poll getUpdates / sendMessage, исходящие, перезапуск)
- Заявлено: DOCS/10-STATION-SETTINGS.md:141 — «Telegram — единственный внешний канал, и он исходящий (long poll getUpdates/sendMessage, без webhook и входящих сокетов)»; :113 — «Сохранение само перезапускает бота (`PUT /api/settings/channel`)… бот также стартует вместе с ядром (`StartTelegram`)… (`ErrTelegramNotConfigured`)»; :161-162 — события `telegram.connect` / `telegram.poll_error`
- Писатель: engine/internal/webapi/tunnel.go:439-470 (`GetUpdates`: GET `…/getUpdates`), :792-796 (`sendTelegram` → `sendMessage`), :635-653 (`Poll`, событие `telegram.poll_error` :646), :307-343 (`StartTelegram`)
- Читатель: engine/internal/webapi/tunnel.go:601-631 (`relayChat`: реплика → loopback POST /api/turn → ответ в Telegram), :475-497 (`PollOnce`); вне кода — Telegram-клиент игрока
- Прод-вызов: да: engine/cmd/tns65/main.go:66-84 (`startTelegramBot` → `svc.StartTelegram` при старте ядра); перезапуск при сохранении: handlers_settings.go:822-893 (`handleSettingsChannel` → :897-926 `stopTelegramChannel`/`restartTelegramChannel`) → main.go:258-268 (хуки `StopTelegram`/`TelegramRestart`)
- Наблюдение: исходящие HTTPS к api.telegram.org; события журнала `telegram.connect` (tunnel.go:228-233) и `telegram.poll_error` (tunnel.go:646)
- Тест: живой — engine/internal/webapi/telegram_runtime_test.go:39 (`TestStartTelegramLifecycle` на фейковых Bot API/loopback серверах), handlers_channel_test.go:164 (`TestChannelPutRestartsBotOnce`, спай хука перезапуска)
- Вердикт: работает

#### Туннель cloudflared (TunnelConfig, запуск, tunnel_running)
- Заявлено: DOCS/10-STATION-SETTINGS.md:147-149 — «Бинарник cloudflared проект не поставляет… Запуск: scripts/tunnel.sh или tns65 tunnel --run… сухой прогон… пишет событие tunnel.connect»; :242, :249 — `tunnel_running` — «найден живой процесс cloudflared… вне Linux поле всегда false»; :70-71 — `tunnel.edge`/`tunnel.local`
- Писатель: engine/internal/webapi/tunnel.go:79-89 (`TunnelConfig{Edge,Local,Bind,TelegramToken,TelegramChatID}`), :153-159 (`LoadTunnelConfig`), :129-140 (`Command`: `cloudflared tunnel --edge … --url …`); запуск — engine/scripts/tunnel.sh:12-38 (парсинг edge/local из config.yaml, событие `tunnel.connect`) и engine/cmd/tns65/main.go:774-830 (`tns65 tunnel` / `--run` → `scripts/tunnel.sh`)
- Читатель: engine/internal/webapi/handlers_settings.go:301 (LoadTunnelConfig для карточки «Канал»), :386 (`tunnelProcessRunning` → `tunnel_running`; реализация tunnel_proc_linux.go:14-35)
- Прод-вызов: да: main.go:133 (подкоманда `tunnel`) → main.go:774-818; UI-признак — GET /api/settings (routes.go:113) → handlers_settings.go:386
- Наблюдение: событие `tunnel.connect` (tunnel.sh:33-38; tunnel.go:217-226), поле `tunnel_running` в ответе /api/settings
- Тест: живой — engine/internal/webapi/tunnel_test.go (Validate/Command/LoadTunnelConfig, :1-200); сам запуск cloudflared не тестируется (внешний бинарник, запуск отдельной командой)
- Вердикт: работает

#### Сохранение и чтение настроек (settings.html → API → файлы → UI)
- Заявлено: DOCS/10-STATION-SETTINGS.md:110-111 — «telegram_chat_id, edge, local пишутся в секцию tunnel файла engine/config.yaml; токен пишется в engine/settings.toml… с правами 0600»; :10 — «Ключи и токены — engine/settings.toml»; digest/modules/M-40-internal-webapi.md:89 — модуль «пишет… привязки слотов и настраиваемые параметры мира»
- Писатель: engine/internal/webapi/handlers_settings.go:651-673 (`handleSettingsConfig` → `updateConfigScalars` :2296-2297 — config.yaml), :780-808 (`handleSettingsKeys` → `writeSettingsKeys` :2278), :822-893 (`handleSettingsChannel`: tunnel.edge/local/chat_id → config.yaml :852-857, токен → settings.toml :862-871), :2338-2356 (`writeFileAtomic`, chmod 0600); мировые параметры — engine/internal/webapi/world_readonly.go:122-160 (`handleWorldTunables` → `world_meta`)
- Читатель: engine/internal/webapi/handlers_settings.go:260+ (`handleSettingsGet`: `readSettingsKeys` :2248, `LoadConfig` server.go:208, `readWorldMeta`); UI — engine/web/static/app.js:2859 (GET /api/settings), :4322-4418 (PUT → `loadSettingsData` перечитывает), :5279-5330 (живой опрос открытых экранов)
- Прод-вызов: да: /settings.html (routes.go:111) → app.js PUT /api/settings/config|keys|channel (routes.go:116-118)
- Наблюдение: строки config.yaml и settings.toml (0600), строки `world_meta`, ответ GET /api/settings на экране
- Тест: живой — engine/internal/webapi/handlers_channel_test.go:44 (`TestChannelPutRoundTrip`: файлы + GET без токена), handlers_settings_test.go (PUT/GET round-trip)
- Вердикт: работает

#### Мастер первого запуска (wizard.html): шаги + анкета → рождение мира
- Заявлено: DOCS/10-STATION-SETTINGS.md:221 — «Страница /wizard.html при прямом открытии работает сама: встроенный скрипт… ведёт шаги»; engine/internal/webapi/ROUTES.md:56, 72-73 — `/wizard.html` («мастер первого запуска»), `/api/first-run`, `/api/first-run/step` («шаг 4 завершает мастера»); digest/modules/M-40-internal-webapi.md:19 — «мастер запуска»
- Писатель: engine/internal/webapi/handlers_settings.go:2433-2468 (`handleFirstRunGet`/`handleFirstRunStep` → `writeFirstRunState` → `state/first-run.json`); рождение мира — engine/internal/webapi/handlers_atlas.go:254-268 (`handleAtlasBirth` → `birth.Birth`, `setActiveSlug`)
- Читатель: engine/web/static/wizard.js:97-117 (GET /first-run, PUT /first-run/step), :251 (GET /atlas/birth), :270-310 (форма → POST /api/atlas/worlds/birth); engine/web/static/app.js:5279-5330 (перечитывание раз в 2 с)
- Прод-вызов: да: GET /wizard.html (routes.go:112) → wizard.js → routes.go:128-129 (/api/first-run), :94 (POST /api/atlas/worlds/birth) → birth.Birth
- Наблюдение: `state/first-run.json` (шаги 0-4, complete), каталоги `worlds/<slug>/`, активный мир; ответы API на экране
- Тест: живой — engine/internal/webapi/first_run_test.go:24-38 (вызов хэндлеров, идемпотентность шага), handlers_atlas_test.go:168 (`TestAtlasBirth` через `handleAtlasBirth`; сидировка миров — `birth.Birth`, прод-писатель)
- Вердикт: работает

#### Страница atlas: карта и граф миров
- Заявлено: digest/modules/M-40-internal-webapi.md:16-17 — «Атлас: список миров, рождение и переигровка через birth… карта и граф — только чтение»; engine/internal/webapi/ROUTES.md:35-36 — `/api/atlas/worlds/map` (places/paths/hero/rings), `/api/atlas/worlds/graph` (nodes/edges из social_graph)
- Писатель: геоданных — paganel вне webapi; веб-слой только читает (handlers_map.go:61-160: `SELECT` places/characters :139, `social_graph` :159-160)
- Читатель: engine/web/static/map.js:230 (GET /api/atlas/worlds/map → drawMap на canvas), engine/web/static/graph.js:245 (GET /api/atlas/worlds/graph → drawGraph), engine/web/static/app.js:538 (fetch /atlas.html)
- Прод-вызов: да: routes.go:87, 90-92 → handlers_atlas.go:187 (`handleAtlasList` → `birth.List`), handlers_map.go:61, 105
- Наблюдение: canvas карты и графа на экране atlas.html; JSON-ответы вьюпорта
- Тест: живой для читателя — engine/internal/webapi/handlers_map_test.go:77, 147 (хэндлеры); фикстура геоданных — прямой INSERT в таблицы paganel (handlers_map_test.go:34-52), прод-писатель этих таблиц — вне модуля
- Вердикт: работает

#### Страница history: окно «Моя книга»
- Заявлено: digest/modules/M-40-internal-webapi.md:23, 42 — «полка книг и окно "Моя книга"»; `handlers_book.go`, `book.go` — «окно "Моя книга" и выгрузка MD»; engine/internal/webapi/ROUTES.md:32 (GET /history.html), :13-19 (/api/book/window, digest, censor-cuts, export, edits, toc, chapter, save)
- Писатель: окно только читает; правки игрока пишутся через handlers_book.go:306 (`textlimit.Check`) → book/edits.go:286, 330 (`book_text`, `published=0`)
- Читатель: engine/web/static/app.js:1741 (fetch /history.html), :1817 (GET /api/book/window → renderBookWindow), :1894 (/api/book/export), :1964 (/api/book/edits); engine/web/static/workspace.js:184, 192 (/api/book/chapter, /api/book/toc), :1023-1026 (/api/book/save)
- Прод-вызов: да: routes.go:88 (экран), 78-85 (/api/book/*) → handlers_book.go:117 (`handleBookWindow`)
- Наблюдение: модалка «Моя книга» (history.html:1-30), файл выгрузки `worlds/<slug>/export/<slug>-book.md`
- Тест: живой — engine/internal/webapi/handlers_book_test.go:133 (`TestBookWindow`), :353 (правки через хэндлер), :431 (`TestBookEditsPublishBridge`: публикация версии проверяется по book_text после вызова хэндлера)
- Вердикт: работает

#### Страница mcp: ковка, кольца, коэффициенты
- Заявлено: digest/modules/M-40-internal-webapi.md:20-21, 36, 41 — «Ковка книг: импорт сырья, очередь, запуск и стоп роя… журнал колец»; `handlers_mcp.go`; «коэффициенты и переключатель лемматизатора»; engine/internal/webapi/ROUTES.md:43-52 (/api/mcp/dash, sources, import, forge, stop, reforge, rings, coeffs)
- Писатель: прогресс ковки — webapi.SetForgeSlotStats/SetForgeStage из engine/cmd/tns65/main.go:1510-1535 (ковка книги); коэффициенты — engine/internal/webapi/handlers_coeffs.go:151-172 (`handleMcpCoeffsPut` → `updateConfigScalars` в config.yaml), событие `coeffs.changed` :31, :404
- Читатель: engine/web/static/app.js:2016 (fetch /mcp.html), :2069 (GET /api/mcp/dash → renderMcpDash), :2342 (GET /api/mcp/rings → renderMcpRings); engine/web/static/coeffs.js:98, 130 (GET/PUT /api/mcp/coeffs)
- Прод-вызов: да: routes.go:99-110 → handlers_mcp.go:230 (`handleMcpDash`), :1284 (`handleMcpRings` → `paganel.CollectRingJournal`), handlers_coeffs.go:151
- Наблюдение: экран mcp.html (очередь/статистика ковки, кольца Паганеля), коэффициенты в config.yaml, событие `coeffs.changed`
- Тест: живой — engine/internal/webapi/handlers_mcp_test.go:278 (импорт/ковка через хэндлеры), handlers_coeffs_test.go:72, 145; фикстуры ковки — INSERT в forge_log/rings (handlers_mcp_test.go:152, 177; писатели этих таблиц — workshop/paganel вне модуля)
- Вердикт: работает

#### Монитор использования (usage.jsonl → /api/monitor → экран)
- Заявлено: DOCS/10-STATION-SETTINGS.md:82 — «Мониторинг — слоты/роли/машины/деградации/журнал… только чтение»; engine/internal/webapi/ROUTES.md:79 — «`roles` считаются из журнала вызовов `state/usage.jsonl`… `limit_remaining` — остаток лимита из заголовков ответа провайдера»
- Писатель: engine/internal/models/provider.go:556-576 (`AppendCall` дописывает JSON-строку в `state/usage.jsonl`); прод-вызовы писателя — engine/internal/turn/weaver_path.go:49 и engine/internal/paganel/deep_scout.go:226
- Читатель: engine/internal/webapi/handlers_monitor.go:161, 186 (`models.ReadCalls` → `latestLimits`/`monitorRoles`), :97 (`handleMonitor`); UI — engine/web/static/app.js:2911-2919 (`renderMonitor`), engine/web/static/control-panel.js:2006
- Прод-вызов: да: routes.go:135 (GET /api/monitor); писатель живёт в живом ходе (слот Ткача/сканер), экран — settings.html «Мониторинг»
- Наблюдение: JSON /api/monitor (slots/roles/machines/degradations/journal_tail), экран мониторинга; WS-топик `monitor` на turn.degraded (handlers_monitor.go:34-45)
- Тест: живой — engine/internal/webapi/handlers_monitor_test.go:59 (пять блоков, read-only); фикстуры журнала — строки формата `AppendCall` (handlers_monitor_test.go:22, handlers_providers_test.go:59-72), прод-писатель покрыт через models/turn
- Вердикт: работает

#### Оценка лимита токенов на фронте (tokenlimit.js ↔ бэк IMP-7)
- Заявлено: DOCS/11-ATLAS.md:25, 32 — «описание мира (до 2000 токенов, у поля счётчик "N / 2000")… счётчик считает с поправкой на язык, превышение подсвечивает поле красным и блокирует отправку»; engine/internal/webapi/ROUTES.md:19 — POST /api/turn «`text` не длиннее 2000 токенов (оценка с поправкой на язык, IMP-7)»
- Писатель: формула и лимит — engine/internal/textlimit/textlimit.go:16-17 (`DefaultLimit = 2000`) и engine/web/static/tokenlimit.js:5-36 (CONST: cyrillic_weight=2, other_weight=1, units_per_token=4, default_limit=2000; `estimate`)
- Читатель: engine/web/static/chat.js:44-56, 660-666 (сабмит не уходит при превышении), engine/web/static/app.js:1186-1198, 1263, 1348-1382, 1477-1483 (счётчик «N / 2000», блокировка отправки анкеты); бэк — engine/internal/webapi/handlers_chat.go:147, handlers_book.go:306, engine/internal/birth/ancketa.go:122-131
- Прод-вызов: да: POST /api/turn (routes.go:73) → handlers_chat.go:147 (`textlimit.Check`); POST /api/atlas/worlds/birth → birth/ancketa.go:128
- Наблюдение: `bad_request` с подсказкой (сервер), красный счётчик и отказ формы (UI)
- Тест: живой — engine/internal/textlimit/js_parity_test.go:43-60 (константы и поведение JS сверяются с Go по маркеру TOKENLIMIT-CONST)
- Вердикт: работает

#### Вести станка в Telegram (топик WS `station.news`)
- Заявлено: формулировки в DOCS/*.md, GLOSSARY.md и digest/modules нет; заявка только в коде — engine/internal/webapi/tunnel.go:55-57 («топик WS loopback-сервера, по которому бот забирает вести станка») и :238-240 («пересылка вестей станка — в Telegram»); GLOSSARY.md:96 «Вести» — иная механика (события `news` в /api/state)
- Писатель: нет — `WSMessage{Topic:"station.news"}` не шлёт никто (поиск Broadcast/WSMessage по engine: только handlers_chat.go:755, 776 — `turn.stream`, handlers_mcp.go:121 — `mcp`, handlers_monitor.go:36 — `monitor`)
- Читатель: engine/internal/webapi/tunnel.go:663-700 (`SubscribeNews` фильтрует `newsTopic`), :323-331 (`StartTelegram` → `SendNews`)
- Прод-вызов: только тесты — подписка стартует (main.go:79 → tunnel.go:323), но писателя топика нет, в Telegram ничего не уходит
- Наблюдение: нет (сообщение не создаётся)
- Тест: маскирует engine/internal/webapi/tunnel_test.go:462 (тест сам делает `hub.Broadcast` в `station.news`, чего прод не производит)
- Вердикт: отсутствует

#### Состав анкеты рождения («ровно 15 ключей»)
- Заявлено: engine/internal/webapi/ROUTES.md:38 — «анкета рождения (15 ключей)»; :176 — «принимают анкету рождения — ровно 15 ключей (слаг латиницей и 14 смысловых полей, T-02-01)»
- Писатель: engine/internal/birth/ancketa.go:21-38 — `Fields` содержит 16 ключей (слаг + 15 смысловых; комментарий :37 «анкета рождения: 16 полей — слаг и пятнадцать смысловых»); тот же ROUTES.md:178-193 перечисляет 16 имён (включая `favorite_books`)
- Читатель: engine/internal/webapi/handlers_atlas.go:243-250 (`decodeAncketa` декодирует структуру 16 полей; счётка «ровно N ключей» не проверяется — лишние ключи игнорируются, недостающие идут нулями)
- Прод-вызов: да: POST /api/atlas/worlds/birth (routes.go:94), POST /api/atlas/worlds/replay (:96)
- Наблюдение: `world_meta`; замороженный набор — engine/internal/webapi/world_readonly.go:22-38 (15 полей без `favorite_books`)
- Тест: нет — тесты состав «ровно 15 ключей» не сверяют (engine/internal/webapi/handlers_atlas_test.go, birth-тесты)
- Вердикт: расхождение
- Исправлено (T-37-17): engine/internal/webapi/ROUTES.md — 16 ключей (слаг и 15 смысловых полей)

#### Статика фронта: диск/embed и дрейф хэшей
- Заявлено: digest/modules/M-40-internal-webapi.md:12 — «Фронт: страницы с диска, если каталог фронта полон, иначе встроенная копия»; :59-60 — «Статика с диска — только при полном составе фронта, иначе встроенная; расхождение хэшей пишется событием»
- Писатель: engine/internal/webapi/static.go:86-110 (`resolveStatic`: полный `web/` — диск, иначе embed; событие источника :105), :123-152 (`warnStaticDrift` → событие дрейфа :145)
- Читатель: engine/internal/webapi/static.go:168-186 (`staticServe`/`serveScreen` из `sv.Static.fsys`) → браузер
- Прод-вызов: да: routes.go:68-69, 87-89, 111-112 (экраны и /static/) → serveScreen; сборка источника — main.go:235 (`webapi.New`)
- Наблюдение: тела HTML/JS в ответах; события `webapi` об источнике статики и дрейфе в `state/journal/engine.log`
- Тест: живой — engine/internal/webapi/static_test.go:160 (`TestStaticDiskFirst`), :197 (`TestStaticEmbedFallback`), :238 (неполный каталог → embed), :270 (`TestStaticManifestDrift`)
- Вердикт: работает

#### Источник экранов «из embed» (ROUTES.md)
- Заявлено: engine/internal/webapi/ROUTES.md:10-11, 31-33, 55-56 — ответы «`index.html` из embed», «файл `static/*` из embed», «`atlas.html`/`history.html`/`mcp.html`/`settings.html`/`wizard.html` из embed»
- Писатель: engine/internal/webapi/static.go:86-105 (`resolveStatic`: полный каталог `web/` рядом с бинарником — диск, embed — только фолбэк), :175-186 (`serveScreen` читает `sv.Static.fsys`, не embed напрямую)
- Читатель: браузер (GET /, /static/, /…html); engine/internal/webapi/static.go:188-190 (`serveIndex`)
- Прод-вызов: да: routes.go:68-69, 87-89, 111-112 → serveScreen/staticServe
- Наблюдение: в рабочем раскладе репозитория (каталог `engine/web/` полон) экраны отдаются с диска, не из embed
- Тест: живой против кода (static_test.go:160, 197 — диск-первый режим), но текст ROUTES.md «из embed» тестами не сверяется
- Вердикт: расхождение

#### Loopback-слушатель веб-фасада
- Заявлено: digest/modules/M-40-internal-webapi.md:53-54 — «Слушатель только loopback: host из фиксированной таблицы, иначе ошибка старта; дефолт 127.0.0.1:8720»; DOCS/02-ARCHITECTURE.md:141 — «web (WSS через cloudflared, только исходящие соединения, без открытых портов)»
- Писатель: engine/internal/webapi/server.go:17-29 (`DefaultHost = "127.0.0.1"`, `allowedHosts`, `ErrHostNotAllowed`), :53-63 (`Listen` — старт только по таблице хостов)
- Читатель: engine/cmd/tns65/main.go:237 (`webSrv.Listen`)
- Прод-вызов: да: main.go:229 (`LoadConfig`) → :235 (`webapi.New`) → :237 (`Listen`) → :243-246 (`Serve`)
- Наблюдение: слушающий сокет только 127.0.0.1:8720; внешний host — ошибка старта
- Тест: живой — engine/internal/webapi/server_test.go:162 (`TestLoopbackOnly`)
- Вердикт: работает

работает 13 / формально 0 / отсутствует 1 / расхождение 2

## 12. Инфраструктура станции — supervisor, portgate, netgate, core, journal, db, textlimit, censor, configyaml

#### Замок одного экземпляра ядра (state/tns65.lock), второй экземпляр — код 4
- Заявлено: digest/modules/M-34-internal-supervisor.md:17 («Замок одного экземпляра ядра на файле `state/tns65.lock`»), M-34:46 («Второй экземпляр ядра — `ErrAlreadyRunning`, main отдаёт код возврата 4»)
- Писатель: engine/internal/supervisor/lock.go:25 (`Acquire`, flock через lock_unix.go:11), `ErrAlreadyRunning` — lock.go:14
- Читатель: engine/cmd/tns65/main.go:149-154 (`errors.Is(err, supervisor.ErrAlreadyRunning)` → `return 4`)
- Прод-вызов: да: `run` (engine/cmd/tns65/main.go:146) → `supervisor.Acquire("state/tns65.lock")` (main.go:149) → возврат 4 (main.go:153)
- Наблюдение: код выхода процесса 4 и строка «tns65: core is already running» в stderr (main.go:152)
- Тест: живой (engine/internal/supervisor/lock_test.go:35 `TestSecondInstance` — реальный `Acquire` на temp-пути; путь кода 4 проверяется бинарником, а не моком — lock_test.go:23)
- Вердикт: работает

#### Порт-гейт при старте: белый список 8720/5001/5002, чужой слушающий сокет — отказ код 3
- Заявлено: digest/modules/M-25-internal-portgate.md:10-17 (список из `ports.whitelist`, `ExitDeny` (3) — отказ, событие `portgate.deny`), DOCS/10-STATION-SETTINGS.md:84 («чужой сокет — отказ старта, код 3 (T-01-12)»), engine/config.yaml:38-44
- Писатель: engine/internal/portgate/portgate.go:15 (`const ExitDeny = 3`), :82-99 (`Evaluate` → `Code=ExitDeny`), :100-113 (`run`, события журнала); сбор сокетов — portgate_linux.go:24 (`collectLinux`)
- Читатель: engine/cmd/tns65/main.go:219-226 (до `Listen`) и main.go:288-292 (повтор после старта слушателей, D-135)
- Прод-вызов: да: `run` → `portgate.LoadWhitelist("config.yaml")` (main.go:219) → `portgate.Run` (main.go:224 и 290) → возврат кода 3 из main
- Наблюдение: код выхода 3 + журнал станка: событие `portgate.deny` с полем `addr` (portgate.go:105-110; journal/events.go:8)
- Тест: живой (engine/internal/portgate/portgate_test.go — фикстуры внешнего адреса/loopback/`::1` через штатную подмену сборщика в `run`, см. M-25:29)
- Вердикт: расхождение — белый список и код 3 работают только на сокетах ядра и его потомков (`ourInodes` portgate_linux.go:25, :173-203): сокет чужого процесса не собирается и отказа не даёт; слушатель чужого процесса на :8720 приводит к падению `Listen` (main.go:236-239, код 1), а не к коду 3, вопреки формулировке DOCS/10-STATION-SETTINGS.md:84 (ограничение «чужие процессы не рассматриваются» зафиксировано в M-25:44-45)

#### Перезапуск упавших дочерних процессов с паузами 5/10/20/30/60 с и гашение в обратном порядке
- Заявлено: DOCS/02-ARCHITECTURE.md:127-128 («Надзиратель лечит падения паузами 5/10/20/30/60 с, а по SIGTERM/SIGINT гасит детей в обратном порядке»), digest/modules/M-34-internal-supervisor.md:13, :16, :41
- Писатель: engine/internal/supervisor/child.go:23-28 (`restartPause` 5/10/20/30/60 с), :83-180 (цикл `run`: падение → `incDegraded`/`logDegraded` → `backoff`), :218-235 (`backoff`/`pauseFor`); обратный порядок — supervisor.go:153-168 (`Stop`: `for i := len(children)-1; i>=0; i--`)
- Читатель: engine/cmd/tns65/main.go:302-311 (SIGTERM/SIGINT → `awaitCoreStop` → `sup.Stop()`)
- Прод-вызов: да: `run` → `supervisor.New` (main.go:280) → `sup.Run()` (main.go:287) → горутина `child.run`; остановка — main.go:303-311
- Наблюдение: журнал: события `child.degraded` (child.go:337-348) и `child.stopped` (child.go:352); порядок останова виден в тесте stopOrder (supervisor_test.go:146)
- Тест: живой (supervisor_test.go — fakeRunner/fakeClock через документированные инъекции WithRunner/WithClock, M-34:47)
- Вердикт: работает

#### Health-check дочерних процессов и смена модели на лету (стоп → старт → health, откат)
- Заявлено: DOCS/02-ARCHITECTURE.md:128-130 («стоп → старт с новым файлом → health; для эмбеддера косинус-проверка пулинга, провал возвращает прежний файл манифеста»), digest/modules/M-34-internal-supervisor.md:14-15, :43
- Писатель: engine/internal/supervisor/status.go:36 (`SwitchModel`), engine/internal/supervisor/health.go:17-35 (`CheckHealth` — GET `127.0.0.1:<port><health_path>` через netgate.Local), child.go:187-216 (`waitReady` — опрос готовности до `ready_timeout`)
- Читатель: engine/internal/webapi/handlers_settings.go:1639-1670 (`startInstalledModelChild`: `ModelChildSwitch`, провал → откат `ModelChildSwitch(prevSpec)` на :1669), engine/internal/embedserver/embedserver.go:136 (`supervisor.CheckHealth` перед косинус-проверкой пулинга)
- Прод-вызов: да: `run` → `svc.ModelChildSwitch = runner.switchModel` (main.go:283) → `childRunner.switchModel` (main.go:366-374) → `sup.SwitchModel`; триггер — установка модели в настройках (handlers_settings.go:1655)
- Наблюдение: HTTP-ответ установки модели (started|rolled_back|failed), журнал `model.child.*` (handlers_settings.go:1660), состояние детей в окне настроек (`svc.SupervisorStatus`, main.go:284)
- Тест: живой (supervisor_test.go — фейковые процессы/часы через штатные With…, ожидание готовности и откат проверяются на своих ступенях)
- Вердикт: работает

#### Сетевой гейт: белый список внешних хостов, проверка hostname до соединения, запрет редиректа за пределы списка
- Заявлено: digest/modules/M-00-small-packages.md:23 («сетевой гейт: наружу только по белому списку хостов»), M-00:45-46 («клиент сверяет хост с белым списком до соединения, редирект наружу не выполняется»), DOCS/10-STATION-SETTINGS.md:83, :177
- Писатель: engine/internal/netgate/gate.go:39-59 (`hostSet.add/allows`), :90-99 (`Load` → `defaultGate.allowed`), :133-166 (`client`: проверка hostname в DialContext и `CheckRedirect`); список — engine/config.yaml:5-35 (29 записей `netgate.allowed_hosts`, «~30 хостов»)
- Читатель: engine/internal/models/openai.go:53, :254 (`netgate.ClientTimeout`), models/fetch.go:119, engine/internal/webapi/tunnel.go:277 (Telegram), webapi/model_files.go:102, webapi/handlers_provider_models.go:91, supervisor/health.go:24 (`netgate.LocalTimeout`)
- Прод-вызов: да: `run` → `netgate.Load("config.yaml")` (main.go:173) → клиенты моделей/Telegram идут через `netgate.Client*` на живом ходу и варке
- Наблюдение: журнал: событие `netgate.deny` с хостом и вызывающим (gate.go:182-186; journal/events.go:7); соединение не устанавливается (`ErrDeniedHost`, gate.go:19)
- Тест: живой (engine/internal/netgate/gate_test.go — Load и allow/deny по конфигу во временном каталоге)
- Вердикт: работает

#### Базовый планировщик (core): не более 3 фоновых задач мастерской
- Заявлено: digest/modules/M-00-small-packages.md:19 («планировщик: три слота (места для фоновых задач) мастерской (фоновой обработки), ход впереди»), M-00:61-62 («мастерская берёт `core.DefaultScheduler` в `internal/workshop/queue.go`»)
- Писатель: engine/internal/core/sched.go:9 (`const WorkshopSlots = 3`), :36-55 (`AcquireWorkshop`)
- Читатель: engine/internal/workshop/queue.go:171 (`scheduler()` → `core.DefaultScheduler`), engine/internal/workshop/scheduler.go:220 (`runOne`: `scheduler().AcquireWorkshop()`)
- Прод-вызов: да: main.go:299 `go workshopWorker.run` → tick (main.go:1007) → `workshop.Scheduler.runOne` (workshop/scheduler.go:210-224) → `core.DefaultScheduler.AcquireWorkshop`
- Наблюдение: таблица `workshop_queue` мира (статусы заказов; queue.go:185-195) — заказы куются не более чем в три потока
- Тест: живой (engine/internal/core/sched_test.go — выигрыш/ожидание слотов, счётчики busy/waiting)
- Вердикт: работает

#### Приоритет живого хода: сжатие семафора планировщика до нуля на время хода
- Заявлено: digest/modules/M-00-small-packages.md:19 («ход впереди»), заявка в коде engine/internal/core/sched.go:33-35 («Пока идёт ход, слоты не выдаются (семафор сжат до нуля)»)
- Писатель: engine/internal/core/sched.go:59-66 (`BeginTurn`), :74-83 (`TurnGuard.End`)
- Читатель: нет — `grep -rn --include='*.go' 'BeginTurn' engine/` даёт только определение (sched.go:57-59) и тесты (core/sched_test.go:31, 135-142)
- Прод-вызов: только тесты (engine/internal/core/sched_test.go)
- Наблюдение: нет: страж хода в проде не поднимается, очереди мастерской во время хода не сжимаются
- Тест: маскирует engine/internal/core/sched_test.go:31, 137 — зелёный тест зовёт `BeginTurn` напрямую и проверяет сжатие, которого прод-путь не производит
- Вердикт: формально

#### Журнал событий: JSONL с ротацией по размеру; кто читает журнал
- Заявлено: digest/modules/M-00-small-packages.md:22 («журнал: JSON-строка на событие, ротация по размеру»), M-00:46-47 («наблюдатель — вне мьютекса»)
- Писатель: engine/internal/journal/journal.go:127-176 (`Event` — одна JSON-строка с `'\n'`, типизированная запись `eventRecord` :117-124), :151-155 (ротация по размеру: `maxBytes` 50 МБ, `maxFiles` 5 — :75-76), :189 (`rotateLocked`); имена событий — journal/events.go:5+
- Читатель: engine/internal/webapi/handlers_monitor.go:280-308 (`readMonitorJournal` читает `state/journal/engine.log`), :46-51 (`OnEvent` → WS-хаб); наблюдатели вызываются вне мьютекса (journal.go:160-166, :178-185)
- Прод-вызов: да: `run` → `journal.New("state/journal/engine.log")` (main.go:160) → `logger.Event` по всему контуру; чтение — GET /api/monitor (webapi/routes.go:135 → `handleMonitor`)
- Наблюдение: файл `state/journal/engine.log` и архивы `.1`–`.5`; HTTP-ответ монитора (`journal_tail`, handlers_monitor.go:104) и WS-события
- Тест: живой (engine/internal/journal/journal_test.go — реальные файлы, ротация, наблюдатель)
- Вердикт: работает

#### Миграции SQLite: раннер, порядок применения, контроль применённых
- Заявлено: digest/modules/M-12-internal-db.md:13-16 («SQL-файлы зашиты в бинарник (`//go:embed schema`), применяются по возрастанию ведущего номера имени, учёт — в таблице `schema_migrations` с составным ключом (номер, имя)»), M-12:37-43 (порядок, пропуск применённых, миграция и запись учёта в одной транзакции, `user_version`)
- Писатель: engine/internal/db/migrate.go:29 (`Migrate`), :22 (`migrationsDDL`), :88-91 (сортировка по номеру), :96-99 (пропуск применённых пар (version, name)), :111-113 (`INSERT INTO schema_migrations` в транзакции миграции), :122-125 (`PRAGMA user_version`)
- Читатель: engine/internal/birth/birth.go:365 (`db.Migrate` при рождении мира), engine/cmd/tns65/main.go:663, :1475-1479 (`EnsureMigrated`), engine/internal/webapi/handlers_forge.go:38-47, :159-162 (`EnsureMigrated` на открытии варки)
- Прод-вызов: да: `run`/webapi → `world.EnsureMigrated()` (migrate.go:144-152 → `Migrate`) на ковке книги и варке (main.go:1475, handlers_forge.go:38)
- Наблюдение: таблица `schema_migrations (version, name, applied_at)` и `PRAGMA user_version` в world/literary базах
- Тест: живой (engine/internal/db/migrate_test.go:64-114 — легаси-мир до 0013 восстанавливается как историческое состояние, затем проверяется `EnsureMigrated`; учёт миграций не подменяется)
- Вердикт: работает

#### Лимит длины ввода в токенах с поправкой на кириллицу (×2), IMP-7 — вызов в ходе
- Заявлено: DOCS/03-LIVE-TURN.md:317 («потолок реплики игрока | 2000 токенов (кириллица весит вдвое дороже латиницы) | рабочее (IMP-7)»), engine/config.yaml:140-141 (`limits.player_message_tokens: 2000`)
- Писатель: engine/internal/textlimit/textlimit.go:32-45 (`Estimate`/`RuneWeight`: `CyrillicWeight = 2` для U+0400–U+04FF), :17 (`DefaultLimit = 2000`), :99-111 (`LoadConfig` секции `limits`)
- Читатель: engine/internal/webapi/handlers_chat.go:147 (`textlimit.Check` до старта конвейера), webapi/handlers_book.go:306, webapi/tunnel.go:392 (Telegram-путь, `TooLongError`)
- Прод-вызов: да: POST /api/turn (webapi/routes.go → `handleChatTurn`, handlers_chat.go:127) → `textlimit.Check` (handlers_chat.go:147) → отказ 400 с подсказкой, конвейер не запускается
- Наблюдение: HTTP 400 (`codeBadRequest`) с `Hint` (textlimit.go:50-53) либо ответ боту; паритет с браузером — web/static/tokenlimit.js (js_parity_test.go)
- Тест: живой (engine/internal/textlimit/textlimit_test.go, js_parity_test.go — сверка формулы Go и JS)
- Вердикт: работает

#### Цензор: стоп-листы базовый/16+/21+ и вызов на выдаче
- Заявлено: DOCS/02-ARCHITECTURE.md:79 («Цензор (живого хода) | живой ход | словарная цензура всего живого | пропуск/брак»), GLOSSARY.md:33 («словарная цензура живого хода»), DOCS/MECHANICS.md:363 («словарь и запрет-листы, автоматом, в живом ходе, для всего живого… Живая сцена с насилием выше рейтинга мира мгновенно режется словарём»), DOCS/MECHANICS.md:607-613 («словарная цензура ставится на выход варки, до записи в банки»)
- Писатель: engine/internal/censor/censor.go:204-229 (`LoadStoplistProfile`: база `stoplist.txt`, 16+ — база + `stoplist_16.txt`, 21+ — только `stoplist_21.txt`), :48-88 (`New`/`Check`); файлы — engine/packs/ru/stoplist*.txt
- Читатель: engine/internal/workshop/censor_profile.go:149 (`buildRatingCensor` → `LoadStoplistProfile`) → engine/internal/workshop/horoscope.go:235-243 (ветки гороскопа до записи); базовый список без профилей — engine/internal/paganel/forge_ring.go:363-368 (`censorPass`), engine/cmd/tns65/main.go:1297 (`packCensor` → sediment/write.go:44)
- Прод-вызов: да, но только в контуре варки/оседания: main.go:299 `workshopWorker` → horoscope.go:235; `ForgeRing` (forge_ring.go:334); `sediment.NewPipeline` (main.go:1190). Вызова на выдаче живого хода нет: реестр стадий хода (engine/internal/turn/stages.go:158-191) цензора не содержит, на тексте ответа игрока `Check` не зовётся (grep `censor` по internal/turn и webapi — только `IsRefusal` в turn/news_scene.go:132); записи `bank_pool` на выходе варки идут без проверки (workshop/forge_pipeline.go:163, :193)
- Наблюдение: отказ ковки («Цензор не пропустил ветку гороскопа», horoscope.go:239), событие `sediment.censor_reject` (sediment/journal.go:16); на выдаче живого хода внешнего эффекта нет
- Тест: живой по словарям (engine/internal/censor/censor_test.go:254-321 — реальные файлы профилей во временном pack-каталоге); в сценариях варки цензор подменяется — workshop/censor_profile_test.go:150 `SetCensor(fakeCensor{})`
- Вердикт: расхождение

#### Парсер секций config.yaml — чтение секций прод-кодом
- Заявлено: digest/modules/M-00-small-packages.md:43 («`internal/configyaml` | общий загрузчик YAML-скаляров (indent/ключ/комментарий)»), M-00:58-59 («Файлы настроек — `config.yaml` (секции `netgate.allowed_hosts`, `llm:`, `limits:`)»)
- Писатель: engine/internal/configyaml/configyaml.go:48 (`Parse`), :97 (`Load`), :21/:26 (`Section.Field`/`List`)
- Читатель: прод-читатели секций: netgate/gate.go:216 (`netgate`), portgate/portgate.go:119 (`ports`), textlimit/textlimit.go:99 (`limits`), llmparams/llmparams.go:120 (`llm`), providerroute/route.go:152 (`routes`), supervisor/supervisor.go:216 (`child`), models/provider.go:96 (`slots`), turn/confirm.go:51, turn/timejump.go:412, selector/saw.go:51 и др.
- Прод-вызов: да: `run` → `netgate.Load("config.yaml")` (main.go:173) → `configyaml.Load(path, "netgate")` (gate.go:216); порт-гейт — main.go:219 → `configyaml.Load(path, "ports")` (portgate.go:119)
- Наблюдение: собственного внешнего эффекта нет; результат — настройки механик (списки netgate/ports, лимиты ввода, дети надзирателя)
- Тест: живой (engine/internal/configyaml/configyaml_test.go — реальные YAML во временных файлах)
- Вердикт: работает

работает 9 / формально 1 / отсутствует 0 / расхождение 2
