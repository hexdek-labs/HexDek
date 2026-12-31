#!/usr/bin/env python3
"""Whip of Erebos exports its abilities as typed parts.

Before: a per_card stub with one custom placeholder and no engine handler,
so the lifelink grant and the reanimation ability did nothing. Now the
generic parse reads the card: the lifelink grant, the {2}{B}{B}, {T}
reanimate ability, "it gains haste", and "exile it" with its "at the
beginning of the next end step" marker (the engine joins the two into a
delayed trigger, delayed_rider.go).

Run: python3 -I scripts/test_whip_of_erebos.py
"""

import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

from mtg_ast import Activated, Reanimate, Static  # noqa: E402
import parser as P  # noqa: E402

P.load_extensions()

ast = P.parse_card({
    "name": "Whip of Erebos",
    "oracle_text": "Creatures you control have lifelink.\n{2}{B}{B}, {T}: Return target creature card from your "
                   "graveyard to the battlefield. It gains haste. Exile it at the beginning of the next end step. "
                   "If it would leave the battlefield, exile it instead of putting it anywhere else. Activate only "
                   "as a sorcery.",
    "type_line": "Legendary Enchantment Artifact", "mana_cost": "{2}{B}{B}", "layout": "normal"})

fails = []
kinds = [a.modification.kind for a in ast.abilities if isinstance(a, Static) and a.modification]
if "custom" in kinds:
    fails.append(f"still a placeholder: {kinds!r}")
if "keyword_grant" not in kinds:
    fails.append(f"no lifelink grant: {kinds!r}")
act = [a for a in ast.abilities if isinstance(a, Activated)]
if not (act and isinstance(act[0].effect, Reanimate) and act[0].cost.tap):
    fails.append(f"activated: {act!r}")
if "delayed_trigger" not in kinds or "typed_spell_effect" not in kinds:
    fails.append(f"no exile-at-end-step parts: {kinds!r}")
if ast.parse_errors:
    fails.append(f"parse errors: {ast.parse_errors!r}")

if fails:
    print("FAIL\n" + "\n".join(fails))
    sys.exit(1)
print("ok")
