# Seat-tracker plan (r185): turn / round / game / triggered scopes, plus combat, per-permanent, granted-ability and exile-permission lifetimes

Status: PLAN + PROBE. No engine code changed. Probed on `origin/main` `9eb3bedc` (2026-12-23).
Tracking issue: see the PR description. Defects filed from this probe: #1184 #1185 #1186 #1187 #1188 #1189 #1190 #1191 #1192 #1193 (related, filed earlier: #1179).

## TLDR for a non-dev

A lot of Magic cards ask about something that happened earlier: "if you gained life this turn", "your second spell each turn", "if a creature died this turn", "if this creature attacked this turn", "for as long as it remains exiled". To answer, the game needs a running count for each player that goes back to zero at the right moment, for **every** player and not just the one whose turn it is.

What we found:

- **Waiting players keep their counts from their own last turn** (#1184, plus #1179 for life gained). Cast an instant on an opponent's turn and the sim counts the spells, draws, deaths and mana you spent on your own turn as if they happened now. For example, Mahadi makes Treasures for creatures that died on another turn, and Expend never triggers on opponents' turns.
- **Some counts never reset at all.** "Cards drawn this turn" (#1185: The Council of Four and Trouble in Pairs pay out once per game) and morbid's "a creature died this turn" (#1186: always on after the first death).
- **Several limits are not enforced.** Boast is free and unlimited (#1187). "Activate only once each turn" and similar restrictions are ignored (#1188, 118+ abilities). Rule of Law and its cousins are ignored (#1189).
- **Lifetimes are wrong in two places.** Rev, Tithe Extractor and Gonti lose "cast it for as long as it remains exiled" when they die (#1190). Overrun gives +3/+3 but no trample (#1191).
- **Private per-card counters go wrong.** Emry works once per game and Nadu twice per creature per game (#1192). Betor and Hope Estheim miss life gained before they entered (#1193).

What still works: until-end-of-turn grants survive their source dying, static grants end when the source leaves, mass grants lock their set when they resolve, and combat flags clear correctly at end of combat.

The plan: one set of per-player counters (turn, round, game), all reset at turn start for every player. Per-creature flags only for facts that only that creature asks about. Shared gates for "once each turn", boast and spell caps. Explicit lifetimes for exile permissions. Slice 1 is the all-player turn reset. It is small, cheap (about 150 nanoseconds per turn) and fixes #1179, #1184, #1185 and #1186 at the root.

---

## 0. Method and caveats

- **Corpus:** Scryfall `oracle-cards.json` (prod `.206`, 2026-09-14), flattened to 33,213 playable cards (31,656 Commander-legal; tokens, art series, memorabilia and funny sets dropped). Family regexes: `scripts/seat_tracker_language_probe.py` (committed with this doc). The families over-match on purpose, so read every count as an upper bound on how common the language is, not as a count of engine work. Known noise: `K.blocked_this_turn` includes "can't be blocked this turn" (evasion, not a tally); `T.land_played` includes landfall; `R.each_players_turn` and `X.next_turn` are very broad.
- **Oracle text:** every example card below was re-fetched from `https://hexdek.dev/api/oracle/card/<name>` during this probe. Excerpts are verbatim.
- **AST:** prod `ast_dataset.jsonl`, read in place (counts only).
- **Live impact:** `data/muninn/parser_gaps.json` on prod (602 entries, 4.48M observations). Its snippets are **card names the parser flags**. Every defect filed here is a *silent* behaviour defect on a card the parser considers handled, so **none of them appear in the gap list**. Gap-list rank measures parser coverage, not tracker correctness (§3.4).
- **Probes:** throwaway Go tests on a populated board in a detached worktree, run, then deleted. Each defect below quotes the probe's output.
- **CR:** every rule quoted below was grepped by exact header from `data/rules/MagicCompRules-20260819.txt`. Rules not quoted here are not cited.

---

## (a) Scope model

### a.1 The scopes and their reset points

| Scope | Lives on | Reset point | Who it covers | Examples |
|---|---|---|---|---|
| **Game** | `Seat` (and `GameState`) | never (game end) | every seat | emblems, speed, city's blessing, commander casts (`CommanderCastCounts`), commander damage (`CommanderDamage`), "for the rest of the game", "spells you've cast this game" |
| **Round** | `Seat` | at the start of **that seat's own** turn (snapshot, then clear) | every seat, each at its own boundary | "since your last turn", "during your last turn", "until your next turn", "if you didn't cast a spell last turn" |
| **Turn** | `Seat.Turn` (`TurnCounters`) | **turn start (untap step), for ALL seats** | every seat, active or waiting | "you gained life this turn", "your second spell each turn", "an opponent lost life this turn", "a creature died this turn", Expend |
| **Combat** (sub-scope of turn) | `Permanent` flags plus `GameState` combat state | end of combat step (per combat phase) | permanents in combat, plus a per-turn roll-up on `Seat.Turn` | "this combat", "until end of combat", enlist, "dealt combat damage this turn" (the turn roll-up) |
| **Triggered (armed one-shot)** | a registry of armed listeners on `GameState` | consumed on first match, or expired at its stated end ("this turn") | the arming seat | "the next instant or sorcery spell you cast this turn", "the next time", Savage Summoning, Kaza, Crackling Spellslinger |
| **Per-permanent (object)** | `Permanent` | its own rule: turn stamp, untap consume, or zone change (a new object, CR 400.7) | that object only | boast "this creature attacked this turn", exert, power-up "only once", "activate only once each turn" |

CR anchors (all quoted verbatim):

- CR 500.1: "A turn consists of five phases, in this order: beginning, precombat main, combat, postcombat main, and ending."
- CR 514.2: "Second, the following actions happen simultaneously: all damage marked on permanents (including phased-out permanents) is removed and all “until end of turn” and “this turn” effects end." (This ends *effects*. Tallies that "this turn" *conditions* read are game history and reset at the next turn start.)
- CR 506.4: "A permanent is removed from combat if it leaves the battlefield, if its controller or protector changes, if it phases out, ..."
- CR 400.7: "An object that moves from one zone to another becomes a new object with no memory of, or relation to, its previous existence."
- CR 602.5b: "If an activated ability has a restriction on its use (for example, “Activate only once each turn”), the restriction continues to apply to that object even if its controller changes."
- CR 603.2h: "A triggered ability may have an instruction followed by “Do this only once each turn.” This ability triggers only if its source’s controller has not yet taken the indicated action that turn."
- CR 114.1: "Some effects put emblems into the command zone. An emblem is a marker used to represent an object that has one or more abilities, but usually no other characteristics." CR 114.4: "Abilities of emblems function in the command zone."

### a.2 Seat-level vs per-permanent: the decision rule

> **If another card, an opponent, or a rule reads the fact, it is a seat tally. If only the permanent itself reads it, it is a per-permanent flag with a defined reset.**

Sharpened by what the probe found:

1. **Card text about a player ("you gained", "an opponent lost", "you've cast") is ALWAYS a seat tally**, even when only one card reads it. A per-permanent listener cannot see events from before the permanent existed or before a flicker (CR 400.7). That is exactly the Betor and Hope Estheim defect (#1193).
2. **"Once each turn" / "only once" activation limits are per-object, not per-seat.** CR 602.5b says the restriction stays with the object across a control change, and CR 400.7 makes a re-entered permanent a new object with a fresh limit. Store them as `(object, ability)` stamps, not seat flags.
3. **"This creature attacked / entered / was dealt damage this turn"** is per-permanent (boast, power-up's "entered this turn", `EnteredThisTurn`), with a turn-start reset for **all** permanents, not only the active seat's.
4. **Use turn stamps, not booleans.** A flag stored as `= gs.Turn` (as in `alela_cunning_conqueror.go`, `hope_estheim.go`, `trigger_limit_r141.go`) is reset lazily for every seat, so it cannot leak. A bare `= 1` needs an explicit reset site, and most bare flags we found have none (§d).

### a.3 Where resets happen today (two sites)

1. `UntapAll` (`internal/gameengine/phases.go:860`):
   - `seat.Turn.Reset()` and `DescendedThisTurn`: **active seat only**.
   - For **all** seats: `Flags["miracle_draws_this_turn"]=0`, `Turn.LifeLost=0`, deletes `life_lost_this_turn` / `lost_life_this_turn`, `Turn.CombatDamageBy[:0]`, deletes `creature_dealt_combat_damage_to_player`.
   - `ClearBeholdRegistry` (game-level).
   - Per permanent of the active seat only: `SummoningSick=false`, delete `loyalty_used_this_turn`, consume `exert_skip_next_untap`.
2. `internal/tournament/turn.go:141-259` (the turn driver every game path uses: showmatch, spectate, paritycheck, judge, loki all route through it):
   - `gs.Flags["_trigger_fires_this_turn"]=0` and `draws_this_turn_seat_<i>=0` for all seats.
   - Active seat only: deletes `attacked_this_turn`, `seat.SpellsCastThisTurn=0`.
   - `gs.SpellsCastThisTurn=0` (global).
   - The comment says waiting seats "keep accumulating" on purpose. That is wrong for every per-seat "this turn" reader (#1184).
3. End-of-turn cleanup (`phases.go` around `:416`): clears `Permanent.EnteredThisTurn` and expires until-end-of-turn effects and grants.
4. End of combat (`combat.go:2811-2828`): clears attacking, blocking, declared-attacker, attacked-this-combat, entered-attacking and `enlisted_this_combat` on every permanent of every seat, plus `varina_triggered_this_combat`. **This one is correct, and it is the model for the turn reset.**

Precedent for the fix: miracle (`miracle_draws_this_turn`) and prowl/freerunning (`Turn.CombatDamageBy`) were each moved to an all-seat reset by earlier fixes. Their comments in `UntapAll` describe the exact bug class this plan removes everywhere.

---

## (b) Language clusters

Counts: distinct cards / Commander-legal. Unions by scope (Commander-legal): **turn tallies 878**, type/zone cast buckets 332, combat 533, first-event and once-per gates 391, per-permanent 128, armed one-shots 64, last-turn/round 79, game scope 251.

### b.1 Turn scope: seat tallies ("this turn")

| Family | Cards | Common phrasings (count) | Commander-legal examples |
|---|---|---|---|
| gained life | 80 / 73 | "if you gained life this turn" (33); "amount of life you gained this turn" (22); "if you gained N or more life this turn" (16); "as long as you gained life this turn" (3) | Crested Sunmare, Astarion the Decadent, Syndicate Heavy, Betor, Hope Estheim |
| you lost life | 9 / 9 | "life you lost this turn" (4); "life you've lost this turn" (2) | Rowan, Scion of War; Mortarion, Daemon Primarch; Willowdusk, Essence Seer; Betor |
| opponent lost life | 51 / 49 | "opponent lost life this turn" (31); "opponent lost N or more life this turn" (4); "life your opponents have lost this turn" (4) | Hired Claw, Rakdos Lord of Riots, Bloodchief Ascension, Neheb the Eternal, Teysa Opulent Oligarch |
| drew | 99 / 97 | "draw your second card each turn" (54); "you've drawn N or more cards this turn" (16); "draws their second card each turn" (10); "cards you've drawn this turn" (6) | Loxodon Eavesdropper, Lake-town Toymaker, Kydele, Archmage Ascension, The Council of Four |
| milled / put into graveyard | 21 / 21 | "card would be put into your graveyard from anywhere this turn" (4); "milled this turn" (3) | Yawgmoth's Will, Macabre Reconstruction, Raphael Fiendish Savior |
| cast a spell (any) | 138 / 129 | "spell you cast this turn" (36); "you've cast a noncreature spell this turn" (14); "spells you've cast this turn" (11) | Aetherflux Reservoir, Narset Jeskai Waymaster, Sorcerer Class |
| Nth spell | 78 / 73 (+143 "second X each turn") | "cast your second spell each turn" (50); "cast N or more spells this turn" (10) | Sunstar Lightsmith, Kraum Violent Cacophony, Shiko and Narset Unified, Wanda's Vision |
| storm-like | 64 / 60 | "storm", "for each spell cast before it this turn" | Command the Storm, Crackling Spellslinger, Storm Force of Nature |
| for each cast this turn / this game | 24 / 21; 18 / 17 | "for each ... spell you've cast this turn"; "cast this game" | Sorcerer Class, Thrasta; Empyrial Storm, Jyoti |
| creature/permanent entered | 87 / 81 | "land permanents entered ... this turn" (12); "an artifact entered ... this turn" (8) | Oath of Liliana, Akal Pakal, Grand Ball Guest |
| creature died | 98 / 92 | "creature died this turn" (53); "creature that died this turn" (9); morbid ETB (8) | Mahadi, Gravetiller Wurm, Hollowhenge Scavenger, Feast of the Victorious Dead |
| discarded | 39 / 34 | "discarded it this turn" (15); "discarded a card this turn" (9) | Tinybones Trinket Thief, Sadistic Slash |
| sacrificed | 19 / 18 | "sacrificed this turn" (7) | Korvold, Count Nefaria, Briarbridge Patrol |
| counters placed | 23 / 20 | "put a counter on a creature this turn" | Beast Erudite Aerialist, Sigardian Paladin |
| tokens created | 5 / 5 | "tokens you created this turn" | Vazi Keen Negotiator, Idol of Oblivion |
| left battlefield / exiled | 41 / 39 | "left the battlefield this turn" (21) | Shortcut to Mushrooms, Sarevok |
| crime / descend | 27 / 27; 30 / 29 | "committed a crime this turn"; "descended this turn" | Oko the Ringleader; Akawalli |
| expend | via reminder text | "You expend 4 as you spend your fourth total mana to cast spells during a turn." | Bark-Knuckle Boxer |
| activated an ability | 148 / 143 (mostly "activate only once each turn": see b.5) | | Mindful Biomancer, Ebon Praetor |

Verified example oracle text, and how each fits the framework:

| Card | Oracle (verified) | Engine today | Fits plan? |
|---|---|---|---|
| Crested Sunmare | "At the beginning of each end step, if you gained life this turn, create a 5/5 white Horse creature token." | AST path | Yes: read the controller's `Turn.LifeGained` at **each** end step. Needs the all-seat reset (#1184/#1179) for end steps on opponents' turns. |
| Sanguine Indulgence | "This spell costs {3} less to cast if you've gained 3 or more life this turn." | AST path | Yes: a cost-time read of a seat tally. |
| Bloodchief Ascension | "At the beginning of each end step, if an opponent lost 2 or more life this turn, ..." | per_card, reads `Turn.LifeLost` | Yes: needs an opponent-seat tally. `LifeLost` is already reset for all seats. |
| Rakdos, Lord of Riots | "You can't cast Rakdos unless an opponent lost life this turn. ... cost {1} less ... for each 1 life your opponents have lost this turn." | per_card, reads `Turn.LifeLost` | Yes: sums opponent seats. Correct today because `LifeLost` is all-seat. |
| Astarion, the Decadent | "Feed — Target opponent loses life equal to the amount of life they lost this turn. • Friends — You gain life equal to the amount of life you gained this turn." | AST path | Yes: reads both the opponent's and your own tallies. "Friends" is broken by #1179/#1184 on later turns. |
| Lake-town Toymaker | "At the beginning of combat on your turn, if you've drawn two or more cards this turn, ..." | AST path | Yes: reads `Turn.CardsDrawn`. |
| Loxodon Eavesdropper | "Whenever you draw your second card each turn, ..." | AST path | Yes: event ordinal = `Turn.CardsDrawn` after increment. Broken today by #1185 (it uses the never-reset flag as the ordinal). |
| Kydele, Chosen of Kruphix | "{T}: Add {C} for each card you've drawn this turn." | AST path | Yes. |
| Mahadi, Emporium Master | "At the beginning of your end step, create a Treasure token for each creature that died this turn." | per_card, sums `Turn.CreaturesDied` over all seats | Yes, but it over-counts today: stale seats are included (#1184). |
| Gravetiller Wurm / Hollowhenge Scavenger | "Morbid — ... if a creature died this turn" | `evalCondition` (never-reset gs flag) or the ability-word path (stale all-seat sum) | Yes, once one game-level "creatures died this turn" roll-up exists (#1186). |
| Feast of the Victorious Dead | "At the beginning of your end step, if one or more creatures died this turn, you gain that much life ..." | per_card, reads the controller's `Turn.CreaturesDied` only | **Breaks**: oracle counts *all* creatures that died, not only yours. Needs a game-level roll-up (§e slice 1 adds `gs.TurnDeaths`). Not filed separately; it is part of the #1186 fix scope. |
| Bark-Knuckle Boxer | "Whenever you expend 4, ..." | per_card plus `TrackManaSpentThisTurn` | Yes: CR 700.14 "the amount of mana that player spent this turn to cast spells". Broken on opponents' turns (#1184). |
| Aetherflux Reservoir | "Whenever you cast a spell, you gain 1 life for each spell you've cast this turn." | per_card (private ctx key) | Yes: reads `Turn.SpellsCast`. Correct on your own turn, stale on opponents' turns (#1184). |
| Betor, Ancestor's Voice | "... equal to the amount of life you gained this turn. Return up to one target creature card with mana value less than or equal to the amount of life you lost this turn ..." | per_card, private per-permanent tallies | **Breaks**: misses pre-entry gains (#1193). The fix is a seat-tally read. |
| Hope Estheim | "At the beginning of your end step, each opponent mills X cards, where X is the amount of life you gained this turn." | per_card, private turn-stamped tally | **Breaks**: same as Betor (#1193). |

Edge cases for the turn scope: **opponent-turn events** (instants, flash, end steps on others' turns) are the main failure today. **Simultaneous events**: a board wipe kills N creatures at once, so the tally must go up by N inside a single event (it does, per zone-change call). **Copies**: copies are not cast (CR 702.40a's storm copies, and `IncrementCastCount` is already not called for copies). **Seat elimination**: an eliminated seat's tallies must not feed "each opponent" sums. Today `Lost` seats are skipped by most readers, but not by `mahadi_emporium_master.go`, which sums every seat.

### b.2 Turn scope: type and zone cast buckets

| Family | Cards | Common phrasings (count) | Examples |
|---|---|---|---|
| cast a [type] spell this turn | 106 / 99 | "cast an instant or sorcery spell this turn" (28); "cast a noncreature spell this turn" (16); "cast a creature spell this turn" (11) | Hall of Oracles, Najal the Storm Runner, H.E.R.B.I.E. |
| first/Nth [type] each turn | 30 / 28 | "first creature spell you cast each turn" (5); "first instant or sorcery spell each turn" (4); "first noncreature spell each turn" (4) | Esper Sentinel, Arcane Bombardment, Eluge the Shoreless Sea |
| for each [type] cast | 6 / 4 | "for each instant and sorcery spell you've cast this turn" | Sorcerer Class, Rionya Fire Dancer, Demilich |
| magecraft / prowess / "whenever you cast [type]" | 439 / 401 | (event triggers, not tallies) | Soul-Scar Mage, Kykar |
| from-zone | 74 / 66 | "whenever you cast a spell from anywhere other than your hand" (16); "cast your commander from the command zone" (13); "from exile" (9); "from your graveyard" (7) | Keeper of Secrets, Empyrial Storm, Appa Steadfast Guardian |
| Rule of Law caps | 12 / 12 | "can't cast more than one spell each turn" (9); "... one noncreature spell each turn" | Rule of Law, Eidolon of Rhetoric, Deafening Silence |

| Card | Oracle (verified) | Engine today | Fits plan? |
|---|---|---|---|
| Esper Sentinel | "Whenever an opponent casts their first noncreature spell each turn, draw a card unless that player pays {X} ..." | per_card, scans `opp.Turn.Casts` | Yes: a per-seat, per-type ordinal. Wrong when the opponent casts during a third player's turn (#1184). |
| Shiko and Narset, Unified | "Flurry — Whenever you cast your second spell each turn, ..." | per_card, `Flags["spells_cast_this_turn"] != 2` | Yes. Stale on opponents' turns (#1184). |
| Sunstar Lightsmith | "Whenever you cast your second spell each turn, put a +1/+1 counter on this creature and draw a card." | AST path | Yes. |
| Kraum, Violent Cacophony | "Whenever you cast your second spell each turn, put a +1/+1 counter on Kraum and draw a card." | per_card | Yes. |
| Keeper of Secrets | "Whenever you cast a spell from anywhere other than your hand, ..." | AST path; the event ctx has `cast_zone` | Partly: the event carries the zone (`stack.go:3515`), but `CastRecord` (`state.go:1039`) has **no from-zone field**, so "have you cast a spell from exile this turn" tallies cannot be answered (only the `Turn.CastFromExile` integer exists). |
| Rule of Law / Deafening Silence | "Each player can't cast more than one [noncreature] spell each turn." | parsed to `cast_limit_one_per_turn`, **no reader** | Will fit once a per-seat, per-type cast tally (reset for all seats) gates `CastSpell` (#1189). |

What bucketing exists today: `RecordCast` (`cast_counts.go`) appends `{CardName, Types, ManaValue, XCost, XValue}`. Helpers are `NthCastOfType`, `HasXCast` and `MaxManaValue`. Missing: cast zone, colors, supertypes (legendary/historic), multicolored. Proposal: add `Zone string`, `Colors []string`, `Supertypes []string` to `CastRecord`, and derive every bucket on read. The `Casts` slice is already always on and costs one append per cast.

### b.3 Combat sub-scope

| Family | Cards | Common phrasings (count) | Examples |
|---|---|---|---|
| this combat / until end of combat | 261 / 255 | "end of combat" (153); "this combat" (70); "until end of combat" (38) | Goblin Flotilla, Murk Dwellers |
| combat damage this turn | 155 / 153 | "combat damage that would be dealt this turn" (46, Fog effects); "combat damage this turn" (34); "dealt combat damage to a player this turn" (27) | Merciless Harlequin, Notorious Throng, Ezio |
| attacked this turn (condition) | 107 / 105 | "if ... attacked this turn"; raid | Angel of Destiny, Kaito Shizuki |
| attack with N or more | 46 / 42 | "attack with two or more creatures" | Trouble in Pairs, Tahngarth |
| combat windows | 406 / 385 | "beginning of combat on your turn"; "activate only during combat"; "declare blockers step" | Hot Pursuit, Greasefang |
| additional combats | 278 / 266 | "additional combat phase"; "first combat phase" | Zariel, Karlach, Moraug |

| Card | Oracle (verified) | Engine today | Fits plan? |
|---|---|---|---|
| Notorious Throng | "Prowl {5}{U} ... Create X 1/1 ... where X is the damage dealt to your opponents this turn." | AST path | Prowl: yes (`Turn.CombatDamageBy`, all-seat reset). X needs a seat tally of **damage this seat dealt to opponents** this turn, which does not exist (only `DamageReceived` on the receiver). Gap, not filed. |
| Merciless Harlequin | "Freerunning {1}{B} (... if you dealt combat damage to a player this turn with an Assassin or commander.)" | `Turn.CombatDamageBy` | Yes. This is the existing precedent. |
| Aradesh, the Founder | "Whenever a creature you control attacks, if it enlisted a creature this combat, ..." | `enlisted_this_combat`, cleared at end of combat for all permanents | Yes. A correct combat-scope per-permanent flag. |
| Varina, Lich Queen | "Whenever you attack with one or more Zombies, draw that many cards ..." | per_card, seat flag `varina_triggered_this_combat`, cleared at end of combat | Yes. |
| Rev / Gonti | "Whenever one or more creatures you control deal combat damage to a player, ..." | per_card dedupe key per (defender, **turn**) | **Probably breaks with extra combats**: CR 510.4 gives a second combat damage step only for first strike within one combat, but an *additional combat phase* is a new damage event and should trigger again. The dedupe should be per combat damage step. Not probed, so not filed. |

CR anchors: CR 506.4 (quoted in a.1); CR 702.154a Enlist: "... When you do, this creature gets +X/+0 until end of turn ..."; CR 702.76a Prowl: "... if a player was dealt combat damage this turn by a source that, at the time it dealt that damage, was under your control ..."; CR 702.173a Freerunning (same shape).

Engine coverage: combat-scoped per-permanent flags are cleared correctly for every seat at end of combat, and until-end-of-combat continuous effects expire there. The turn roll-up `Turn.Attacked` resets only for the active seat (#1184). That matters for "if you attacked this turn" read at instant speed on someone else's turn. Latent: `evalCondition` case `first_combat_phase` (`resolve.go:595`) reads `gs.Flags["combat_phases_this_turn"]`, **which nothing writes**, so the condition is always true. No AST node uses it today (0 hits in `ast_dataset.jsonl`). Karlach and Tifa use their own turn-stamped markers. Fix it when combat counting lands; not filed.

### b.4 First-event and once-per-scope gates

| Family | Cards | Common phrasings (count) | Examples |
|---|---|---|---|
| this ability triggers only once each turn | 145 (on non-Activated nodes) | (trigger limiter) | Fang Fearless l'Cie, Kingpin |
| activate only once each turn | 107 + 56 folded into null restrictions | "activate only once each turn" (107); "... during your upkeep and only once each turn" (12); "... as a sorcery and only once each turn" (8) | Mindful Biomancer, Hired Claw, Ebon Praetor |
| the first time each turn | 51 / 47 | "first time each turn" (46); "the first time you would draw a card each turn" (2) | Mindlink Mech, Scion of Halaster |
| miracle | 24 / 24 | "the first card you drew this turn" | Bonfire of the Damned |
| paradigm | 6 / 5 | | Decorum Dissertation |
| only once (per game / per object) | 24 / 10 | "activate only once" | (power-up uses the same mechanism) |

| Card | Oracle (verified) | Engine today | Fits plan? |
|---|---|---|---|
| Bonfire of the Damned | "Miracle {X}{R} (You may cast this card for its miracle cost when you draw it if it's the first card you drew this turn.)" | `Flags["miracle_draws_this_turn"]`, all-seat reset | Yes. The precedent. CR 702.94a: "... if it’s the first card you’ve drawn this turn." |
| Scion of Halaster | "Commander creatures you own have “The first time you would draw a card each turn, instead ...”" | AST path | Yes: a replacement gated on `Turn.CardsDrawn == 0` for that seat, any turn. |
| Mindlink Mech | "Whenever this Vehicle becomes crewed for the first time each turn, ..." | AST path | Per-object first-event stamp. Fits a.2 rule 2. |
| Decorum Dissertation | "Paradigm (... you may cast a copy of it from exile ... at the beginning of each of your first main phases.)" | per_card, `ParadigmExile` | Yes: a game-scope "resolved before" fact plus a round-scope "each of your first main phases". CR 702.192a: "If this is the first time a spell you control with this spell’s name has resolved this game ..." |
| Mindful Biomancer | "{2}{G}: This creature gets +2/+2 until end of turn. Activate only once each turn." | AST `once_per_turn`, **not enforced** | Fits as a per-object stamp (#1188). |
| Hired Claw | "... Activate only if an opponent lost life this turn and only once each turn." | restriction dropped (null) | Needs both a seat tally (opponent lost life) and an object stamp (#1188). |
| Ebon Praetor | "... Activate only during your upkeep and only once each turn." | AST restriction string, **not enforced** | Phase window plus object stamp (#1188). |

Coverage: triggered "once each turn" is enforced by `trigger_limit_r141.go`. It is keyed by (perm, ability), lazily reset by `gs.Turn`, so it covers every seat. That is the right shape, and it should be generalised to activated abilities. Speed's "This ability triggers only once each turn" (CR 702.179d) is `Turn.SpeedAdvancedThisTurn`, which resets at the controller's own untap. Speed only rises during that player's own turn, so this is correct.

### b.5 Per-permanent state class

| Mechanic | Oracle / CR (verified) | Where it lives | Writer / reader | Reset / clear | Zone change / flicker / control change | Verdict |
|---|---|---|---|---|---|---|
| Boast | CR 702.142a "'Boast — [Cost]: [Effect]' means '[Cost]: [Effect]. Activate only if this creature attacked this turn and only once each turn.'" Dragonkin Berserker: "Boast — {4}{R}: Create a 5/5 red Dragon ..." | **nowhere** | none (the cost is parsed into `cost.extra`, so the activation is free) | none | n/a | **Broken (#1187).** |
| Exert | CR 701.43a "To exert a permanent, you choose to have it not untap during your next untap step." 701.43b "If you exert a permanent more than once before your next untap step, each effect causing it not to untap expires during the same untap step." Anep: "You may exert Anep as it attacks." | `perm.Flags["exert_skip_next_untap"]` | consumed in `UntapAll` | consumed at the next untap of the permanent's **current controller** | flicker: new object, flag gone (correct, CR 400.7); control change: the new controller's untap consumes it, but CR 701.43a says "**your** next untap step" (the exerting player's). Edge case, unprobed. | Mostly fits; there is a control-change edge. Multiple exerts collapse to one flag, which matches 701.43b. |
| Endure | CR 701.63a "... that permanent’s controller creates an N/N white Spirit creature token unless they put N +1/+1 counters on that permanent." Krumar Initiate: "{X}{B}, {T}, Pay X life: This creature endures X. Activate only as a sorcery." | no state (one-shot) | n/a | n/a | n/a | Not a tracker. Activation timing "as a sorcery" is enforced. |
| Power-up | CR 702.193a "'Power-up — [Cost]: [Effect]' means '[Cost]: [Effect]. If this permanent entered this turn, this ability’s cost is reduced by this permanent’s mana cost. Activate this ability only once.'" Thanos: "Power-up — {C}{W}{U}{B}{R}{G}: ..." | `perm.Flags["exhaust_used_<idx>"]` (shared with exhaust), `Permanent.EnteredThisTurn` | `activation.go:527/775/985` | used flag permanent for the object; `EnteredThisTurn` cleared at end-of-turn cleanup for all permanents | flicker: new object, so a fresh use (correct per 400.7) | **Fits.** The model per-object "only once" gate. |
| Activate only once each turn | CR 602.5b (a.1) | **nowhere** | none | none | must follow the object across control change (602.5b) | **Broken (#1188).** |
| Planeswalker loyalty | — | `perm.Flags["loyalty_used_this_turn"]` | activation | cleared in `UntapAll` for the active seat's permanents only | a walker that changes control mid-turn after activating keeps the flag until its new controller's untap | Fits in practice: loyalty is sorcery-speed on your own turn. |
| Entered this turn | — | `Permanent.EnteredThisTurn` | ETB | cleanup, all permanents | new object on flicker | Fits. |
| Summoning sickness | — | `Permanent.SummoningSick` | ETB | active seat's untap | control change behaviour not examined here | Out of scope. |
| Private once/twice-per-turn | Emry: "{T}: Choose target artifact card in your graveyard. You may cast that card this turn."; Nadu: "... This ability triggers only twice each turn." | `perm.Flags["emry_activated_this_turn"]`, `target.Flags["nadu_target_triggers_this_turn"]` | per_card | **never** | — | **Broken (#1192).** |

### b.6 Triggered (armed one-shot) scope

| Family | Cards | Phrasings | Examples |
|---|---|---|---|
| the next [type] spell | 45 / 36 | "the next spell" (17); "the next instant or sorcery spell" (9); "the next noncreature spell" (4); "the next creature spell" (3) | Kaza Roil Chaser, Saheeli the Gifted, Crackling Spellslinger, Savage Summoning, Storm Force of Nature |
| the next time | 111 / 111 | mostly prevention shields ("the next time a source of your choice would deal damage") | Circle of Protection cycle |
| this turn, whenever ... | 30 / 28 | delayed "this turn" listeners | Spiritualize, Aphelia |

| Card | Oracle (verified) | Engine today | Fits plan? |
|---|---|---|---|
| Kaza, Roil Chaser | "{T}: The next instant or sorcery spell you cast this turn costs {X} less to cast ..." | AST path, no armed-listener primitive | Needs an armed cost-modifier listener: filter = instant/sorcery, consumed on match, expires at turn end. |
| Saheeli, the Gifted | "+1: The next spell you cast this turn has affinity for artifacts." | AST path | Same shape. |
| Crackling Spellslinger | "... the next instant or sorcery spell you cast this turn has storm." | per_card, `crackling_armed_turn` (turn-stamped) | Works (bespoke). It should migrate to the shared registry. |
| Storm, Force of Nature | "Whenever Storm deals combat damage to a player, the next instant or sorcery spell you cast this turn has storm." | per_card, `storm_grant_pending` | Bespoke. Check the expiry when migrating. |
| Savage Summoning | "The next creature spell you cast this turn can be cast as though it had flash. That spell can't be countered. That creature enters with an additional +1/+1 counter on it." | AST path | Needs the registry plus a three-part payload. |

Coverage: `DelayedTrigger` has a `TriggerAt: "on_event"` + `ConditionFn` + `OneShot` design (`state.go:700-745`). But **`FireEventDelayedTriggers` has no callers and nothing registers an `on_event` trigger.** The armed one-shot scope has a built but dead primitive. Of the 45 "next spell" cards, only 3 have bespoke handlers (Elminster, Storm, Crackling Spellslinger), each with its own private flag.

### b.7 Round and last-turn scope

| Family | Cards | Phrasings | Examples |
|---|---|---|---|
| last turn | 49 / 47 | "last turn" (45); "during your last turn" (2) | Tangle Kelp, Weathered Sentinels, Giant Turtle |
| daybound/nightbound | 70 / 68 | day/night | Tovolar's Huntmaster |
| since your last turn | 3 / 2 | "since your last turn" | Premature Burial, Invasion of Fiora |
| until your next turn | 179 / 165 | effect durations (already handled by `until_your_next_turn` in `ScanExpiredDurations`) | Vivien Champion of the Wilds |
| during each opponent's turn | 34 / 32 | "during an opponent's turn" (20); "during each opponent's turn" (9) | Alela Cunning Conqueror, Citadel Siege |

| Card | Oracle (verified) | Engine today | Fits plan? |
|---|---|---|---|
| Tangle Kelp | "Enchanted creature doesn't untap during its controller's untap step if it attacked during its controller's last turn." | AST path; no "attacked last turn" record | Needs a round-scope snapshot: at a seat's own turn start, copy this seat's `Turn` into `Seat.LastTurn` before resetting. Per-permanent "attacked during last turn" also needed. |
| Premature Burial | "Destroy target nonblack creature that entered since your last turn ended." | AST path | Needs a per-permanent `EnteredTurnStamp` compared with `Seat.LastTurnEndedAt`. |
| Day/night | — | `gs.SpellsCastByActiveLastTurn` snapshot (`tournament/turn.go:206`) | Correct: global count of the previous turn. |

Coverage: the round scope has **no home**. `SpellsCastLastTurn` is the only per-seat last-turn snapshot. Proposal: `Seat.LastTurn TurnCounters`, snapshotted at that seat's own turn start (it is a round fact: "your last turn" is the most recent turn **you** took), plus `Seat.TurnsTaken`.

### b.8 Game scope

| Family | Cards | Examples |
|---|---|---|
| for the rest of the game | 62 / 55 | Radiant Destiny (city's blessing), Detective of the Month |
| emblem | 100 / 88 | Elspeth Sun's Champion: "−7: You get an emblem with “Creatures you control get +2/+2 and have flying.”" |
| speed / start your engines | 47 / 40 | Momentum Breaker: "Start your engines! (... It increases once on each of your turns when an opponent loses life. Max speed is 4.)" |
| power-up | 40 / 40 | Thanos |
| this game | 32 / 28 | Empyrial Storm, Fury Storm |
| monarch / initiative / ring / blessing | 222 / 215 | Queen Marchesa, Call of the Ring |

Coverage: emblems (`emblems.go`), speed (`keywords_speed_counter.go`), monarch, initiative, ring level, city's blessing, `CommanderCastCounts` and `CommanderDamage` all exist as game-scope seat state. They fit the plan unchanged. The only gap is "spells you've cast this game" (no `Seat.Game.SpellsCast`), which is an always-on integer.

---

## (c) Current-engine coverage matrix

### c.1 `TurnCounters` (`internal/gameengine/state.go:1052`)

W = production write sites, R = production reads (approximate grep counts).

| Field | Written | Read | Reset scope | Notes |
|---|---|---|---|---|
| LifeGained | 1 (`GainLife`) | ~21 | **active seat only** | #1179, #1184 |
| LifeLost | 1 (`LoseLife`, combat) | ~45 | **all seats** | correct |
| DamageReceived | 3 | 1 | active only | |
| LifePaid | 4 | 0 | active only | written, never read |
| CardsDrawn | 1 (`drawOne`) | ~5 | active only | #1184. Most draw-ordinal readers use the never-reset flag instead (#1185). |
| SpellsCast | 1 (`IncrementCastCount`) | ~17 | active only (plus `seat.SpellsCastThisTurn` by the driver, active only) | #1184 |
| Casts []CastRecord | 1 (`RecordCast`) | 4 | active only | no zone/colour/supertype |
| CreaturesEntered / ArtifactsEntered / EnchantmentsEntered | 2 / 4 / 2 | 0 / 0 / 0 | active only | written, never read |
| TokensCreated / TreasuresCreated | 4 / 1 | 0 / 2 | active only | |
| Sacrificed | 1 | ~7 | active only | |
| PermanentsLeft | 4 | ~5 | active only | |
| Discarded | 2 | readers via `gs.Flags["discarded_N"]` path | active only | two parallel trackers |
| CommittedCrimes | 1 | 3 | active only | |
| Milled | 2 | 1 | active only | |
| LandsPlayed | **0** | **0** | — | dead field. Land plays are tracked in `gs.Flags` by the driver (`clearPlayedLand`). |
| CreaturesDied | 2 (`zone_change.go:148/355`) | ~10 | active only | cross-seat sums over-count (#1184) |
| ExiledCards / CastFromExile | 4 / 2 | 1 / 1 | active only | |
| Descended (+ `Seat.DescendedThisTurn`) | yes | yes | active only | |
| SpeedAdvancedThisTurn | 1 | 1 | active only | correct (speed only rises on your own turn) |
| Attacked | 1 (`combat.go:754`) | ~9 | active only | stale at instant speed on others' turns (#1184) |
| CombatDamageBy | 1 | ~11 | **all seats** | correct (precedent) |
| ManaSpent | 1 (`TrackManaSpentThisTurn`) | ~6 | active only | Expend broken on opponents' turns (#1184) |

### c.2 `_this_turn` / `_this_combat` Flags keys (production code)

| Key | Lives on | Written | Read | Reset | Verdict |
|---|---|---|---|---|---|
| `life_gained_this_turn` | seat | `state.go:3182` | era3_batch, sorin_of_house_markov, shanna (+ `scaling.go`) | **never** | #1179 |
| `life_lost_this_turn` / `lost_life_this_turn` | seat | `state.go:3311-3312` | bloodchief_ascension, … | all seats (`UntapAll`) | correct |
| `damage_taken_this_turn` | seat | `state.go:3313`, `combat.go:2439`, `resolve.go:1197` | **none** | **never** | dead write, harmless |
| `cards_drawn_this_turn` | seat | `state.go:3344` | trigger ctx `nth_this_turn`, archmage_ascension | **never** | #1185 |
| `spells_cast_this_turn` | seat | `cast_counts.go:53` (mirror of `Turn.SpellsCast`) | shiko_and_narset | never deleted; overwritten on the next cast | #1184 (stale between casts) |
| `miracle_draws_this_turn` | seat | `drawOne` | `drawOne` | all seats | correct (precedent) |
| `creature_died_this_turn` | **gs** | `zone_change.go:159/359` | `evalCondition` morbid | **never** | #1186 |
| `permanents_to_graveyard_this_turn` | gs | 3 sites | **none** | **never** | dead write |
| `attacked_this_turn` | seat | `combat.go:753` | kaito_shizuki | driver, active seat | fine (sorcery-speed reader) |
| `draws_this_turn_seat_<i>` | gs | `resolve.go:3395` | `resolve.go:3373` | driver, all seats | correct |
| `_trigger_fires_this_turn` | gs | stack | stack | driver | correct (engine guard) |
| `exile_instead_of_graveyard_this_turn` | — | anger_of_the_gods | **none** | never | inert (Inert Flags class, #1100) |
| `combat_phases_this_turn` | gs | **none** | `resolve.go:599` | — | reader of a never-written key (latent) |
| `enlisted_this_combat` | perm | `keywords_enlist.go:99` | aradesh | end of combat, all perms | correct |
| `varina_triggered_this_combat` | seat | commanders_batch | commanders_batch | end of combat, all seats | correct |
| `visited_this_turn` | perm | keywords_visit | keywords_visit | own EOT hook | correct |
| `karador_used_this_turn`, `tajic_battalion_pumped_this_turn`, `speed_bumped_this_turn` | perm/seat | per_card | per_card | own hooks | correct |
| `alela_cast_this_turn`, `hope_estheim_turn`, `crackling_armed_turn`, `karlach_*_turn_marker`, `tifa_*_turn_marker`, `mikey_drawn_turn` | perm | per_card | per_card | turn-stamped (lazy) | correct pattern |
| `emry_activated_this_turn` | perm | per_card | per_card | **never** | #1192 |
| `nadu_target_triggers_this_turn` | perm | per_card | per_card | **never** | #1192 |

### c.3 Granted-ability persistence (CR 611)

CR 611.2a: "A continuous effect generated by the resolution of a spell or ability lasts as long as stated by the spell or ability creating it (such as “until end of turn”). If no duration is stated, it lasts until the end of the game."
CR 611.2b: "Some continuous effects generated by the resolution of a spell or ability have durations worded “for as long as . . . .” If the “for as long as” duration never starts, the effect does nothing. ..."
CR 611.2c: "If a continuous effect generated by the resolution of a spell or ability modifies the characteristics or changes the controller of any objects, the set of objects it affects is determined when that continuous effect begins. After that point, the set won’t change. ..."
CR 611.3a: "A continuous effect generated by a static ability isn’t “locked in”; it applies at any given moment to whatever its text indicates." CR 611.3b: "The effect applies at all times that the permanent generating it is on the battlefield or the object generating it is in the appropriate zone."
CR 113.7a: "Once activated or triggered, an ability exists on the stack independently of its source. Destruction or removal of the source after that time won’t affect the ability."

| Probe | Card(s) (oracle verified) | Result | Verdict |
|---|---|---|---|
| (a) resolved grant, source leaves | Torch Courier "Sacrifice this creature: Another target creature gains haste until end of turn."; Vial of Poison "{1}, Sacrifice this artifact: Target creature gains deathtouch until end of turn."; Selfless Savior "... gains indestructible until end of turn." | the keyword is present after the source is gone (layer-aware and raw); removed at cleanup | **PASS** |
| (c) set locked at resolution | Unbreakable Formation "Creatures you control gain indestructible until end of turn."; Heroic Intervention "Permanents you control gain hexproof and indestructible until end of turn." | the creature already there gets it; a creature entering after resolution does not | **PASS** |
| (c') mass pump + keyword | Overrun "Creatures you control get +3/+3 and gain trample until end of turn."; Make a Stand "... get +1/+0 and gain indestructible until end of turn." | P/T applied, **keyword dropped** | **FAIL (#1191)** |
| (d) static grant ends when the source leaves | Levitation "Creatures you control have flying."; Lightning Greaves "Equipped creature has haste and shroud." | a late-entering creature gets flying (611.3a); destroying Levitation removes it | **PASS** |
| (b) "for as long as" grants | see c.4 | — | see c.4 |
| (e) granted quoted ABILITIES vs KEYWORDS | Iron Fist "... gains “{T}: Iron Fist deals damage equal to his power to any other target” until end of turn."; Cruel Deceiver "... gains “Whenever this creature deals damage to a creature, destroy that creature” until end of turn." | `Permanent.GrantedAbilities` is `[]string` (keyword names, `state.go:1920`). There is no storage for a granted **triggered or activated** ability body. Both cards parse to residual tails (`cast_trigger_tail`, `if_intervening_tail`). The Equipment/Aura quoted-trigger class was #1180 (closed). | Keywords: supported. Quoted abilities granted by **resolved** effects: no runtime home (about 10 cards found by regex). A planned primitive, not filed separately. |

### c.4 Exile-permission lifetimes

CR 607.2a: "If an object has an activated or triggered ability printed on it that instructs a player to exile one or more cards and an ability printed on it that refers either to “the exiled cards” or to cards “exiled with [this object],” these abilities are linked. The second ability refers only to cards in the exile zone that were put there as a result of an instruction to exile them in the first ability."

| Lifetime | Cards (Commander-legal) | Verified examples | Engine | Verdict |
|---|---|---|---|---|
| (1) "for as long as it remains exiled": tied to the **card**, survives the source | 72 | Rev, Tithe Extractor "You may cast that card for as long as it remains exiled."; Gonti, Canny Acquisitor "You may play that card for as long as it remains exiled, and mana of any type can be spent ..."; Edward Kenway "You may play that card for as long as it remains exiled."; Brainstealer Dragon "You may play those cards for as long as they remain exiled."; Vivien, Champion of the Wilds "For as long as it remains exiled, you may cast it if it's a creature spell." | `ZoneCastGrants[card]`. `ExpireSourceGrants` (`zone_cast.go:880`) deletes **every** grant whose `SourceTimestamp` matches the leaving permanent, whatever its Duration. Nothing deletes a grant when its card leaves exile. | **FAIL both ways (#1190)**: revoked when Rev/Gonti dies (probed); revived when the card re-enters exile through another effect (probed, CR 400.7). |
| (2) "exiled with ~" linked reads | 158 | Gustha's Scepter "{T}: Return a card you own exiled with this artifact to your hand."; Duplicity "... put all other cards you own exiled with this enchantment into your hand." | `Permanent.LinkedExile` / exile-linkage state (ExileLinkage invariant resolved r63) | Fits CR 607.2a (linkage is per object; a flickered source is a new object with no linkage). Not re-probed here. |
| (3) "until ~ leaves the battlefield": the source leaving ENDS it | 106 | Banisher Priest "... exile target creature an opponent controls until this creature leaves the battlefield."; Detention Chariot "... until this Vehicle leaves the battlefield." | per_card `banisher_priest_family_r60.go` plus the generic return-on-LTB path | Fits (source-bound). Not re-probed here. |

Rev's first ability ("Whenever you attack, target creature gains deathtouch until end of turn.") is not handled by `rev_tithe_extractor.go`. It parses to `Triggered{event: you_attack, effect: grant_ability}` and goes through the generic you-attack AST path. The grant itself works, per probe (a).

---

## (d) What we missed: findings with evidence

Filed (each issue has a plain-language TLDR and probe output):

1. **#1184** Per-turn seat tallies reset only for the active seat. 24 of the 26 `TurnCounters` fields reset for the active seat only. Symptoms: Mahadi over-counts, morbid ability-word path stale, Shiko & Narset and Esper Sentinel miscount, Expend never fires on opponents' turns, `Turn.Attacked` stale.
2. **#1185** `cards_drawn_this_turn` never resets, so "second card each turn" fires once per game. Also The Council of Four's Knight half reads `ctx["casts_this_turn"]`, which the engine never supplies.
3. **#1186** Morbid via `evalCondition` reads a never-reset `gs.Flags` key.
4. **#1187** Boast: free, no attack requirement, unlimited.
5. **#1188** Activated-ability restrictions are not enforced (once each turn, phase windows, "only if <seat fact>").
6. **#1189** Rule of Law family: `cast_limit_one_per_turn` has no reader.
7. **#1190** "For as long as it remains exiled" is revoked when the source leaves, and revives on re-exile.
8. **#1191** Mass "+X/+Y and gain <keyword>" drops the keyword.
9. **#1192** Emry's invented gate and Nadu's cap are never reset.
10. **#1193** Betor and Hope Estheim private tallies miss pre-entry events. Pattern also seen (unprobed) in bre_of_clan_stoutarm, markov_purifier, the_archimandrite, zimone_and_dina, gen_lyse_hext.

Not filed (latent, dead, or unprobed). Listed so nobody re-derives them:

- Dead writes: `damage_taken_this_turn`, `permanents_to_graveyard_this_turn`; `Turn.LifePaid` / `CreaturesEntered` / `ArtifactsEntered` / `EnchantmentsEntered` written but never read; `Turn.LandsPlayed` never written nor read.
- Reader of a never-written key: `first_combat_phase` → `gs.Flags["combat_phases_this_turn"]` (no AST users today).
- Dead primitive: `DelayedTrigger{TriggerAt:"on_event"}` / `FireEventDelayedTriggers` has no callers (§b.6).
- Two reset sites (`UntapAll` plus `tournament/turn.go`). Any new turn driver that skips the tournament driver silently loses half the resets.
- Rev and Gonti dedupe per (defender, turn), so a second combat phase probably doesn't re-trigger them. Unprobed.
- Exert under control change: consumed at the new controller's untap, where CR 701.43a says "your next untap step". Unprobed.
- Seat elimination: `mahadi_emporium_master.go` sums tallies of `Lost` seats as well.
- No `Seat.LastTurn` (round scope), no `CastRecord.Zone`, no "damage dealt to opponents this turn" tally (Notorious Throng's X).
- Stale CR numbers in engine comments next to these trackers: `phases.go` cites "702.112b" for exert (702.112b is Renowned; exert is 701.43), and `state.go` / `keywords_expend.go` cite "702.190" for Expend (702.190a is Sneak; expend is 700.14). These are for the crcite owners; this doc does not edit them.

---

## (e) Phased implementation plan

### Slice 1: all-seat turn tallies, migrate `_this_turn` flag readers (fixes #1179, #1184, #1185, #1186 at the root)

1. Add `ResetTurnTalliesAllSeats(gs)` in `internal/gameengine` and call it once from `UntapAll`, before the active-seat work. It calls `seat.Turn.Reset()` for **every** seat, zeroes `seat.SpellsCastThisTurn`, and resets `DescendedThisTurn`. It replaces the per-seat block that today clears only LifeLost, CombatDamageBy and miracle. Move the driver's `seat.SpellsCastThisTurn = 0` / `SpellsCastLastTurn` snapshot (`tournament/turn.go:257-259`) into the engine so there is one reset site. Keep the active-seat `SpellsCastLastTurn` snapshot. It is round scope and moves to `Seat.LastTurn` in slice 3.
2. Delete the mirrored flags and point readers at the struct:
   - `life_gained_this_turn` → `Turn.LifeGained` (era3_batch, sorin_of_house_markov, shanna, `scaling.go`).
   - `cards_drawn_this_turn` → `Turn.CardsDrawn` (`drawOne` ctx `nth_this_turn`, archmage_ascension).
   - `spells_cast_this_turn` → `Turn.SpellsCast` (shiko_and_narset).
   - `creature_died_this_turn` (gs) → a new game-level roll-up `gs.TurnDeaths` (sum across seats, reset in the same function), used by both morbid paths and by Feast of the Victorious Dead / Mahadi.
   - Delete the dead keys `damage_taken_this_turn` and `permanents_to_graveyard_this_turn`.
3. Add `casts_this_turn` (the caster's `Turn.SpellsCast`) to the canonical `spell_cast` ctx (`stack.go:3515`). This fixes the Council of Four Knight half.
4. Tests to write (each must fail on current main):
   - Waiting seat: seat 1 casts 2 spells on its own turn; at seat 0's untap, `seat1.Turn.SpellsCast == 0`; an instant on seat 0's turn reads 1.
   - Draw ordinal: two draws on each of two separate turns, so Council of Four triggers twice.
   - Morbid: a death on turn 1, then morbid is false on turn 2 for both paths.
   - Mahadi: a death on seat 1's turn creates 0 Treasures at seat 0's end step if nothing died on seat 0's turn.
   - Expend: 5 mana on its own turn, then a 4-mana instant on an opponent's turn, so expend 4 fires.
   - Betor/Hope (after slice 2's migration): gain before entry counts.
   - A table-driven "every `TurnCounters` field is zero for every seat after `UntapAll`" test that uses reflection over the struct. New fields are then covered automatically.
5. Risks: readers that **relied** on carry-over. The storm global is unaffected. Grep every `Turn.` reader for "last turn" semantics before merging (`SpellsCastLastTurn`, day/night via the gs-level snapshot). The judge.yml 300-game gate covers behaviour drift. Run a Loki pass for invariant regressions. Commander-damage and cast counts are game scope and stay untouched.

### Slice 2: shared per-object gates and seat-fact restrictions (#1187, #1188, #1192, #1193)

- `ActivationGate` in `ActivateAbility`: per-object stamps keyed by (permanent, ability index), lazily reset by `gs.Turn` (generalising `trigger_limit_r141.go`); phase/step windows; "only if <seat tally>" predicates that read slice-1 tallies.
- Per-permanent `AttackedThisTurn` (set at declare attackers, cleared for **all** permanents at turn start) for boast; parser fix for boast cost plus `timing_restriction: "boast"`.
- Delete Emry's gate; turn-stamp Nadu; migrate Betor, Hope and the five pattern-matched handlers to seat tallies.
- Tests: Biomancer twice in a turn (second refused) and again next turn (allowed); boast before and after attacking; control change keeps the stamp (CR 602.5b); flicker resets it (CR 400.7).

### Slice 3: round scope, cast buckets, spell caps (#1189)

- `Seat.LastTurn TurnCounters` snapshotted at that seat's own turn start; `Seat.TurnsTaken`; `Seat.Game` (game-scope integers: spells cast this game, etc.).
- `CastRecord.Zone`, `.Colors`, `.Supertypes`; helpers `CastsThisTurn(filter)`.
- Cast-legality spell cap that reads `Turn.Casts` with a type filter: Rule of Law, Eidolon, Deafening Silence (parser: emit `cast_limit` for the noncreature variant).
- Tests: Rule of Law blocks a second spell on your turn **and** on an opponent's turn (independent counts); Tangle Kelp "attacked during its controller's last turn".

### Slice 4: armed one-shot registry and lifetimes (#1190, #1191)

- Revive `on_event` delayed triggers as `ArmedListener{Seat, Filter, Payload, Expires, OneShot}`, consumed on the first matching cast/ETB. Migrate Crackling Spellslinger and Storm; cover Kaza, Saheeli and Savage Summoning through the AST.
- `ZoneCastPermission.Lifetime` enum (`while_in_zone`, `while_source_on_bf`, `until_end_of_turn`, `until_next_turn`). `ExpireSourceGrants` only removes `while_source_on_bf`. `MoveCard` out of the granted zone drops `while_in_zone`.
- Spell-body anthem keyword tail (#1191). Granted quoted abilities: a runtime home for granted triggered/activated bodies (follow-on to #1180).

### Slice 5: combat roll-ups

- `Turn.CombatPhases`, `Turn.DamageDealtToOpponents` (Notorious Throng), and a per-combat-damage-step dedupe helper for "one or more creatures deal combat damage" (Rev, Gonti, Edward). Wire `first_combat_phase`.

---

## (f) Always-on vs scan-armed

**Recommendation: always-on for every integer tally and the `Casts` slice. Scan-armed only for listeners that carry payload (armed one-shots) and for anything that would need a per-event board scan.**

Measured (Go benchmark, `GOMAXPROCS=1`, Apple silicon, 4 seats, throwaway, deleted):

| Operation | ns/op | allocs |
|---|---|---|
| `Turn.Reset()` active seat only (today) | 22–26 | 0 |
| `Turn.Reset()` for all 4 seats + delete 3 mirrored flags | 163–180 | 0 |
| full `UntapAll` on a 4×15-permanent board | 1,549–1,675 | 0 |

The all-seat reset adds about **145 ns per turn**, under 10% of `UntapAll` itself and negligible against a game turn (milliseconds of AI evaluation per turn on prod). Each tally increment is a single integer add at a call site that already exists. Every field in `TurnCounters` is already incremented today; slice 1 only fixes when they reset. A deck-load scan to decide *which* integers to maintain would cost more in code and correctness risk than the increments it saves. A missed card in the scan would be another silent defect of exactly the kind this probe found.

Scan-armed is still right where the tracker is not an integer: armed "next spell" listeners (payload plus filter plus expiry), per-card replacement watchers, and anything expensive per event (e.g. "the first time each turn a creature with power 4 or greater ..." needs a predicate per event). Arm those from the cards actually on the battlefield or in the command zone at the time, not from a deck scan, so copies, steals and emblems are covered.

---

## Appendix: reproducing the counts

```bash
# on a machine with oracle-cards.json
python3 -I - <<'EOF' oracle-cards.json cards.json
import json,sys
d=json.load(open(sys.argv[1])); out=[]
for c in d:
    if c.get('layout') in ('token','double_faced_token','emblem','art_series','vanguard','scheme','planar'): continue
    if c.get('set_type') in ('memorabilia','funny'): continue
    t=c.get('oracle_text') or '\n'.join((f.get('name','')+': '+(f.get('oracle_text') or '')) for f in c.get('card_faces',[]))
    out.append({'name':c['name'],'text':t,'cmdr':c.get('legalities',{}).get('commander')=='legal','type':c.get('type_line','')})
json.dump(out,open(sys.argv[2],'w'))
EOF
python3 -I scripts/seat_tracker_language_probe.py cards.json fam.json phrases.json
```
