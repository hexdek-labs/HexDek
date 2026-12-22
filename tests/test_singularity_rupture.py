import unittest

import parser
from mtg_ast import Destroy, Mill, Sequence


class SingularityRuptureParserTest(unittest.TestCase):
    def test_destroy_then_optional_player_mill(self):
        card = parser.parse_card({
            "name": "Singularity Rupture",
            "type_line": "Sorcery",
            "oracle_text": (
                "Destroy all creatures, then any number of target players "
                "each mill half their library, rounded down."
            ),
        })
        self.assertTrue(card.fully_parsed)
        (spell,) = card.abilities
        self.assertEqual(spell.modification.kind, "typed_spell_effect")
        (body,) = spell.modification.args
        self.assertIsInstance(body, Sequence)
        destroy, mill = body.items
        self.assertIsInstance(destroy, Destroy)
        self.assertEqual(destroy.target.quantifier, "all")
        self.assertFalse(destroy.target.targeted)
        self.assertIsInstance(mill, Mill)
        self.assertEqual(mill.count, "half_target_library_rounded_down")
        self.assertEqual(mill.target.base, "player")
        self.assertEqual(mill.target.quantifier, "any")
        self.assertTrue(mill.target.targeted)
