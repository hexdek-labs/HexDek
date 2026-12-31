#!/usr/bin/env python3
"""Master of Cruelties exports its attack trigger as typed parts.

"Whenever this creature attacks a player and isn't blocked, that player's
life total becomes 1. This creature assigns no combat damage this combat."
Before: a junk type_change effect on an attack_player trigger plus a
per_card stub with no engine handler. Now: attack_unblocked trigger, a
SetLife on "that player", and the second sentence as a typed spell-effect
static the engine resolves as part of the trigger.

Run: python3 -I scripts/test_master_of_cruelties.py
"""

import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

from mtg_ast import Modification, SetLife, Static, Triggered  # noqa: E402
import parser as P  # noqa: E402

P.load_extensions()

ast = P.parse_card({
    "name": "Master of Cruelties",
    "oracle_text": "First strike, deathtouch\nThis creature can only attack alone.\n"
                   "Whenever this creature attacks a player and isn't blocked, that player's "
                   "life total becomes 1. This creature assigns no combat damage this combat.",
    "type_line": "Creature — Demon", "mana_cost": "{3}{B}{R}", "layout": "normal"})

fails = []
trig = [a for a in ast.abilities if isinstance(a, Triggered)]
if not (len(trig) == 1 and trig[0].trigger.event == "attack_unblocked"):
    fails.append(f"trigger: {trig!r}")
elif not (isinstance(trig[0].effect, SetLife) and trig[0].effect.amount == 1
          and trig[0].effect.target.base == "that_player"):
    fails.append(f"effect: {trig[0].effect!r}")
tail = [a for a in ast.abilities if isinstance(a, Static) and a.modification
        and a.modification.kind == "typed_spell_effect"]
if not (tail and isinstance(tail[0].modification.args[0], Modification)
        and tail[0].modification.args[0].kind == "no_combat_damage_this_turn"):
    fails.append(f"second sentence: {tail!r}")
if any((getattr(a, "raw", "") or "").startswith("<") for a in ast.abilities):
    fails.append("still exports a per-card placeholder")

for f in fails:
    print("  FAIL", f)
if fails:
    sys.exit(1)
print("all passed")
