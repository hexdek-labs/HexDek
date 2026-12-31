#!/usr/bin/env python3
"""'<creatures / a creature type> you control have "<ability>"' exports as
a group_quoted_ability_grant carrying the parsed ability (the engine gives
it to the group), not as the parsed_tail the tribal-static catch-all
(partial_final._tribal_static) made of it. A line that also does
something else keeps its parsed_tail.

Run: python3 -I scripts/test_group_quoted_grant_tribal.py
"""

import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

from mtg_ast import Activated, Static, Triggered  # noqa: E402
import parser as P  # noqa: E402
from parser import parse_card  # noqa: E402

P.load_extensions()
fails = []


def statics(name, text, tl="Enchantment"):
    ast = parse_card({"name": name, "oracle_text": text, "type_line": tl,
                      "mana_cost": "{1}", "layout": "normal"})
    return [a for a in ast.abilities if isinstance(a, Static)]


def grant(st):
    if st.modification is None or st.modification.kind != "group_quoted_ability_grant":
        return None
    return [a for a in st.modification.args if isinstance(a, (Activated, Triggered))]


s = statics("Phenax Test", 'Creatures you control have "{T}: Target player mills X cards, '
            'where X is this creature\'s toughness."')
g = grant(s[0]) if s else None
if not (g and isinstance(g[0], Activated)):
    fails.append(f"creatures you control have {{T}}: {s!r}")

s = statics("Retaliation Test", 'Creatures you control have "Whenever this creature becomes '
            'blocked by a creature, this creature gets +1/+1 until end of turn."')
g = grant(s[0]) if s else None
if not (g and isinstance(g[0], Triggered)):
    fails.append(f"creatures you control have a trigger: {s!r}")

s = statics("Sachi Test", 'Shamans you control have "{T}: Add {G}{G}."', "Legendary Creature — Snake Shaman")
if not (s and grant(s[0])):
    fails.append(f"a creature type you control: {s!r}")

s = statics("Peacock Test", 'Artifacts you control are Clues in addition to their other types and '
            'have "{2}, Sacrifice this artifact: Draw a card."')
if not (s and s[0].modification.kind == "parsed_tail"):
    fails.append(f"a line that also changes types kept its parsed_tail: {s!r}")

s = statics("Path Test", 'Eldrazi you control have "{T}: Add one mana of any color."')
if not (s and s[0].modification.kind == "parsed_tail"):
    fails.append(f"a subject the grant reader doesn't take kept its parsed_tail: {s!r}")

for f in fails:
    print("  FAIL", f)
if fails:
    sys.exit(1)
print("all passed")
