package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1716: an orphan-sweep cease of a card still being cast. Local repro of
// the prod "ceased by the orphan sweep after the game had ended; last move
// exile->stack" shape (Spodem / Ayula / Dina / Cruelclaw, seed 5448):
// Eviscerator's Insight is flashed back; it leaves the graveyard, then its
// additional cost sacrifices Blood Artist, Blood Artist's drain kills the
// last opponent, and the game-end orphan sweep ceases the Insight, which
// is in no zone until the stack push. It then resolves into exile ceased.
// Verbatim prod rows, 4 seats.
func TestOrphanSweptCardBeingCastIsRevived(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(orphanSweptCastRows))
	if err != nil {
		t.Fatal(err)
	}
	gs := newGame(t, 4)
	gs.Active, gs.Phase, gs.Step = 3, "main", "precombat_main"
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			c := &gameengine.Card{Name: "Filler", Owner: i, Types: []string{"land"}}
			gameengine.MintOGInstanceID(gs, c)
			gs.Seats[i].Library = append(gs.Seats[i].Library, c)
		}
	}
	// Seats 0 and 1 are out; seat 2 is at 1 life.
	for _, s := range []int{0, 1} {
		gs.Seats[s].Lost = true
		gs.Seats[s].LossReason = "test"
		gameengine.HandleSeatElimination(gs, s)
	}
	gs.Seats[2].Life = 1

	artistAST, _ := corpus.Get("Blood Artist")
	artist := addPerm(gs, 3, "Blood Artist", "creature")
	artist.Card.AST = artistAST
	gameengine.MintOGInstanceID(gs, artist.Card)

	insightAST, _ := corpus.Get("Eviscerator's Insight")
	insight := &gameengine.Card{Name: "Eviscerator's Insight", Owner: 3, AST: insightAST, Types: []string{"instant"}, ManaCostString: "{1}{B}", CMC: 2}
	gameengine.MintOGInstanceID(gs, insight)
	gs.Seats[3].Graveyard = append(gs.Seats[3].Graveyard, insight)
	gameengine.AddMana(gs, gs.Seats[3], "B", 6, "probe")

	res, err := gameengine.CastFlashback(gs, 3, insight, -1)
	if err != nil {
		t.Fatalf("flashback: %v", err)
	}
	gameengine.FinishGraveyardCast(gs, 3, res.StackItem)
	if !gs.Seats[2].Lost {
		t.Fatalf("Blood Artist's drain did not kill seat 2 (life %d)", gs.Seats[2].Life)
	}
	for _, v := range gameengine.RunAllInvariants(gs) {
		if v.Name == "ZoneConservation" {
			t.Errorf("%s", v.Message)
		}
	}
}

const orphanSweptCastRows = `{"name": "Eviscerator's Insight", "oracle_text": "As an additional cost to cast this spell, sacrifice an artifact or creature.\nDraw two cards.\nFlashback {4}{B} (You may cast this card from your graveyard for its flashback cost and any additional costs. Then exile it.)", "type_line": "Instant", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Eviscerator's Insight", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "additional_cost", "args": ["as an additional cost to cast this spell, sacrifice an artifact or creature"], "layer": null}, "raw": "as an additional cost to cast this spell, sacrifice an artifact or creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Draw", "kind": "draw", "count": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "draw two cards"}, {"__ast_type__": "Keyword", "name": "flashback", "args": ["{4}{b}"], "raw": "flashback {4}{b}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Blood Artist", "oracle_text": "Whenever this creature or another creature dies, target player loses 1 life and you gain 1 life.", "type_line": "Creature — Vampire", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Blood Artist", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "self_and_another", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature or another creature dies, target player loses 1 life and you gain 1 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
