package per_card

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// "Channel — {1}{G}, Discard this card: Destroy target ... That player may
// search ... This ability costs {1} less to activate for each legendary
// creature you control." The channel ability could not be activated (no
// channel keyword node), and the per-card handlers only ran from the
// battlefield. Runs with the registry loaded; rows are verbatim.
const channelRows = `{"name": "Boseiju, Who Endures", "oracle_text": "{T}: Add {G}.\nChannel — {1}{G}, Discard this card: Destroy target artifact, enchantment, or nonbasic land an opponent controls. That player may search their library for a land card with a basic land type, put it onto the battlefield, then shuffle. This ability costs {1} less to activate for each legendary creature you control.", "type_line": "Legendary Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Boseiju, Who Endures", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {g}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["channel - {1}{g}", "discard this card"]}, "effect": {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": true, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "channel - {1}{g}, discard this card: destroy target artifact, enchantment, or nonbasic land an opponent controls"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["that player may search their library for a land card with a basic land type, put it onto the battlefield, then shuffle"], "layer": null}], "layer": null}, "raw": "that player may search their library for a land card with a basic land type, put it onto the battlefield, then shuffle"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "additional_cost", "args": ["this ability costs {1} less"], "layer": null}, "raw": "this ability costs {1} less to activate for each legendary creature you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Otawara, Soaring City", "oracle_text": "{T}: Add {U}.\nChannel — {3}{U}, Discard this card: Return target artifact, creature, enchantment, or planeswalker to its owner's hand. This ability costs {1} less to activate for each legendary creature you control.", "type_line": "Legendary Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Otawara, Soaring City", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {u}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["channel - {3}{u}", "discard this card"]}, "effect": {"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "owners_hand"}, "timing_restriction": null, "raw": "channel - {3}{u}, discard this card: return target artifact, creature, enchantment, or planeswalker to its owner's hand"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "additional_cost", "args": ["this ability costs {1} less"], "layer": null}, "raw": "this ability costs {1} less to activate for each legendary creature you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func channelGame(t *testing.T, land string) (*gameengine.GameState, *gameengine.Card) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(channelRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(land)
	if !ok {
		t.Fatalf("fixture missing %q", land)
	}
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(207)), nil)
	gs.Active, gs.Phase, gs.Step = 2, "main", "precombat_main"
	card := &gameengine.Card{Name: land, Owner: 2, Types: []string{"legendary", "land"}, AST: ast}
	gs.Seats[2].Hand = append(gs.Seats[2].Hand, card)
	put := func(seat int, name string, types ...string) *gameengine.Permanent {
		p := &gameengine.Permanent{Card: &gameengine.Card{Name: name, Owner: seat, Types: types},
			Controller: seat, Owner: seat, Flags: map[string]int{}, Counters: map[string]int{}}
		p.Timestamp = gs.NextTimestamp()
		gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
		return p
	}
	put(2, "Isamaru, Hound of Konda", "legendary", "creature", "dog")
	return gs, card
}

func TestChannel_BoseijuDestroysAndOpponentFetches(t *testing.T) {
	gs, boseiju := channelGame(t, "Boseiju, Who Endures")
	ring := &gameengine.Permanent{Card: &gameengine.Card{Name: "Sol Ring", Owner: 0, Types: []string{"artifact"}},
		Controller: 0, Owner: 0, Flags: map[string]int{}, Counters: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, ring)
	gs.Seats[0].Library = append(gs.Seats[0].Library,
		&gameengine.Card{Name: "Forest", Owner: 0, Types: []string{"basic", "land", "forest"}})
	cost, n, ok := gameengine.ChannelManaCost(gs, 2, boseiju)
	if !ok || n != 1 || cost != "{G}" {
		t.Fatalf("one legendary creature: Boseiju's channel should cost {G}, got %q (%d, %v)", cost, n, ok)
	}
	gameengine.AddMana(gs, gs.Seats[2], "G", 1, "probe")
	if err := gameengine.ActivateChannel(gs, 2, boseiju, n); err != nil {
		t.Fatalf("channel Boseiju: %v", err)
	}
	gameengine.ResolveStackTop(gs)
	if len(gs.Seats[0].Graveyard) != 1 || gs.Seats[0].Graveyard[0].Name != "Sol Ring" {
		t.Fatalf("Sol Ring should be destroyed, graveyard=%v", gs.Seats[0].Graveyard)
	}
	found := false
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card.Name == "Forest" {
			found = true
		}
	}
	if !found {
		t.Fatal("Sol Ring's controller should fetch a land with a basic land type")
	}
	if len(gs.Seats[2].Graveyard) != 1 {
		t.Fatalf("Boseiju is discarded to pay the cost, graveyard=%v", gs.Seats[2].Graveyard)
	}
}

// Sibling (not on the benchmark): Otawara bounces for {2}{U} with one
// legendary creature.
func TestChannel_OtawaraBounces(t *testing.T) {
	gs, otawara := channelGame(t, "Otawara, Soaring City")
	wurm := &gameengine.Permanent{Card: &gameengine.Card{Name: "Craw Wurm", Owner: 1, Types: []string{"creature"}},
		Controller: 1, Owner: 1, Flags: map[string]int{}, Counters: map[string]int{}}
	gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, wurm)
	cost, n, ok := gameengine.ChannelManaCost(gs, 2, otawara)
	if !ok || n != 3 || cost != "{2}{U}" {
		t.Fatalf("Otawara's channel should cost {2}{U}, got %q (%d, %v)", cost, n, ok)
	}
	gameengine.AddMana(gs, gs.Seats[2], "U", 3, "probe")
	if err := gameengine.ActivateChannel(gs, 2, otawara, n); err != nil {
		t.Fatalf("channel Otawara: %v", err)
	}
	gameengine.ResolveStackTop(gs)
	if len(gs.Seats[1].Hand) != 1 || gs.Seats[1].Hand[0].Name != "Craw Wurm" {
		t.Fatalf("Craw Wurm should return to its owner's hand, hand=%v", gs.Seats[1].Hand)
	}
}
