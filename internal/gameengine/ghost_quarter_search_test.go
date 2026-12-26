package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r12 riders. Verbatim prod rows.
const r12RiderRows = `{"name": "Ghost Quarter", "oracle_text": "{T}: Add {C}.\n{T}, Sacrifice this land: Destroy target land. Its controller may search their library for a basic land card, put it onto the battlefield, then shuffle.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Ghost Quarter", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "land", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{t}, sacrifice this land: destroy target land"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "chain_controller_may", "args": ["its controller may search their library for a basic land card, put it onto the battlefield, then shuffle"], "layer": null}, "raw": "its controller may search their library for a basic land card, put it onto the battlefield, then shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "General's Enforcer", "oracle_text": "Legendary Humans you control have indestructible.\n{2}{W}{B}: Exile target card from a graveyard. If it was a creature card, create a 1/1 white Human Soldier creature token.", "type_line": "Creature — Human Soldier", "mana_cost": "{W}{B}", "cmc": 2.0, "colors": ["B", "W"], "ast": {"__ast_type__": "CardAST", "name": "General's Enforcer", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_you_control_have", "args": ["legendary humans", "indestructible"], "layer": null}, "raw": "legendary humans you control have indestructible"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "card", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, "timing_restriction": null, "raw": "{2}{w}{b}: exile target card from a graveyard"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "card_type_check", "args": ["creature card"], "layer": null}, "create a 1/1 white human soldier creature token"], "layer": null}, "raw": "if it was a creature card, create a 1/1 white human soldier creature token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Gleaming Splendor", "oracle_text": "Whenever an opponent draws their second card each turn, you create a Treasure token.\n{2}{W}: Two target players each draw a card.", "type_line": "Enchantment", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Gleaming Splendor", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_draws_ordinal", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": ["treasure"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an opponent draws their second card each turn, you create a treasure token"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["two target players each draw a card"], "layer": null}, "timing_restriction": null, "raw": "{2}{w}: two target players each draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func r12RiderAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(r12RiderRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	return ast
}

func activatedIdx(ast *gameast.CardAST, n int) int {
	seen := 0
	for i, ab := range ast.Abilities {
		if _, ok := ab.(*gameast.Activated); ok {
			if seen == n {
				return i
			}
			seen++
		}
	}
	return -1
}


// g1102 #966: Ghost Quarter destroyed Ancient Den and its controller got
// no basic-land search.
func TestR12_GhostQuarterControllerSearches(t *testing.T) {
	ast := r12RiderAST(t, "Ghost Quarter")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 30, 0, "main", "precombat_main"
	gq := addBattlefield(gs, 0, "Ghost Quarter", 0, 0, "land")
	gq.Card.AST = ast
	gq.Owner = 0
	den := addBattlefield(gs, 2, "Ancient Den", 0, 0, "artifact", "land")
	den.Owner = 2
	gs.Seats[2].Library = []*Card{{Name: "Plains", Owner: 2, Types: []string{"basic", "land", "plains"}}}
	if err := ActivateAbility(gs, 0, gq, activatedIdx(ast, 1), []Target{{Kind: TargetKindPermanent, Permanent: den, Seat: 2}}); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if permanentOnBattlefield(gs, den) {
		t.Fatal("Ancient Den was not destroyed")
	}
	found := false
	for _, p := range gs.Seats[2].Battlefield {
		if p.Card.Name == "Plains" {
			found = true
		}
	}
	if !found {
		t.Fatal("the destroyed land's controller did not fetch a basic")
	}
}


// Assassin's Trophy: the same sentence after a spell's destroy.
const assassinsTrophyRow = `{"name": "Assassin's Trophy", "oracle_text": "Destroy target permanent an opponent controls. Its controller may search their library for a basic land card, put it onto the battlefield, then shuffle.", "type_line": "Instant", "mana_cost": "{B}{G}", "cmc": 2.0, "colors": ["B", "G"], "ast": {"__ast_type__": "CardAST", "name": "Assassin's Trophy", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "permanent", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": true, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target permanent an opponent controls"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "chain_controller_may", "args": ["its controller may search their library for a basic land card, put it onto the battlefield, then shuffle"], "layer": null}, "raw": "its controller may search their library for a basic land card, put it onto the battlefield, then shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestChainControllerSearch_AssassinsTrophy(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(assassinsTrophyRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Assassin's Trophy")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 14, 0, "main", "precombat_main"
	relic := addBattlefield(gs, 3, "Opposing Relic", 0, 0, "artifact")
	relic.Owner = 3
	gs.Seats[3].Library = []*Card{{Name: "Swamp", Owner: 3, Types: []string{"basic", "land", "swamp"}}}
	card := &Card{Name: "Assassin's Trophy", Owner: 0, Types: []string{"instant"}, AST: ast,
		ManaCostString: "{B}{G}", CMC: 2, Colors: []string{"B", "G"}}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	AddMana(gs, gs.Seats[0], "B", 1, "test")
	AddMana(gs, gs.Seats[0], "G", 1, "test")
	if err := CastSpell(gs, 0, card, []Target{{Kind: TargetKindPermanent, Permanent: relic, Seat: 3}}); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if permanentOnBattlefield(gs, relic) {
		t.Fatal("the target was not destroyed")
	}
	found := false
	for _, p := range gs.Seats[3].Battlefield {
		if p.Card.Name == "Swamp" {
			found = true
		}
	}
	if !found {
		t.Fatal("the destroyed permanent's controller did not fetch a basic")
	}
}
