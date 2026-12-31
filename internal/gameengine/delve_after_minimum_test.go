package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Delve (and convoke, improvise) pay the total cost; Trinisphere's minimum
// is part of that total (CR 601.2f, 702.66a). The engine took the delve
// "reduction" first and then raised the rest to three, so under
// Trinisphere a Treasure Cruise with seven cards to exile still asked for
// three mana. Rows are verbatim export entries; 4 seats.
const paymentMinRows = `
{"name": "Treasure Cruise", "oracle_text": "Delve (Each card you exile from your graveyard while casting this spell pays for {1}.)\nDraw three cards.", "type_line": "Sorcery", "mana_cost": "{7}{U}", "cmc": 8.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Treasure Cruise", "abilities": [{"__ast_type__": "Keyword", "name": "delve", "args": [], "raw": "delve"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Draw", "kind": "draw", "count": 3, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "draw three cards"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Trinisphere", "oracle_text": "As long as this artifact is untapped, each spell that would cost less than three mana to cast costs three mana to cast. (Additional mana in the cost may be paid with any color of mana or colorless mana. For example, a spell that would cost {1}{B} to cast costs {2}{B} to cast instead.)", "type_line": "Artifact", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Trinisphere", "abilities": [{"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as this artifact is untapped, each spell that would cost less than three mana to cast costs three mana to cast"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as this artifact is untapped, each spell that would cost less than three mana to cast costs three mana to cast"], "layer": null}, "raw": "as long as this artifact is untapped, each spell that would cost less than three mana to cast costs three mana to cast"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Dig Through Time", "oracle_text": "Delve (Each card you exile from your graveyard while casting this spell pays for {1}.)\nLook at the top seven cards of your library. Put two of them into your hand and the rest on the bottom of your library in any order.", "type_line": "Instant", "mana_cost": "{6}{U}{U}", "cmc": 8.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Dig Through Time", "abilities": [{"__ast_type__": "Keyword", "name": "delve", "args": [], "raw": "delve"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "LookAt", "kind": "look_at", "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "zone": "library_top_n", "count": 1}], "layer": null}, "raw": "look at the top seven cards of your library"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "card_from_revealed", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "hand", "count": 2, "optional": false, "shuffle_after": false, "reveal": true, "rest": "bottom"}], "layer": null}, "raw": "put two of them into your hand and the rest on the bottom of your library in any order"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func paymentMinGame(t *testing.T, spell, cost string, cmc, graveyard int) (*GameState, *Card) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(paymentMinRows)))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(109)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	triAST, _ := c.Get("Trinisphere")
	addBattlefieldWithAST(gs, 1, "Trinisphere", 0, 0, triAST, "artifact")
	for i := 0; i < graveyard; i++ {
		gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, &Card{Name: "Wastes", Owner: 0, Types: []string{"land"}})
	}
	ast, ok := c.Get(spell)
	if !ok {
		t.Fatalf("fixture missing %q", spell)
	}
	card := &Card{Name: spell, Owner: 0, CMC: cmc, ManaCostString: cost, Types: []string{"sorcery"}, AST: ast}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	return gs, card
}

func TestDelveAfterTrinisphere_TreasureCruise(t *testing.T) {
	gs, card := paymentMinGame(t, "Treasure Cruise", "{7}{U}", 8, 7)
	if got := CalculateTotalCost(gs, card, 0); got != 1 {
		t.Fatalf("eight total, seven paid by delve: one mana left to pay, got %d", got)
	}
}

// Sibling (not on the benchmark): Dig Through Time with six cards to
// exile leaves {U}{U}, not three.
func TestDelveAfterTrinisphere_DigThroughTime(t *testing.T) {
	gs, card := paymentMinGame(t, "Dig Through Time", "{6}{U}{U}", 8, 6)
	if got := CalculateTotalCost(gs, card, 0); got != 2 {
		t.Fatalf("eight total, six paid by delve: two mana left to pay, got %d", got)
	}
	// Without cards to exile Trinisphere changes nothing (eight is more
	// than three); a one-mana spell still costs three.
	gs2, card2 := paymentMinGame(t, "Dig Through Time", "{6}{U}{U}", 8, 0)
	if got := CalculateTotalCost(gs2, card2, 0); got != 8 {
		t.Fatalf("no delve: eight, got %d", got)
	}
}
