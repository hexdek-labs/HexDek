#!/usr/bin/env python3
"""Enrage / Rally / Opus / Paradox / Celebration / Flurry / Repartee are CR
207.2c ability words: "<word> — <triggered ability>" exports as the
ability_word static wrapping the parsed trigger (the engine fires it like a
printed one), not as an opaque parsed_tail.

Run: python3 -I scripts/test_ability_words_cr.py
"""

import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

from mtg_ast import Static, Triggered  # noqa: E402
import parser as P  # noqa: E402
from parser import parse_card  # noqa: E402

P.load_extensions()
fails = []


def aw(name, text, tl="Creature — Dinosaur"):
    ast = parse_card({"name": name, "oracle_text": text, "type_line": tl,
                      "mana_cost": "{1}", "layout": "normal"})
    for a in ast.abilities:
        if isinstance(a, Static) and a.modification and a.modification.kind == "ability_word":
            return a.modification.args
    return None


args = aw("Ripjaw Raptor", "Enrage — Whenever this creature is dealt damage, draw a card.")
if not (args and args[0] == "enrage" and isinstance(args[2], Triggered) and args[2].trigger.event == "dealt_damage"):
    fails.append(f"enrage: {args!r}")
args = aw("Kor Bladewhirl", "Rally — Whenever this creature or another Ally you control enters, "
          "creatures you control gain first strike until end of turn.", "Creature — Kor Soldier Ally")
if not (args and args[0] == "rally" and isinstance(args[2], Triggered)):
    fails.append(f"rally: {args!r}")

for f in fails:
    print("  FAIL", f)
if fails:
    sys.exit(1)
print("all passed")
