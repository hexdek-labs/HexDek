package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r6: Ephemerate went to the graveyard with no rebound (g506) and All
// Suns' Dawn went to the graveyard instead of exiling itself (g503, g504).
// Verbatim prod AST rows.
const reboundRows = `
{"name": "All Suns' Dawn", "oracle_text": "For each color, return up to one target card of that color from your graveyard to your hand. Exile All Suns' Dawn.", "type_line": "Sorcery", "mana_cost": "{4}{G}", "cmc": 5.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "All Suns' Dawn", "abilities": [{"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "for_each", "args": ["color"]}, "modification": {"__ast_type__": "Modification", "kind": "for_each_rider", "args": ["color", "return up to one target card of that color from your graveyard to your hand"], "layer": null}, "raw": "for each color, return up to one target card of that color from your graveyard to your hand"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}], "layer": null}, "raw": "exile ~"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ephemerate", "oracle_text": "Exile target creature you control, then return it to the battlefield under its owner's control.\nRebound (If you cast this spell from your hand, exile it as it resolves. At the beginning of your next upkeep, you may cast this card from exile without paying its mana cost.)", "type_line": "Instant", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Ephemerate", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}], "layer": null}, "raw": "exile target creature you control, then return it to the battlefield under its owner's control"}, {"__ast_type__": "Keyword", "name": "rebound", "args": [], "raw": "rebound"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func reboundCard(t *testing.T, name, typ string) *Card {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(reboundRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row %q", name)
	}
	return &Card{Name: name, Owner: 0, Types: []string{typ}, AST: ast}
}

func rebInCards(cards []*Card, c *Card) bool {
	for _, x := range cards {
		if x == c {
			return true
		}
	}
	return false
}

func TestRebound_EphemerateExilesAndRecastsNextUpkeep(t *testing.T) {
	gs := NewGameState(2, rand.New(rand.NewSource(41)), nil)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	guy := addBattlefield(gs, 0, "Solemn Simulacrum", 2, 2, "creature")
	_ = guy
	card := reboundCard(t, "Ephemerate", "instant")
	gs.Stack = append(gs.Stack, &StackItem{ID: 1, Controller: 0, Card: card, Effect: collectSpellEffect(card),
		Targets: []Target{{Kind: TargetKindPermanent, Permanent: guy, Seat: 0}}})
	ResolveStackTop(gs)
	if rebInCards(gs.Seats[0].Graveyard, card) || !rebInCards(gs.Seats[0].Exile, card) {
		t.Fatal("Ephemerate cast from hand didn't go to exile with rebound")
	}
	// Opponent's upkeep: nothing yet.
	gs.Turn, gs.Active = 4, 1
	FireDelayedTriggers(gs, "beginning", "upkeep")
	DrainStack(gs)
	if !rebInCards(gs.Seats[0].Exile, card) {
		t.Fatal("rebound fired in an opponent's upkeep")
	}
	// Its controller's next upkeep: cast from exile; it then goes to the
	// graveyard (cast from exile, so no second rebound).
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "beginning", "upkeep"
	FireDelayedTriggers(gs, "beginning", "upkeep")
	DrainStack(gs)
	if rebInCards(gs.Seats[0].Exile, card) {
		t.Fatal("Ephemerate wasn't recast from exile at its controller's next upkeep")
	}
	if !rebInCards(gs.Seats[0].Graveyard, card) {
		t.Fatal("the rebound copy of Ephemerate should end in the graveyard")
	}
}

func TestSelfExile_AllSunsDawn(t *testing.T) {
	gs := NewGameState(2, rand.New(rand.NewSource(43)), nil)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	card := reboundCard(t, "All Suns' Dawn", "sorcery")
	gs.Stack = append(gs.Stack, &StackItem{ID: 1, Controller: 0, Card: card, Effect: collectSpellEffect(card)})
	ResolveStackTop(gs)
	if rebInCards(gs.Seats[0].Graveyard, card) || !rebInCards(gs.Seats[0].Exile, card) {
		t.Fatal("All Suns' Dawn didn't exile itself")
	}
}
