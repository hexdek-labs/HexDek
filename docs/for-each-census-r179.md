# `for_each` corpus census — all 268 nodes

**Source:** `/home/josh/hexdek/data/rules/ast_dataset.jsonl` (51MB, manifest
`export_date 2026-10-16T09:07:45+0000`, `entry_count 32417`,
`parser_source_hash 72e89f15…`). Read in place on `192.168.1.206`; nothing
was copied or regenerated.

**Why this document exists.** `for_each` is the single largest unhandled
condition kind in live play: the production grinder's `condunk=` census reads
`for_each:715375` over 163,811 games — **4.37 occurrences per game**, more
than twice the next kind. All 268 nodes were a no-op, because `evalCondition`
has no `for_each` case and falls through to its fail-closed default.

A previous attempt at this fix classified 65 of the 268 as "safe to implement
as repeat-N" by grepping the AST body JSON for the phrase "that player". That
classification was worthless: the parser never wrote that phrase into the
body. This census exists so the next decision rests on a stated method with a
stated error rate instead.

---

## 1. Method

1. Walk every `ast` field in the JSONL; collect every `Condition` node whose
   `kind == "for_each"`, together with its **parent** node. → **268** hits,
   plus 153 sibling `Modification{kind:"for_each_rider"}` nodes.
2. **Axis A — what is iterated.** Regex-classify `Condition.args[0]` (the set
   clause) into one of 16 categories, and label each category *countable from
   game state* or not.
3. **Axis B — does the body reference the iterated element.** Recover the body
   clause and test it for anaphora (`that player`, `that creature`, `those`,
   `them`, `their`, `its`, `the copy`, `the difference`, …). The body clause
   is recovered two ways:
   - Static-path nodes: verbatim from `for_each_rider.args[1]`.
   - Conditional-path nodes: sliced out of `oracle_text`, anchored on the set
     clause. **0 of 268 failed to recover.**
4. **Axis C — structural.** The parsed body node's AST type and filter flags.

Scripts: `extract2.py` / `classify.py` / `struct.py` / `gate.py`, kept in the
session scratchpad; each is ~60 lines and re-runnable against the box.

### Where the referent actually lives

This is the finding that killed the earlier attempt, stated precisely:

| path | count | body in the AST | referent |
|---|---|---|---|
| `Conditional` (`_for_each`) | 115 | **parsed** into a typed node | **dropped** — "that player controls" never reaches the `Filter` |
| `Static` (`_trailing_for_each`) | 153 | **raw text** in `for_each_rider.args[1]` | preserved, but as unexecutable English |

Bronzebeak Foragers is the canonical case. Oracle: *"for each opponent, exile
up to one target nonland permanent that player controls."* Body node:
`Exile{Filter{base:"permanent", targeted:true, you_control:false,
opponent_controls:false, extra:["non-land"]}}`. The controller restriction is
gone. Repeating that body three times exiles three arbitrary permanents
instead of one per opponent.

---

## 2. Axis A — what is iterated (all 268)

| what is iterated | nodes | countable from state? |
|---|---:|---|
| each opponent (bare) | 48 | **yes** |
| each player / each other player | 18 | **yes** |
| each opponent, filtered ("who does", "who can't") | 8 | no — depends on a prior per-player outcome |
| **players, subtotal** | **74** | |
| effect-local tally ("…discarded/milled/exiled/revealed/destroyed **this way**") | 67 | no — needs an effect-scoped ledger that does not exist |
| permanents, unrestricted scope ("creature token on the battlefield", "creature your opponents control") | 25 | no — scope and filter are not both answerable |
| permanents you control (creature/land/token/shrine/…) | 19 | **yes** |
| prior-choice set ("of them", "copy", "target …") | 20 | no — depends on choices made earlier in the same resolution |
| counters on a permanent | 10 | **yes** |
| colour among permanents you control | 4 | **yes** |
| colour, other scopes | 4 | no |
| spell / cast history, mana spent | 6 | no |
| cards in a zone | 3 | **yes** |
| mana value / mana symbol derived | 2 | no |
| other quantity derived | 1 | no |
| unclassified | 33 | no |
| **total** | **268** | 102 yes / 166 no |

## 3. Axis B — does the body reference the iterated element

| | nodes |
|---|---:|
| **element-referencing** (needs a binding) | **193** |
| element-independent (safe as repeat-N) | 75 |

## 4. The intersection that is actually implementable

| gate | nodes surviving |
|---|---:|
| all `for_each` nodes | 268 |
| … set countable from state | 102 |
| … **and** body element-independent (text gate) | 11 |
| … **and** body structurally element-independent (shipped gate) | **9** |

The structural gate is the one in the engine, and it is *stricter* than the
text gate on purpose — see §6, where the text gate's false positives are the
nodes the structural gate throws out.

### The 9 nodes the engine now handles

| card | iterated set | body | body kind |
|---|---|---|---|
| Bloom Tender | colour among permanents you control | add one mana of that colour | `add_mana` |
| Faeburrow Elder | colour among permanents you control | add one mana of that colour | `add_mana` |
| Tarnation Vista | colour among monocoloured permanents you control | add one mana of that colour | `add_mana` |
| Cadira, Caller of the Small | token you control | create a 1/1 white Rabbit | `create_token` |
| Crescent Island Temple | Shrine you control | create a 1/1 red Monk with prowess | `create_token` |
| Hollowhenge Overlord | creature you control that's a Wolf or a Werewolf | create a 2/2 green Wolf | `create_token` |
| Bladewing, Deathless Tyrant | creature card in your graveyard | create a 2/2 black Zombie Knight with menace | `create_token` |
| Eumidian Hatchery | hatchling counter on it | create a 1/1 black Insect with flying | `create_token` |
| Vraska, Regal Gorgon | creature card in your graveyard | put a +1/+1 counter on each creature you control | `counter_mod` |

