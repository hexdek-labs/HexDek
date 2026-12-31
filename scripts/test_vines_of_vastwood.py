#!/usr/bin/env python3
"""Vines of Vastwood exports from the generic parse instead of a stub.

Before: a per_card stub with one custom placeholder and no engine handler.
Now: kicker, the "can't be the target of spells or abilities your opponents
control this turn" sentence (read by the engine,
residual_cant_be_targeted.go) and the kicked +4/+4 gate.

Run: python3 -I scripts/test_vines_of_vastwood.py
"""

import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

from mtg_ast import Keyword, Static  # noqa: E402
import parser as P  # noqa: E402

P.load_extensions()

ast = P.parse_card({
    "name": "Vines of Vastwood",
    "oracle_text": "Kicker {G} (You may pay an additional {G} as you cast this spell.)\nTarget creature can't be "
                   "the target of spells or abilities your opponents control this turn. If this spell was kicked, "
                   "that creature gets +4/+4 until end of turn.",
    "type_line": "Instant", "mana_cost": "{G}", "layout": "normal"})

fails = []
if ast.parse_errors:
    fails.append(f"parse errors: {ast.parse_errors!r}")
if not any(isinstance(a, Keyword) and a.name == "kicker" for a in ast.abilities):
    fails.append("no kicker")
raws = [a.raw for a in ast.abilities if isinstance(a, Static)]
if "target creature can't be the target of spells or abilities your opponents control this turn" not in raws:
    fails.append(f"no targeting sentence: {raws!r}")
if any(getattr(a, "modification", None) and a.modification.kind == "custom" for a in ast.abilities):
    fails.append("still a placeholder")

if fails:
    print("FAIL\n" + "\n".join(fails))
    sys.exit(1)
print("ok")
