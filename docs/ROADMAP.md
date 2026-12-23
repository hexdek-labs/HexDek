# Roadmap: where HexDek is going

This page collects where we want HexDek to go: bigger goals, expansions of the tools we already have, and things we have stumbled across while working but haven't planned yet. Nothing here has a promised date unless it says so.

Known bugs and work already in flight are on the **[To do and active loose ends](TODO.md)** list. Some items appear on both pages because a bug fix is also the first step toward a goal; those are marked **(also on the to-do list)**.

*Last refreshed: 2026-12-23.*

---

## Next release: 0.2.1

**Planned for roughly February/March.** 0.2.1 is meant to capstone the progress made since 0.1.5. Its main job is an overhaul of how the simulator understands complex card interactions and core mechanics, starting with:

- **Mill:** every way a card counts how much to mill, and everything that cares about cards being milled.
- **Life gain:** life gained per player and per turn, and the cards that pay off on it. **(also on the to-do list: [#1179](https://github.com/hexdek-labs/HexDek/issues/1179), [#1193](https://github.com/hexdek-labs/HexDek/issues/1193))**
- **Alternative costs:** costs that replace or add to a spell's mana cost, and ability costs that are currently skipped. **(also on the to-do list: [#1206](https://github.com/hexdek-labs/HexDek/issues/1206), [#1187](https://github.com/hexdek-labs/HexDek/issues/1187))**
- **Phasing:** permanents phasing in and out and everything that should ignore them while they're gone.

The per-player tracking work below ("this turn", "once each turn") is a large part of this.

## Freya as the single front door for decks

Today a deck can arrive in several ways, and only some of them start a Freya analysis. The goal is one front door: **Freya handles upload, the deck information the engine reads, the stats you see, and the deck editor.** Other tools stay separate for now and fold into Freya as they are changed. The current state, and where each tool is headed, is mapped in [deck-to-engine-flow-r185.md](deck-to-engine-flow-r185.md).

- **One "submit a deck" path.** Paste, file upload, Moxfield, Archidekt and editor saves all end the same way: the deck is saved, a version is recorded, and Freya analyzes it, every time. **(also on the to-do list: [#1113](https://github.com/hexdek-labs/HexDek/issues/1113))**
- **One deck reader.** The deck page and the engine read deck lists the same way, so card counts always agree. **(also on the to-do list: [#1202](https://github.com/hexdek-labs/HexDek/issues/1202))**
- **The AI picks up a new analysis right away**, without waiting for a server restart. **(also on the to-do list: [#1201](https://github.com/hexdek-labs/HexDek/issues/1201))**
- **One owner for archetypes, combos and the Game Changers list.** Today a few tools keep their own copies; Freya should own them and serve them to the rest of the site.

### The loop we're building toward

> new deck → Freya → edit the deck → Freya update → the AI plays it → game data is collected → that data goes back to Freya for the next analysis

Game results stay separate from the deck and its Freya analysis, but are linked to them by deck and **deck version**, so you can ask "did my edit help?". **(also on the to-do list: [#1203](https://github.com/hexdek-labs/HexDek/issues/1203), [#1200](https://github.com/hexdek-labs/HexDek/issues/1200))**

### When a deck gets re-analyzed

- **Never analyzed:** always.
- **Edited after its last analysis:** always.
- **Stale** (not played, edited or analyzed for a week): refreshed weekly.

## Learning from games

- **Close the learning loop on the live server**, so card pairs the sim discovers in real games actually reach Freya. **(also on the to-do list: [#1200](https://github.com/hexdek-labs/HexDek/issues/1200))**
- **Keep a per-player play record for each game**: which cards each player cast and on which turn. This is what lets us answer questions like "does casting a fast mana rock early help that player win?". **(also on the to-do list: [#1213](https://github.com/hexdek-labs/HexDek/issues/1213))**
- **Teach the AI to pilot fast-mana and combo decks.** Until it can, the sim undervalues those cards, and anything that learns card value from sim results learns it backwards. **(also on the to-do list: [#1209](https://github.com/hexdek-labs/HexDek/issues/1209))**
- **Per-deck card stats** that compare a card against similar decks without it, instead of a pooled number across every deck. **(also on the to-do list: [#1215](https://github.com/hexdek-labs/HexDek/issues/1215))**

## Per-player tracking ("this turn", "once each turn", "for as long as")

The plan in [seat-tracker-plan-r185.md](seat-tracker-plan-r185.md), tracked in [#1194](https://github.com/hexdek-labs/HexDek/issues/1194), comes in five parts. Part 1 is partly merged ([#1199](https://github.com/hexdek-labs/HexDek/pull/1199)) with the rest in review ([#1208](https://github.com/hexdek-labs/HexDek/pull/1208)); the later parts are planned:

1. Reset every player's "this turn" counts at the start of each turn. **(also on the to-do list)**
2. Shared "once each turn" gates, boast, and restrictions like "only if an opponent lost life this turn". **(also on the to-do list)**
3. "Each round" counts, spells-by-type counts, and spell caps like Rule of Law. **(also on the to-do list)**
4. Correct lifetimes for "cast it for as long as it remains exiled" and "until end of turn" keyword grants. **(also on the to-do list)**
5. Combat summaries: how many combat phases happened this turn, combat damage dealt to opponents this turn, and "one or more creatures deal combat damage" triggers firing once per damage step.

## Brackets and Game Changers

- **Bracket and Game Changer tagging driven by the official lists**, generated from Scryfall's data instead of typed by hand. We're waiting for the announced effective date of the latest update before switching. **(also on the to-do list: [#1102](https://github.com/hexdek-labs/HexDek/issues/1102))**

## New cards and rules updates

- **New-card and new-mechanic coverage after the next card data and Comprehensive Rules refresh.** New sets come in through Scryfall's card data; the engine is then checked against the matching edition of the Comprehensive Rules.
- **Alchemy is intentionally out of scope.** Digital-only Alchemy cards are not supported; an Alchemy card is in scope only if it has also been printed as a physical card.

## Match history

- **Per-deck match history in the site** ([#1207](https://github.com/hexdek-labs/HexDek/issues/1207)): how a deck's past games went, and how each edit changed its results. This is a topic of interest, not scheduled work. It depends on results being recorded per deck version first ([#1203](https://github.com/hexdek-labs/HexDek/issues/1203)).

## Freya analysis ideas

- **Combos of four or more cards.** Combo detection currently stops at three-card combos.
- **Better tutor detection** for modal spells and unusually worded tutors.
- **Smarter reading of card text** for the edge cases where simple text matching gets it wrong.

## Things we've stumbled across but haven't planned yet

These came up while working on something else. They are real, but nobody has picked them up.

- **The AI never crews Vehicles.** The crew rules are in the engine, but the AI doesn't use them, so Vehicles never attack.
- **Will of the council voting cards** (Council's Judgment and similar) don't use the engine's shared voting system yet.
- **Dungeons use a simplified single path** rather than letting you choose a dungeon and branch through its rooms.
- **"Choose new targets" for copied spells** and **"from among them" effects** need new engine building blocks before they can work. **(also on the to-do list: [#1083](https://github.com/hexdek-labs/HexDek/issues/1083), [#1082](https://github.com/hexdek-labs/HexDek/issues/1082))**
- **A full inventory of the hand-written card scripts**, to find the ones that look finished but quietly do nothing. **(also on the to-do list: [#1100](https://github.com/hexdek-labs/HexDek/issues/1100))**

---

Have an idea that isn't here? [Open a GitHub issue](https://github.com/hexdek-labs/HexDek/issues/new) or tell us at [hexdek.dev/feedback](https://hexdek.dev/feedback).
