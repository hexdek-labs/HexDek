package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Its controller creates / discards / mills / loses life equal to ...":
// the exporter's chain_controller_* kinds had no reader. Rows from a
// candidate export of main; 4 seats.
const chainControllerRows = `
{"name": "Pongify", "oracle_text": "Destroy target creature. It can't be regenerated. Its controller creates a 3/3 green Ape creature token.", "type_line": "Instant", "mana_cost": "{U}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Pongify", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "no_regen_tail_it", "args": [], "layer": null}, "raw": "it can't be regenerated"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "chain_controller_creates", "args": ["its controller creates a 3/3 green ape creature token"], "layer": null}, "raw": "its controller creates a 3/3 green ape creature token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Assassin's Strike", "oracle_text": "Destroy target creature. Its controller discards a card.", "type_line": "Sorcery", "mana_cost": "{4}{B}{B}", "cmc": 6.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Assassin's Strike", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "chain_controller_verb", "args": ["its controller discards a card"], "layer": null}, "raw": "its controller discards a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Countermand", "oracle_text": "Counter target spell. Its controller mills four cards.", "type_line": "Instant", "mana_cost": "{2}{U}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Countermand", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "spell", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "unless": null}], "layer": null}, "raw": "counter target spell"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "chain_controller_verb", "args": ["its controller mills four cards"], "layer": null}, "raw": "its controller mills four cards"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Phthisis", "oracle_text": "Destroy target creature. Its controller loses life equal to its power plus its toughness.\nSuspend 5—{1}{B} (Rather than cast this card from your hand, you may pay {1}{B} and exile it with five time counters on it. At the beginning of your upkeep, remove a time counter. When the last is removed, you may cast it without paying its mana cost.)", "type_line": "Sorcery", "mana_cost": "{3}{B}{B}{B}{B}", "cmc": 7.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Phthisis", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "chain_controller_loses_var", "args": ["its controller loses life equal to its power plus its toughness"], "layer": null}, "raw": "its controller loses life equal to its power plus its toughness"}, {"__ast_type__": "Keyword", "name": "suspend", "args": ["5", "{1}{b}"], "raw": "suspend 5-{1}{b}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func chainControllerGame(t *testing.T, name string) (*GameState, *Card, *Permanent) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(chainControllerRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(707)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	for s := 0; s < 4; s++ {
		gs.Seats[s].Life = 40
		gs.Seats[s].Hand = append(gs.Seats[s].Hand, &Card{Name: "Island", Owner: s, Types: []string{"land"}})
		for i := 0; i < 10; i++ {
			gs.Seats[s].Library = append(gs.Seats[s].Library, &Card{Name: "Filler", Owner: s, Types: []string{"land"}})
		}
	}
	wurm := addBattlefield(gs, 1, "Craw Wurm", 6, 4, "creature")
	return gs, &Card{Name: name, Owner: 0, Types: []string{"instant"}, AST: ast}, wurm
}

func castAt(gs *GameState, card *Card, tgt Target) {
	PushStackItem(gs, &StackItem{Controller: 0, Card: card, Kind: "spell", Effect: CollectSpellEffectOf(card), Targets: []Target{tgt}})
	ResolveStackTop(gs)
}

// Pongify: "Destroy target creature. It can't be regenerated. Its
// controller creates a 3/3 green Ape creature token."
func TestChainController_PongifyApe(t *testing.T) {
	gs, card, wurm := chainControllerGame(t, "Pongify")
	castAt(gs, card, Target{Kind: TargetKindPermanent, Permanent: wurm, Seat: 1})
	if permanentOnBattlefield(gs, wurm) {
		t.Fatal("Craw Wurm is destroyed")
	}
	apes := 0
	for s := 0; s < 4; s++ {
		for _, p := range gs.Seats[s].Battlefield {
			if p.IsToken() {
				if s != 1 || gs.PowerOf(p) != 3 {
					t.Fatalf("the 3/3 Ape goes to the Wurm's controller (seat %d, %d/%d)", s, gs.PowerOf(p), gs.ToughnessOf(p))
				}
				apes++
			}
		}
	}
	if apes != 1 {
		t.Fatalf("%d Apes, want 1", apes)
	}
}

// Sibling: Assassin's Strike, "Destroy target creature. Its controller
// discards a card."
func TestChainController_AssassinsStrikeDiscard(t *testing.T) {
	gs, card, wurm := chainControllerGame(t, "Assassin's Strike")
	castAt(gs, card, Target{Kind: TargetKindPermanent, Permanent: wurm, Seat: 1})
	if len(gs.Seats[1].Hand) != 0 || len(gs.Seats[0].Hand) != 1 {
		t.Fatalf("seat 1 discards: hands seat0=%d seat1=%d", len(gs.Seats[0].Hand), len(gs.Seats[1].Hand))
	}
}

// Phthisis: "... Its controller loses life equal to its power plus its
// toughness." (last known 6/4: 10)
func TestChainController_PhthisisLastKnown(t *testing.T) {
	gs, card, wurm := chainControllerGame(t, "Phthisis")
	castAt(gs, card, Target{Kind: TargetKindPermanent, Permanent: wurm, Seat: 1})
	if gs.Seats[1].Life != 30 {
		t.Fatalf("life %d, want 30", gs.Seats[1].Life)
	}
}
