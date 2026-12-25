package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r4 g301: Razorkin Needlehead ("Whenever an opponent draws a card,
// this creature deals 1 damage to them") never triggered. Row is the
// verbatim prod ast_dataset.jsonl entry.
const razorkinRow = `
{"name": "Razorkin Needlehead", "oracle_text": "This creature has first strike during your turn.\nWhenever an opponent draws a card, this creature deals 1 damage to them.", "type_line": "Creature — Human Assassin", "mana_cost": "{R}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Razorkin Needlehead", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["razorkin_first_strike_your_turn"], "layer": null}, "raw": "<per-card:razorkin_first_strike_your_turn>"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_draws_card", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["<per-card:razorkin_opp_draw_1_damage>"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "<per-card:razorkin_opp_draw_1_damage>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestRazorkinNeedlehead_OpponentDrawsTakeDamage(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(razorkinRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Razorkin Needlehead")
	if !ok {
		t.Fatal("no AST row")
	}
	gs := newGame(t, 2)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	for s := 0; s < 2; s++ {
		for i := 0; i < 5; i++ {
			gs.Seats[s].Library = append(gs.Seats[s].Library, &gameengine.Card{Name: "Island", Owner: s, Types: []string{"land"}})
		}
	}
	rk := addPerm(gs, 0, "Razorkin Needlehead", "creature", "human", "assassin")
	rk.Card.AST = ast
	rk.Card.BasePower, rk.Card.BaseToughness = 2, 1
	life0, life1 := gs.Seats[0].Life, gs.Seats[1].Life

	gameengine.DrawN(gs, 1, 2, nil)
	gameengine.DrainStack(gs)
	if got := gs.Seats[1].Life; got != life1-2 {
		t.Fatalf("opponent life %d after drawing two cards, want %d", got, life1-2)
	}
	gameengine.DrawN(gs, 0, 1, nil)
	gameengine.DrainStack(gs)
	if got := gs.Seats[0].Life; got != life0 {
		t.Fatalf("controller life %d after its own draw, want %d", got, life0)
	}
}
