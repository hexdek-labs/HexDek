#!/usr/bin/env python3
"""Ability-word "instead" riders are exported as a parsed replacement.

"Morbid - That creature gets -13/-13 until end of turn instead if a
creature died this turn" exports as Static{condition: morbid,
modification: ability_word [morbid, "instead", <Effect>]}. A body the
grammar can't read completely (a dropped qualifier or second clause), a
word the engine's condition registry doesn't know, and a sweeping /
extra-turn / game-result reading (#1948 gate) stay as before.

Inline Scryfall-shaped fixtures, no corpus. Exits non-zero on failure.

Run: python3 -I scripts/test_ability_word_instead.py
"""

import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

from mtg_ast import Static, Buff, CounterMod, CreateToken  # noqa: E402
import parser as P  # noqa: E402

P.load_extensions()

FAILURES = []


def check(cond, msg):
    if not cond:
        FAILURES.append(msg)


def aw(ast, sub):
    out = []
    for a in ast.abilities:
        if isinstance(a, Static) and a.modification is not None and a.modification.kind == "ability_word":
            if len(a.modification.args) >= 2 and a.modification.args[1] == sub:
                out.append(a)
    return out


def card(name, text, type_line="Instant"):
    return P.parse_card({"name": name, "oracle_text": text, "type_line": type_line,
                         "mana_cost": "{B}", "layout": "normal"})


# Parsed: morbid, delirium, threshold.
slip = card("Tragic Slip", "Target creature gets -1/-1 until end of turn.\n"
            "Morbid — That creature gets -13/-13 until end of turn instead if a creature died this turn.")
got = aw(slip, "instead")
check(len(got) == 1 and isinstance(got[0].modification.args[2], Buff)
      and got[0].modification.args[2].power == -13 and got[0].condition is not None
      and got[0].condition.kind == "morbid", f"Tragic Slip: want a morbid instead Buff -13/-13, got {slip.abilities}")

might = card("Might Beyond Reason", "Put two +1/+1 counters on target creature.\n"
             "Delirium — Put three +1/+1 counters on that creature instead if there are four or more card types among cards in your graveyard.")
got = aw(might, "instead")
check(len(got) == 1 and isinstance(got[0].modification.args[2], CounterMod)
      and got[0].modification.args[2].count == 3 and got[0].condition.kind == "delirium",
      f"Might Beyond Reason: want a delirium instead CounterMod 3, got {might.abilities}")

bears = card("Grizzly Fate", "Create two 2/2 green Bear creature tokens.\n"
             "Threshold — Create four 2/2 green Bear creature tokens instead if there are seven or more cards in your graveyard.",
             "Sorcery")
got = aw(bears, "instead")
check(len(got) == 1 and isinstance(got[0].modification.args[2], CreateToken)
      and got[0].modification.args[2].count == 4 and got[0].condition.kind == "threshold",
      f"Grizzly Fate: want a threshold instead CreateToken 4, got {bears.abilities}")

# Refused: a qualifier the grammar drops (Fatal Push) stays condition_only.
push = card("Fatal Push", "Destroy target creature if it has mana value 2 or less.\n"
            "Revolt — Destroy that creature if it has mana value 4 or less instead if a permanent left the battlefield under your control this turn.")
check(not aw(push, "instead"), f"Fatal Push: the mana value qualifier would be dropped; want no instead node, got {push.abilities}")

# Refused: a second clause (Kamahl's Sledge: "... and 4 damage to that creature's controller").
sledge = card("Kamahl's Sledge", "Kamahl's Sledge deals 4 damage to target creature.\n"
              "Threshold — If there are seven or more cards in your graveyard, instead Kamahl's Sledge deals 4 damage to that creature and 4 damage to that creature's controller.")
check(not aw(sledge, "instead"), f"Kamahl's Sledge: the second clause would be dropped; want no instead node, got {sledge.abilities}")

# Refused: a sweeping reading (#1948 gate).
wrath = card("Kirtar's Wrath", "Destroy all creatures. They can't be regenerated.\n"
             "Threshold — If there are seven or more cards in your graveyard, instead destroy all creatures, then create two 1/1 white Spirit creature tokens with flying. Creatures destroyed this way can't be regenerated.",
             "Sorcery")
check(not aw(wrath, "instead"), f"Kirtar's Wrath: a mass destroy must not be exported as an instead; got {wrath.abilities}")

if FAILURES:
    for f in FAILURES:
        print("FAIL:", f)
    sys.exit(1)
print("ok: ability-word instead riders")