Bloom Tender and Faeburrow Elder are the ones that matter most in practice:
both are Commander mana creatures whose *entire function* was inert.

---

## 5. Why the remaining 259 stay on the census

| blocker | nodes | what it would take |
|---|---:|---|
| body is unparsed raw text (Static path) | 153 | see §7 — **not** the real blocker for this family |
| body needs a per-element binding | 193 (overlaps above) | a binding; see NOTES.md |
| set is an effect-local tally ("this way") | 67 | an effect-scoped ledger threaded through resolution |
| set depends on prior choices in the same resolution | 20 | the same ledger, plus choice plumbing |
| set scope/filter not both answerable | 25 | a general filter-counting primitive |

**The dominant single prize is 46 nodes**: `for each opponent, <do something
to that player's stuff>` — Bronzebeak Foragers, Sylvan Primordial, Hammers of
Moradin, Unexplained Absence, Tragic Arrogance, Acererak, Tri-Sentinel,
Afterlife from the Loam, Highcliff Felidar and 37 more. Their set is trivially
countable; the *only* thing missing is a seat binding. That is 5× the win this
commit ships, and NOTES.md states exactly why it is not buildable from a
handler's position today.

---

## 6. Spot-check error rate

**51 nodes hand-audited against my own labels** — all 11 that the text gate
called safe, plus a seed-fixed random sample of 40 from the other 257.

**Safety-verdict errors: 4 / 51 = 7.8%.** Both directions:

*False positives — labelled safe, actually need a binding (2 of 11 = 18% of
the safe set):*
- **Nihiloor.** Body "tap up to one untapped creature you control" reads
  element-independent, but the compensating *"When you do, gain control of
  target creature **that player** controls"* lives in a separate reflexive
  trigger. Repeat-3 taps three of your own creatures for no payoff — strictly
  worse than the no-op.
- **Khorvath's Fury.** "For each player, choose friend or foe." The
  designation attaches to the element. Repeating the choice N times assigns
  nothing.

*False negatives — labelled unsafe, actually safe (2 of 40):*
- **Captain America, Liberator** — "for each Equipment attached to him, create
  a 1/1 white Soldier". Countable; my set regex didn't recognise the clause.
- **Crescent Island Temple** — "for each Shrine you control…". My permanent
  regex required a card *type* word and missed the subtype. Recovered and
  shipped.

**Axis-B-only errors (label wrong on the body axis, safety verdict unchanged):
5 / 51 = 9.8%.** `Celestial Judgment` ("that **power**") and `Heirloom Epic`
("that **mana**") were missed because those two nouns were absent from the
anaphor list; `Frankenstein's Monster` and `Blademane Baku` were over-flagged
because bare `it` / `this creature` refer to the *source*, not the element.
The shipped regex adds `power` and `mana`; the over-flag direction is left in
place deliberately, because over-flagging costs a no-op and under-flagging
costs a wrong answer.

**What the error rate means for the shipped set.** An 18% false-positive rate
on an 11-node allowlist is not shippable on the text gate alone. The
structural gate was added for exactly this reason, and it rejects all three
bad nodes on independent grounds: Nihiloor's body is a `Modification`,
Khorvath's Fury's and Pandora's Box's bodies do not parse to a typed effect at
all. Every one of the surviving 9 was then read by hand against its oracle
text. That hand-read, not the regex, is what the 9 rest on.

---

## 7. A measured negative: parsing the 153 raw bodies would not help

The obvious next parser fix is to make `_trailing_for_each` parse its body the
way `_for_each` does, unlocking the 153 Static-path nodes. **It does not pay
off, and here is the number.**

Running the repo's own `parse_effect` over all 153 raw body clauses:

| result | nodes |
|---|---:|
| does not parse at all | 129 |
| parses to a structurally-safe kind | 14 |
| parses to an unsafe kind | 10 |

And of those 14, **none** has a countable set: 123 of the 153 Static-path
nodes are an effect-local tally or a prior-choice set (`Seasoned Pyromancer` —
"nonland card discarded this way"; `Culmination of Studies` — "blue card
exiled this way"; `Tempt with Glory` — "opponent who does"). The blocker for
that whole family is **set-countability, not body structure**. The parser
change was therefore not made, and the budget went to the referent fix in §8
instead.

---

## 8. Parser change that was made

`scripts/extensions/compound_seq.py`, both emitters: the `for_each`
**Condition** now carries the body clause verbatim as `args[1]`.

That is the change that makes the classification this document attempts
*valid on the AST* rather than only on the oracle text — reversing the exact
failure that killed the earlier attempt. The engine's anaphor gate reads
`args[1]`; without it that gate has nothing to read, and `args[0]`-only
consumers (`cmd/hexdek-thor`'s `detectForEach`) are unaffected because the
change is purely additive.

It does **not** by itself make any node executable, and is not counted in the
9.
