package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// A spell sentence the exporter kept as text inside typed_spell_effect ("~
// deals 2 damage divided as you choose among one or two targets") was
// skipped: Electrolyze only drew a card, Forked Bolt had no body. Rows from
// a candidate export of main; 4 seats.
const textBodyRows = `
{"name": "Electrolyze", "oracle_text": "Electrolyze deals 2 damage divided as you choose among one or two targets.\nDraw a card.", "type_line": "Instant", "mana_cost": "{1}{U}{R}", "cmc": 3.0, "colors": ["R", "U"], "ast": {"__ast_type__": "CardAST", "name": "Electrolyze", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "spell_effect", "args": ["~ deals 2 damage"], "layer": null}, "raw": "~ deals 2 damage divided as you choose among one or two targets"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Forked Bolt", "oracle_text": "Forked Bolt deals 2 damage divided as you choose among one or two targets.", "type_line": "Sorcery", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Forked Bolt", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "spell_effect", "args": ["~ deals 2 damage"], "layer": null}, "raw": "~ deals 2 damage divided as you choose among one or two targets"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func textBodyCast(t *testing.T, name string) (*GameState, *Permanent, *Permanent) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(textBodyRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(1201)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	for s := 0; s < 4; s++ {
		gs.Seats[s].Life = 40
		for i := 0; i < 5; i++ {
			gs.Seats[s].Library = append(gs.Seats[s].Library, &Card{Name: "Filler", Owner: s, Types: []string{"land"}})
		}
	}
	a := addBattlefield(gs, 1, "Llanowar Elves", 1, 1, "creature")
	b := addBattlefield(gs, 2, "Birds of Paradise", 0, 1, "creature")
	card := &Card{Name: name, Owner: 0, Types: []string{"instant"}, AST: ast}
	PushStackItem(gs, &StackItem{Controller: 0, Card: card, Kind: "spell", Effect: CollectSpellEffectOf(card),
		Targets: []Target{{Kind: TargetKindPermanent, Permanent: a, Seat: 1}, {Kind: TargetKindPermanent, Permanent: b, Seat: 2}}})
	ResolveStackTop(gs)
	StateBasedActions(gs)
	return gs, a, b
}

// Electrolyze: "~ deals 2 damage divided as you choose among one or two
// targets. Draw a card."
func TestTextSpellBody_Electrolyze(t *testing.T) {
	gs, a, b := textBodyCast(t, "Electrolyze")
	if permanentOnBattlefield(gs, a) && permanentOnBattlefield(gs, b) {
		t.Fatal("2 damage divided among the two 1-toughness creatures kills at least one")
	}
	if len(gs.Seats[0].Hand) != 1 {
		t.Fatalf("and draws a card: hand %d", len(gs.Seats[0].Hand))
	}
}

// Sibling: Forked Bolt (same sentence, no draw).
func TestTextSpellBody_ForkedBolt(t *testing.T) {
	gs, a, b := textBodyCast(t, "Forked Bolt")
	if permanentOnBattlefield(gs, a) && permanentOnBattlefield(gs, b) {
		t.Fatal("Forked Bolt kills at least one of the two creatures")
	}
}
