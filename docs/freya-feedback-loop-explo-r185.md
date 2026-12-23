# Freya feedback loop: getting game results back into deck analysis (explo, r185)

Status: EXPLORATION. Design and evidence only. No engine, Freya or hat code changed.
Probed on `origin/main` `f02f57aa` (2026-12-23) and a read-only copy of prod `.206` data (DB copied to scratch; nothing written on prod).
Tracking issue for the recommended first slice: #1216. Defects and gaps filed from this explo: #1209 #1210 #1211 #1212 #1213 #1214 #1215. Related, filed earlier by other lanes: #1200 (Huginn never graduates on the server), #1201 (fresh Freya profiles don't reach the AI until restart), #1203 (deck versions never receive results), #1102 (Game Changers list stale), #1113 (Freya profile coverage).

Sibling docs: `docs/deck-lifecycle.md` (June trace), `docs/deck-to-engine-flow-r185.md` (forward path, separate lane), `docs/seat-tracker-plan-r185.md` (per-seat counters; slice 1 here reuses its shape).

## TLDR for a non-dev

Think of the loop as: you sleeve up a new deck, Freya reads the list and tells you what it is, the sim plays it a few hundred times, and then **what happened in those games should come back and make Freya's next read smarter.** Titanic asked whether we can use that last step to answer things like "how much did my Mana Vault actually matter?" or "do Game Changers win games for this deck?"

What we found:

