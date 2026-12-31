package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Morph / megamorph cards could not be cast face down (only disguise had a
// face-down cast) nor turned up for their morph cost. Rows are verbatim
// export entries; 4 seats.
const morphCastRows = `
{"name": "Exalted Angel", "oracle_text": "Flying\nWhenever this creature deals damage, you gain that much life.\nMorph {2}{W}{W} (You may cast this card face down as a 2/2 creature for {3}. Turn it face up any time for its morph cost.)", "type_line": "Creature — Angel", "mana_cost": "{4}{W}{W}", "cmc": 6.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Exalted Angel", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "deals_damage", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "GainLife", "kind": "gain_life", "amount": "var", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature deals damage, you gain that much life"}, {"__ast_type__": "Keyword", "name": "morph", "args": ["{2}{w}{w}", {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}], "raw": "morph {2}{w}{w}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "face_down_copy_effect", "args": ["vanilla"], "layer": "1"}, "raw": "(face-down characteristic override — variant=vanilla)"}], "parse_errors": [], "fully_parsed": true, "morph_cost": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "disguise_cost": null, "manifest_token": false, "has_morph": true, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Den Protector", "oracle_text": "Creatures with power less than this creature's power can't block it.\nMegamorph {1}{G} (You may cast this card face down as a 2/2 creature for {3}. Turn it face up any time for its megamorph cost and put a +1/+1 counter on it.)\nWhen this creature is turned face up, return target card from your graveyard to your hand.", "type_line": "Creature — Human Warrior", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Den Protector", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["creatures with power less than"], "layer": null}, "raw": "creatures with power less than this creature's power can't block it"}, {"__ast_type__": "Keyword", "name": "megamorph", "args": ["{1}{g}", {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}], "raw": "megamorph {1}{g}"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "turned_face_up", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "card", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "owners_hand"}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature is turned face up, return target card from your graveyard to your hand"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "face_down_copy_effect", "args": ["vanilla"], "layer": "1"}, "raw": "(face-down characteristic override — variant=vanilla)"}], "parse_errors": [], "fully_parsed": true, "morph_cost": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "disguise_cost": null, "manifest_token": false, "has_morph": true, "has_megamorph": true, "has_disguise": false, "faces": []}}
`

func morphGame(t *testing.T, name string, pow, tough int, land string, lands int, types ...string) (*GameState, *Card) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(morphCastRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(97)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	for i := 0; i < lands; i++ {
		addBattlefield(gs, 0, land, 0, 0, "land", "basic", strings.ToLower(land))
	}
	card := &Card{Name: name, Owner: 0, BasePower: pow, BaseToughness: tough, Types: types, AST: ast}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	seat := gs.Seats[0]
	seat.Mana = &ColoredManaPool{C: 3}
	seat.ManaPool = 3
	return gs, card
}

func TestMorphCast_ExaltedAngelFaceDownThenUp(t *testing.T) {
	gs, card := morphGame(t, "Exalted Angel", 4, 5, "Plains", 4, "creature", "angel")
	p, err := CastMorphFaceDown(gs, 0, card)
	if err != nil || p == nil {
		t.Fatalf("cast face down: %v", err)
	}
	if !IsFaceDown(p) || gs.PowerOf(p) != 2 || gs.ToughnessOf(p) != 2 || gs.HasKeywordOf(p, "flying") {
		t.Fatalf("face down it is a 2/2 with no abilities, got %d/%d flying=%v", gs.PowerOf(p), gs.ToughnessOf(p), gs.HasKeywordOf(p, "flying"))
	}
	if len(gs.Seats[0].Hand) != 0 {
		t.Fatal("the card left the hand")
	}
	if !TurnFaceUpMorph(gs, p) {
		t.Fatal("turning it up for {2}{W}{W} with four Plains must work")
	}
	if IsFaceDown(p) || gs.PowerOf(p) != 4 || gs.ToughnessOf(p) != 5 || !gs.HasKeywordOf(p, "flying") {
		t.Fatalf("face up it is Exalted Angel 4/5 flying, got %d/%d", gs.PowerOf(p), gs.ToughnessOf(p))
	}
}

// Sibling (not on the benchmark): Den Protector's megamorph adds a +1/+1
// counter, and its turned-face-up trigger returns a card to hand.
func TestMorphCast_DenProtectorMegamorph(t *testing.T) {
	gs, card := morphGame(t, "Den Protector", 2, 1, "Forest", 2, "creature", "human", "warrior")
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, &Card{Name: "Sol Ring", Owner: 0, Types: []string{"artifact"}})
	p, err := CastMorphFaceDown(gs, 0, card)
	if err != nil {
		t.Fatalf("cast face down: %v", err)
	}
	if !TurnFaceUpMorph(gs, p) {
		t.Fatal("turning it up for {1}{G} with two Forests must work")
	}
	DrainStack(gs)
	if p.Counters["+1/+1"] != 1 || gs.PowerOf(p) != 3 || gs.ToughnessOf(p) != 2 {
		t.Fatalf("megamorph: a +1/+1 counter, 3/2; got %d counters, %d/%d", p.Counters["+1/+1"], gs.PowerOf(p), gs.ToughnessOf(p))
	}
	if len(gs.Seats[0].Hand) != 1 || gs.Seats[0].Hand[0].Name != "Sol Ring" {
		t.Fatalf("turned face up it returns Sol Ring to hand, hand=%v", gs.Seats[0].Hand)
	}
}
