#!/usr/bin/env python3
"""r179 regression — a for_each condition carries its body clause.

Inline Scryfall-shaped fixtures, no corpus. Exits non-zero on failure.

WHY THIS CHANGE EXISTS. `for_each` was the largest unhandled condition kind
in live play (715,375 census hits over 163,811 games; 268 AST nodes). An
earlier attempt to implement it as repeat-N classified 65 nodes "safe" by
grepping the AST body for the phrase "that player" -- a phrase the parser
never wrote into the body. The classification was worthless and the fix was
correctly killed.

The body text WAS available all along, just not on the node the engine gates
on. So both for_each emitters now put the body clause verbatim on the
Condition as args[1]. That is what lets the engine ask "does this body
reference the element I am iterating?" of the AST instead of of the oracle
text.

What this pins, and why each case is here:
  * The effect-level emitter ("for each X, <effect>." mid-card) carries the
    body. 115 of the 268 nodes take this path and it is the one that loses
    the referent entirely -- the parsed body Filter drops "that player
    controls".
  * The statement-level emitter (orphan rider) carries it too, so a consumer
    reading the CONDITION does not have to go find the sibling Modification.
    153 nodes take this path.
  * args[0] is UNCHANGED and still the set clause. cmd/hexdek-thor's
    detectForEach reads args[0] only; the change has to be purely additive or
    it breaks the scaffold generator.
  * A body carrying an element referent round-trips that referent. This is
    the case the whole change exists for: if the text arrives stripped, the
    engine's anaphor gate reads clean on a node that needs a binding and the
    engine hands out a WRONG answer where it used to hand out a visible
    no-op.
  * for_each_rider's own args are untouched.

Run: python3 -I scripts/test_for_each_body_binding_r179.py
"""

import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

import parser as P  # noqa: E402
from mtg_ast import Condition  # noqa: E402

P.load_extensions()

FAILURES = []


def fail(msg):
    FAILURES.append(msg)
    print("FAIL: %s" % msg)


def card(name, oracle, type_line="Creature — Test", mana="{2}{G}"):
    return {
        "name": name,
        "oracle_text": oracle,
        "type_line": type_line,
        "mana_cost": mana,
        "cmc": 3.0,
        "colors": ["G"],
    }


def for_each_conditions(ast):
    """Every Condition node with kind == 'for_each', anywhere in the AST."""
    found = []

    def walk(n):
        if isinstance(n, Condition):
            if n.kind == "for_each":
                found.append(n)
            return
        if hasattr(n, "__dataclass_fields__"):
            for f in n.__dataclass_fields__:
                walk(getattr(n, f))
        elif isinstance(n, (list, tuple)):
            for x in n:
                walk(x)

    walk(ast)
    return found


def check(label, oracle, want_set, want_body_substr, name="Probe"):
    ast = P.parse_card(card(name, oracle))
    conds = for_each_conditions(ast)
    if not conds:
        fail("%s: no for_each condition emitted for %r" % (label, oracle))
        return None
    c = conds[0]
    if len(c.args) < 1 or want_set not in str(c.args[0]).lower():
        fail("%s: args[0] = %r, expected the set clause to contain %r"
             % (label, c.args[:1], want_set))
        return c
    if len(c.args) < 2:
        fail("%s: condition carries NO body clause (args=%r). The engine's "
             "anaphor gate has nothing to read, so an element-referencing "
             "body would be accepted as safe." % (label, c.args))
        return c
    body = str(c.args[1]).lower()
    if want_body_substr not in body:
        fail("%s: args[1] = %r, expected it to contain %r"
             % (label, c.args[1], want_body_substr))
    return c


# -- 1. effect-level emitter. Bronzebeak Foragers' real shape: the body's
#       "that player controls" is dropped from the parsed Filter, and args[1]
#       is the only place it survives in the node.
check(
    "effect-level / element referent round-trips",
    "When this creature enters, for each opponent, exile up to one target "
    "nonland permanent that player controls.",
    want_set="opponent",
    want_body_substr="that player controls",
    name="Bronzebeak Probe",
)

# -- 2. effect-level, element-INDEPENDENT body. This is the shape the engine
#       is allowed to repeat N times, and the gate still needs to see the text
#       to prove there is no referent in it.
check(
    "effect-level / element-independent body",
    "At the beginning of your upkeep, for each creature you control that's a "
    "Wolf or a Werewolf, create a 2/2 green Wolf creature token.",
    want_set="wolf",
    want_body_substr="create a 2/2 green wolf creature token",
    name="Hollowhenge Probe",
)

# -- 3. statement-level orphan rider (153 nodes).
c = check(
    "statement-level rider",
    "When this creature enters, each opponent discards a card. For each "
    "opponent who can't, you draw a card.",
    want_set="opponent",
    want_body_substr="you draw a card",
    name="Refurbished Probe",
)

# -- 4. args[0] must still be the set clause ALONE. detectForEach in
#       cmd/hexdek-thor reads args[0] and nothing else.
ast = P.parse_card(card(
    "Brass Probe",
    "For each land you control, create a Treasure token.",
    type_line="Sorcery", mana="{6}{R}"))
conds = for_each_conditions(ast)
if not conds:
    fail("args[0] shape: no for_each condition emitted")
else:
    got = str(conds[0].args[0]).strip().lower()
    if got != "land you control":
        fail("args[0] = %r, want exactly 'land you control' (a widened args[0] "
             "would break cmd/hexdek-thor detectForEach)" % got)
    if len(conds[0].args) < 2 or "treasure" not in str(conds[0].args[1]).lower():
        fail("args[1] = %r, want the body clause" % (conds[0].args[1:],))

# -- 5. for_each_rider's own args are unchanged: (set, body).
for ab in getattr(ast, "abilities", []):
    mod = getattr(ab, "modification", None)
    if mod is not None and getattr(mod, "kind", "") == "for_each_rider":
        if len(mod.args) != 2:
            fail("for_each_rider args changed arity: %r" % (mod.args,))
        elif "you control" not in str(mod.args[0]).lower():
            fail("for_each_rider args[0] = %r, want the set clause" % (mod.args[0],))

if FAILURES:
    print("\n%d failure(s)" % len(FAILURES))
    sys.exit(1)
print("ok - for_each conditions carry their body clause")
