# M-24 · internal/paganel — диаграмма

География мира: места и дороги, положение героя и край земли, дни пути,
рост карты (ковка колец) и разведка наружу. Пример страницы раздела
`llm-wiki/diagrams/`: потребители сверху, кластеры пакета в середине,
импортируемые модули снизу.

```mermaid
flowchart TB
    M01["M-01 · cmd/tns65"]
    M40["M-40 · webapi"]
    M07["M-07 · birth"]

    subgraph PAG["M-24 · internal/paganel — география мира"]

        subgraph MAP["карта: данные мира"]
            geo["места и пути · geomodel.go<br/>Place · Path · трение 1.0/0.7/0.5"]
            pos["герой и край · position.go<br/>ReadHeroPosition · NearEdge"]
            pmap["карта игрока · player_map.go<br/>MarkPlaceKnown · ReadPlayerMap"]
            atlas["атлас в браузер · atlas_view.go<br/>BuildAtlasView ✱"]
        end

        subgraph RING["рост карты: кольца"]
            thr["порог · threshold.go<br/>EnsureRingOnEdge · QueueRingTriggers"]
            ring["очередь · rings.go<br/>NextQueuedRing · StartRing · FinishRing"]
            forge["ковка · forge_ring.go<br/>Forge · Promote · draft→baked→reforge"]
            corr["коридоры · corridor.go<br/>RecordCorridor · Budget"]
            rj["журнал ковки · ring_journal.go<br/>CollectRingJournal ✱"]
        end

        subgraph CALC["расчёты кодом"]
            days["дни пути · days.go<br/>DaysCalc · ReadDayNorm"]
            cal["калибровка · calibrate.go<br/>TravelMode · RealDays"]
            pre["префильтр · prefilter.go<br/>NewPrefilter · Keep"]
        end

        subgraph SCOUT["разведка наружу"]
            sr["маршрут к провайдеру · scout_route.go<br/>LoadRoutedScout ✱ · RoutedScout"]
            ds["глубокая разведка · deep_scout.go<br/>DeepScout · бюджет · тайм-аут"]
        end

        subgraph SET["настройки"]
            set["settings.go + localmode.go<br/>LoadPaganelConfig ✱ · DefaultPaganelConfig ✱ · LocalMode"]
        end
    end

    subgraph EXT["импортирует · 12 модулей"]
        DB[("M-12 · db<br/>база мира")]
        GEO["M-15 · geo"]
        JRN["M-16 · journal"]
        MDL["M-21 · models"]
        LLP["M-20 · llmparams"]
        CNS["M-10 · censor"]
        PRM["M-26 · prompts"]
        PVD["M-27 · providercfg"]
        PRT["M-28 · providerroute"]
        SDM["M-30 · sediment"]
        CFG["M-43 · configyaml"]
        WSP["M-41 · workshop · только тип"]
    end

    M01 -->|воркер колец| ring
    M01 -->|слот ковки| forge
    M01 -->|NewPrefilter| pre
    M01 -->|конфиг · режим походов| set
    M40 -->|BuildAtlasView| atlas
    M40 -->|CollectRingJournal| rj
    M40 -->|LoadRoutedScout| sr
    M40 -->|конфиг paganel| set
    M07 -.->|только тесты| ds

    thr --> pos
    thr --> ring
    forge --> geo
    forge --> pos
    forge --> days
    corr --> forge
    ds --> corr
    days --> geo
    cal --> geo
    atlas --> days
    atlas --> pos
    sr --> ds
    ds --> set
    set --> corr

    MAP --> DB
    MAP --> GEO
    MAP --> PRM
    RING --> DB
    RING --> GEO
    RING --> CNS
    RING --> LLP
    RING --> PRM
    CALC --> DB
    CALC --> GEO
    CALC --> SDM
    SCOUT --> DB
    SCOUT --> JRN
    SCOUT --> MDL
    SCOUT --> PRM
    SCOUT --> PVD
    SCOUT --> PRT
    SET --> CFG
    SET --> JRN
    SET --> WSP

    classDef live fill:#e8f5e9,stroke:#2e7d32,stroke-width:2px
    classDef ext fill:#f5f5f5,stroke:#9e9e9e
    class atlas,ring,forge,rj,pre,cal,sr,set live
    class GEO,JRN,MDL,LLP,CNS,PRM,PVD,PRT,SDM,CFG,WSP ext
```

## Как читать

- `✱` — символ зовётся из продакшн-кода другого пакета; точки входа
  перечислены в таблице фактов ниже. Зелёная обводка — кластер с живым
  входом.
- Сплошные стрелки от M-01/M-40 — живые вызовы; пунктир от M-07 — тестовая
  связь (`internal/birth/deep_scout_test.go`).
- Внутренние стрелки — ссылки на символы другого файла пакета (порог ≥2).
  Оркестрация воркера колец живёт в M-01, внутри пакета только ступени:
  `cmd/tns65/main.go`, `ringStep` — NextQueuedRing → StartRing → Forge →
  Promote → счётчики → FinishRing, отказ модели возвращает кольцо в
  очередь (`RequeueRing`).
- Рёбра от кластеров вниз — файловые импорты: все 13 файлов кластера
  «карта» тянут `db`; связь на M-41 workshop — импорт типа пресета
  провайдера в `localmode.go`, помечена кандидатом на разрыв.

## Проверенные факты (срез 2026-12-08)

- Пакет `tns65/internal/paganel`: 19 production-файлов + 17 тестовых
  (`go list`, каталог пакета).
- Импортирует 12 модулей: M-10, M-12, M-15, M-16, M-20, M-21, M-26, M-27,
  M-28, M-30, M-41, M-43 (`go list -f {{.Imports}}`, сверено с
  `gograph_deps`).
- Потребители: M-01 `cmd/tns65`, M-40 `webapi`; тестовый — M-07 `birth`
  (`gograph_dependents`).
- Живые точки входа (файл:строка):
  - `BuildAtlasView` — `internal/webapi/handlers_map.go:75`;
  - `CollectRingJournal` — `internal/webapi/handlers_mcp.go:1297`;
  - `LoadRoutedScout` + `BirthScout` — `internal/webapi/scout_wiring.go:15`;
  - `LoadPaganelConfig` — `cmd/tns65/main.go:918`,
    `internal/webapi/handlers_settings.go:297`;
  - `DefaultPaganelConfig` — `internal/webapi/handlers_settings.go:296`;
  - `ReadTravelMode` — `cmd/tns65/main.go:1663`;
  - воркер колец: `NextQueuedRing`/`StartRing`/`FinishRing`/
    `UpdateRingCounters` — `cmd/tns65/main.go:1085–1112`;
  - `NewPrefilter` — `cmd/tns65/main.go:1315`.
- Долг D-001 (кольца и ковка не подключены к живому ходу) закрыт
  2026-11-29, T-26-01; страница дайджеста
  `digest/modules/M-24-internal-paganel.md` в разделе «Подключение к
  живому ходу» написана до закрытия и устарела — живой список здесь.

## Соседние страницы

- Проза модуля: `digest/modules/M-24-internal-paganel.md`
- Факты пакета: `digest/facts/internal-paganel.json`
- Таблица символов: `llm-wiki/packages/internal-paganel.md`
- Реестр долга: `digest/90-DEBT.md` (D-001…D-007)
