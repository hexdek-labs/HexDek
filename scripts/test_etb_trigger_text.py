#!/usr/bin/env python3
"""Elesh Norn, Mother of Machines exports its two enter-trigger statics as text.

Before: a per_card stub with two custom placeholders and no engine handler.
Now: the generic parse keeps both statics as text the engine reads
(gameengine/etb_trigger_text.go); the "Permanents entering don't cause
abilities of permanents your opponents control to trigger" sentence, which
the generic grammar dropped as a parse error, gets a partial_final rule.

Run: python3 -I scripts/test_etb_trigger_text.py
"""

import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

from mtg_ast import Static  # noqa: E402
import parser as P  # noqa: E402

P.load_extensions()

ast = P.parse_card({
    "name": "Elesh Norn, Mother of Machines",
    "oracle_text": "Vigilance\nIf a permanent entering causes a triggered ability of a permanent you control to "
                   "trigger, that ability triggers an additional time.\nPermanents entering don't cause abilities "
                   "of permanents your opponents control to trigger.",
    "type_line": "Legendary Creature — Phyrexian Praetor", "mana_cost": "{4}{W}", "layout": "normal"})

fails = []
if ast.parse_errors:
    fails.append(f"parse errors: {ast.parse_errors!r}")
raws = [a.raw for a in ast.abilities if isinstance(a, Static)]
if "if a permanent entering causes a triggered ability of a permanent you control to trigger, that ability triggers an additional time" not in raws:
    fails.append(f"no doubler static: {raws!r}")
if "permanents entering don't cause abilities of permanents your opponents control to trigger" not in raws:
    fails.append(f"no stopper static: {raws!r}")
if any(getattr(a, "modification", None) and a.modification.kind == "custom" for a in ast.abilities):
    fails.append("still a placeholder")

if fails:
    print("FAIL\n" + "\n".join(fails))
    sys.exit(1)
print("ok")
