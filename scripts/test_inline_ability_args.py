#!/usr/bin/env python3
"""aura_inline_ability / equip_inline_ability carry a quoted ACTIVATED
ability parsed like a printed one as their third arg, so the engine can
give it to the enchanted / equipped object (gameengine
granted_group_activated.go). Other quoted shapes keep two args.

Run: python3 -I scripts/test_inline_ability_args.py
"""

import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

from mtg_ast import Activated, Static  # noqa: E402
import parser as P  # noqa: E402
from parser import parse_card  # noqa: E402

P.load_extensions()
fails = []


def inline(name, text, tl):
    ast = parse_card({"name": name, "oracle_text": text, "type_line": tl,
                      "mana_cost": "{1}", "layout": "normal"})
    for a in ast.abilities:
        if isinstance(a, Static) and a.modification and a.modification.kind in (
                "aura_inline_ability", "equip_inline_ability"):
            return a.modification.args
    return None


args = inline("Psionic Gift", "Enchant creature\nEnchanted creature has \"{T}: This creature "
              "deals 1 damage to any target.\"", "Enchantment — Aura")
if not (args and len(args) == 3 and isinstance(args[2], Activated) and args[2].cost.tap):
    fails.append(f"Psionic Gift: {args!r}")
args = inline("Heavy Arbalest", "Equipped creature doesn't untap during its controller's untap "
              "step.\nEquipped creature has \"{T}: This creature deals 2 damage to any target.\"\n"
              "Equip {4}", "Artifact — Equipment")
if not (args and len(args) == 3 and isinstance(args[2], Activated)):
    fails.append(f"Heavy Arbalest: {args!r}")
args = inline("Clawing Torment", "Enchant artifact or creature\nAs long as enchanted permanent is a "
              "creature, it gets -1/-1 and can't block.\nEnchanted permanent has \"At the beginning "
              "of your upkeep, you lose 1 life.\"", "Enchantment — Aura")
if args is not None and len(args) != 2:
    fails.append(f"Clawing Torment (triggered) gained a third arg: {args!r}")

for f in fails:
    print("  FAIL", f)
if fails:
    sys.exit(1)
print("all passed")
