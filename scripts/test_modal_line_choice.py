#!/usr/bin/env python3
"""A bare modal spell line ("choose one — • A ; • B") exports as a Choice,
not as the text of a "named ability" (parsed_tail) or an
inline_modal_with_bullets static: Rain of Rust, Tooth and Nail, Boros
Charm, Cryptic Command. "Whenever you cast a spell, choose up to one —"
exports its header as modal_header_typed (Hullbreaker Horror).

Run: python3 -I scripts/test_modal_line_choice.py
"""

import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

from mtg_ast import Choice, Keyword, Modification, Static, Triggered  # noqa: E402
import parser as P  # noqa: E402
from parser import parse_card  # noqa: E402

P.load_extensions()
fails = []


def spell_body(name, text, tl="Instant"):
    ast = parse_card({"name": name, "oracle_text": text, "type_line": tl,
                      "mana_cost": "{1}", "layout": "normal"})
    for a in ast.abilities:
        if isinstance(a, Static) and a.modification and a.modification.kind in ("typed_spell_effect", "spell_effect"):
            return a.modification.args[0]
    return None


cases = [
    ("Rain of Rust", "Choose one —\n• Destroy target artifact.\n• Destroy target land.\n"
     "Entwine {3}{R} (Choose both if you pay the entwine cost.)", 1, 2),
    ("Cryptic Command", "Choose two —\n• Counter target spell.\n• Return target permanent to its owner's hand.\n"
     "• Tap all creatures your opponents control.\n• Draw a card.", 2, 4),
    ("Boros Charm", "Choose one —\n• Boros Charm deals 4 damage to target player or planeswalker.\n"
     "• Permanents you control gain indestructible until end of turn.\n"
     "• Target creature gains double strike until end of turn.", 1, 3),
    ("Tooth and Nail", "Choose one —\n• Search your library for up to two creature cards, reveal them, put them into your hand, then shuffle.\n"
     "• Put up to two creature cards from your hand onto the battlefield.\n"
     "Entwine {2} (Choose both if you pay the entwine cost.)", 1, 2),
]
for name, text, pick, n in cases:
    b = spell_body(name, text, "Sorcery" if name == "Tooth and Nail" else "Instant")
    if not isinstance(b, Choice):
        fails.append(f"{name}: body {type(b).__name__}, want Choice")
    elif b.pick != pick or len(b.options) != n:
        fails.append(f"{name}: pick {b.pick} with {len(b.options)} options, want {pick}/{n}")

ast = parse_card({"name": "Hullbreaker Horror", "type_line": "Creature — Kraken Horror", "mana_cost": "{5}{U}{U}",
                  "layout": "normal", "oracle_text": "Flash\nThis spell can't be countered.\n"
                  "Whenever you cast a spell, choose up to one —\n"
                  "• Return target spell you don't control to its owner's hand.\n"
                  "• Return target nonland permanent to its owner's hand."})
trig = [a for a in ast.abilities if isinstance(a, Triggered)]
if not trig or not isinstance(trig[0].effect, Modification) or trig[0].effect.kind != "modal_header_typed" \
        or tuple(trig[0].effect.args) != ("up_to", 1):
    fails.append(f"Hullbreaker Horror trigger effect is {trig[0].effect if trig else None!r}, want modal_header_typed up_to 1")

# A mass mode whose rider the parse drops and the loader can't restore, a
# stat qualifier the loader can't restore, or a mode whose player became
# the caster keeps the text path.
for name, text in [
    ("Wail of the Nim", "Choose one —\n• Regenerate each creature you control.\n"
     "• Wail of the Nim deals 1 damage to each creature and each player.\nEntwine {B}"),
    ("Test Charm", "Choose one —\n• Destroy target creature with the greatest power among creatures on the battlefield.\n"
     "• Draw a card."),
    ("Riveteers Charm", "Choose one —\n• Target opponent sacrifices a creature or planeswalker they control with the greatest "
     "mana value among creatures and planeswalkers they control.\n• Exile the top three cards of your library. Until your "
     "next end step, you may play those cards.\n• Exile target player's graveyard."),
]:
    if isinstance(spell_body(name, text), Choice):
        fails.append(f"{name}: exported as a Choice, want the text path kept")

# Collective Effort: no per-card stub; a Choice (or_more) and its
# "escalate—tap an untapped creature you control" cost.
ast = parse_card({"name": "Collective Effort", "type_line": "Sorcery", "mana_cost": "{1}{W}{W}", "layout": "normal",
                  "oracle_text": "Escalate—Tap an untapped creature you control. (Pay this cost for each mode chosen beyond the first.)\n"
                  "Choose one or more —\n• Destroy target creature with power 4 or greater.\n• Destroy target enchantment.\n"
                  "• Put a +1/+1 counter on each creature target player controls."})
kinds = [a.modification.kind for a in ast.abilities if isinstance(a, Static) and a.modification]
esc = [a for a in ast.abilities if isinstance(a, Keyword) and a.name == "escalate"]
if not esc or "typed_spell_effect" not in kinds or "custom" in kinds:
    fails.append(f"Collective Effort abilities {kinds} escalate={esc!r}, want an escalate keyword + typed_spell_effect, no custom")

# Riders the loader writes back (stat_qualifiers.go, modal_mass_riders.go)
# let a mass mode move: Solar Tide, Take Down ("each creature with flying"),
# Artistic Process ("each creature you don't control").
for name, text in [
    ("Solar Tide", "Choose one —\n• Destroy all creatures with power 2 or less.\n• Destroy all creatures with power 3 or greater.\n"
     "Entwine—Sacrifice two lands. (Choose both if you pay the entwine cost.)"),
    ("Take Down", "Choose one —\n• Take Down deals 4 damage to target creature with flying.\n"
     "• Take Down deals 1 damage to each creature with flying."),
    ("Crux of Fate", "Choose one —\n• Destroy all Dragon creatures.\n• Destroy all non-Dragon creatures."),
    ("Cleansing Nova", "Choose one —\n• Destroy all creatures.\n• Destroy all artifacts and enchantments."),
    ("Brotherhood's End", "Choose one —\n• Brotherhood's End deals 3 damage to each creature and each planeswalker.\n"
     "• Destroy all artifacts with mana value 3 or less."),
    ("Artistic Process", "Choose one —\n• Artistic Process deals 6 damage to target creature.\n"
     "• Artistic Process deals 2 damage to each creature you don't control.\n"
     "• Create a 3/3 blue and red Elemental creature token with flying. It gains haste until end of turn."),
]:
    if not isinstance(spell_body(name, text, "Sorcery"), Choice):
        fails.append(f"{name}: kept as text, want a Choice (the loader restores its rider)")

for f in fails:
    print("FAIL:", f)
print("ok" if not fails else f"{len(fails)} failure(s)")
sys.exit(1 if fails else 0)
