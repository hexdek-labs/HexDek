package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Sirocco (not on the benchmark): "Target player reveals their hand. For
// each blue instant card revealed this way, that player discards that card
// unless they pay 4 life." Each such card is an offer through the shared
// unless-pay decision (for_each_unless_rider.go). 4 seats; verbatim row.
func TestForEachUnless_SiroccoRevealedHand(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(siroccoRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Sirocco")
	for _, pay := range []bool{true, false} {
		h := &unlessHat{pay: pay}
		gs := fvGame(t, h)
		blue1 := &Card{Name: "Counterspell", Owner: 2, Types: []string{"instant"}, Colors: []string{"U"}}
		blue2 := &Card{Name: "Brainstorm", Owner: 2, Types: []string{"instant"}, Colors: []string{"U"}}
		red := &Card{Name: "Shock", Owner: 2, Types: []string{"instant"}, Colors: []string{"R"}}
		gs.Seats[2].Hand = []*Card{blue1, red, blue2}
		gs.Seats[2].Life = 30
		card := &Card{Name: "Sirocco", Owner: 0, AST: ast, Types: []string{"instant"}, CMC: 1, ManaCostString: "{1}"}
		gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
		AddMana(gs, gs.Seats[0], "C", 1, "probe")
		if err := CastSpell(gs, 0, card, nil); err != nil {
			t.Fatal(err)
		}
		DrainStack(gs)
		if len(h.offers) != 2 || h.offers[0].Life != 4 {
			t.Fatalf("pay=%v: offers %+v, want two 4-life offers", pay, h.offers)
		}
		wantHand, wantLife := 1, 30
		if pay {
			wantHand, wantLife = 3, 22
		}
		if len(gs.Seats[2].Hand) != wantHand || gs.Seats[2].Life != wantLife {
			t.Errorf("pay=%v: hand %d life %d, want %d %d", pay, len(gs.Seats[2].Hand), gs.Seats[2].Life, wantHand, wantLife)
		}
	}
}

const siroccoRows = `
{"name": "Sirocco", "oracle_text": "Target player reveals their hand. For each blue instant card revealed this way, that player discards that card unless they pay 4 life.", "type_line": "Instant", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Sirocco", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Reveal", "kind": "reveal", "source": "target_hand", "count": 1, "actor": "controller"}], "layer": null}, "raw": "target player reveals their hand"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "for_each", "args": ["blue instant card revealed this way", "that player discards that card unless they pay 4 life"]}, "modification": {"__ast_type__": "Modification", "kind": "for_each_rider", "args": ["blue instant card revealed this way", "that player discards that card unless they pay 4 life"], "layer": null}, "raw": "for each blue instant card revealed this way, that player discards that card unless they pay 4 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
