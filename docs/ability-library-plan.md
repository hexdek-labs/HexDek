# Ability library: project plan (draft for review)

Status: **draft for maintainer critique** (requested by Titanic Mistake in #dev-work). Nothing here is built yet. Edit or strike any task.

## Goal

A catalogue of reusable ability parts ("the ability library"). Every card ability is a composition of parts from the library. Each part has exactly one resolver, one owner location, and one table-driven test over many real cards. Fixing a part fixes every card that uses it. Cards that bridge several clusters are composed from parts, not hand-coded.

## Why

- 18.3% of cards (5,917 of 32,417, prod export of 2026-10-16) have at least one ability the parser left as `parsed_effect_residual` (4,441 cards) or `untyped_effect` (1,668 cards). Those resolve and do nothing.
- Blind tape reviews r10 to r17 keep finding the same defect shapes under different cards (dropped second clause, wrong player, phantom trigger, granted keyword lost).
- 1,803 files in `internal/gameengine/per_card/` are hand-written behavior. Many handlers fire on every event and check their own condition (#1465).
- There is no list of which part handles which cluster. About 200 `case "..."` arms in `resolve_helpers.go` and `resolve.go` carry most effect resolution, spread over several switch sites.

## Prior art to build on (do not redo)

- `scripts/semantic_clusters.py` and `scripts/cluster_priority.py` (clusters ranked by EDH play weight via `edhrec_rank`).
- `scripts/ast_corpus_health.py`, `scripts/coverage_honest.py`, `scripts/audit_unknown_effects.py`.
- `docs/audit-percard-registry-r60.md`, `docs/ast-corpus-health-r60.md`.
- The live gap list on prod (`muninn/parser_gaps.json`).
- Lane census of 2026-12-27: cluster signature = (ability kind, trigger event or cost shape, effect kinds), 5,864 clusters.

## Phases and tasks

### Atoms: the single-game-action layer (draft list, from maintainer review)

An **atom** is one game action with parameters. A card's ability is a trigger or cost or timing wrapper around a sequence of atoms. Example: Opt = cast cost {U} + atom `scry(1)` + atom `draw(1)`.

Draft atom list (to be cross-checked against the existing effect kinds in T0.1; add or strike freely):
- Life: gain life, lose life, set life, pay life.
- Cards: draw, discard, mill, scry, surveil, look at top N, reveal, shuffle, search (tutor) with a destination.
- Zone moves, parameterized by source and destination zone: exile from {battlefield, hand, library, graveyard, stack}, return to the battlefield from {exile, hand, graveyard, library}, put into hand / library (top, bottom, Nth) / graveyard, sacrifice, destroy, bounce.
- Permanents: tap, untap, phase out, phase in, transform, attach, goad, gain control, copy, create token, put or remove counters, regenerate, fight, deal damage.
- Spells and stack: counter a spell or ability, copy a spell, cast from a zone, change targets.
- Mana and turn structure: add mana, extra turn, extra combat, skip a step, become the monarch, take the initiative, the Ring tempts you, venture, vote.
- Game result: win the game, lose the game.

Each atom gets: one resolver, a parameter schema (who, what, from-zone, to-zone, amount, duration), the CR section it implements, and a table-driven test.

### Continuous-effect parts (statics: anthems, lords, control change), added after maintainer review

Atoms are single actions. Statics are different: they are continuous effects that apply in a CR layer for a duration. They are parts too, each with a layer, a subject filter and a duration:
- Gain control (layer 2; until end of turn, while a source stays, or permanent). Atom `gain_control` starts it; the continuous effect is the part that keeps it applied and ends it.
- Anthems and P/T changes (layer 7): "creatures you control get +N/+N", set base P/T, counters-based.
- Lords and keyword grants (layer 6): "<qualified> creatures you control have <keyword>", including granted quoted abilities.
- Type, subtype, colour and ability-removal effects (layers 4, 5, 6): changeling, "is a Swamp in addition", "loses all abilities".
- Cost modifiers, restrictions ("can't attack", "can't be blocked"), and replacement/prevention effects (own part family, CR 614/615).
Each gets one implementation, a parameter schema (subject filter, layer, duration, source-dependence) and a table-driven test, plus the dependency-order behavior (CR 613.8) tested once centrally.

### Duration and delayed-trigger parts (added after maintainer review)

Duration is a first-class parameter on every continuous effect and on every delayed trigger, not a per-card detail:
- **Durations:** until end of turn, until your next turn (or next upkeep/end step), until a source leaves the battlefield, while a condition holds, for as long as something remains true (for example "as long as it remains exiled"), this combat, and permanent.
- **Reflexive triggers ("when you do"):** an effect that fires only if the preceding action actually happened (cast, draw, discard, sacrifice, pay). One implementation, parameterized by the preceding action.
- **Event-scoped delayed triggers:** "the next time you [cast / draw / discard / ...] this turn", "when an opponent next draws / discards / casts", "at the beginning of the next end step". One implementation, parameterized by the watched event, whose action counts, how many times, and when it expires.
- **Colour adding, power/toughness changes and counters** are already continuous-effect parts and atoms above; the duration parameter applies to all of them.
Each gets a table-driven test that checks the expiry (cleanup step, leaving the battlefield, turn change) and that a delayed trigger fires once, for the right player, and then goes away.

### Permission parts and traceable seat-level state (added after maintainer review)

- **Duration includes "until a permanent leaves play"** (and "for as long as it remains exiled"): the duration is tied to a specific object, and ends when that object leaves the battlefield or changes zones.
- **Play/cast permission parts** are their own family with their own handlers: "you may cast / play this from [graveyard, exile, library top, opponent's hand] [as long as / this turn / until X]" (Gravecrawler is the example: cast from graveyard while you control a Zombie). Parameters: source zone, which cards, who, any cost change or restriction, expiry. The engine already has a `zone_cast_grants` record and a `ZoneCastGrantExpiry` invariant; the part formalizes it and the tests cover grant, use, and expiry.
- **Seat-level toggles must be traceable:** a duration that turns something on or off for a seat ("can't cast spells", "extra land drop", "skip your next untap", monarch, day/night, "can't gain life") is recorded as a seat-level flag with a source object, a start event and an expiry, and shows up in the game log and in tapes. That makes each one auditable, and the invariant checker can verify that every flag has a live source or a pending expiry and nothing is left on after its source is gone.

### Phase 0: agree the vocabulary (1 PR, docs only)
- T0.1 Define "part": a trigger event, a cost, an effect kind, a target filter shape, a duration, a replacement, a static modification. List the existing kinds (the `Modification` kinds, effect node types, trigger events) as the first draft of the library index.
- T0.2 Decide where the index lives (proposal: `docs/ability-library.md`, generated from code by a tool, never hand-edited).

### Phase 1: the census tool, committed (1 to 2 PRs)
- T1.1 Turn the 2026-12-27 census script into a committed tool (Go, decided, so it runs in CI against the same loader the engine uses, including load-time fix-ups). Output: cluster table with card count, unresolved count, play weight.
- T1.2 Join with `edhrec_rank` (existing `cluster_priority.py`) and with tape-review flags (a small CSV of flagged card names per round, kept out of the main tree if it is noise).
- T1.3 Publish the table as the library index (T0.2). It is regenerated, never edited by hand.

### Phase 1.5: known-good baseline first, then work backwards (added after maintainer review)
- T1.5.1 Mark which parts are known to work: a part is "known good" when it has a table-driven 4-seat test over several real cards and no tape flag in the last N rounds. Record it in the generated index.
- T1.5.2 Parameterize, don't clone: a known-good part is generalized over source zone, target, target type, controller and duration, so a card in a different context reuses it instead of getting a new handler.
- T1.5.3 Work backwards from the known-good set: take the unresolved ~18% and the truly unique abilities, and map each onto a known-good part plus parameters. Whatever cannot be mapped is the real list of unique abilities, kept as explicit per-card handlers.

### Phase 2: part ownership and tests (several small PRs, one per part family)
- T2.1 For each of the top clusters, name the single resolver, move stray duplicates behind it, and add a table-driven test: many real prod AST rows through a 4-seat game, asserting effect, controller and target.
- T2.2 Order (proposal, to be re-ranked by T1.2): unresolved residual statics and spells (about 1,900 cards), enter triggers with residual effects (410), mana abilities with a residual clause (276), activated abilities with an extra cost (239), phase and attack triggers with a residual effect, then combat-damage and death triggers.
- T2.3 Phrase mining: for each unresolved cluster, rank the most common residual phrases, so each parser rule fixes many cards.

### Phase 3: compose bridge cards from parts
- T3.1 Replace hand-written per_card handlers that duplicate a library part with a composition of parts. Start with handlers that the judge or tapes flagged, and with the 1,039 hand-coded `custom` statics.
- T3.2 A card whose behavior spans several clusters (for example "that player draws, then discards, unless they pay") is expressed as a sequence of parts. Add the sequencing and "unless" / "when you do" glue once, in the library, with tests.

### Phase 4: gates
- T4.1 CI check: a card that resolves through a part not in the library index fails the gate, or is on an explicit allow-list that shrinks over time.
- T4.2 A coverage number per cluster in the generated index: resolved / total cards, and tape flags per round.

## Metrics

- Cards with an unresolved ability (now 18.3%), per round.
- Clean-game streak from the blind tape reviews (the headline metric).
- Per-cluster flag counts across rounds. A cluster should drop to zero flags once its part is owned and tested.

## Out of scope

Format changes, i18n, the Cavern of Souls decision (#1176), new set data, bracket tags.

## Open questions for review

1. Is the index generated from code (proposal) or kept by hand?
2. ~~Should the census tool live in Go or stay Python?~~ **Decided (Titanic Mistake): everything in the ability library is Go.** The census tool, the index generator and the part registry are Go, using the same loader the engine uses. The existing Python scripts (`semantic_clusters.py`, `cluster_priority.py`) are references to port, not dependencies.
3. Ranking: raw card count, EDH play weight, tape flag count, or a mix?
4. Should Phase 3 (replacing hand-coded handlers) wait until Phases 1 and 2 have measured results?
5. Who owns each part family: one maintainer per family, or the lane rotation?
