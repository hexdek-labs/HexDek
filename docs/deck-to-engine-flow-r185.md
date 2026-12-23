# Deck → engine flow (r185)

*Code-grounded trace of where a deck goes from the moment a user submits it to the moment its game results show up on screen. Every arrow was checked against `origin/main` at `f02f57aa` (2026-12-23). File:line references are into that commit. Production facts come from a read-only look at `.206` on the same day.*

**Supersedes** [deck-lifecycle.md](deck-lifecycle.md) (2026-06-12, stops at "play") and the data-flow parts of [architecture-system-map.md](architecture-system-map.md) (2026-05-05). Neither is deleted. Several things they describe as working do not happen on the live server (see [Known broken arrows](#known-broken-arrows)).

## TLDR for a non-dev

A deck goes through two halves.

- **Half A, the deck itself.** You paste a list, upload a file, or import from Moxfield or Archidekt. We save it as a text file. Freya then reads it and writes a profile: the deck's archetype, combos, card roles, bracket and Game Changers. The deck page and the editor show that profile.
- **Half B, the engine.** Separately, every card's Oracle text from Scryfall is turned into a machine-readable form, which the engine uses to play the cards. When the deck sits down at a table, the AI pilot (the "hat") reads Freya's profile to decide how to play it. After the game, ratings, card stats and observations are saved, and the stats pages show them.

What's broken today, in plain words:

1. Freya only runs when someone pastes or edits a deck or opens its analysis tab. **Moxfield and Archidekt imports never start it, and the ~1,400 pool decks never get one.** Prod has 81 profiles for about 1,758 decks (#1113).
2. **A fresh profile doesn't reach the AI until the server restarts.** New decks play their first gauntlets with no plan at all (#1201).
3. **The "learn from games, feed it back to Freya" loop never closes on the live server.** Observations pile up, but the step that turns them into learned card pairs only runs in the offline tournament tool (#1200).
4. **Results are recorded per deck, never per deck version.** You can't ask "did my edit help?" (#1203).
5. The deck page still counts `//maybeboard` cards (#1202). The engine's own parser was fixed on 2026-10-09; the page's parser wasn't.

---

## Half A: deck → Freya → display

```mermaid
flowchart TD
    subgraph SUBMIT["1 · SUBMIT (hexdek/src)"]
        P["Paste, or upload .txt<br/>ImportModal.jsx:321 reads the file in the browser"]
        MX["Moxfield URL"]
        AR["Archidekt URL"]
        ED["Workshop editor save<br/>DeckArchive.jsx:2406"]
        CLI["cmd/hexdek-import<br/>(manual CLI, no cron)"]
    end

    P --> IMP["POST /api/decks · handleImportDeck<br/>handler.go:1502"]
    MX --> MXH["POST /api/import/moxfield<br/>handleMoxfieldImport handler.go:1699"]
    AR --> ARH["POST /api/import/archidekt<br/>handleArchidektImport handler.go:1877"]
    ED --> UPD["PUT /api/decks/:owner/:id<br/>handleUpdateDeck handler.go:598"]

    subgraph STORE["2 · STORE (no legality check at submit)"]
        FILE[("data/decks/OWNER/ID.txt<br/>the deck of record")]
        DAG[(".versions DAG<br/>versioning.go:137 RegisterVersion")]
        SQL[("SQLite: deck_meta, import_log<br/>(deck and deck_version tables unused by this path)")]
    end

    IMP --> FILE
    MXH --> FILE
    ARH --> FILE
    UPD --> FILE
    CLI --> FILE
    IMP & MXH & ARH & UPD --> REG["registerDeckVersion<br/>handler.go:2806"]
    REG --> DAG
    IMP --> SQL

    subgraph FREYA["3 · ANALYZE (cmd/hexdek-freya)"]
        RF["runFreya goroutine<br/>handler.go:1220 / 1242<br/>global freyaMu, findFreyaBinary"]
        FB["hexdek-freya --deck PATH --format json"]
        DP["internal/deckparser<br/>ParseDeckReader deckparser.go:626"]
        LEG["legality: judge.CheckDeckLegality<br/>legality.go:297"]
        BR["bracket estimateMeasuredBracket archetype.go:2465<br/>gameChangersList archetype.go:460"]
        FO[("OWNER/freya/: ID.strategy.json, ID_freya.md,<br/>ID.profile.json, ID.suggestions.json<br/>saveFreyaData main.go:1078")]
    end

    IMP --> RF
    UPD --> RF
    AN["POST .../analyze, no cache<br/>handler.go:1214"] --> RF
    GA["GET .../analysis<br/>handleGetAnalysis handler.go:1156<br/>starts Freya if strategy.json is missing"] --> RF
    RF --> FB
    CLI --> FB
    FB --> DP
    FB --> LEG
    FB --> BR
    DP & LEG & BR --> FO
    FO --> PROF["deck_freya_profile upsert<br/>persistFreyaProfile handler.go:1320"]
    RF --> ARCH["DAG UpdateArchetype<br/>handler.go:1277"]
    RF --> SSE["SSE freya_complete"]

    subgraph DISPLAY["4 · DISPLAY and EDITOR"]
        LITE["hexapi parseDeckList<br/>handler.go:2537"]
        DECK["GET /api/decks/:owner/:id<br/>handleGetDeck handler.go:455"]
        PANEL["analysis panel, suggestions,<br/>freya-export, share page"]
        VER["/versions, /archetype-history"]
    end

    FILE --> LITE --> DECK
    FO --> GA --> PANEL
    DAG --> VER

    POOL["buildDeckPool showmatch.go:5424<br/>startup + reload-pool<br/>reads existing strategy.json only"]
    FILE --> POOL
    FO --> POOL
    POOL ==> HALFB(["to Half B: game setup"])

    MXH -.->|"never calls runFreya #1113"| RF
    ARH -.->|"never calls runFreya #1113"| RF
    POOL -.->|"pool decks never trigger Freya: 81 profiles for about 1,758 decks #1113"| FB
    LITE -.->|"counts //maybeboard, keeps the SET tail #1202"| DECK
    BR -.->|"Game Changers list stale #1102"| FO

    linkStyle 38,39,40,41,42 stroke:#d33,stroke-width:2px,stroke-dasharray:6 4
```

## Half B: oracle → engine → game → results

```mermaid
flowchart TD
    subgraph CARDS["5 · CARD DATA (offline, per corpus refresh)"]
        FETCH["scripts/fetch-oracle.sh<br/>(missing)"]
        SCRY[("data/rules/oracle-cards.json<br/>Scryfall bulk, 163MB")]
        PY["scripts/export_ast_dataset.py:279<br/>uses scripts/parser.py, not cmd/hexdek-thor"]
        AST[("data/rules/ast_dataset.jsonl<br/>written export_ast_dataset.py:301")]
    end
    SCRY --> PY --> AST

    subgraph LOAD["6 · SERVER STARTUP (loadAndRun showmatch.go:901)"]
        AL["astload.Load corpus.go:97<br/>called at showmatch.go:913"]
        META["deckparser MetaDB + SupplementWithOracleJSON<br/>deckparser.go:264 / :131"]
        BUILD["deckparser buildCard deckparser.go:1530<br/>corpus.Get(name)"]
        STRAT["sm.strategies map<br/>assigned only at showmatch.go:959 and :5512"]
    end
    AST --> AL --> BUILD
    SCRY --> META --> BUILD

    FROMA(["from Half A: buildDeckPool"]) --> BUILD
    FROMA --> LSF["hat.LoadStrategyFromFreya<br/>strategy_loader.go:263"] --> STRAT
    LOOKUP["lookupDeckForPlay<br/>deckpool_readthrough.go:94<br/>(gauntlet for a deck not in the pool)"] --> BUILD

    subgraph SETUP["7 · GAME SETUP (RunGauntlet showmatch.go:1328, grinder, spectate)"]
        SCG["SetupCommanderGame commander.go:85<br/>showmatch.go:1462"]
        HAT["YggdrasilHat yggdrasil.go:27<br/>NewYggdrasilHatWithPool showmatch.go:1475"]
        MULL["RunLondonMulligan turn.go:743<br/>showmatch.go:1482"]
    end
    BUILD --> SCG --> MULL
    STRAT --> HAT

    subgraph LOOP["8 · GAME LOOP"]
        TT["TakeTurn turn.go:32"]
        STK["PriorityRound stack.go:1705 → ResolveStackTop stack.go:2367"]
        PC["per_card registry: OnETB :319, OnResolve :361, OnTrigger :446<br/>InvokeResolveHook stack.go:2705"]
        GEN["generic: ResolveEffect resolve.go:25<br/>→ resolveResidualByText resolve_helpers.go:5121"]
        SBA["StateBasedActions sba.go:41"]
        LAY["layers: GetEffectiveCharacteristics layers.go:536"]
    end
    MULL --> TT --> STK
    HAT --> TT
    STK --> PC
    STK -->|"no handler fired"| GEN
    TT --> SBA
    STK --> LAY

    GAP["parser_gap events<br/>emitPartial per_card/helpers.go:45, resolve.go:167"]
    PC --> GAP
    GEN --> GAP
    GAP --> MUN[("Muninn data/muninn/parser_gaps.json<br/>PersistParserGaps muninn.go:145")]

    subgraph POST["9 · POST-GAME"]
        ELO["updateELO showmatch.go:3776<br/>TrueSkill :3878 → showmatch_elo"]
        GDB["PersistGameTx showmatch.go:2933<br/>showmatch_game, _seat keyed by deck_key<br/>card_win_stats, gauntlet_runs"]
        HEIM["Heimdall RecordObservation showmatch.go:1586<br/>→ showmatch_game_observation"]
        HRAW[("Huginn data/huginn/raw_observations.json<br/>huginn_adapter.go:123")]
        INV["RunAllInvariants showmatch.go:1610<br/>Judge watchdog only if HEXDEK_JUDGE_SAMPLE above 0"]
    end
    SBA --> ELO
    SBA --> GDB
    SBA --> HEIM --> HRAW
    SBA --> INV
    ELO & GDB --> STATS["stats pages: /elo-history, /matchups,<br/>/card-stats, /leaderboard"]

    T3[("tier3_for_freya.json<br/>never written on prod")]
    FREAD["Freya findEmergentSynergies<br/>main.go:1642 → strategy.json emergent_synergies"]
    DAGV[(".versions VersionNode<br/>rating, games_played")]
    NEWFO(["fresh strategy.json from a Freya run"])

    FETCH -.->|"script does not exist #1204"| SCRY
    HRAW -.->|"Ingest + tier3 export only in the tournament CLI #1200"| T3
    T3 -.-> FREAD
    NEWFO -.->|"not loaded until restart or reload-pool #1201"| STRAT
    GDB -.->|"results keyed owner/id, never per version #1203"| DAGV
    GEN -.->|"~1,200 no-op spells #1138, 4.5% residual match #1080, unparseable bodies #1093"| GAP

    linkStyle 30,31,32,33,34,35 stroke:#d33,stroke-width:2px,stroke-dasharray:6 4
```

---

## Stage by stage

### Half A

| # | Stage | What happens | Where |
|---|---|---|---|
| 1 | Paste / upload | File upload has no server route. The browser reads the file (`FileReader.readAsText`) and sends the text like a paste. | `hexdek/src/components/ImportModal.jsx:321-329`, `hexdek/src/services/api.js:138` |
| 1 | Paste endpoint | `POST /api/decks` and the alias `POST /api/decks/import`. Writes the file with only an empty-text check, then runs `registerDeckVersion`, `logImport` and `runFreya` in the background. | routes `internal/hexapi/handler.go:214`, `:219`; `handleImportDeck` `:1502`; write `:1562`; DAG `:1587`; Freya `:1609` |
| 1 | Moxfield | Fetches `api2.moxfield.com/v3` itself (not through `internal/moxfield`), builds `COMMANDER:` + `N Card` lines, writes the file, registers a version. **Does not run Freya.** | `handler.go:274`, `:1699`, fetch `:1736`, lines `:1782-1793`, write `:1827`, DAG `:1833` |
| 1 | Archidekt | Same shape as Moxfield. **Does not run Freya.** | `handler.go:275`, `:1877`, write `:1973`, DAG `:1979` |
| 1 | Editor save | Workshop and commander picker save through `PUT`. The old file is archived to `OWNER/versions/ID_vN`, the new one written, a version registered, and Freya run. | `DeckArchive.jsx:2406`, `:1878`; `handleUpdateDeck` `handler.go:598`, archive `:644`, write `:654`, DAG `:669`, Freya `:673` |
| 1 | Clone / fork | Also write a file, register a version and run Freya. | `handler.go:722` / `:905`; Freya `:870` / `:1041` |
| 1 | CLI import | `cmd/hexdek-import` uses `internal/moxfield` and runs Freya after each import unless `HEXDEK_IMPORT_SKIP_FREYA` is set. Nothing schedules it. | `cmd/hexdek-import/main.go:40`, `runFreyaOnDeck` `:537` |
| 2 | Parse | **Engine and Freya:** `internal/deckparser`. `//maybeboard`-style headers are recognized (`:766-772`). `COMMANDER: Name (SET) 123` tails are stripped in `cleanCardName` (`:2066`, regex applied `:2078`). Both were fixed in `dfc63128` (2026-10-09). **Deck page and import response:** a second, lighter parser, `parseDeckList`, which still skips every `//` line (so maybeboard cards count) and keeps the SET tail (#1202). | `deckparser.go:531`, `:626`; `handler.go:2537`, `:2543`, `:2548` |
| 2 | Validate | **Nothing is validated at submit.** Legality (card count, color identity, singleton, banned list, commander) runs inside Freya. On a cache hit it is recomputed. When the analysis is served, stale bans and undercounts are patched. | `cmd/hexdek-freya/legality_judge.go:25` → `internal/judge/legality.go:297` (sub-checks `:393`, `:413`, `:454`, `:490`, `:520`); `cache.go:189`; `legality_reconcile.go:31`, `:188` |
| 2 | Store | Files are the deck store. `.versions` DAG via `versioning.LoadDAG` / `RegisterVersion` / `SaveDAG`. SQLite `deck_meta` (name, tags, clone/fork lineage, archetype feedback), `import_log`, `deck_freya_profile`. The `deck` table is written only by the old party lobby API. **`deck_version` has no production writer.** | `versioning.go:281`, `:137`, `:298`; `deckmeta.go:144-550`; `handler.go:2012`; `internal/db/deck.go:23` (callers `internal/party/handler.go:181`, `:242`, `:333`, `:617`); `schema.sql:445` |
| 3 | Freya trigger | `runFreya` → `runFreyaWithOptions`: takes the global `freyaMu`, runs `findFreyaBinary`, then `hexdek-freya --deck PATH --format json [--no-cache]`. Called from paste, editor, clone, fork, `POST .../analyze` (no cache), and lazily from `GET .../analysis` and `GET .../suggestions` when the file is missing. No scheduled run exists. `scripts/refreya-all.sh` is a manual whole-pool backfill. | `handler.go:1220`, `:1242`, `:1167-1172`; `health_r60.go:148`; `deck_suggestions.go:65` |
| 3 | Freya outputs | `ID_freya.md`, `ID.strategy.json`, `ID.profile.json`, `ID.suggestions.json` under `OWNER/freya/`. Afterwards hexapi stamps the archetype onto the DAG head, upserts `deck_freya_profile` and publishes `freya_complete`. | `cmd/hexdek-freya/main.go:1078` (`:1087`, `:1098`, `:1109`, `:1120`); `handler.go:1277-1302`, `:1320` |
| 3 | Bracket / Game Changers | `estimateMeasuredBracket`; `gameChangersList` has 53 entries ("Feb 2026"), mirrored by hand in `hexdek/src/data/gameChangers.js`. It is stale against `internal/judge/legality.go`'s overrides (#1102). Both go into strategy.json. | `archetype.go:2465`, `:460`, match `:1250`; `main.go:1361`, `:1369` |
| 3 | Pool decks | `buildDeckPool` parses every pool deck and **reads** any existing strategy.json. It never runs Freya. Prod logs "loaded 65/1421 Freya strategy profiles … 1358 unclassified" (#1113). | `showmatch.go:5424`, `:5469`; startup `:937`; reload `:5502` |
| 4 | Display | Deck detail (`parseDeckList` + Freya system tags), analysis panel (strategy.json + legality patch + freshness flag), suggestions, Freya export, share page, versions, archetype history. | `handler.go:455`, `:1156`, `:1188-1189`; `freya_freshness.go:111`; `deck_suggestions.go:56`; `freya_export.go:97`; `sharepage.go:33`; routes `handler.go:230-231`, `:245` |

### Half B

| # | Stage | What happens | Where |
|---|---|---|---|
| 5 | Oracle data | `oracle-cards.json` is fetched by hand. The documented fetch script doesn't exist (#1204). `internal/oracle` is a live Scryfall lookup with a SQLite cache, not this file. | `scripts/parser.py:48`; `cmd/hexdek-server/main.go:154`; `internal/oracle/scryfall.go:213` |
| 5 | AST parse | Python: `scripts/export_ast_dataset.py` reads the oracle dump through `scripts/parser.py` and writes `ast_dataset.jsonl`. `cmd/hexdek-thor` is **not** the parser. | `export_ast_dataset.py:43`, `:279`, `:301` |
| 6 | Corpus load | `astload.Load` builds the corpus. `LoadMetaFromJSONL` plus `SupplementWithOracleJSON` build the card metadata. | `internal/astload/corpus.go:97`, `loader.go:48`; `showmatch.go:913`, `:923`, `:932`; `deckparser.go:264`, `:131` |
| 6 | Deck → cards | `ParseDeckFile` → `buildCard` → `corpus.Get(name)`. | `deckparser.go:531`, `:1530`, `:1533` |
| 6 | Strategy map | `hat.LoadStrategyFromFreya` reads `OWNER/freya/ID.strategy.json` into `sm.strategies`. This happens **only** at startup and on `POST /api/showmatch/reload-pool`. A Freya run afterwards isn't seen (#1201). | `strategy_loader.go:263`, `:302`; `showmatch.go:959`, `:5512`; `spectate_rooms.go:748` |
| 7 | Game setup | `RunGauntlet` → `lookupDeckForPlay` (falls back to reading from disk for non-pool decks; doesn't load a strategy) → `SetupCommanderGame` → `NewYggdrasilHatWithPool(…, sm.strategies[key], …)` → `RunLondonMulligan`. The same three calls are in the grinder (`runOneGameFast` `:2207`/`:2220`/`:2227`) and showmatch (`runOneGame` `:2513`/`:2526`/`:2534`). The CLI runner does the same in `tournament.Run`. | `showmatch.go:1328`, `:1330`, `:1462`, `:1475`, `:1482`; `deckpool_readthrough.go:94`; `commander.go:85`; `turn.go:743`; `runner.go:75`, `:425`, `:444` |
| 8 | Game loop | `TakeTurn` → `takeTurnImpl`; `drainStack` loops `PriorityRound` / `ResolveStackTop`. A per_card resolve handler, if one fires, replaces the generic `ResolveEffect`. Unknown effects emit `parser_gap`. SBA and layers run as usual. | `turn.go:32`, `:73`, `:2414`; `stack.go:1705`, `:2367`, `:2705`, `:2742`; `resolve.go:25`, `:167`; `resolve_helpers.go:5121`; `sba.go:41`; `layers.go:536`, `:858` |
| 8 | per_card | Registration: `OnETB` `:319`, `OnCast` `:343`, `OnResolve` `:361`, `OnActivated` `:379`, `OnTrigger` `:446`. `installEngineHooks` wires them into the engine hook variables. | `per_card/registry.go:1149`; `gameengine/per_card_hooks.go:37-43`, `:136`, `:171`, `:181` |
| 8 | Muninn | `emitPartial` and `parser_gap` events → `heimdall.ExtractParserGaps` → `muninn.RecordParserGaps` → batcher → `parser_gaps.json`. | `per_card/helpers.go:45`; `showmatch.go:1588`; `heimdall/observer.go:141`; `muninn_adapter.go:47`; `muninn/batcher.go:262`, `:287`; `muninn.go:125`, `:145` |
| 9 | Ratings | `updateELO` → TrueSkill multiplayer → `showmatch_elo`. Skipped in maintenance mode. | `showmatch.go:3776`, `:3878`, `:3791`, `:1815` |
| 9 | Game records | `PersistGameTx` writes `showmatch_game` + `showmatch_game_seat` (keyed by `deck_key = owner/id`). Also `card_win_stats` (keyed by card + commander), `gauntlet_runs`, `gauntlet_run_game`. | `showmatch.go:2933`, `:2999`, `:3003`, `:1371`, `:1570`, `:1763`; `schema.sql:245`, `:307`, `:319`, `:379`, `:429` |
| 9 | Heimdall → Huginn | Heimdall records each game's observation (SQL `showmatch_game_observation` via `snapshot_adapter.go:37`) and passes co-triggers to the Huginn adapter, which **only appends** to `raw_observations.json` (capped at 20,000). | `showmatch.go:704`, `:1586`; `heimdall/observer.go:126`; `huginn_adapter.go:40`, `:123` |
| 9 | Huginn → Freya | `huginn.Ingest` (tier promotion + `exportTier3ForFreya`) is called only from `graduateHuginn` in `tournament.Run`'s post-run hook, so only the `hexdek-tournament` / `hexdek-heimdall` CLIs. Freya does read the file (`findEmergentSynergies`) and the hat reads `emergent_synergies`. **On prod the file has never existed** (#1200). | `runner.go:1387`, `:1424`; `huginn.go:334`, `:448`, `:548`; `cmd/hexdek-freya/main.go:1585`, `:1642`; `hat/evaluator.go:1950` |
| 9 | Invariants / Judge | `RunAllInvariants` after every live game. The Judge watchdog attaches only when `HEXDEK_JUDGE_SAMPLE > 0`. | `showmatch.go:1610`, `:769`, `:2187`; `judge_watchdog.go:95-97` |
| 9 | Stats shown | `/elo-history`, `/matchups`, `/card-stats/:commander`, `/card-stats/card/:name`, `/leaderboard`. | `handler.go:237`, `:238`, `:262`, `:271`, `:285-286` |

### Is the live sim "taken down"?

No. The only switch that stops live play is `HEXDEK_MAINTENANCE=1` (`showmatch.go:765`). It turns off the grinder (`:974`), returns 503 for gauntlet (`:4336`) and spectate (`spectate_rooms.go:758`), stops running games between turns (`:2258`, `:2600`) and skips ELO (`:3791`). `SetMaintenance` (`:442`) has no caller. On prod, `run-server.sh` doesn't set it, `server.log` has no maintenance line, and `/api/health` returns 200. All gameplay routes are present in `hexdek/src/App.jsx:83-112`.

---

## Which Freya outputs reach the engine

Freya writes `strategyJSON` (`cmd/hexdek-freya/main.go:1180`). The hat parses it in `buildFromStrategyJSON` (`internal/hat/strategy_loader.go:302`). Each "reaches hat" row below was confirmed by reading the consumer line, not only by grep. **None of it reaches the hat for a deck analyzed after the last server start (#1201), and none of it exists for the ~95% of pool decks with no profile (#1113).**

| Freya output | Reaches hat / engine? | Consumer |
|---|---|---|
| archetype, weights (per-archetype eval weights) | yes | `hat/conviction.go:140`; `heimdall_feedback.go:158` + evaluator |
| combo pieces, finisher cards, tutor targets, value engine keys | yes | `conviction.go:227`, `:234`; `yggdrasil.go:832`, `:829` |
| bracket | yes (bracket dial, plus the HexELO bracket cache) | `yggdrasil.go:794` (`applyBracketDial` `:791`); `showmatch.go:5469` |
| power tier + confidence | yes | `power_tier_routing.go:39`, `:46` |
| card roles, star / cuttable cards | yes | `yggdrasil.go:877`, `:838`, `:841` |
| color demand, mana base grade, keepable hand % | yes | `yggdrasil.go:4447`, `:4946`, `:4707` |
| commander themes / synergy / commander-centric | yes | `yggdrasil.go:2974`, `:9074`; `evaluator.go:2739` |
| vulnerable-to (hoser report), interaction avg CMC, cheap interaction | yes | `evaluator.go:2330`; `yggdrasil.go:3190`, `:3663` |
| protected / unprotected key pieces | yes | `strategy.go:359` → `evaluator.go:2006` |
| synergy clusters, meta matchups, Huginn predictions | yes | `yggdrasil.go:3776`, `:869`, `:3724` |
| emergent synergies (from Huginn tier 3) | wired, **always empty on prod** (#1200) | `evaluator.go:1950` |
| max recursion depth | loader only (boosts weights) | `strategy_loader.go:640` |
| power percentile, gameplan summary | parsed, display only | gameplan summary read by `sharepage.go:110` only |
| `weakness`, `elo_games_played` | parsed, never populated, dead | `evaluator.go:137` branch unreachable |
| `game_changer_count` / `game_changer_cards`, `bracket_label`, `legality`, `unresolved_cards`, `unsupported_cards`, `mana_curve`, `color_balance`, `curve_warnings`, `color_mismatch`, `combo_notes`, `gameplan_script`, `cuttable_card_rationale`, `keepable_hand_pct_adjusted` (+ free-mull variants), `value_chains`, `freya_version`, `generated_at` | **display only**: not in the hat's wire struct (`strategy_loader.go:76`), and no reader in `internal/gameengine` or `internal/tournament` | analysis panel / share page / `freya_freshness.go` |

So Freya already does the deck-level "data flags for the engine" job, and the per-deck AI tuning runs entirely through strategy.json. Game Changer and legality output never reaches the engine. The engine doesn't refuse an illegal deck; the pool filter checks only for a commander, at least 80 cards and a commander that isn't banned (`showmatch.go:5439-5452`).

---

## Where flags for the engine come from

There are two kinds of "flag", and they don't touch each other.

**1. Deck-level flags, from Freya.** These are the strategy.json fields above, read once per pool build into a `StrategyProfile` and handed to the hat. Nothing in `internal/gameengine` reads a Freya output.

**2. Runtime flags, inside a game.** All of these are `map[string]int` on three objects, plus typed counters:

| Holder | Field | Set by | Reset |
|---|---|---|---|
| game | `GameState.Flags` (`state.go:266`) | engine + per_card | ad hoc. The turn driver zeroes a few keys (`internal/tournament/turn.go:141` onward). |
| seat | `Seat.Flags` (`state.go:1435`) | `GainLife` / `LoseLife` / `drawOne` / cast counting / per_card | partly in `UntapAll` (`phases.go:877`), partly in the turn driver, some never |
| seat | `Seat.Turn TurnCounters` (`state.go:1379`, type `:1094`, `Reset` `:1149`) | typed per-turn tallies (life gained/lost, spells cast, draws, deaths, mana spent…) | `Reset()` for the **active seat only** today |
| permanent | `Permanent.Flags` (`state.go:1981`), `Counters` (`:1945`) | per_card handlers, keyword code, combat | per handler. Turn-stamped (`= gs.Turn`) keys reset lazily; bare `= 1` keys need an explicit reset. |

Readers are `evalCondition` (`resolve.go:466`, conditions like morbid), trigger contexts, layer and combat code, and the per_card handlers themselves. There is **no registry of flag keys.** [seat-tracker-plan-r185.md](seat-tracker-plan-r185.md) §c lists every `_this_turn` / `_this_combat` key and its writer, reader and reset. The broader picture is in #1100: 262 of 316 per_card flag keys have no engine-side reader. The tracked defects in this area:

- #1179, #1184, #1185, #1186: per-turn tallies reset only for the active seat, or never.
- #1187, #1188, #1189, #1192, #1193: "once each turn", boast and spell-cap gates.
- #1190, #1191: lifetimes.
- #1089: shields and flags with no readers.

#1194 tracks the fix plan. Slice 1, the all-seat turn reset, is in progress separately.

---

## Tools that overlap Freya's job: fold-in map

Titanic's direction: Freya becomes the single front door for deck upload, the engine's deck flags, user-facing stats and the editor. Other tools can stay separate for now, but fold in as they change. This section only describes today's state; each row ends with a one-line direction. `cmd/hexdek-odin` and `cmd/hexdek-valkyrie` **no longer exist** (deleted in `c4e048b8`, PR #1051; see `docs/LEGACY-EOL.md:51-52`).

### Upload, parse, import

| Tool | What it does today | Overlap with Freya | Direction |
|---|---|---|---|
| `internal/deckparser` | The canonical decklist → `TournamentDeck` parser used by the engine pool and by Freya itself (`cmd/hexdek-freya/main.go`, `cache.go`, `legality_judge.go` import it). `deckparser.go:531`, `:626` | Freya is a consumer, not a duplicate | Stays distinct as the shared library under Freya. Every other reader should route through it. |
| hexapi `parseDeckList` | A second, lighter reader for the deck page, import `card_count` and `deckTotalCards`. `handler.go:2537`; `legality_reconcile.go:166` | Counts cards that Freya's `report.TotalCards` already counts correctly | Fold into deckparser (#1202). Output stays the same, the numbers come out correct. |
| `internal/moxfield` | Moxfield API client, snapshots, import registry, plus a third text parser, `ParseDecklist` (`textlist.go:45`). Used by `cmd/hexdek-import` and the party lobby (`internal/party/handler.go:217`, `:301`). **Not** used by hexapi's Moxfield import. | Fetching and normalizing, before Freya | Keep it as the fetch client behind one import endpoint that always ends with a Freya run. Retire `ParseDecklist` in favor of deckparser. |
| hexapi import handlers | Paste / Moxfield / Archidekt / update / clone / fork each write the file and register a version. Only some run Freya. Moxfield and Archidekt carry their own fetch code. `handler.go:1502`, `:1699`, `:1877`, `:598`, `:722`, `:905` | They *are* Freya's front door today, applied unevenly | Fold into one "submit deck" path: input text or URL, output file + version + Freya run, every time. |
| `cmd/hexdek-import` | Manual CLI: Moxfield via `internal/moxfield`, Archidekt inline, writes `data/decks/OWNER/NAME.txt`, runs Freya (`main.go:537`). No automation calls it. | Same job as the hexapi import endpoints, as a CLI | Keep it as a thin CLI over the same submit path, or retire it. |
| party API `/api/deck/import*` | Old lobby flow. The only writer of the SQLite `deck` table. `internal/party/handler.go:40-42`, `internal/db/deck.go:23` | Separate deck store that Freya never sees | Retire, or point it at the file store. |

### Analysis and flags for the engine

| Tool | What it does today | Overlap with Freya | Direction |
|---|---|---|---|
| `internal/hat` strategy bridge | `LoadStrategyFromFreya` / `buildFromStrategyJSON` turn strategy.json into a `StrategyProfile` (`strategy_loader.go:263`, `:302`). Used by the server (`showmatch.go:5469`), `hexdek-tournament`, `hexdek-heimdall` and `tournament-audit`. | It is the Freya → engine wire | Stays as the single reader. Fold-in means making it refresh on each Freya run (#1201). |
| hat in-game classifiers | `inferOpponentArchetype` (`yggdrasil.go:11606`) reads observed casts. The deprecated PokerHat has `classifyArchetype` (`poker.go:627`) and `knownCombos` (9 pairs, `poker.go:150`). | Second archetype and combo knowledge | Opponent inference stays distinct (it only sees public information). The PokerHat copies retire with PokerHat. |
| Heimdall (`internal/analytics`, `cmd/hexdek-heimdall`) | Post-game analytics from event logs: `AnalyzeGame` (`analyzer.go:22`), `RankCards` (`card_rankings.go:11`), keystones, fingerprints, `ComputeWeightDeltas` (`heimdall_feedback.go:227`) feeding hat weights. Also its own `ClassifyArchetype` (`fingerprint_archetype.go:33`) and a ~10-entry `KnownCombos` (`combos.go:13`). | The archetype classifier and combo list duplicate Freya's | Keep the empirical game analysis distinct (it is the "results" side). Make Freya the only owner of archetype and combo lists. |
| Huginn (`internal/huginn`) | Mines co-trigger card pairs from observations, promotes tiers, exports `tier3_for_freya.json`. Promotion only runs in the CLI tournament (#1200). | Feeds Freya's emergent synergies | Stays distinct as a data source. The fold-in is making its export a scheduled input to Freya. |
| Bracket / Game Changers | Freya `gameChangersList` (53, `archetype.go:460`) and `estimateMeasuredBracket` (`:2465`). The frontend mirror is `hexdek/src/data/gameChangers.js:4` (53, same names). `internal/judge/legality.go` `unbannedOverrides` names four more Game Changers that neither list has (#1102). `cmd/hexdek-judge/deck_construction_check.go:129` has its own bracket land ranges. `per_card/game_changers.go:14` holds card *behavior* handlers, not a list. | Three hand-kept lists | One list, generated from Scryfall's `game_changer` field (#1102), owned by Freya and served to the frontend. |

### User-facing stats

| Tool | What it does today | Overlap with Freya | Direction |
|---|---|---|---|
| ELO / TrueSkill | `updateELO` → `showmatch_elo` (`showmatch.go:3776`); `/elo-history`, `/leaderboard`. | None. This is results data. | Stays separate by design (see target flow). Joined to Freya data by `deck_key`. |
| card stats / upgrades | `card_win_stats` (keyed by card + commander), `/card-stats/...`, `handleDeckUpgrade` (`upgrade.go:75`) and `deck_card_stats.go:69` rank cards by win rate. `similar.go:165` scores overlap but takes archetype and bracket from strategy.json. | Upgrade suggestions overlap Freya's `suggestions.json` and card quality tiers | Results stay separate. Suggestions can merge into Freya's output, with win-rate evidence as an input. |
| `deck_freya_profile` table | Scalar copy of the Freya profile, for SQL joins against `showmatch_elo`. `handler.go:1320` | A mirror of Freya output | Stays as Freya's SQL index. |

### Editing

| Tool | What it does today | Overlap with Freya | Direction |
|---|---|---|---|
| Frontend workshop / picker | Inside `DeckArchive.jsx` (`WorkshopCommanderPicker` `:613`). Saves through `PUT` (`api.js:173`); renames and tags through `PATCH` (`deckmeta.go:596`). | The save already re-runs Freya | Becomes Freya's editor surface. No backend change needed beyond #1201. |
| `.versions` DAG | `internal/versioning`: content-hash nodes with `CreatedAt` and `Archetype`. The `Rating` / `GamesPlayed` slots are never written (#1203). `OWNER/versions/ID_vN` holds archived file copies. | Holds Freya's archetype per version | Stays as the version store. Results get keyed to it (#1203). |
| SQLite `deck_version` | No production writer. `schema.sql:445` | none | Drop it, or adopt it as the DAG's SQL index. Choose one. |

---

## Target flow vs today

Titanic's target loop:

> new deck → Freya → edit deck → Freya update → engine (Yggdrasil hat) → data collection → data back to Freya for the next upload.

Game and run results stay **separate** from deck and Freya data, but are **directly connected by deck id and version**.

Refresh policy:

- **(a)** never analyzed: always.
- **(b)** edited after the last analysis (`edited_at > last_analyzed_at`): always.
- **(c)** stale (not played, edited or analyzed for a week): weekly.

| Step | Today | Status |
|---|---|---|
| new deck → Freya | Paste import runs Freya (`handler.go:1609`). Moxfield and Archidekt don't. Pool decks never do. | **partly** (#1113) |
| edit deck → Freya update | `PUT` save runs Freya (`:673`). So do clone and fork. | **exists** |
| Freya → engine / hat | strategy.json is read only at server start or reload-pool (`showmatch.go:959`, `:5512`). | **partly** (#1201) |
| data collection | Handlers, from code: `updateELO` → `showmatch_elo`; `PersistGameTx` → `showmatch_game` / `_seat` / `card_win_stats` / `gauntlet_runs`; Heimdall `RecordObservation` → `showmatch_game_observation`; Huginn adapter → `raw_observations.json`; Muninn → `parser_gaps.json`; `RunAllInvariants` (+ Judge watchdog when sampled). | **exists** |
| data → Freya | Freya reads Huginn `tier3_for_freya.json`, n-tuples and learned interactions (`main.go:1642`, `:1665`, `:1691`). The file is never produced on the server. Freya reads nothing else from results: no ELO, no card win rates. | **missing** on prod (#1200) |
| results separate but joined by deck id + version | Results are keyed by `deck_key = owner/id` (`showmatch_elo`, `showmatch_game_seat`, `gauntlet_runs`). `card_win_stats` keys on commander, not deck. No result row carries a version hash, and `DeckDAG.UpdateRating` has no caller. | **partly**: joined by id, not by version (#1203) |
| refresh (a) never analyzed | Only lazily, when someone opens the analysis tab (`handler.go:1167`). No sweep. `scripts/refreya-all.sh` is manual. | **partly** |
| refresh (b) `edited_at > last_analyzed_at` | Edits through the API run Freya right away, so (b) only matters when that run failed, or when the file changed outside the API (hand edits, data patches, CLI writes). Nothing checks for it. | **missing** as a rule; mostly covered by the save trigger |
| refresh (c) stale weekly | No scheduler. Nothing scheduled runs Freya (#1113). | **missing** |

### Timestamps a refresh trigger could read today

| Needed | Candidates that exist | Can it stand in? |
|---|---|---|
| `last_analyzed_at` | `generated_at` in strategy.json (`main.go:1351`, RFC3339). `deck_freya_profile.updated_at` (`schema.sql:280`, written on each successful run). strategy.json file mtime. | **Yes.** `generated_at` is the most direct. `freya_freshness.go` already compares `freya_version` for staleness. |
| `edited_at` | The deck `.txt` mtime. `VersionNode.CreatedAt` of the DAG head (`versioning.go:58`, set on `RegisterVersion`). `deck_meta.updated_at` (`deckmeta.go:25`; it changes on rename and tags too, so it is not a pure edit time). | **The DAG head's `CreatedAt` is the better one.** It only changes when the card list changes (content hash), so a rename or tag edit doesn't force a re-run. File mtime also changes on data patches, which is what (b) needs to catch. A rule that checks either catches both. |
| `last_played_at` | `showmatch_elo.updated_at` (per `deck_key`, upserted after rated games, `internal/db/showmatch.go:96`). `max(showmatch_game.finished_at)` joined through `showmatch_game_seat.deck_key`. `gauntlet_runs.finished_at`. | **Yes, per deck id.** Not per version (#1203). |

**Caveat for (c):** Freya's cache key is (commander + card quantities + Freya version) (`cache.go:53`, `:77`). A weekly re-run of an unchanged deck without `--no-cache` is a cache hit. It refreshes only what is computed after the cache: emergent synergies (`main.go:1585`) and legality (`cache.go:189`). That is the right behavior only if those are the inputs expected to change. Fresh results data can't change a cached report until Freya reads results data.

### Cost estimate (not measured on a batch)

- **Per run, prod:** median **16 s**, range 13–29 s per `hexdek-freya --deck` process. Source: `server.log` "analyzing" / "completed" pairs, **n = 12** runs since 2026-12-18. That is a small sample. The coordinator's ~29 s/deck figure sits at the top of this range.
- **Fixed cost dominates.** 5 of 7 decks ran twice back-to-back (the import trigger, then the analysis tab's lazy trigger, queued behind `freyaMu`). The second run, which should be a cache hit, took as long as the first. So most of each run is loading the 163MB oracle JSON, not analysis.
- **Backfill (a), about 1,685 decks:**
  - Per-deck processes through `runFreya`, which is serialized by `freyaMu`: 1,685 × 16 s ≈ **7.5 h** (≈ 13.6 h at 29 s).
  - `hexdek-freya --all-decks DIR` loads the oracle once per call (`main.go:110`, `:331`; `scripts/refreya-all.sh` already uses it per owner folder). Its per-deck marginal cost is **unmeasured**. If it is near the ~1–3 s the code comment claims (`handler.go:1229-1236`), the backfill is roughly 0.5–1.5 h.
  - Caveat: `listDeckFiles` (`main.go:1732`) skips only `freya` / `benched` / `test` folders, so `OWNER/versions/ID_vN` archives may be swept in. Their names end in `_vN`, so check whether they carry `.txt`.
- **Steady-state weekly (c):** the upper bound is every deck once a week. At 16 s/process that is ≈ 7.8 h of one core per week, about 5% of one core. With `--all-decks`, plus cache hits for unchanged decks, it is far less. (a) and (b) are event-driven and already sized by import and edit volume, which is single digits per day in the current log.

---

## Known broken arrows

Every entry was verified on `f02f57aa`, or on prod read-only, on 2026-12-23.

| Arrow | What's wrong | Issue |
|---|---|---|
| Moxfield / Archidekt import → Freya | Neither handler calls `runFreya`. The profile only appears if someone opens the analysis tab. | #1113 (updated) |
| pool deck → Freya | Nothing analyzes pool decks. Prod: 81 profiles / 78 strategy files for about 1,758 decks; "loaded 65/1421" at pool build. | #1113 |
| fresh strategy.json → hat | `sm.strategies` is a startup / reload snapshot. New and edited decks play with no profile or an old one. | **#1201** (new) |
| Huginn raw → tier3 → Freya | `Ingest` / `exportTier3ForFreya` never run in the server. On prod, `data/huginn/` has only `raw_observations.json`. | **#1200** (new) |
| game results → deck version | No version hash on result rows. `UpdateRating` has no caller. `deck_version` table has no writer. | **#1203** (new) |
| deck file → deck page count | `parseDeckList` counts `//maybeboard` and keeps the `(SET) N` commander tail. (The engine-side parser was fixed in `dfc63128`.) | **#1202** (new) |
| fetch script → oracle-cards.json | `scripts/fetch-oracle.sh` doesn't exist. Referenced by CLAUDE.md, `refreya-all.sh:26`, `parser-coverage.sh:11`. | **#1204** (new) |
| Freya bracket → Game Changers | Hand-kept list is stale against judge overrides. | #1102 |
| AST → generic resolution | About 1,200 spells resolve as no-ops. Residual-text matching hits 4.5% of routed nodes. 37.5% of residual bodies are unreachable. | #1138, #1080, #1093 |
| runtime flags → readers | Many per-turn flags never reset or have no reader. | #1194 (plan), #1100, #1089, #1179, #1184–#1193 |

### Re-verified and found **closed** on main

- **`COMMANDER: Name (SET) 123` doesn't resolve:** fixed in `dfc63128` (2026-10-09) inside `cleanCardName` (`deckparser.go:2066`, `:2078`).
- **`//maybeboard` / `// Sideboard` cards leak into the main count (deckparser):** fixed in the same commit (`deckparser.go:766-772`). It survives only in hexapi's display parser (#1202).
- **Freya `.exe` lookup on Windows:** `findFreyaBinary` checks the exe dir, PATH and cwd (`health_r60.go:148`).