- **Today almost nothing comes back.** Freya reads exactly one thing from games: Huginn's "these two cards fired together" file. That file has never been written on the live server (#1200). Even if it were, about half of its pairs are two *different players'* cards that happened to come down on back-to-back turns (#1212). Freya never sees win rates, cast turns or matchups.
- **The game records can't answer "did casting X early help" yet.** For each game the server keeps who sat where, who won, how long it went and what the winner had on the battlefield. It does not keep which cards each player cast or when (#1213). The card stats it does keep are lopsided. Two tables count mostly the winner's cards, so they say cards "win" 90% or 39% of the time when the real average is 25% (#1211). The live per-card page credits your deck with plays your opponent made (#1214). Gauntlet games don't record whether they ended by turn limit (#1210).
- **The biggest finding: in our sim, stronger decks lose.** The cEDH (bracket 5) decks in the pool win about 7% of games where an average deck wins 25%, even against bracket 3 tables. Inside every bracket, the more Game Changers and fast mana a deck runs, the *less* it wins. Thassa's Oracle, Ad Nauseam and Lion's Eye Diamond are at the bottom. The fair value cards are at the top (Teferi's Protection, Farewell, Smothering Tithe). That almost certainly means the AI can't pilot fast mana and combo yet, not that Mana Crypt is bad (#1209). **If we fed sim win rates straight into Freya's power score or bracket today, Freya would learn that Game Changers make decks weaker.** That's backwards.

What we recommend:

1. **Keep the bracket as a rules label.** Game Changers and fast mana come from the published list, via the tags another lane is building. Sim results never move the bracket.
2. **Start counting the right thing, cheaply.** For each player, record the first time they cast each card, on *their own* turn number. At game end, fold that into one small table: "games where this deck cast this card by its own turn 3 (or 6), and how many it won", next to "games where it was still alive at turn 3 and didn't". Whether you draw a card early is mostly the shuffle, so comparing a deck against itself ("with it on time" vs "without it") gets close to a fair test. This is slice 1 (#1216). It costs about as much as a stat counter we already pay for, and it fixes #1214 as a side effect.
3. **Then show it, labelled honestly.** Freya gets an "In HexDek sims" panel: "with Mana Vault out by your turn 3 this deck won X% vs Y% without (n games)", pooled by tag (all your fast mana together) when single cards don't have enough games. It's information, not a grade.
4. **Hold the "threat weighting" idea** (AIs treating a player who slammed a Game Changer as the bigger threat) until the data from step 2 shows those cards actually swing games in our sim. Today they don't (#1209), so the AI would gang up on the decks that are already losing. We'd be changing behaviour, not improving it. If we try it, test it with one AI seat changed and three not, on the same shuffles.

---

## 1. What flows from game data back into Freya today

### 1.1 The one wired path: Huginn → `tier3_for_freya.json` → `emergent_synergies`

| hop | code | prod state |
|---|---|---|
| grinder ETB diff per turn (all seats unioned) | `internal/hexapi/showmatch.go:2239`, `:2263-2275`; `heimdall.SnapshotBattlefieldNames` `internal/heimdall/replay.go:454` | runs |
| co-trigger pairs (same turn = 1.0, adjacent turn = 0.5) | `heimdall.ExtractCoTriggers` `replay.go:402`; observer → `huginnAdapter.IngestCoTriggers` `internal/hexapi/huginn_adapter.go:59` | runs; `data/huginn/raw_observations.json` 11.0 MB, capped at 20,000 observations ≈ **110 games** |
| graduation OBSERVED → RECURRING → CONFIRMED, export | `huginn.Ingest` `internal/huginn/huginn.go:334` → `exportTier3ForFreya` `:548` | **never runs on the server.** Only caller is `graduateHuginn` `internal/tournament/runner.go:1424` (CLI `tournament.Run`). Prod has no `learned_interactions.json`, no `tier3_for_freya.json` (#1200) |
| Freya reader | `findEmergentSynergies` `cmd/hexdek-freya/main.go:1628` (reads tier 3 pairs `:1642`, n-tuples `:1665`, tier 2+ learned `:1691`) → `emergent_synergies` in strategy.json | reads nothing on prod |
| hat reader | `internal/hat/strategy_loader.go:397` → `evaluator.go:1946` (emergent synergy bonus) | inert on prod |
| frontend | `hexdek/src/screens/DeckArchive.jsx:2180` | renders nothing |

`docs/deck-lifecycle.md:71` says "`huginn.Ingest()` is called from nowhere". That is stale: since r63 round 2 it is called from the CLI tournament runner. The conclusion still holds for the live server.

Two more defects sit on this path:

- **The pairs are cross-player** (#1212). One loop iteration is one seat's turn, and the battlefield snapshot unions all seats, so every window-1 pair joins one player's turn to the *next player's* turn. On prod's file, 6,835 of 15,561 deck-attributable pairs (44%) are made of cards that are only in different decks of that game; for window 1 it is 65%.
- **Freya's cache key ignores game data.** `DeckCacheKey` (`cmd/hexdek-freya/cache.go:53`) hashes deck contents only; staleness is a Freya *version* mismatch (`internal/hexapi/freya_freshness.go:136`). A new `tier3_for_freya.json` does not change a cached report until the deck is edited or Freya is rebuilt. Any game-derived section must live outside the cached report, or put its input's hash into the key (section 3).

### 1.2 Everything else: computed, but nothing reaches Freya

| store | written by | what it measures | reaches Freya? | can it value a GC / fast-mana piece? |
|---|---|---|---|---|
| `card_stats` (DB, 14,795 rows) | `persistGame` deck-list loop `showmatch.go:3006-3060` | per card, pooled across all decks: seat-games where the card is **in the list**, wins | no (deck page widget `GET /api/deck-card-stats` reads it, #1215) | no. Cross-deck pooled, so it mostly measures *which decks* run the card (section 2.3). `avg_turn_played` is 0 in every row (#1211) |
| `card_win_stats` (69,290 rows) | `persistGame` `:2973-2996` | per (card, commander): on the battlefield **at game end** | no | no. Losers' boards are empty at game end, so pooled "win rate" is 0.896 (#1211) |
| `card_performance` (15,978) | `cardPerformanceDeltas` `:3073` | battlefield+hand+graveyard at game end, first-played turn | no | no. Same survivorship (pooled 0.395); turn is the game-wide global turn |
| `cardstats.Default` (memory) | `showmatch.go:2369` | in-list wins + first-played turn | no (`/api/analytics/cards`) | no. Each seat is credited with *any* seat's plays, global turn (#1214) |
| `analytics.RankCards` | `internal/analytics/card_rankings.go:11` | `WinRateWhenCast`, dead-in-hand, kill shots, avg turn cast | no; CLI tournaments only (needs full event-log `GameAnalysis`) | conceptually yes (`WinRateWhenCast`), but not on grinder data and not paired by deck |
| `showmatch_elo`, `gauntlet_runs`, `deck_freya_profile` | ELO update; gauntlet; `persistFreyaProfile` `internal/hexapi/handler.go:1300` (def `:1320`) | deck rating; Freya scalars **copied into** the DB | `deck_freya_profile` is Freya → DB, the opposite direction | deck-level only |
| `hat.ApplyHeimdallFeedback` | `internal/hat/heimdall_feedback.go:154` | per-dimension eval-weight nudges | no; only `cmd/hexdek-tournament/main.go:137` | n/a (but its auto-reject guard is a good pattern, section 3c) |
| Freya `--tournament` | `cmd/hexdek-freya/tournament_summary.go` | coaching summary of a CLI TournamentResult | separate CLI mode, mutually exclusive with `--deck` | n/a |

**Answer to Q1:** nothing per deck or per card is joined back to a deck's Freya profile today. The only game → Freya arrow is the Huginn pair file, which is absent on prod and, once present, would be about half cross-player noise.

## 2. Is the data there to answer "how valuable was this GC / fast-mana card?"

### 2.1 What a finished game leaves behind (grinder runs `EventLogNone`)

`EventLogNone` retains no events, but hats still observe every event (`internal/gameengine/state.go:970-1008`), so an always-on tally is free to hook either at `ResolveStackTop` or in the observer.

| field | retained? | where |
|---|---|---|
| seat → deck_key, commander | yes | `showmatch_game_seat` (425,644 rows / 106,411 games, 2026-06-07 → 2026-12-23) |
| winner, turns (global), win_reason, rng_seed | yes | `showmatch_game` |
| end_reason (turn-cap adjudication vs real win) | grinder yes; **gauntlet always `unknown`** (58,237 rows, #1210) | `showmatch_game` |
| end-of-game life, hand/library/graveyard/battlefield sizes | yes | `showmatch_game_seat` |
| end-of-game battlefield names | winner only in practice (306,187/306,253 losing rows are `[]`) | `showmatch_game_seat.battlefield_cards` |
| elimination order / turn | **no** (`Seat.LostOrder` exists in memory, not persisted) | #1213 |
| cards cast per seat, with turn | **no** (`gs.CardFirstPlayed` is game-wide, global turn, memory only) | #1213 |
| commander damage, mulligans | no | |
| per-game observation snapshot | **0 rows** (sink never wired) | #1213 |
| seed `turn_counters` | present but all zero in 29,000 lines | #1213 |
| deck version played | no (results keyed `owner/id`) | #1203 |

So **"win rate conditional on a Game Changer / fast-mana piece being cast by turn N" cannot be computed from anything saved.** The missing fields are: (1) caster seat for each cast, (2) the seat's *own* turn number at cast, (3) the seat's own-turn count at elimination (to know who was still alive at turn N), (4) deck version. Item (5) is end_reason on gauntlet games, which is needed to treat adjudicated games separately.

### 2.2 What we *can* measure today: deck-level association

With deck lists joined from `data/decks/<deck_key>.txt` (prod, copied read-only), Freya's 53-card `gameChangersList` (`cmd/hexdek-freya/archetype.go:460`) and a **provisional** fast-mana list (Mana Crypt, Mana Vault, Grim Monolith, Chrome Mox, Mox Diamond/Opal/Amber, Jeweled Lotus, Lotus Petal, Lion's Eye Diamond, Ancient Tomb, Simian/Elvish Spirit Guide, Dark/Cabal Ritual, Rite of Flame, Sol Ring, Dockside Extortionist; to be replaced by the tag lane's list), grinder games only (191,099 seat-games, 1,401 decks, every deck ≥30 games, baseline 0.249):

**Deck-level, within bracket** (bracket = the `_bN_` tag in pool deck keys; b0 = untagged user/precon decks):

| bracket | decks | median GC | Spearman(GC count, WR) | median FM | Spearman(FM count, WR) | median deck WR |
|---|---:|---:|---:|---:|---:|---:|
| b0 | 123 | 0 | −0.26 (perm p≈0.004) | 1 | −0.21 | 0.214 |
| b2 | 456 | 0 | n/a (all 0) | 1 | +0.00 | 0.257 |
| b3 | 487 | 2 | −0.09 (p≈0.06) | 1 | −0.08 | 0.243 |
| b4 | 283 | 5 | −0.36 (p<0.002) | 2 | −0.42 | 0.162 |
| b5 | 47 | 16 | −0.31 (p≈0.03) | 10 | −0.24 | 0.070 |

**Per card** (median per-deck WR of carriers vs. median of same-bracket decks without the card, bracket-weighted; selected rows):

| card | tag | decks | median carrier WR | same-bracket control | difference |
|---|---|---:|---:|---:|---:|
| Teferi's Protection | GC | 83 | 0.297 | 0.149 | +0.147 |
| Farewell | GC | 46 | 0.279 | 0.185 | +0.094 |
| Smothering Tithe | GC | 123 | 0.211 | 0.151 | +0.059 |
| Cyclonic Rift | GC | 162 | 0.165 | 0.159 | +0.007 |
| Demonic Tutor | GC | 178 | 0.172 | 0.164 | +0.008 |
| Rhystic Study | GC | 181 | 0.141 | 0.171 | −0.030 |
| Sol Ring | FM | 1,218 | 0.218 | 0.255 | −0.037 |
| Mana Vault | GC/FM | 137 | 0.098 | 0.191 | −0.093 |
| Chrome Mox | GC/FM | 132 | 0.089 | 0.194 | −0.105 |
| Mox Diamond | GC/FM | 95 | 0.072 | 0.188 | −0.116 |
| Lion's Eye Diamond | GC/FM | 53 | 0.061 | 0.172 | −0.111 |
| Ad Nauseam | GC | 35 | 0.060 | 0.169 | −0.109 |
| Thassa's Oracle | GC | 54 | 0.061 | 0.173 | −0.112 |

(Full 61-row table reproducible with the appendix script. Mana Crypt and Jeweled Lotus appear in 3 and 0 qualifying decks, too few to read.)

Pods are not bracket-matched: the bracket spread (max − min) is 3 or more in 67% of games. b5 seats win 10.4% in pods where every opponent is b3 or below (n=6,406, all games incl. gauntlet). Grinder seats are balanced (0.245/0.244/0.255/0.251). In gauntlet games, seat 0 (the deck under test, 22 decks) wins 0.133.

**Reading.** Every comparison here is between decks, so deck strength, archetype and AI competence are all mixed together. But the pattern is consistent and large: in this engine, fast mana and combo Game Changers go with *losing*, and fair, resilient value cards go with winning. That is the opposite of real Commander. The likely cause is the AI failing to convert fast starts and combo pieces (#1209). Two consequences for design:

1. Sim-derived card impact measures **"how well HexDek's AI uses this card in this deck"**. It does not measure real-world card power. It is valuable (it is exactly the signal that found #1209), but it must not move Freya's bracket or power percentile.
2. A within-deck design (cast on time vs not, same deck) is needed to separate the card from the deck. The between-deck tables above can't do that.

### 2.3 Why the existing per-card numbers mislead

`card_stats` pooled inclusion WR for Chrome Mox is 0.120, and the deck-page widget shows that as Chrome Mox's "delta vs baseline" on *your* deck (#1215). The per-deck median (0.089) and the bracket control (0.194) show the number is about the 132 decks that run Chrome Mox, not about Chrome Mox. Grinder volume per deck is small too: in the last 30 days, 1,421 decks got a median of 13 seat-games each (p10 8, p90 17). A per-deck, per-card number from grinder traffic alone is noise. Gauntlets (500 games per run) are the per-deck data source.

### 2.4 Cheapest instrumentation (slice 1)

Consistent with `docs/seat-tracker-plan-r185.md` (game-scope counters on `Seat`):

- `Seat.OwnTurns int`: incremented when that seat's turn begins (extra turns count; the per-seat "round" scope of the seat-tracker plan).
- `Seat.FirstCast map[string]int`: card name → `OwnTurns` at first resolution of a spell **this seat cast**, written next to the existing `gs.CardFirstPlayed` write (`internal/gameengine/stack.go:2622-2632`, `item.Controller`). Spells only, first resolution only (same semantics as today). Lands are optional (`play_land` hat event). Ancient Tomb is a land and a GC, so include lands via the existing land-play path.
- `Seat.TurnOrderPos int`: 0–3, the seat's position relative to the random starting seat (`gs.Active` at turn 1), so seat-order effects can be stratified.
- `Seat.OwnTurnsAtLoss int`: stamped in `HandleSeatElimination` (next to `LostOrder`, `internal/gameengine/multiplayer.go:566-582`).
- Game end (grinder **and** gauntlet): fold into a bounded aggregate, `card_impact(deck_key, deck_hash, card)` with landmark counters for N ∈ {2, 3, 4, 6}: `alive_N`, `alive_N_won`, `cast_by_N`, `cast_by_N_won`; plus `games`, `wins`, `adjudicated` (turn-cap/draw). Deck rows are upserted for every card in the list, so "in deck, not cast" is the remainder. The flush goes through the existing `persistWorker` batch, the same path as `card_performance`.

**Cost estimate.** CPU: one map insert per distinct spell per seat, replacing (or duplicating) the game-wide `CardFirstPlayed` insert already on this path. The order is tens of inserts per seat per game, under a microsecond each, against games that take on the order of a minute or more each on prod (about 1,400 games per day in the last 24 h). Memory: four small maps per live game. DB: about 100 upserts per seat per game. That's the same order as the `card_stats` deck-list upsert `persistGame` already does (about 400 per game). Rows are bounded by decks × cards: about 1,400 × 100 ≈ 140k, or ×versions with `deck_hash`. Not raw per-game rows, so no growth with game count. Benchmark gate: the per-game allocation delta must stay under 1% (measure it, don't reason about it).

Raw per-game first-cast lists (about 1–2 KB per seat) are **only** worth keeping for gauntlet games. Those are user decks at about 500 games per run, where a user may want "show me the games where I had Mana Vault on turn 1".

## 3. Design options for the hook-up

Freya refresh policy assumed: re-analyze when never analyzed, when edited after the last analysis, or when the analysis is older than 1 week. (Today only the first two plus a Freya version bump trigger it, section 1.1. The 1-week rule would be new, and a cache hit makes it a no-op unless the game-derived section is outside the cache.)

### (a) Freya reads an aggregated per-card impact table (`card_impact.json`)

- **Input:** the `card_impact` aggregate (slice 1), exported weekly (or on Freya run) to `data/analytics/card_impact.json`: per card, pooled over decks with a Mantel–Haenszel risk difference **stratified by deck**: `{card, tags[], decks, games, cast_by_3: {n, wr}, alive_not_cast_3: {n, wr}, rd_3, ci95_3, sign_test_decks_pos/neg, leave_top_deck_out_rd_3, adjudicated_share}`, plus the same per **tag** (all fast mana pooled, all GCs pooled). `tags[]` comes from `data/bracket_lists.json` (tag lane). The engine writes card *names*; tags join at export time, so a list update re-tags history with no re-collection.
- **Output in Freya:** a new "In HexDek sims" report section: for this deck's tagged cards, the pool-wide within-deck effect with n and CI, and the deck's own row when it has gauntlet volume. **Not** an input to bracket, archetype, power percentile or hat weights.
- **Storage/cadence:** one JSON file (≈ 1–3 MB), regenerated weekly, read on Freya run; the section is computed outside the content-addressed cache (or the file's hash becomes part of the key).
- **Risks:** (1) inverted signal (#1209): showing "fast mana −10pp" to users would be wrong advice. Mitigation: label it as sim behaviour, and gate the section off per tag until the AI-competence check (section 5) passes. (2) Survivorship in "cast by N": a seat that died on its turn 2 can't cast on turn 3, so the denominator must be `alive_N` (landmark), never "all games". (3) Tutors make "cast early" partly a decision, not luck. Report tutor-heavy decks separately or stratify by tutor count.

### (b) Per-deck match history joined by deck id + version

- **Input:** gauntlet games for this deck version (`gauntlet_run_game` → `showmatch_game(_seat)`), plus slice-1 rows keyed by `deck_hash`. This depends on #1203 (results keyed by version) and #1210 (gauntlet end_reason).
- **Output:** the deck's own record by version: WR, placement distribution, kill methods, adjudicated share, and "your tagged cards: cast-by-3 vs not" for this deck only.
- **Cadence:** after each gauntlet run. A Freya re-run is triggered by the gauntlet finishing, not by time.
- **Risks:** n. 500 games, and a 1-of is seen by own turn 3 in roughly 10–15% of games, so about 50–75 "treated" games. The 95% CI half-width is about ±10–12pp. Per-card rows are noise; per-tag rows (a deck with 5 fast-mana pieces has one by turn 3 in about 40% of games) give about ±8pp. Show tag rows, hide card rows below n=200 treated.

### (c) "Threat assessment weighting" as trackable seat state

**Today.** The hat's threat picture is board-observable plus a light profile:
`OpponentProfile` (`internal/hat/opponent_profile.go:26`) counts spells, creatures, tutors (with recency), removal, counters and combo-piece hits (`h.comboPieceSet`, from Freya). `computeThreatLevel` (`:539`) blends creature count and power, hand size and an archetype bump (combo plus a recent tutor dominates). `assessAllThreats` (`internal/hat/yggdrasil.go:1088`) adds eval score, mana sources (`CountManaRocksAndLands`, which already captures fast-mana *advantage* once it's on the board), damage history, momentum, interaction probability, entropy/held-mana sandbagging and kingmaker. The evaluator's ThreatExposure dimension (`evaluator.go:2285` `scoreThreat`) reads opponents' offensive power, hard-to-answer permanents, dangerous text predicates and Freya hosers.

**Proposal shape.** Add `Seat.ImpactTally` (game scope, per the seat-tracker plan): `{gc_cast, fast_mana_cast, commander_casts, mana_lead}`, incremented on cast via a tag lookup. The hat reads it in `computeThreatLevel` / `assessAllThreats` as an additive term weighted by a learned per-tag weight from (a).

**Would it be better or just different?** Probably just different, and today possibly worse:
- Most of what a GC or fast-mana cast *does* is already on the board, and the hat already sees it (mana sources, eval score, permanents). The tag adds information only as a *prior about the deck* ("this player is running high-power cards") and about hidden follow-ups. The archetype classifier and `comboPieceSet` already approximate that prior.
- The data says these decks are already losing in our sim (#1209). Raising their threat makes three AIs focus the weakest seat, which pushes sim results further from real tables.
- A weight learned from sim outcomes inherits the inversion: fast mana would get a *negative* threat weight.

**How to verify if we try it.** A seat-level A/B in the grinder: same decks, same seeds, the change enabled for **one** rotating seat. The gain is zero-sum across 4 seats, so all-seats-on can't show improvement. Metrics: treated-seat WR vs control (paired by seed), plus fairness (b4/b5 WR must not drop further). Sample size: detecting +2pp at a 25% base with 80% power needs about 7,400 paired games per arm. At a minute or more per game that is a dev-box job (the CLI tournament runner with fixed `--seed`), not prod: prod is single-threaded per game and accuracy-first. Reuse the auto-reject guard pattern from `--apply-feedback` (baseline vs observed WR, `cmd/hexdek-tournament/main.go:125-160`).

### Comparison

| | needs | answers Titanic's question | risk | effort |
|---|---|---|---|---|
| today | — | no | misleading numbers on deck page and card page (#1211 #1214 #1215) | — |
| slice 1 (instrument + aggregate) | nothing | makes it answerable | low (bounded table) | S–M |
| (a) Freya reads card_impact | slice 1, tag lane | yes, pool-wide, per card/tag | inverted signal until #1209 moves; must stay out of bracket | M |
| (b) per-deck history | slice 1, #1203, #1210 | yes for one deck, per tag | small n per card | M |
| (c) hat threat tally | slice 1 + (a) weights | indirectly | likely "different not better"; amplifies #1209 | M + long A/B |

**Should it work better than today?** (a) and (b): yes. Today's per-card numbers are survivorship- or deck-confounded, and Freya sees none of them. A within-deck landmark comparison is a real improvement *as information*. (c): not on current evidence.

## 4. Confounds and the statistical rules we'd apply

| confound | how it bites | rule |
|---|---|---|
| deck strength / archetype | cross-deck comparisons measure the decks (section 2.2, #1215) | compare a deck **to itself** (cast-on-time vs not); pool with Mantel–Haenszel stratified by deck; report the *number of decks* and a sign test across decks (rank statistic), not only the pooled delta |
| survivorship / game length | late casts imply the seat survived; losers' boards vanish (#1211) | landmark analysis: denominator is "alive at own turn N"; never use end-of-game zones |
| choice vs luck | tutors and AI choices make "cast early" partly deliberate | stratify by tutor count; treat the AI's choice as part of what's measured ("AI with this card on time") |
| seat / turn order | global turn numbers depend on seating; gauntlet seat 0 is always the test deck | use **own-turn** numbers; turn order isn't persisted, so slice 1 also records each seat's position in turn order (`TurnOrderPos`) |
| turn-cap / draw adjudication | 9.0% of grinder games are crowned by a turn-cap or draw adjudicator, and gauntlet's share is unknown (#1210) | report `adjudicated_share`; primary estimate on `last_seat_standing` games, adjudicated as sensitivity |
| pool vs user decks | user decks (b0, gauntlets) are a different population from the moxfield pool | report separately; never pool into one headline |
| deck versions | lists change; results keyed `owner/id` (#1203) | key by `deck_hash`; drop rows whose hash no longer matches when a deck is analyzed |
| small samples | about 13 grinder games per deck per month | minimum n: tag rows at ≥200 treated games; card rows at ≥200 treated across ≥10 decks; show CI always; write "none in n=48", not "none" |
| heavy tails | one deck can dominate a card's games (gauntlet decks were up to 36% of a card's seat-games before filtering) | median-of-decks and leave-top-deck-out sensitivity; **never** headline a share of a heavy-tailed total |
| AI competence (#1209) | the sim's answer is about the AI, not the card | label as sim behaviour; keep it out of bracket and power; re-check after hat fixes |

## 5. Recommendation

**Simplest valuable first step (slice 1, #1216):** per-seat first-cast instrumentation plus the bounded `card_impact` aggregate (section 2.4), with **no Freya or hat change**. It is tag-agnostic (card names; tags join later from `data/bracket_lists.json`). It also fixes #1214 at the root, gives #1213 its missing field, and costs about the same as the `card_stats` write we already do.

Tests for slice 1:
1. Attribution: two seats cast the same card on different own turns → each seat's `FirstCast` holds its own own-turn number. A copy or storm copy doesn't overwrite. An opponent's cast never appears in another seat's map.
2. Own-turn counter: with a random starting seat, seat k's first turn is `OwnTurns==1`. Extra turns increment it. `OwnTurnsAtLoss` is stamped once.
3. Landmark math: a seat eliminated on own turn 2 counts in `alive_2` but not in `alive_3`. A card cast on own turn 4 counts in `cast_by_4`/`cast_by_6` only.
4. Adjudication flag: a turn-cap-crowned game increments `adjudicated` (grinder and gauntlet, after #1210).
5. Persistence round trip through `persistWorker` (upsert sums are additive across batches).
6. Determinism: same seed and decks → identical counters across two runs.
7. Cost: a benchmark asserting the per-game allocation delta stays under 1% against the baseline grinder game.

**Then, in order:** fix #1212 before #1200 closes the Huginn loop. Fix #1210. Send #1209 to the hat lane (b5 mirror benchmark; "combo assembled but not executed" counter). After about 4 weeks of slice-1 data, build the weekly `card_impact.json` export and Freya's "In HexDek sims" section (option a). Gate the fast-mana and combo-GC tags off until #1209 shows b4/b5 decks no longer underperform. Option (b) follows #1203. Option (c) waits until slice-1 data shows a positive within-deck effect for a tag, and then runs only as a one-seat A/B.

## Appendix: reproduction

Prod data was copied read-only: `hexdek.db` and `-wal` (snapshot 2026-12-23 22:49 UTC) and `data/decks` (tar stream). Script (python3, stdlib only; run with `-I`):

```python
# usage: python3 -I gcimpact.py <dir with hexdek.db + decks/> <gc_list.txt (one lowercased name per line, first line = count)>
import sqlite3, os, re, sys, statistics, collections
P, GC = sys.argv[1], sys.argv[2]
gc = set(l.strip() for l in open(GC).read().splitlines()[1:] if l.strip())
FAST = {"mana crypt","mana vault","grim monolith","chrome mox","mox diamond","mox opal","mox amber","jeweled lotus",
        "lotus petal","lion's eye diamond","ancient tomb","simian spirit guide","elvish spirit guide","dark ritual",
        "cabal ritual","rite of flame","sol ring","dockside extortionist"}   # provisional; replace with tag-lane list
c = sqlite3.connect(os.path.join(P, "hexdek.db"))
rows = c.execute("""select s.seat, s.deck_key, g.winner from showmatch_game_seat s join showmatch_game g using(game_id)
                    where g.end_reason != 'unknown'""").fetchall()          # grinder games only (#1210)
def parse(path):
    out = set()
    for line in open(path, errors="ignore"):
        line = line.strip(); m = re.match(r"^COMMANDER:\s*(.+)$", line, re.I) or re.match(r"^\d+x?\s+(.+)$", line)
        if m:
            n = re.sub(r"\s*\([A-Z0-9]+\)\s*\S*$", "", m.group(1)).strip().lower(); out.add(n.split(" // ")[0])
    return out
st = collections.defaultdict(lambda: [0, 0]); decks = {}
for seat, dk, w in rows:
    p = os.path.join(P, "decks", dk + ".txt")
    if dk not in decks: decks[dk] = parse(p) if os.path.exists(p) else None
    if decks[dk] is None: continue
    st[dk][0] += 1; st[dk][1] += (w == seat)
good = {d: v[1] / v[0] for d, v in st.items() if v[0] >= 30}
br = {d: int(m.group(1)) if (m := re.search(r"_b(\d)_", d)) else 0 for d in good}
for name in sorted(gc | FAST):
    car = [d for d in good if name in decks[d]]
    if len(car) < 3: continue
    ctrl = []
    for b, k in collections.Counter(br[d] for d in car).items():
        pool = [good[d] for d in good if br[d] == b and name not in decks[d]]
        if pool: ctrl += [statistics.median(pool)] * k
    print(f"{name:28s} decks={len(car):4d} carrierMed={statistics.median(good[d] for d in car):.3f} ctrlMed={statistics.median(ctrl):.3f}")
```

Co-trigger cross-player classification (#1212): for each `raw_observations.json` entry, look up both cards in the 4 deck lists named by `deck_names`; "same deck possible" if some list holds both, "cross-player" if each card is only in lists that lack the other.
