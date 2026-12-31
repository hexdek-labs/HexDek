#!/usr/bin/env python3
"""Dress Down exports its four abilities as typed parts.

"Flash / When this enchantment enters, draw a card. / Creatures lose all
abilities. / At the beginning of the end step, sacrifice this enchantment."
Before: a per_card stub (three custom placeholders) with no engine handler.
Now: flash, an enters draw trigger, the static as text the engine registers
(group_lose_all_abilities.go), and an end-step sacrifice trigger.

Run: python3 -I scripts/test_group_lose_all_abilities.py
"""

import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

from mtg_ast import Keyword, Static, Triggered  # noqa: E402
import parser as P  # noqa: E402

P.load_extensions()

ast = P.parse_card({
    "name": "Dress Down",
    "oracle_text": "Flash\nWhen this enchantment enters, draw a card.\nCreatures lose all abilities.\n"
                   "At the beginning of the end step, sacrifice this enchantment.",
    "type_line": "Enchantment", "mana_cost": "{1}{U}", "layout": "normal"})

fails = []
if ast.parse_errors:
    fails.append(f"parse errors: {ast.parse_errors!r}")
if not any(isinstance(a, Keyword) and a.name == "flash" for a in ast.abilities):
    fails.append("no flash")
trig = [a for a in ast.abilities if isinstance(a, Triggered)]
if sorted(t.effect.kind for t in trig) != ["draw", "sacrifice"]:
    fails.append(f"triggers: {[t.effect.kind for t in trig]!r}")
st = [a for a in ast.abilities if isinstance(a, Static)]
if not (len(st) == 1 and st[0].modification.kind == "parsed_tail"
        and st[0].raw == "creatures lose all abilities"):
    fails.append(f"static: {st!r}")

hum = P.parse_card({"name": "Humility",
                    "oracle_text": "All creatures lose all abilities and have base power and toughness 1/1.",
                    "type_line": "Enchantment", "mana_cost": "{2}{W}{W}", "layout": "normal"})
hs = [a for a in hum.abilities if isinstance(a, Static)]
if not (len(hs) == 1 and hs[0].raw == "all creatures lose all abilities and have base power and toughness 1/1"):
    fails.append(f"humility: {hum.abilities!r}")

if fails:
    print("FAIL\n" + "\n".join(fails))
    sys.exit(1)
print("ok")
