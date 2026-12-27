package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r19 g1806 #942-#943: Etchings of the Chosen (Spirit chosen) paid
// "{1}, Sacrifice a creature of the chosen type" with Teysa, Orzhov Scion,
// a Human Advisor. "of the chosen type" made the cost text unreadable and
// the fallback took any creature. Verbatim prod rows, 4 seats.
func TestSacrificeCostOfChosenType(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(sacChosenTypeRows))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		idx  int
	}{{"Etchings of the Chosen", 2}, {"Doom Cannon", 1}} {
		ast, _ := corpus.Get(tc.name)
		ab := ast.Abilities[tc.idx].(*gameast.Activated)
		for _, withSpirit := range []bool{true, false} {
			gs := NewGameState(4, rand.New(rand.NewSource(19)), nil)
			mk := func(name string, types ...string) *Permanent {
				p := &Permanent{Card: &Card{Name: name, Owner: 1, Types: types, BasePower: 2, BaseToughness: 2,
					TypeLine: strings.Join(types, " ")},
					Controller: 1, Owner: 1, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
				gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, p)
				return p
			}
			src := mk(tc.name, "enchantment")
			src.Card.AST = ast
			src.ChosenCreatureType = "spirit"
			mk("Teysa, Orzhov Scion", "legendary", "creature", "human", "advisor")
			var spirit *Permanent
			if withSpirit {
				spirit = mk("Spirit Token", "token", "creature", "spirit")
			}
			victims := FindSacrificeVictims(gs, 1, src, ab)
			switch {
			case withSpirit && (len(victims) != 1 || victims[0] != spirit):
				t.Errorf("%s: sacrifice victims %v, want the Spirit", tc.name, permNamesSC(victims))
			case !withSpirit && len(victims) != 0:
				t.Errorf("%s: with no Spirit, victims %v, want none", tc.name, permNamesSC(victims))
			}
		}
	}
}

func permNamesSC(ps []*Permanent) []string {
	var out []string
	for _, p := range ps {
		out = append(out, p.Card.Name)
	}
	return out
}

const sacChosenTypeRows = `{"name": "Etchings of the Chosen", "oracle_text": "As this enchantment enters, choose a creature type.\nCreatures you control of the chosen type get +1/+1.\n{1}, Sacrifice a creature of the chosen type: Target creature you control gains indestructible until end of turn. (Damage and effects that say \"destroy\" don't destroy it.)", "type_line": "Enchantment", "mana_cost": "{1}{W}{B}", "cmc": 3.0, "colors": ["B", "W"], "ast": {"__ast_type__": "CardAST", "name": "Etchings of the Chosen", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose_creature_type_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this enchantment enters, choose a creature type"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem_chosen", "args": [1, 1], "layer": null}, "raw": "creatures you control of the chosen type get +1/+1"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "indestructible", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": null, "raw": "{1}, sacrifice a creature of the chosen type: target creature you control gains indestructible until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Doom Cannon", "oracle_text": "As this artifact enters, choose a creature type.\n{3}, {T}, Sacrifice a creature of the chosen type: This artifact deals 3 damage to any target.", "type_line": "Artifact", "mana_cost": "{6}", "cmc": 6.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Doom Cannon", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose_creature_type_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this artifact enters, choose a creature type"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{3}", "generic": 3, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 3, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "{3}, {t}, sacrifice a creature of the chosen type: this artifact deals 3 damage to any target"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
