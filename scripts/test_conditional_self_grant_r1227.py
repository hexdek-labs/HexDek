#!/usr/bin/env python3
"""#1227 regression — an ability-word static that grants its own permanent a
quoted activated ability is exported as that activated ability, at its real
cost, carrying the ability word.

Inline Scryfall-shaped fixtures, no corpus. Exits non-zero on failure.

What this pins:
  * Possessed Aven: the granted "{2}{B}, {T}: Destroy target blue creature."
    becomes an Activated with mana {2}{B}, tap, and "threshold - ..." in
    Cost.extra (the shape the engine's ability-word gate reads), and the
    +1/+1 / "is black" part stays a separate threshold Static. Before the fix
    parse_activated cut the text at the ':' inside the quote, so the whole
    static became a free, unconditional destroy.
  * A tap-only grant (Repentant Vampire) and a grant with no other static
    part both work.
  * An "as long as" grant WITHOUT an ability word the engine can check is
    left alone (the engine refuses it outright) rather than emitted as an
    ability that would work unconditionally.
  * A grant to another object ("enchanted creature has ...") is not touched.

Run: python3 -I scripts/test_conditional_self_grant_r1227.py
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


def card(name, text, type_line="Creature - Horror"):
    return {"name": name, "oracle_text": text, "type_line": type_line,
            "mana_cost": "{2}{U}{U}", "layout": "normal"}


def acts(ast):
    return [a for a in ast.abilities if isinstance(a, Activated)]


def mana(a):
    return [s.raw for s in (a.cost.mana.symbols if a.cost.mana else ())]


print("Possessed Aven")
ast = parse_card(card(
    "Possessed Aven",
    "Flying\nThreshold — As long as there are seven or more cards in your "
    "graveyard, this creature gets +1/+1, is black, and has \"{2}{B}, {T}: "
    "Destroy target blue creature.\""))
a = acts(ast)
check("exactly one Activated", len(a) == 1, repr(a))
if a:
    a = a[0]
    check("real mana cost {2}{B}", mana(a) == ["{2}", "{b}"], mana(a))
    check("tap cost", a.cost.tap is True)
    check("threshold label in Cost.extra",
          bool(a.cost.extra) and a.cost.extra[0].startswith("threshold - "),
          repr(a.cost.extra))
    check("no 'as long as' left in the cost",
          not any("as long as" in e for e in a.cost.extra), repr(a.cost.extra))
    check("effect is the destroy", type(a.effect).__name__ == "Destroy",
          type(a.effect).__name__)
statics = [s for s in ast.abilities if isinstance(s, Static)]
check("threshold static kept for +1/+1 and is black",
      any(s.condition is not None and s.condition.kind == "threshold"
          and "+1/+1" in (s.raw or "") for s in statics),
      repr(statics))
check("fully parsed", ast.fully_parsed, repr(ast.parse_errors))

print("Repentant Vampire (tap-only grant)")
ast = parse_card(card(
    "Repentant Vampire",
    "Threshold — As long as there are seven or more cards in your "
    "graveyard, this creature is white and has \"{T}: Destroy target black "
    "creature.\""))
a = acts(ast)
check("one Activated", len(a) == 1, repr(a))
if a:
    check("tap, no mana", a[0].cost.tap and not mana(a[0]), repr(a[0].cost))
    check("threshold label", a[0].cost.extra[0] == "threshold - {t}",
          repr(a[0].cost.extra))

print("Grant with no other static part")
ast = parse_card(card(
    "Test Grant",
    "Hellbent — As long as you have no cards in hand, this creature has "
    "\"{B}: Regenerate this creature.\""))
a = acts(ast)
check("one Activated, hellbent-labelled", len(a) == 1
      and a[0].cost.extra[0] == "hellbent - {b}", repr(a))
check("no stray Static", not any(isinstance(x, Static) for x in ast.abilities),
      repr(ast.abilities))

print("Unlabelled condition is left to the engine's refusal")
ast = parse_card(card(
    "Villainous Ogre",
    "As long as you control a Demon, this creature has \"{B}: Regenerate "
    "this creature.\""))
a = acts(ast)
check("not emitted as a clean activated ability",
      all(any("as long as" in e for e in x.cost.extra) for x in a), repr(a))

print("Grant to another object is untouched")
ast = parse_card(card(
    "Test Aura",
    "Threshold — As long as there are seven or more cards in your "
    "graveyard, enchanted creature has \"{T}: Draw a card.\"",
    type_line="Enchantment - Aura"))
a = acts(ast)
check("no threshold-labelled self grant",
      not any(x.cost.extra and x.cost.extra[0] == "threshold - {t}" for x in a),
      repr(a))

if FAILURES:
    print(f"\n{len(FAILURES)} failure(s)")
    sys.exit(1)
print("\nall passed")
