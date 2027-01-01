#!/usr/bin/env python3
"""Forbidden Orchard and Zhur-Taa Druid export from the generic parse.

Before: per_card stubs (custom placeholders, no engine handler), so the
mana ability and the "whenever you tap this ... for mana" trigger did
nothing. Now: a typed add_mana ability and a Triggered node with event
self_tapped_for_mana (niche_triggers.py).

Run: python3 -I scripts/test_self_tapped_for_mana.py
"""

import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

from mtg_ast import Activated, Triggered  # noqa: E402
import parser as P  # noqa: E402

P.load_extensions()

fails = []
for name, text, typ in [
    ("Forbidden Orchard", "{T}: Add one mana of any color.\nWhenever you tap this land for mana, target opponent creates a 1/1 colorless Spirit creature token.", "Land"),
    ("Zhur-Taa Druid", "{T}: Add {G}.\nWhenever you tap this creature for mana, it deals 1 damage to each opponent.", "Creature — Human Druid"),
]:
    ast = P.parse_card({"name": name, "oracle_text": text, "type_line": typ, "mana_cost": "", "layout": "normal"})
    if ast.parse_errors:
        fails.append(f"{name}: parse errors {ast.parse_errors!r}")
    acts = [a for a in ast.abilities if isinstance(a, Activated)]
    trigs = [a for a in ast.abilities if isinstance(a, Triggered)]
    if len(acts) != 1 or getattr(acts[0].effect, "kind", "") != "add_mana":
        fails.append(f"{name}: mana ability {acts!r}")
    if len(trigs) != 1 or trigs[0].trigger.event != "self_tapped_for_mana":
        fails.append(f"{name}: trigger {trigs!r}")

if fails:
    print("FAIL\n" + "\n".join(fails))
    sys.exit(1)
print("ok")
