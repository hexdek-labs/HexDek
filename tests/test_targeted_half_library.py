import unittest

import parser
from mtg_ast import Mill


class TargetedHalfLibraryTest(unittest.TestCase):
    def test_typed_spell_body(self):
        cases = [
            ("Kitsune's Technique", "Target opponent mills half their library, rounded up.", "opponent", "up"),
            ("Traumatize", "Target player mills half their library, rounded down.", "player", "down"),
            ("Legacy spelling", "Target opponent mills half library rounded up.", "opponent", "up"),
        ]
        for name, oracle, target, rounding in cases:
            with self.subTest(card=name):
                card = parser.parse_card({"name": name, "type_line": "Sorcery", "oracle_text": oracle})
                (spell,) = card.abilities
                self.assertEqual(spell.modification.kind, "typed_spell_effect")
                (mill,) = spell.modification.args
                self.assertIsInstance(mill, Mill)
                self.assertEqual(mill.count, f"half_target_library_rounded_{rounding}")
                self.assertEqual(mill.target.base, target)
                self.assertTrue(mill.target.targeted)

    def test_defending_player_is_a_different_rule(self):
        effect = parser.parse_effect("defending player mills half their library, rounded up")
        self.assertNotIsInstance(effect, Mill)
