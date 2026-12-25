package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r5 g404: Temmet's "Zombies you control get +1/+1 until end of turn"
// was stamped as permanent +1/+1 counters, so the pump never wore off and
// stacked across turns (it decided the game). Verbatim prod AST row.
const temmetRow = `{"name": "Temmet, Naktamun's Will", "oracle_text": "Vigilance, menace\nWhenever you attack, draw a card, then discard a card.\nWhenever you draw a card, Zombies you control get +1/+1 until end of turn.", "type_line": "Legendary Creature — Zombie Wizard", "mana_cost": "{2}{W}{U}{B}", "cmc": 5.0, "colors": ["B", "U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Temmet, Naktamun's Will", "abilities": [{"__ast_type__": "Keyword", "name": "vigilance", "args": [], "raw": "vigilance"}, {"__ast_type__": "Keyword", "name": "menace", "args": [], "raw": "menace"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "you_attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Discard", "kind": "discard", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "chosen_by": "controller"}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you attack, draw a card, then discard a card"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "draw_card", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["zombies you control get +1/+1 until end of turn"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you draw a card, zombies you control get +1/+1 until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func temmetGame(t *testing.T) (*gameengine.GameState, *gameengine.Permanent, *gameengine.Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(temmetRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Temmet, Naktamun's Will")
	if !ok {
		t.Fatal("no AST row")
	}
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	for s := 0; s < 2; s++ {
		for i := 0; i < 10; i++ {
			gs.Seats[s].Library = append(gs.Seats[s].Library, &gameengine.Card{Name: "Library Card", Owner: s})
		}
	}
	temmet := addPerm(gs, 0, "Temmet, Naktamun's Will", "creature", "legendary", "zombie")
	temmet.Card.AST = ast
	temmet.Card.BasePower, temmet.Card.BaseToughness = 2, 2
	zombie := addPerm(gs, 0, "Wayward Servant", "creature", "zombie")
	zombie.Card.BasePower, zombie.Card.BaseToughness = 2, 2
	return gs, temmet, zombie
}

func TestTemmet_DrawPumpIsUntilEndOfTurn(t *testing.T) {
	gs, _, zombie := temmetGame(t)
	gameengine.DrawCards(gs, 0, 1, nil)
	gameengine.DrainStack(gs)
	if got := gs.PowerOf(zombie); got != 3 {
		t.Fatalf("Zombie power %d after one draw, want 3", got)
	}
	if n := zombie.Counters["+1/+1"]; n != 0 {
		t.Fatalf("the pump left %d permanent +1/+1 counters", n)
	}
	gameengine.DrawCards(gs, 1, 1, nil)
	gameengine.DrainStack(gs)
	if got := gs.PowerOf(zombie); got != 3 {
		t.Fatalf("an opponent's draw pumped Temmet's Zombies (power %d, want 3)", got)
	}
	gameengine.ScanExpiredDurations(gs, "ending", "cleanup")
	if got := gs.PowerOf(zombie); got != 2 {
		t.Fatalf("Zombie power %d after cleanup, want 2 (the pump wears off)", got)
	}
}

func TestTemmet_AttackLootsOnce(t *testing.T) {
	gs, _, _ := temmetGame(t)
	gs.Phase, gs.Step = "combat", "declare_attackers"
	lib := len(gs.Seats[0].Library)
	if got := gameengine.DeclareAttackers(gs, 0); len(got) == 0 {
		t.Fatal("nothing attacked")
	}
	gameengine.DrainStack(gs)
	if got := lib - len(gs.Seats[0].Library); got != 1 {
		t.Fatalf("Temmet's attack loot drew %d cards, want 1", got)
	}
}
