#!/usr/bin/env python3
"""grant_abilities — "<subject> gets +N/+M and gains <keywords> and
"<ability>" until end of turn" exports one grant_abilities node whose
quoted abilities are parsed like any printed ability.

Inline Scryfall-shaped fixtures, no corpus. Exits non-zero on failure.

What this pins:
  * Showstopper (leading "until end of turn,", group subject, quoted
    dies trigger) and Lightning Volley (quoted {T} ability).
  * Rabid Attack ("any number of target creatures you control each get
    +1/+0 and gain ...") keeps the P/T delta on the same node.
  * Hunter's Prowess (trailing "until end of turn", keyword + quote).
  * A static inside the quotes, or a subject outside the grammar,
    declines: the sentence stays a residual instead of a half-read grant.

Run: python3 -I scripts/test_grant_abilities_eot.py
"""

import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

from mtg_ast import Activated, Modification, Static, Triggered  # noqa: E402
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


def grant_node(name, text, type_line="Instant"):
    ast = parse_card({"name": name, "oracle_text": text, "type_line": type_line,
                      "mana_cost": "{1}", "layout": "normal"})
    for ab in ast.abilities:
        eff = None
        if isinstance(ab, Static) and ab.modification is not None and ab.modification.args:
            eff = ab.modification.args[0]
        elif isinstance(ab, (Triggered, Activated)):
            eff = ab.effect
        if isinstance(eff, Modification) and eff.kind == "grant_abilities":
            return eff
    return None


print("Showstopper")
g = grant_node("Showstopper", 'Until end of turn, creatures you control gain "When this '
               'creature dies, it deals 2 damage to target creature an opponent controls."')
check("grant_abilities node", g is not None)
if g:
    f, dur, p, t, kws, abil, texts = g.args
    check("group subject", f.base == "creature" and f.quantifier == "all" and f.you_control, repr(f))
    check("until end of turn", dur == "until_end_of_turn")
    check("dies trigger parsed", len(abil) == 1 and isinstance(abil[0], Triggered)
          and abil[0].trigger.event == "die", repr(abil))

print("Lightning Volley")
g = grant_node("Lightning Volley", 'Until end of turn, creatures you control gain "{T}: '
               'This creature deals 1 damage to any target."')
check("{T} ability parsed", g is not None and isinstance(g.args[5][0], Activated)
      and g.args[5][0].cost.tap, repr(g))

print("Rabid Attack")
g = grant_node("Rabid Attack", 'Until end of turn, any number of target creatures you control '
               'each get +1/+0 and gain "When this creature dies, draw a card."')
check("P/T on the node", g is not None and (g.args[2], g.args[3]) == (1, 0), repr(g))
check("up to any number, targeted", g is not None and g.args[0].quantifier == "up_to_n"
      and g.args[0].targeted, repr(g and g.args[0]))

print("Hunter's Prowess")
g = grant_node("Hunter's Prowess", 'Until end of turn, target creature gets +3/+3 and gains '
               'trample and "Whenever this creature deals combat damage to a player, draw '
               'that many cards."', "Sorcery")
check("keyword kept", g is not None and g.args[4] == ("trample",), repr(g))
g = P._grant_abilities_eot('target creature gets +2/+0 and gains "when this creature dies, '
                           'draw a card." until end of turn')
check("trailing until end of turn", g is not None and g.args[2] == 2, repr(g))

print("declines")
check("static inside the quotes", grant_node("Garruk Test", 'Until end of turn, creatures you '
      'control gain "You may have this creature assign its combat damage as though it '
      'weren\'t blocked."') is None)
check("subject outside the grammar", grant_node("Outlaw Test", 'Until end of turn, outlaw '
      'creatures you control gain "{T}: This creature deals 1 damage to any target."') is None)

if FAILURES:
    print(f"\n{len(FAILURES)} failure(s)")
    sys.exit(1)
print("\nall passed")
