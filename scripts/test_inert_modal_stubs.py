#!/usr/bin/env python3
"""Modal spells whose per-card Python stub wrote custom slugs no engine
handler reads (inert cards) export their modes instead: Extract the Truth,
Megaton's Fate, Titania's Command, Archdruid's Charm, Scout the City, Dai Li
Indoctrination. A named mode ("Disarm — ...") loses its name.

Run: python3 -I scripts/test_inert_modal_stubs.py
"""

import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

from mtg_ast import Static  # noqa: E402
import parser as P  # noqa: E402
from parser import parse_card  # noqa: E402

P.load_extensions()
cards = {
    "Extract the Truth": "Choose one —\n• Target opponent reveals their hand. You may choose a creature, enchantment, or "
                         "planeswalker card from it. That player discards that card.\n• Target opponent sacrifices an "
                         "enchantment of their choice.",
    "Megaton's Fate": "Choose one —\n• Disarm — Destroy target artifact. Create four Treasure tokens.\n• Detonate — "
                      "Megaton's Fate deals 8 damage to each creature. Each player gets four rad counters.",
    "Scout the City": "Choose one —\n• Look Around — Mill three cards. You may put a permanent card from among them into "
                      "your hand. You gain 3 life.\n• Bring Down — Destroy target creature with flying.",
}
fails = []
for name, text in cards.items():
    ast = parse_card({"name": name, "oracle_text": text, "type_line": "Sorcery", "mana_cost": "{1}", "layout": "normal"})
    kinds = [a.modification.kind for a in ast.abilities if isinstance(a, Static) and a.modification]
    if "custom" in kinds:
        fails.append(f"{name}: still a custom placeholder")
    choices = [a.modification.args[0] for a in ast.abilities if isinstance(a, Static) and a.modification
               and a.modification.kind in ("typed_spell_effect", "spell_effect") and a.modification.args]
    s = repr([getattr(c, "options", c) for c in choices])
    for name_word in ("disarm -", "detonate -", "look around -", "bring down -"):
        if name_word in s.lower():
            fails.append(f"{name}: mode name {name_word!r} kept in the mode text")
for f in fails:
    print("FAIL:", f)
print("ok" if not fails else f"{len(fails)} failure(s)")
sys.exit(1 if fails else 0)
