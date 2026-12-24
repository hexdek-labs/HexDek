package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "This creature enters with X +1/+1 counters on it, where X is the number
// of other creatures on the battlefield" (Custodi Soulbinders, Stag
// Beetle), "… a +1/+1 counter for each creature card in your graveyard"
// (Golgari Grave-Troll), "… X charge counters, where X is your life total"
// (Eternity Vessel): the derived count fell to the kicker read (0), so the
// 0/0s entered with nothing and died (tape r3 g202 #1410-#1416, #1399).
// Rows are verbatim prod ast_dataset.jsonl entries.
const etbDerivedCounterRows = `
{"name": "Everflowing Chalice", "oracle_text": "Multikicker {2} (You may pay an additional {2} any number of times as you cast this spell.)\nThis artifact enters with a charge counter on it for each time it was kicked.\n{T}: Add {C} for each charge counter on this artifact.", "type_line": "Artifact", "mana_cost": "{0}", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Everflowing Chalice", "abilities": [{"__ast_type__": "Keyword", "name": "multikicker", "args": ["{2}"], "raw": "multikicker {2}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "etb_with_counters", "args": ["var", "charge", "for_each:time it was kicked"], "layer": null}, "raw": "this artifact enters with a charge counter on it for each time it was kicked"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "add_mana_per", "args": ["{C}", "charge counter on this artifact"], "layer": null}, "timing_restriction": null, "raw": "{t}: add {c} for each charge counter on this artifact"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Golgari Grave-Troll", "oracle_text": "This creature enters with a +1/+1 counter on it for each creature card in your graveyard.\n{1}, Remove a +1/+1 counter from this creature: Regenerate this creature.\nDredge 6 (If you would draw a card, you may mill six cards instead. If you do, return this card from your graveyard to your hand.)", "type_line": "Creature — Troll Skeleton", "mana_cost": "{4}{G}", "cmc": 5.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Golgari Grave-Troll", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "etb_with_counters", "args": ["var", "+1/+1", "for_each:creature card in your graveyard"], "layer": null}, "raw": "this creature enters with a +1/+1 counter on it for each creature card in your graveyard"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["remove a +1/+1 counter from this creature"]}, "effect": {"__ast_type__": "Modification", "kind": "regenerate_typed", "args": [{"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "timing_restriction": null, "raw": "{1}, remove a +1/+1 counter from this creature: regenerate this creature"}, {"__ast_type__": "Keyword", "name": "dredge", "args": [6], "raw": "dredge 6"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Stag Beetle", "oracle_text": "This creature enters with X +1/+1 counters on it, where X is the number of other creatures on the battlefield.", "type_line": "Creature — Insect", "mana_cost": "{3}{G}{G}", "cmc": 5.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Stag Beetle", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "etb_with_counters", "args": ["x", "+1/+1", "where_x:the number of other creatures on the battlefield"], "layer": null}, "raw": "this creature enters with x +1/+1 counters on it, where x is the number of other creatures on the battlefield"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Custodi Soulbinders", "oracle_text": "This creature enters with X +1/+1 counters on it, where X is the number of other creatures on the battlefield.\n{2}{W}, Remove a +1/+1 counter from this creature: Create a 1/1 white Spirit creature token with flying.", "type_line": "Creature — Human Cleric", "mana_cost": "{3}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Custodi Soulbinders", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "etb_with_counters", "args": ["x", "+1/+1", "where_x:the number of other creatures on the battlefield"], "layer": null}, "raw": "this creature enters with x +1/+1 counters on it, where x is the number of other creatures on the battlefield"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["remove a +1/+1 counter from this creature"]}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["spirit"], "color": ["W"], "keywords": ["flying"], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "{2}{w}, remove a +1/+1 counter from this creature: create a 1/1 white spirit creature token with flying"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Eternity Vessel", "oracle_text": "This artifact enters with X charge counters on it, where X is your life total.\nLandfall — Whenever a land you control enters, you may have your life total become the number of charge counters on this artifact.", "type_line": "Artifact", "mana_cost": "{6}", "cmc": 6.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Eternity Vessel", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "etb_with_counters", "args": ["x", "charge", "where_x:your life total"], "layer": null}, "raw": "this artifact enters with x charge counters on it, where x is your life total"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["landfall", "triggered", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "tribe_you_control_etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["you may have your life total become the number of charge counters on this artifact"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a land you control enters, you may have your life total become the number of charge counters on this artifact"}], "layer": null}, "raw": "landfall - whenever a land you control enters, you may have your life total become the number of charge counters on this artifact"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func etbDerivedCounterEnter(t *testing.T, name string, types []string) (*GameState, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(etbDerivedCounterRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no AST row for %q", name)
	}
	gs := NewGameState(2, rand.New(rand.NewSource(3)), nil)
	gs.Cards = corpus
	gs.Active, gs.Turn = 0, 3
	gs.Phase, gs.Step = "main", "precombat_main"
	bear := func(s int) {
		gs.Seats[s].Battlefield = append(gs.Seats[s].Battlefield, &Permanent{
			Card:       &Card{Name: "Grizzly Bears", Owner: s, Types: []string{"creature", "bear"}, BasePower: 2, BaseToughness: 2},
			Controller: s, Owner: s, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}})
	}
	bear(0)
	bear(0)
	bear(1)
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard,
		&Card{Name: "Grizzly Bears", Owner: 0, Types: []string{"creature", "bear"}},
		&Card{Name: "Lightning Bolt", Owner: 0, Types: []string{"instant"}})
	p := &Permanent{Card: &Card{Name: name, AST: ast, Owner: 0, Types: types}, Controller: 0, Owner: 0,
		Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, p)
	FirePermanentETBTriggers(gs, p)
	StateBasedActions(gs)
	return gs, p
}

func etbDerivedOnBattlefield(gs *GameState, p *Permanent) bool {
	for _, q := range gs.Seats[p.Controller].Battlefield {
		if q == p {
			return true
		}
	}
	return false
}

func TestETBDerivedCounters_OtherCreaturesOnTheBattlefield(t *testing.T) {
	for _, name := range []string{"Custodi Soulbinders", "Stag Beetle"} {
		gs, p := etbDerivedCounterEnter(t, name, []string{"creature"})
		if got := p.Counters["+1/+1"]; got != 3 {
			t.Errorf("%s entered with %d +1/+1 counters, want 3 (three other creatures)", name, got)
		}
		if !etbDerivedOnBattlefield(gs, p) {
			t.Errorf("%s died entering", name)
		}
	}
}

func TestETBDerivedCounters_CreatureCardsInYourGraveyard(t *testing.T) {
	gs, p := etbDerivedCounterEnter(t, "Golgari Grave-Troll", []string{"creature", "troll", "skeleton"})
	if got := p.Counters["+1/+1"]; got != 1 {
		t.Fatalf("Golgari Grave-Troll entered with %d counters, want 1 (one creature card in the graveyard)", got)
	}
	if !etbDerivedOnBattlefield(gs, p) {
		t.Fatalf("Golgari Grave-Troll died entering")
	}
}

func TestETBDerivedCounters_YourLifeTotal(t *testing.T) {
	_, p := etbDerivedCounterEnter(t, "Eternity Vessel", []string{"artifact"})
	if got := p.Counters["charge"]; got != 20 {
		t.Fatalf("Eternity Vessel entered with %d charge counters, want 20 (life total)", got)
	}
}

// "for each time it was kicked" is still the kicker count: unkicked, none.
func TestETBDerivedCounters_KickerCountUnchanged(t *testing.T) {
	_, p := etbDerivedCounterEnter(t, "Everflowing Chalice", []string{"artifact"})
	if got := p.Counters["charge"]; got != 0 {
		t.Fatalf("unkicked Everflowing Chalice entered with %d charge counters, want 0", got)
	}
}
