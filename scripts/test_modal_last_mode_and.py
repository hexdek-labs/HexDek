#!/usr/bin/env python3
"""A modal line keeps an " and " inside its last mode in that mode: the
trial " and " splitter used to cut "and you gain 2 life" out of the last
mode into an effect that happened whichever mode was chosen (Collective
Brutality, Dread Presence, Retreat to Hagra, Lobelia, Grenzo, Bill Ferny).
"choose any number —" chooses one or more modes (Rankle, Master of Pranks).

Run: python3 -I scripts/test_modal_last_mode_and.py
"""

import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

from mtg_ast import Choice, Sequence, Static, Triggered  # noqa: E402
import parser as P  # noqa: E402
from parser import parse_card  # noqa: E402

P.load_extensions()
fails = []


def body(name, text, tl):
    ast = parse_card({"name": name, "oracle_text": text, "type_line": tl,
                      "mana_cost": "{1}", "layout": "normal"})
    for a in ast.abilities:
        if isinstance(a, Triggered):
            return a.effect
        if isinstance(a, Static) and a.modification and a.modification.kind == "typed_spell_effect":
            return a.modification.args[0]
        # "Landfall — <trigger>" (ability_word wraps the parsed trigger).
        if isinstance(a, Static) and a.modification and a.modification.kind == "ability_word":
            for arg in a.modification.args:
                if isinstance(arg, Triggered):
                    return arg.effect
    return None


def kinds(e):
    return [type(x).__name__ for x in e.items] if isinstance(e, Sequence) else [type(e).__name__]


b = body("Collective Brutality",
         "Escalate—Discard a card. (Pay this cost for each mode chosen beyond the first.)\n"
         "Choose one or more —\n"
         "• Target opponent reveals their hand. You choose an instant or sorcery card from it. That player discards that card.\n"
         "• Target creature gets -2/-2 until end of turn.\n"
         "• Target opponent loses 2 life and you gain 2 life.", "Sorcery")
if not isinstance(b, Choice):
    fails.append(f"Collective Brutality body is {type(b).__name__}, want Choice")
elif kinds(b.options[2]) != ["LoseLife", "GainLife"]:
    fails.append(f"Collective Brutality mode 3 is {kinds(b.options[2])}, want LoseLife+GainLife")

b = body("Retreat to Hagra",
         "Landfall — Whenever a land you control enters, choose one —\n"
         "• Target creature gets +1/+0 and gains deathtouch until end of turn.\n"
         "• Each opponent loses 1 life and you gain 1 life.", "Enchantment")
if not isinstance(b, Choice) or len(b.options) != 2:
    fails.append(f"Retreat to Hagra effect is {b!r:.200}, want a two-mode Choice")

b = body("Dread Presence",
         "Whenever a Swamp you control enters, choose one —\n"
         "• You draw a card and you lose 1 life.\n"
         "• This creature deals 2 damage to any target and you gain 2 life.", "Creature — Nightmare")
if not isinstance(b, Choice) or "GainLife" not in kinds(b.options[1]):
    fails.append(f"Dread Presence effect is {b!r:.200}, want the gain inside mode 2")

b = body("Rankle, Master of Pranks",
         "Flying, haste\nWhenever Rankle deals combat damage to a player, choose any number —\n"
         "• Each player discards a card.\n"
         "• Each player loses 1 life and draws a card.\n"
         "• Each player sacrifices a creature.", "Legendary Creature — Faerie Rogue")
if not isinstance(b, Choice) or not b.or_more or b.pick != "1+":
    fails.append(f"Rankle effect is {b!r:.200}, want an or_more Choice")

for f in fails:
    print("FAIL:", f)
print("ok" if not fails else f"{len(fails)} failure(s)")
sys.exit(1 if fails else 0)
