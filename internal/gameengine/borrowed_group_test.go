package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Group borrow grants: "Creatures you control [with +1/+1 counters on
// them] / Foods you control have all activated abilities of all <type>
// cards exiled with <this>" (astload borrow_activated.go, the 4th arg;
// borrowed_activated.go groupBorrowSources). Verbatim 2026-10-16 prod
// rows; on prod these compiled to a keyword grant (Steward), a counter
// anthem (Agatha's Soul Cauldron) and a parsed_tail (Hazel's Brewmaster)
// and no creature ever gained an ability. 4 seats, the source on seat 1.
const groupBorrowRows = `{"name": "Grizzly Bears", "oracle_text": "", "type_line": "Creature — Bear", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Grizzly Bears", "abilities": [], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Steward of the Harvest", "oracle_text": "When this creature enters, exile up to three target land cards from your graveyard.\nCreatures you control have all activated abilities of all land cards exiled with this creature.", "type_line": "Creature — Human Druid", "mana_cost": "{3}{G}", "cmc": 4.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Steward of the Harvest", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "land", "quantifier": "up_to_n", "count": 3, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, exile up to three target land cards from your graveyard"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "permanents_have_keyword", "args": ["creatures", "all activated abilities of all land cards exiled with this creature"], "layer": "6"}, "raw": "creatures you control have all activated abilities of all land cards exiled with this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ghost Quarter", "oracle_text": "{T}: Add {C}.\n{T}, Sacrifice this land: Destroy target land. Its controller may search their library for a basic land card, put it onto the battlefield, then shuffle.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Ghost Quarter", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "land", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{t}, sacrifice this land: destroy target land"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "chain_controller_may", "args": ["its controller may search their library for a basic land card, put it onto the battlefield, then shuffle"], "layer": null}, "raw": "its controller may search their library for a basic land card, put it onto the battlefield, then shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Prodigal Sorcerer", "oracle_text": "{T}: This creature deals 1 damage to any target.", "type_line": "Creature — Human Wizard Sorcerer", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Prodigal Sorcerer", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "{t}: this creature deals 1 damage to any target"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Agatha's Soul Cauldron", "oracle_text": "You may spend mana as though it were mana of any color to activate abilities of creatures you control.\nCreatures you control with +1/+1 counters on them have all activated abilities of all creature cards exiled with Agatha's Soul Cauldron.\n{T}: Exile target card from a graveyard. When a creature card is exiled this way, put a +1/+1 counter on target creature you control.", "type_line": "Legendary Artifact", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Agatha's Soul Cauldron", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "may_spend_typed_mana_any_color", "args": ["any"], "layer": null}, "raw": "you may spend mana as though it were mana of any color to activate abilities of creatures you control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem_by_counter_presence_plural", "args": ["+1/+1", "all activated abilities of all creature cards exiled with ~"], "layer": null}, "raw": "creatures you control with +1/+1 counters on them have all activated abilities of all creature cards exiled with ~"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "card", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, "timing_restriction": null, "raw": "{t}: exile target card from a graveyard"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "exiled_event", "actor": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "target_filter": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when a creature card is exiled this way, put a +1/+1 counter on target creature you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Hazel's Brewmaster", "oracle_text": "Menace\nWhenever this creature enters or attacks, exile up to one target card from a graveyard and create a Food token.\nFoods you control have all activated abilities of all creature cards exiled with this creature.", "type_line": "Creature — Squirrel Warlock", "mana_cost": "{3}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Hazel's Brewmaster", "abilities": [{"__ast_type__": "Keyword", "name": "menace", "args": [], "raw": "menace"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "enter_or_attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "card", "quantifier": "up_to_n", "count": 1, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": ["food", "artifact", "token"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature enters or attacks, exile up to one target card from a graveyard and create a food token"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["foods you control have all activated abilities of all creature cards exiled with this creature"], "layer": null}, "raw": "foods you control have all activated abilities of all creature cards exiled with this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func groupBorrowCard(t *testing.T, c *astload.Corpus, name string, owner int, types ...string) *Card {
	t.Helper()
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	return &Card{Name: name, AST: ast, Owner: owner, Types: types, BasePower: 2, BaseToughness: 2}
}

func groupBorrowHas(p *Permanent, raw string) bool {
	for _, ab := range p.Card.AST.Abilities {
		if a, ok := ab.(*gameast.Activated); ok && a.Raw == raw {
			return true
		}
	}
	return false
}

const sorcererPing = "{t}: this creature deals 1 damage to any target"

// Agatha's Soul Cauldron, end to end: its own {T} exiles a creature card
// from a graveyard, and every creature its controller controls that has
// a +1/+1 counter has that card's abilities; the others, and an
// opponent's countered creature, do not.
func TestGroupBorrow_AgathasSoulCauldron(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(groupBorrowRows))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(5)), nil)
	gs.Active, gs.Phase, gs.Step = 1, "main", "precombat_main"
	cauldron := borrowPerm(gs, groupBorrowCard(t, c, "Agatha's Soul Cauldron", 1, "artifact", "legendary"), 1)
	countered := borrowPerm(gs, groupBorrowCard(t, c, "Grizzly Bears", 1, "creature", "bear"), 1)
	countered.Counters["+1/+1"] = 1
	plain := borrowPerm(gs, groupBorrowCard(t, c, "Grizzly Bears", 1, "creature", "bear"), 1)
	theirs := borrowPerm(gs, groupBorrowCard(t, c, "Grizzly Bears", 2, "creature", "bear"), 2)
	theirs.Counters["+1/+1"] = 1
	sorcerer := groupBorrowCard(t, c, "Prodigal Sorcerer", 3, "creature")
	gs.Seats[3].Graveyard = append(gs.Seats[3].Graveyard, sorcerer)

	idx := -1
	for i, ab := range cauldron.Card.AST.Abilities {
		if a, ok := ab.(*gameast.Activated); ok && a.Cost.Tap {
			idx = i
		}
	}
	if idx < 0 {
		t.Fatalf("no {T} ability on the Cauldron row")
	}
	if err := ActivateAbility(gs, 1, cauldron, idx, nil); err != nil {
		t.Fatalf("activate: %v", err)
	}
	DrainStack(gs)
	if !cardIn(gs.Seats[3].Exile, sorcerer) {
		t.Fatalf("the Cauldron did not exile the Sorcerer")
	}
	RefreshBorrowedActivated(gs, 1)
	RefreshBorrowedActivated(gs, 2)
	for _, p := range gs.Seats[1].Battlefield {
		if !p.IsCreature() {
			continue
		}
		if want := p.Counters["+1/+1"] > 0; groupBorrowHas(p, sorcererPing) != want {
			t.Errorf("creature with %d +1/+1 counters: has the Sorcerer's ability = %v, want %v",
				p.Counters["+1/+1"], !want, want)
		}
	}
	if !groupBorrowHas(countered, sorcererPing) {
		t.Errorf("the countered creature lacks the Sorcerer's ability")
	}
	_ = plain
	if groupBorrowHas(theirs, sorcererPing) {
		t.Errorf("an opponent's creature gained the Cauldron's grant")
	}
	if groupBorrowHas(cauldron, sorcererPing) {
		t.Errorf("the Cauldron itself (not a creature) gained the ability")
	}
}

// Steward of the Harvest (creatures you control) and Hazel's Brewmaster
// (Foods you control): the grant follows the group and the cards
// exiled with the source.
func TestGroupBorrow_StewardAndBrewmaster(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(groupBorrowRows))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(5)), nil)
	steward := borrowPerm(gs, groupBorrowCard(t, c, "Steward of the Harvest", 1, "creature"), 1)
	bear := borrowPerm(gs, groupBorrowCard(t, c, "Grizzly Bears", 1, "creature"), 1)
	quarter := groupBorrowCard(t, c, "Ghost Quarter", 1, "land")
	gs.Seats[1].Exile = append(gs.Seats[1].Exile, quarter)
	steward.ExiledWith = append(steward.ExiledWith, quarter)

	brew := borrowPerm(gs, groupBorrowCard(t, c, "Hazel's Brewmaster", 2, "creature"), 2)
	food := borrowPerm(gs, &Card{Name: "Food", Owner: 2, Types: []string{"artifact", "food", "token"}, AST: &gameast.CardAST{Name: "Food"}}, 2)
	sorcerer := groupBorrowCard(t, c, "Prodigal Sorcerer", 2, "creature")
	gs.Seats[2].Exile = append(gs.Seats[2].Exile, sorcerer)
	brew.ExiledWith = append(brew.ExiledWith, sorcerer)

	for s := 0; s < 4; s++ {
		RefreshBorrowedActivated(gs, s)
	}
	destroy := "{t}, sacrifice this land: destroy target land"
	for _, p := range []*Permanent{steward, bear} {
		if !groupBorrowHas(p, destroy) {
			t.Errorf("%s lacks Ghost Quarter's ability under Steward", p.Card.Name)
		}
	}
	if groupBorrowHas(brew, destroy) {
		t.Errorf("an opponent's creature gained Steward's grant")
	}
	if !groupBorrowHas(food, sorcererPing) {
		t.Errorf("the Food lacks the Sorcerer's ability under Hazel's Brewmaster")
	}
	if groupBorrowHas(brew, sorcererPing) {
		t.Errorf("the Brewmaster (not a Food) gained the Sorcerer's ability")
	}
	// The source leaves: the grant goes.
	gs.Seats[1].Battlefield = []*Permanent{bear}
	RefreshBorrowedActivated(gs, 1)
	if groupBorrowHas(bear, destroy) {
		t.Errorf("the grant outlived Steward of the Harvest")
	}
}
