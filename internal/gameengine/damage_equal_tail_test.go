package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "~ deals damage equal to the sacrificed creature's power to any target"
// (Fling, Thud, Pyrrhic Blast): the exporter kept the sentence as
// parsed_tail text with no Damage node, so the spell dealt nothing. astload damage_equal_tail.go rebuilds the Damage
// with the amount the engine already evaluates. 4 seats; verbatim prod
// ast_dataset.jsonl rows.

func damageEqualTailCast(t *testing.T, name string, types []string, setup func(gs *GameState)) *GameState {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(damageEqualTailRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get(name)
	if ast == nil {
		t.Fatalf("no AST for %s", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(67)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	for i := range gs.Seats {
		gs.Seats[i].Life = 40
		gs.Seats[i].Library = []*Card{{Name: "Library Card", Owner: i}, {Name: "Library Card", Owner: i}}
	}
	setup(gs)
	card := &Card{Name: name, AST: ast, Owner: 0, Types: types, CMC: 2}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	AddMana(gs, gs.Seats[0], "any", 6, "test")
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	DrainStack(gs)
	return gs
}

func TestDamageEqualTail_SacrificedCreaturesPower(t *testing.T) {
	for _, tc := range []struct {
		name  string
		types []string
	}{
		{"Fling", []string{"instant"}},
		{"Thud", []string{"sorcery"}},
		{"Pyrrhic Blast", []string{"instant"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var fodder *Permanent
			gs := damageEqualTailCast(t, tc.name, tc.types, func(gs *GameState) {
				fodder = addBattlefield(gs, 0, "Big Fodder", 5, 5, "creature")
			})
			if permOnBattlefield(gs, fodder) {
				t.Fatalf("%s: the additional cost (sacrifice a creature) was not paid", tc.name)
			}
			dealt := 0
			for i := 1; i < 4; i++ {
				dealt += 40 - gs.Seats[i].Life
			}
			if dealt != 5 {
				t.Errorf("%s dealt %d damage to opponents, want 5 (the sacrificed creature's power)", tc.name, dealt)
			}
		})
	}
}

// Coverage (green on main too, through the parsed_tail spell-body path):
// a count amount keeps working; the rebuild leaves it alone.
func TestDamageEqualTail_NumberOfCreaturesYouControl(t *testing.T) {
	var giant *Permanent
	damageEqualTailCast(t, "Ultimate Alliance", []string{"instant"}, func(gs *GameState) {
		for i := 0; i < 3; i++ {
			addBattlefield(gs, 0, "My Bear", 2, 2, "creature")
		}
		giant = addBattlefield(gs, 2, "Opponent Giant", 9, 9, "creature")
		giant.Owner, giant.Card.Owner = 2, 2
	})
	if giant.MarkedDamage != 3 {
		t.Errorf("Ultimate Alliance marked %d damage on the opponent's creature, want 3 (creatures its caster controls)", giant.MarkedDamage)
	}
}

const damageEqualTailRows = `
{"name": "Fling", "oracle_text": "As an additional cost to cast this spell, sacrifice a creature.\nFling deals damage equal to the sacrificed creature's power to any target.", "type_line": "Instant", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Fling", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "additional_cost", "args": ["as an additional cost to cast this spell, sacrifice a creature"], "layer": null}, "raw": "as an additional cost to cast this spell, sacrifice a creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["~ deals damage equal to the sacrificed creature's power to any target"], "layer": null}, "raw": "~ deals damage equal to the sacrificed creature's power to any target"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Thud", "oracle_text": "As an additional cost to cast this spell, sacrifice a creature.\nThud deals damage equal to the sacrificed creature's power to any target.", "type_line": "Sorcery", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Thud", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "additional_cost", "args": ["as an additional cost to cast this spell, sacrifice a creature"], "layer": null}, "raw": "as an additional cost to cast this spell, sacrifice a creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["~ deals damage equal to the sacrificed creature's power to any target"], "layer": null}, "raw": "~ deals damage equal to the sacrificed creature's power to any target"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Pyrrhic Blast", "oracle_text": "As an additional cost to cast this spell, sacrifice a creature.\nPyrrhic Blast deals damage equal to the sacrificed creature's power to any target. Draw a card.", "type_line": "Instant", "mana_cost": "{3}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Pyrrhic Blast", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "additional_cost", "args": ["as an additional cost to cast this spell, sacrifice a creature"], "layer": null}, "raw": "as an additional cost to cast this spell, sacrifice a creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["~ deals damage equal to the sacrificed creature's power to any target"], "layer": null}, "raw": "~ deals damage equal to the sacrificed creature's power to any target"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ultimate Alliance", "oracle_text": "Ultimate Alliance deals damage equal to the number of creatures you control to target creature.", "type_line": "Instant", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Ultimate Alliance", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["~ deals damage equal to the number of creatures you control to target creature"], "layer": null}, "raw": "~ deals damage equal to the number of creatures you control to target creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
