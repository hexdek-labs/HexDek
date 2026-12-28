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

# A clean parse that brings in a high-impact node does not win: the grammar
# reads Golden Argosy's "exile each creature that crewed it this turn" as
# "exile each creature" and Zimone's Hypothesis as "return each creature",
# far worse than the inert stub.
for name, oracle, type_line in (
    ("Golden Argosy",
     "Whenever Golden Argosy attacks, exile each creature that crewed it this turn. Return them to the "
     "battlefield tapped under their owner's control at the beginning of the next end step.\nCrew 1 "
     "(Tap any number of creatures you control with total power 1 or more: This Vehicle becomes an "
     "artifact creature until end of turn.)",
     "Legendary Artifact — Vehicle"),
    ("Zimone's Hypothesis",
     "You may put a +1/+1 counter on a creature. Then choose odd or even. Return each creature with "
     "power of the chosen quality to its owner's hand. (Zero is even.)",
     "Instant"),
):
    ast = P.parse_card({"name": name, "oracle_text": oracle, "type_line": type_line,
                        "mana_cost": "{4}", "layout": "normal"})
    check(name in P.PER_CARD_HANDLERS, f"{name} is no longer a long-tail card; pick another fixture")
    check(stubs(ast) and not markers(ast) and len(ast.abilities) == len(stubs(ast)),
          f"{name}: want the stub alone (high-impact parse refused), got {ast.abilities}")

# per_card.py placeholder-only stubs yield only to a FULLY typed parse.
def per_card(ast, prefix):
    return [a for a in ast.abilities if (getattr(a, "raw", "") or "").startswith(prefix)]


bulk = P.parse_card({
    "name": "Bulk Up",
    "oracle_text": "Double target creature's power until end of turn.\nFlashback {4}{R}{R} (You may cast "
                   "this card from your graveyard for its flashback cost. Then exile it.)",
    "type_line": "Instant", "mana_cost": "{1}{R}", "layout": "normal",
})
check("Bulk Up" in P.PER_CARD_HANDLERS, "Bulk Up is no longer a per_card.py card; pick another fixture")
check(per_card(bulk, "<yield:per-card:") and not per_card(bulk, "<per-card:")
      and len(bulk.abilities) > len(per_card(bulk, "<yield:per-card:")),
      f"Bulk Up: want the typed grammar plus <yield:per-card:> markers, got {bulk.abilities}")

# Mages' Contest: the grammar parses it without error but only into
# residual text, so the snowflake stub stays.
contest = P.parse_card({
    "name": "Mages' Contest",
    "oracle_text": "You and target spell's controller bid life. You start the bidding with a bid of 1. In "
                   "turn order, each player may top the high bid. The bidding ends if the high bid stands. "
                   "The high bidder loses life equal to the high bid. If you win the bidding, counter that spell.",
    "type_line": "Instant", "mana_cost": "{1}{R}{R}", "layout": "normal",
})
check(per_card(contest, "<per-card:") and len(per_card(contest, "<per-card:")) == len(contest.abilities),
      f"Mages' Contest: want the stub alone, got {contest.abilities}")

# Season of the Bold: a typed parse that flattens its {P} modes into one
# list (no Choice) would run every mode; the stub stays.
season = P.parse_card({
    "name": "Season of the Bold",
    "oracle_text": "Choose up to five {P} worth of modes. You may choose the same mode more than once.\n"
                   "{P} — Create a tapped Treasure token.\n{P}{P} — Exile the top two cards of your library. "
                   "Until the end of your next turn, you may play them.\n{P}{P}{P} — Until the end of your "
                   "next turn, whenever you cast a spell, Season of the Bold deals 2 damage to up to one "
                   "target creature.",
    "type_line": "Sorcery", "mana_cost": "{3}{R}{R}", "layout": "normal",
})
check(per_card(season, "<per-card:") and len(per_card(season, "<per-card:")) == len(season.abilities),
      f"Season of the Bold: want the stub alone (modes not kept as a Choice), got {season.abilities}")

# Deep Analysis: its handler mixes a typed part with a stub; never yielded.
deep = P.parse_card({
    "name": "Deep Analysis",
    "oracle_text": "Target player draws two cards.\nFlashback—{1}{U}, Pay 3 life. (You may cast this card "
                   "from your graveyard for its flashback cost. Then exile it.)",
    "type_line": "Sorcery", "mana_cost": "{3}{U}", "layout": "normal",
})
check(per_card(deep, "<per-card:") and not per_card(deep, "<yield:"),
      f"Deep Analysis: want the handler's AST unchanged, got {deep.abilities}")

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
