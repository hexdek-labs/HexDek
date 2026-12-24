#!/usr/bin/env python3
"""#1256 regression — a line that grants a quoted activated ability to
something else is not exported as an activated ability of the granting card.

Inline Scryfall-shaped fixtures, no corpus. Exits non-zero on failure.

What this pins:
  * Blazing Torch: 'Equipped creature has "{T}, Sacrifice Blazing Torch:
    Blazing Torch deals 2 damage to any target."' Before the fix
    parse_activated cut the line at the ':' inside the quote, so the grant
    subject landed in Cost.extra of an Activated on the Torch itself (an
    unattached Torch could shoot). It is now the equip grant Static.
  * Aura, sliver and token-maker shapes do the same.
  * No Activated anywhere carries a double quote in its cost.
  * A real activated ability whose EFFECT grants a quoted ability still
    parses as an Activated with its real cost.
  * #1227's ability-word self-grant (Possessed Aven) is unaffected.

Run: python3 -I scripts/test_quoted_grant_split_r1256.py
"""

import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

from mtg_ast import Activated, Static  # noqa: E402
import parser as P  # noqa: E402
from parser import parse_card  # noqa: E402

P.load_extensions()

FAILURES = []


def check(label, cond, detail=""):
    if cond:
        print(f"  PASS  {label}")
    else:
        print(f"  FAIL  {label}  {detail}")
        FAILURES.append(label)


def card(name, text, type_line):
    return {"name": name, "oracle_text": text, "type_line": type_line,
            "mana_cost": "{1}", "layout": "normal"}


def acts(ast):
    return [a for a in ast.abilities if isinstance(a, Activated)]


def quoted_costs(ast):
    return [a for a in acts(ast) if any('"' in e for e in (a.cost.extra or ()))]


def static_kinds(ast):
    return [s.modification.kind for s in ast.abilities
            if isinstance(s, Static) and s.modification is not None]


CASES = [
    ("Blazing Torch",
     "Equipped creature can't be blocked by Vampires or Zombies.\n"
     "Equipped creature has \"{T}, Sacrifice Blazing Torch: Blazing Torch "
     "deals 2 damage to any target.\"\nEquip {1}",
     "Artifact — Equipment", "equip_inline_ability"),
    ("Abundant Growth",
     "Enchant land\nWhen this Aura enters, draw a card.\n"
     "Enchanted land has \"{T}: Add one mana of any color.\"",
     "Enchantment — Aura", "aura_inline_ability"),
    ("Acidic Sliver",
     "All Slivers have \"{2}, Sacrifice this permanent: This permanent "
     "deals 2 damage to any target.\"",
     "Creature — Sliver", "group_quoted_ability_grant"),
    ("Gleam of Authority",
     "Enchant creature\nEnchanted creature gets +1/+1 for each +1/+1 counter "
     "on other creatures you control.\nEnchanted creature has vigilance and "
     "\"{W}, {T}: Bolster 1.\"",
     "Enchantment — Aura", None),
]

for name, text, tl, want_kind in CASES:
    print(name)
    ast = parse_card(card(name, text, tl))
    check("no Activated with a quote in its cost", not quoted_costs(ast),
          repr(quoted_costs(ast)))
    check("no Activated on the granting card", not acts(ast), repr(acts(ast)))
    if want_kind:
        check(f"exports a {want_kind} Static", want_kind in static_kinds(ast),
              repr(static_kinds(ast)))

print("Effect-side quote keeps the real activated ability")
ast = parse_card(card(
    "Test Granter",
    "{2}, {T}: Target creature gains \"{T}: Draw a card\" until end of turn.",
    "Artifact"))
a = acts(ast)
check("one Activated", len(a) == 1, repr(a))
if a:
    syms = [s.raw for s in (a[0].cost.mana.symbols if a[0].cost.mana else ())]
    check("real cost {2}, {T}", syms == ["{2}"] and a[0].cost.tap,
          repr(a[0].cost))

print("#1227 ability-word self-grant unaffected")
ast = parse_card(card(
    "Possessed Aven",
    "Flying\nThreshold — As long as there are seven or more cards in your "
    "graveyard, this creature gets +1/+1, is black, and has \"{2}{B}, {T}: "
    "Destroy target blue creature.\"",
    "Creature — Bird Horror"))
a = acts(ast)
check("one threshold-labelled Activated", len(a) == 1
      and a[0].cost.extra[0].startswith("threshold - "), repr(a))

if FAILURES:
    print(f"\n{len(FAILURES)} failure(s)")
    sys.exit(1)
print("\nall passed")
