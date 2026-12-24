package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// The Black Gate: "As The Black Gate enters, you may pay 3 life. If you
// don't, it enters tapped." The prod AST carries the clause only as the
// per-card placeholder black_gate_etb_pay_3_life_or_tapped, so the
// entry-payment pattern (which reads the AST raw text) never saw it and
// the land entered untapped for free (tape r3 g201 #347, g204 #22,
// g206 #13). The row is the verbatim prod ast_dataset.jsonl entry.
const blackGateRow = `{"name": "The Black Gate", "oracle_text": "As The Black Gate enters, you may pay 3 life. If you don't, it enters tapped.\n{T}: Add {B}.\n{1}{B}, {T}: Choose a player with the most life or tied for most life. Target creature can't be blocked by creatures that player controls this turn.", "type_line": "Legendary Land — Gate", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "The Black Gate", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["black_gate_etb_pay_3_life_or_tapped"], "layer": null}, "raw": "<per-card:black_gate_etb_pay_3_life_or_tapped>"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{B}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{T}: Add {B}."}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["{1}{B}"]}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["<per-card:black_gate_creature_unblockable_by_richest>"], "layer": null}, "timing_restriction": null, "raw": "<per-card:black_gate_creature_unblockable_by_richest>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestBlackGate_PaysThreeLifeOrEntersTapped(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(blackGateRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("The Black Gate")
	card := &Card{Name: "The Black Gate", Owner: 0, Types: []string{"land", "legendary", "gate"}, AST: ast}
	if got := EntryLifePaymentCost(card); got != 3 {
		t.Fatalf("EntryLifePaymentCost(The Black Gate) = %d, want 3", got)
	}
	gs := newFixtureGame(t)
	gs.Seats[0].Life = 40
	perm := addBattlefield(gs, 0, "The Black Gate", 0, 0, "land", "legendary", "gate")
	perm.Card.AST = ast
	ApplyEntryLifePayment(gs, perm)
	paid := gs.Seats[0].Life == 37 && !perm.Tapped
	declined := gs.Seats[0].Life == 40 && perm.Tapped
	if !paid && !declined {
		t.Errorf("The Black Gate entered with life %d, tapped=%v: it must cost 3 life or enter tapped", gs.Seats[0].Life, perm.Tapped)
	}
}
