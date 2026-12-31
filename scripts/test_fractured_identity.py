#!/usr/bin/env python3
"""Fractured Identity exports from the generic parse instead of a stub.

Before: a per_card stub with one custom placeholder and no engine handler.
Now: "exile target nonland permanent" and "each player other than its
controller creates a token that's a copy of it" (a spell sentence the
engine reads, residual_others_copy_token.go).

Run: python3 -I scripts/test_fractured_identity.py
"""

import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

from mtg_ast import Static  # noqa: E402
import parser as P  # noqa: E402

P.load_extensions()

ast = P.parse_card({
    "name": "Fractured Identity",
    "oracle_text": "Exile target nonland permanent. Each player other than its controller creates a token that's a copy of it.",
    "type_line": "Sorcery", "mana_cost": "{3}{W}{U}", "layout": "normal"})

fails = []
if ast.parse_errors:
    fails.append(f"parse errors: {ast.parse_errors!r}")
raws = [a.raw for a in ast.abilities if isinstance(a, Static)]
if raws != ["exile target nonland permanent", "each player other than its controller creates a token that's a copy of it"]:
    fails.append(f"statics: {raws!r}")

if fails:
    print("FAIL\n" + "\n".join(fails))
    sys.exit(1)
print("ok")
