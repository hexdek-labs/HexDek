package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Destroy target artifact or enchantment" can target and destroy an
// enchantment, and "destroy target creature or planeswalker" a
// planeswalker (the export had kept only the first type, so the spell
// had no legal target). Production path: CastSpell, four seats, real rows.
func TestTargetTypeOr_DestroysSecondType(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(targetTypeOrEngineRows))
	if err != nil {
		t.Fatal(err)
	}
	get := func(name string, owner int, types ...string) *Card {
		ast, ok := corpus.Get(name)
		if !ok {
			t.Fatalf("no row for %s", name)
		}
		return &Card{Name: name, AST: ast, Owner: owner, Types: types}
	}
	cases := []struct {
		spell, cost, color, victim string
		victimTypes         []string
	}{
		{"Naturalize", "{1}{G}", "G", "Glorious Anthem", []string{"enchantment"}},
		{"Hero's Downfall", "{1}{B}{B}", "B", "Liliana of the Veil", []string{"legendary", "planeswalker"}},
	}
	for _, tc := range cases {
		for _, announced := range []bool{true, false} {
			gs := NewGameState(4, rand.New(rand.NewSource(3)), nil)
			gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 5, "main", "precombat_main"
			for i := 0; i < 4; i++ {
				gs.Seats[i].Life = 40
				gs.Seats[i].Library = append(gs.Seats[i].Library, &Card{Name: "Filler", Owner: i, Types: []string{"land"}})
			}
			victim := &Permanent{Card: get(tc.victim, 2, tc.victimTypes...), Controller: 2, Owner: 2,
				Timestamp: gs.NextTimestamp(), Counters: map[string]int{"loyalty": 3}, Flags: map[string]int{}}
			gs.Seats[2].Battlefield = append(gs.Seats[2].Battlefield, victim)
			spell := get(tc.spell, 0, "instant")
			spell.ManaCostString = tc.cost
			spell.CMC = strings.Count(tc.cost, "{")
			gs.Seats[0].Hand = append(gs.Seats[0].Hand, spell)
			AddMana(gs, gs.Seats[0], tc.color, spell.CMC, "probe")
			var targets []Target
			if announced {
				targets = []Target{{Kind: TargetKindPermanent, Permanent: victim, Seat: 2}}
			}
			if err := CastSpell(gs, 0, spell, targets); err != nil {
				t.Errorf("%s at %s (targets announced=%v): %v", tc.spell, tc.victim, announced, err)
				continue
			}
			for _, p := range gs.Seats[2].Battlefield {
				if p == victim {
					t.Errorf("%s did not destroy %s (targets announced=%v)", tc.spell, tc.victim, announced)
				}
			}
		}
	}
}

const targetTypeOrEngineRows = `{"name": "Hero's Downfall", "oracle_text": "Destroy target creature or planeswalker.", "type_line": "Instant", "mana_cost": "{1}{B}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Hero's Downfall", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target creature or planeswalker"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Hard-Hitting Question", "oracle_text": "Target creature you control deals damage equal to its power to target creature or planeswalker you don't control.", "type_line": "Sorcery", "mana_cost": "{G}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Hard-Hitting Question", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Fight", "kind": "fight", "a": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "b": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "target creature you control deals damage equal to its power to target creature or planeswalker you don't control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Argivian Find", "oracle_text": "Return target artifact or enchantment card from your graveyard to your hand.", "type_line": "Instant", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Argivian Find", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "owners_hand"}], "layer": null}, "raw": "return target artifact or enchantment card from your graveyard to your hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Liliana of the Veil", "oracle_text": "+1: Each player discards a card.\n−2: Target player sacrifices a creature.\n−6: Separate all permanents target player controls into two piles. That player sacrifices all permanents in the pile of their choice.", "type_line": "Legendary Planeswalker — Liliana", "mana_cost": "{1}{B}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Liliana of the Veil", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["+1"]}, "effect": {"__ast_type__": "Discard", "kind": "discard", "count": 1, "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "chosen_by": "discarder"}, "timing_restriction": null, "raw": "+1: each player discards a card"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−2"]}, "effect": {"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "target_player"}, "timing_restriction": null, "raw": "−2: target player sacrifices a creature"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−6"]}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["split piles"], "layer": null}, "timing_restriction": null, "raw": "−6: separate all permanents target player controls into two piles"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "chain_that_player_sacrifices", "args": ["that player sacrifices all permanents in the pile of their choice"], "layer": null}, "raw": "that player sacrifices all permanents in the pile of their choice"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Naturalize", "oracle_text": "Destroy target artifact or enchantment.", "type_line": "Instant", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Naturalize", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target artifact or enchantment"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Glorious Anthem", "oracle_text": "Creatures you control get +1/+1.", "type_line": "Enchantment", "mana_cost": "{1}{W}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Glorious Anthem", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [1, 1], "layer": null}, "raw": "creatures you control get +1/+1"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
