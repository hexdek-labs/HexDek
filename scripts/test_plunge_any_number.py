#!/usr/bin/env python3
"""Plunge into Darkness exports its two modes as a Choice (no per-card
placeholder stub): "sacrifice any number of creatures. you gain 3 life for
each creature sacrificed this way" and "pay any amount of life, then look at
that many cards ...", which the engine's amount decision resolves.

Run: python3 -I scripts/test_plunge_any_number.py
"""

import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

from mtg_ast import Choice, Keyword, Static  # noqa: E402
import parser as P  # noqa: E402
from parser import parse_card  # noqa: E402

P.load_extensions()
ast = parse_card({"name": "Plunge into Darkness", "type_line": "Instant", "mana_cost": "{1}{B}", "layout": "normal",
                  "oracle_text": "Choose one —\n• Sacrifice any number of creatures. You gain 3 life for each creature "
                  "sacrificed this way.\n• Pay any amount of life, then look at that many cards from the top of your "
                  "library. Put one of those cards into your hand and exile the rest.\nEntwine {B} (Choose both if you "
                  "pay the entwine cost.)"})
fails = []
body = [a.modification.args[0] for a in ast.abilities if isinstance(a, Static) and a.modification
        and a.modification.kind in ("typed_spell_effect", "spell_effect")]
if not body or not isinstance(body[0], Choice) or len(body[0].options) != 2:
    fails.append(f"body {body!r:.200}, want a two-mode Choice")
if any(isinstance(a, Static) and a.modification and a.modification.kind == "custom" for a in ast.abilities):
    fails.append("still carries a custom placeholder")
if not any(isinstance(a, Keyword) and a.name == "entwine" for a in ast.abilities):
    fails.append("entwine keyword missing")
for f in fails:
    print("FAIL:", f)
print("ok" if not fails else f"{len(fails)} failure(s)")
sys.exit(1 if fails else 0)
