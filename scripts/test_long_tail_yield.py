#!/usr/bin/env python3
"""Long-tail stubs yield to the grammar.

scripts/extensions/long_tail_handlers.py replaced a card's whole AST with
one "<long-tail:slug>" custom static. The grammar now parses most of those
cards cleanly, so the exporter runs it first: a clean parse is exported
with the stub appended as a "<yield:...>" marker (astload/long_tail_yield.go
picks one),
and the stub alone is exported only when the grammar still fails.

Inline Scryfall-shaped fixtures, no corpus. Exits non-zero on failure.

Run: python3 -I scripts/test_long_tail_yield.py
"""

import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

from mtg_ast import Static  # noqa: E402
import parser as P  # noqa: E402

P.load_extensions()

FAILURES = []


def check(cond, msg):
    if not cond:
        FAILURES.append(msg)


def stubs(ast):
    return [a for a in ast.abilities if isinstance(a, Static) and (a.raw or "").startswith("<long-tail:")]


def markers(ast):
    return [a for a in ast.abilities if isinstance(a, Static) and (a.raw or "").startswith("<yield:long-tail:")]


# Lava Dart: the grammar parses both lines; the row keeps them and the stub.
lava = P.parse_card({
    "name": "Lava Dart",
    "oracle_text": "Lava Dart deals 1 damage to any target.\nFlashback—Sacrifice a Mountain. "
                   "(You may cast this card from your graveyard for its flashback cost. Then exile it.)",
    "type_line": "Instant", "mana_cost": "{R}", "layout": "normal",
})
check("Lava Dart" in P.PER_CARD_HANDLERS, "Lava Dart is no longer a long-tail card; pick another fixture")
check(len(markers(lava)) == 1 and not stubs(lava), f"Lava Dart: want the stub as a <yield:> marker, got {lava.abilities}")
check(len(lava.abilities) > 1, f"Lava Dart: the grammar's abilities were dropped: {lava.abilities}")
check(not lava.parse_errors, f"Lava Dart: parse errors {lava.parse_errors}")

# Savor the Moment: the grammar still leaves a clause unparsed; the stub wins.
savor = P.parse_card({
    "name": "Savor the Moment",
    "oracle_text": "Take an extra turn after this one. Skip the untap step of that turn.",
    "type_line": "Sorcery", "mana_cost": "{1}{U}{U}", "layout": "normal",
})
check(len(savor.abilities) == 1 and len(stubs(savor)) == 1,
      f"Savor the Moment: want the stub alone while the grammar fails, got {savor.abilities}")

# A card without a long-tail handler is untouched by the yield path.
bolt = P.parse_card({
    "name": "Lightning Bolt", "oracle_text": "Lightning Bolt deals 3 damage to any target.",
    "type_line": "Instant", "mana_cost": "{R}", "layout": "normal",
})
check(not stubs(bolt) and not markers(bolt) and bolt.abilities, f"Lightning Bolt: {bolt.abilities}")

if FAILURES:
    for f in FAILURES:
        print("FAIL:", f)
    sys.exit(1)
print("ok")
