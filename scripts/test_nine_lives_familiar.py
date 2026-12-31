#!/usr/bin/env python3
"""Nine-Lives Familiar exports from the generic parse instead of a stub.

Before: a per_card stub with one custom placeholder and no engine handler.
Now: "enters with eight revival counters on it if you cast it", the dies
trigger "if it had a revival counter on it, return it to the battlefield
with one fewer revival counter on it", and the "at the beginning of the
next end step" marker the engine joins to that trigger.

Run: python3 -I scripts/test_nine_lives_familiar.py
"""

import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

from mtg_ast import Static, Triggered  # noqa: E402
import parser as P  # noqa: E402

P.load_extensions()

ast = P.parse_card({
    "name": "Nine-Lives Familiar",
    "oracle_text": "This creature enters with eight revival counters on it if you cast it.\nWhen this creature "
                   "dies, if it had a revival counter on it, return it to the battlefield with one fewer revival "
                   "counter on it at the beginning of the next end step.",
    "type_line": "Creature — Cat", "mana_cost": "{1}{B}", "layout": "normal"})

fails = []
if ast.parse_errors:
    fails.append(f"parse errors: {ast.parse_errors!r}")
kinds = [a.modification.kind for a in ast.abilities if isinstance(a, Static) and a.modification]
if "custom" in kinds:
    fails.append(f"still a placeholder: {kinds!r}")
if "etb_with_counters" not in kinds or "delayed_trigger" not in kinds:
    fails.append(f"statics: {kinds!r}")
trig = [a for a in ast.abilities if isinstance(a, Triggered)]
if not (trig and trig[0].trigger.event == "die" and "one fewer revival counter" in trig[0].raw):
    fails.append(f"dies trigger: {trig!r}")

if fails:
    print("FAIL\n" + "\n".join(fails))
    sys.exit(1)
print("ok")
