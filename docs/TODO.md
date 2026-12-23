# To do and active loose ends

This is the short list of things we know are wrong or unfinished in HexDek right now and intend to fix. It is written for players, not developers: each line says what you would notice at the table or on the site, and links to the GitHub issue where the details and the fix live.

Longer-term ideas and goals live in the **[Roadmap](ROADMAP.md)**. A few items sit on both lists because fixing the bug is also the first step of a bigger goal; those are marked **(also on the roadmap)**.

**How to read the status column**

| Status | Meaning |
|---|---|
| **in progress** | Someone is working on it, or part of the fix has been merged and the rest is still open. |
| **queued** | Confirmed and filed, not started yet. |
| **blocked-on-date** | Ready to do, but waiting for an outside change (for example an official list) to take effect. |

"Merged" means the fix is in the main code. It does not always mean it is on [hexdek.dev](https://hexdek.dev) yet: the live site is updated separately.

*Last refreshed: 2026-12-23, from the open issues on GitHub.*

---

## Rules that the sim tracks per player ("this turn", "once each turn")

Many cards ask what happened earlier: "if you gained life this turn", "your second spell each turn", "if a creature died this turn", "activate only once each turn". The tracking issue is [#1194](https://github.com/hexdek-labs/HexDek/issues/1194), and the plan is in [seat-tracker-plan-r185.md](seat-tracker-plan-r185.md). The first part (reset every player's counts at the start of each turn) is merged in [#1199](https://github.com/hexdek-labs/HexDek/pull/1199); the second part is open as [#1208](https://github.com/hexdek-labs/HexDek/pull/1208). **(also on the roadmap)**

| What you would notice | Issue | Status |
|---|---|---|
| Players who are waiting for their turn see their own last turn counted as "this turn" (spells cast, cards drawn, creatures died, mana spent). | [#1184](https://github.com/hexdek-labs/HexDek/issues/1184) | in progress |
| "Life you gained this turn" cards read your life gained over the whole game. | [#1179](https://github.com/hexdek-labs/HexDek/issues/1179) | in progress |
| "Second card you draw each turn" pays off once per game (The Council of Four, Trouble in Pairs, Archmage Ascension). | [#1185](https://github.com/hexdek-labs/HexDek/issues/1185) | in progress |
| Morbid stays on for the rest of the game after the first creature dies. | [#1186](https://github.com/hexdek-labs/HexDek/issues/1186) | in progress |
| Boast abilities are free, need no attack, and can be used any number of times. | [#1187](https://github.com/hexdek-labs/HexDek/issues/1187) | queued |
| "Activate only once each turn", "only during your turn" and similar limits are ignored. | [#1188](https://github.com/hexdek-labs/HexDek/issues/1188) | queued |
| Rule of Law, Eidolon of Rhetoric and Deafening Silence don't stop extra spells. | [#1189](https://github.com/hexdek-labs/HexDek/issues/1189) | queued |
| Rev, Gonti and similar cards lose "cast it for as long as it remains exiled" when they leave the battlefield. | [#1190](https://github.com/hexdek-labs/HexDek/issues/1190) | queued |
| Overrun-style spells give the +X/+X but not the keyword (trample and so on). | [#1191](https://github.com/hexdek-labs/HexDek/issues/1191) | queued |
| Emry works once per game; Nadu stops after two triggers per creature for the whole game. | [#1192](https://github.com/hexdek-labs/HexDek/issues/1192) | queued |
| Betor and Hope Estheim miss life you gained earlier in the turn, before they entered. | [#1193](https://github.com/hexdek-labs/HexDek/issues/1193) | queued |

## Rules accuracy in the engine

| What you would notice | Issue | Status |
|---|---|---|
| About 1 seat in 6 mulligans all the way down to zero cards, because the AI doesn't know how many times it has already mulliganed. | [#1197](https://github.com/hexdek-labs/HexDek/issues/1197) | queued |
| When the AI looks ahead, it sees every "this turn" count as zero. | [#1198](https://github.com/hexdek-labs/HexDek/issues/1198) | queued |
| Ability-word costs are never paid: Domain, Renew, cohort, coven, max speed and boast abilities activate without spending mana. | [#1206](https://github.com/hexdek-labs/HexDek/issues/1206) | queued |
| Cavern of Souls, Unclaimed Territory and Secluded Courtyard mana can be spent on anything, and Cavern doesn't make the creature uncounterable. | [#1176](https://github.com/hexdek-labs/HexDek/issues/1176) | queued |
| About 64 cards with a tap ability did nothing when actually activated. Several batches are merged (Mother of Runes, Scroll Rack, Ancient Tomb, The One Ring and more). | [#1140](https://github.com/hexdek-labs/HexDek/issues/1140) | in progress |
| Some restrictions are not enforced: unleash creatures can still block, "must be blocked" and Marisi's lock don't apply. The Teferi's Protection life lock is merged. | [#1119](https://github.com/hexdek-labs/HexDek/issues/1119) | in progress |
| Damage prevention shields never wear off, and "must attack" has no effect. The "can't block" part is merged. | [#1089](https://github.com/hexdek-labs/HexDek/issues/1089) | in progress |
| "Choose new targets" for copied spells can't happen yet. | [#1083](https://github.com/hexdek-labs/HexDek/issues/1083) | queued |
| Effects that say "from among them" have nothing to refer to. | [#1082](https://github.com/hexdek-labs/HexDek/issues/1082) | queued |
| A few dozen effects report that they worked but change nothing. | [#1081](https://github.com/hexdek-labs/HexDek/issues/1081) | queued |
| An internal bookkeeping issue in copy and power/toughness-switch effects when several are active at once. | [#1086](https://github.com/hexdek-labs/HexDek/issues/1086) | queued |

## Card coverage and the card parser

| What you would notice | Issue | Status |
|---|---|---|
| Around 1,200 instants and sorceries did nothing when they resolved. Large batches are merged; the rest are still being worked through. | [#1138](https://github.com/hexdek-labs/HexDek/issues/1138) | in progress |
| Mill amounts like "half their library", "X cards where X is..." and "twice that many" didn't resolve (a community report). The variable-count part is merged. | [#1127](https://github.com/hexdek-labs/HexDek/issues/1127) | in progress |
| Working through the ranked list of card text the engine can't handle yet, most common first. Choosing a creature type was the biggest single item and is merged. | [#1123](https://github.com/hexdek-labs/HexDek/issues/1123) | in progress |
| Some card text is turned into a form the engine can't reach at all; a large share comes from one parsing mistake. | [#1093](https://github.com/hexdek-labs/HexDek/issues/1093) | queued |
| The engine's fallback for unusual card text matches only a small fraction of what is sent to it. | [#1080](https://github.com/hexdek-labs/HexDek/issues/1080) | queued |
| Taking a full inventory of the hand-written card scripts to find the ones that look finished but aren't. | [#1100](https://github.com/hexdek-labs/HexDek/issues/1100) | queued |

## Freya and deck analysis

Freya is the deck analyzer: it works out a deck's archetype, combos, card roles and bracket, and tells the AI how to pilot it. How a deck travels from upload to the table is mapped in [deck-to-engine-flow-r185.md](deck-to-engine-flow-r185.md).

| What you would notice | Issue | Status |
|---|---|---|
| Most decks have no Freya profile, so the AI plays them without a plan and they show no bracket. Moxfield and Archidekt imports never start an analysis. **(also on the roadmap)** | [#1113](https://github.com/hexdek-labs/HexDek/issues/1113) | queued |
| A newly analyzed deck plays its first games without its profile, because the server only picks up new profiles when it restarts. **(also on the roadmap)** | [#1201](https://github.com/hexdek-labs/HexDek/issues/1201) | queued |
| The deck page still counts `//maybeboard` cards and keeps a `(SET) 123` tail on the commander line. The engine's own deck reader was fixed earlier; the page uses a second reader. | [#1202](https://github.com/hexdek-labs/HexDek/issues/1202) | queued |
| The "learn from games and feed it back to Freya" step never runs on the live server. **(also on the roadmap)** | [#1200](https://github.com/hexdek-labs/HexDek/issues/1200) | queued |
| The card-pair learning feed sometimes pairs one player's card with a different player's card. | [#1212](https://github.com/hexdek-labs/HexDek/issues/1212) | queued |
| The deck page's per-card "win rate vs baseline" is pooled across every deck that runs the card, not about your deck. | [#1215](https://github.com/hexdek-labs/HexDek/issues/1215) | queued |

## Game data, stats and brackets

| What you would notice | Issue | Status |
|---|---|---|
| The Game Changers list is behind the official December update (10 cards added, 4 removed). We plan to generate it from Scryfall instead of typing it by hand. **(also on the roadmap)** | [#1102](https://github.com/hexdek-labs/HexDek/issues/1102) | blocked-on-date |
| In the sim, stronger decks do worse: bracket 5 decks win far less than average, and more Game Changers and fast mana means a lower win rate. The likely cause is that the AI can't pilot fast combo decks well yet. **(also on the roadmap)** | [#1209](https://github.com/hexdek-labs/HexDek/issues/1209) | queued |
| Every saved game has its end reason recorded as "unknown". | [#1210](https://github.com/hexdek-labs/HexDek/issues/1210) | queued |
| Some card win-rate tables only count the games a card survived to be seen in, so their numbers are inflated; "average turn played" is never filled in. | [#1211](https://github.com/hexdek-labs/HexDek/issues/1211) | queued |
| Card analytics credit every player with a card that any player played. | [#1214](https://github.com/hexdek-labs/HexDek/issues/1214) | queued |
| No record of which cards each player cast, or on which turn, survives the end of a game. **(also on the roadmap)** | [#1213](https://github.com/hexdek-labs/HexDek/issues/1213) | queued |
| Results are recorded per deck, never per deck version, so you can't see whether an edit helped. **(also on the roadmap)** | [#1203](https://github.com/hexdek-labs/HexDek/issues/1203) | queued |

## Platform and automated checks

| What you would notice | Issue | Status |
|---|---|---|
| Two of our self-checks fail and the automated checks on pull requests don't run them. Neither affects games. | [#1129](https://github.com/hexdek-labs/HexDek/issues/1129) | queued |
| The setup docs point to a card-data download script that doesn't exist, so a fresh local setup hits a dead end. | [#1204](https://github.com/hexdek-labs/HexDek/issues/1204) | queued |
| Clean-up of old unmerged work branches: most are done, a few dozen need a person to decide "land it" or "bin it". | [#1091](https://github.com/hexdek-labs/HexDek/issues/1091) | in progress |

## Community contributions

Several items above started as reports from players, for example the mill amounts in [#1127](https://github.com/hexdek-labs/HexDek/issues/1127) and the deck-count problems behind [#1202](https://github.com/hexdek-labs/HexDek/issues/1202). Reports like these are the most useful thing you can send us.

- **Found something wrong?** Use [hexdek.dev/feedback](https://hexdek.dev/feedback) or [open a GitHub issue](https://github.com/hexdek-labs/HexDek/issues/new). The card name, what it did and what it should have done is plenty.
- **Want to pick something up?** Every item on this page links to an issue with the details. See [Get involved](../README.md#get-involved) in the README for how we work with contributors.
