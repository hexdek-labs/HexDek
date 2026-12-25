package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1442: Lost Monarch of Ifnir — "At the beginning of your second main
// phase, if a player was dealt combat damage by a Zombie this turn, mill
// three cards, then you may return a creature card from your graveyard to
// your hand." The condition had no parseConditionText case, so the
// trigger never did anything. Row is the verbatim prod ast_dataset.jsonl
// entry.
const lostMonarchRows = `
{"name": "Lost Monarch of Ifnir", "oracle_text": "Afflict 3 (Whenever this creature becomes blocked, defending player loses 3 life.)\nOther Zombies you control have afflict 3.\nAt the beginning of your second main phase, if a player was dealt combat damage by a Zombie this turn, mill three cards, then you may return a creature card from your graveyard to your hand.", "type_line": "Creature — Zombie Noble", "mana_cost": "{3}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Lost Monarch of Ifnir", "abilities": [{"__ast_type__": "Keyword", "name": "afflict", "args": [3], "raw": "afflict 3"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_you_control_have", "args": ["other zombies", "afflict 3"], "layer": null}, "raw": "other zombies you control have afflict 3"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "beginning_of_ordinal_step", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if a player was dealt combat damage by a zombie this turn, mill three cards, then you may return a creature card from your graveyard to your hand"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your second main phase, if a player was dealt combat damage by a zombie this turn, mill three cards, then you may return a creature card from your graveyard to your hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func lostMonarchGame(t *testing.T) (*GameState, *Permanent, gameast.Effect) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(lostMonarchRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Lost Monarch of Ifnir")
	if !ok {
		t.Fatal("no AST row")
	}
	var eff gameast.Effect
	for _, ab := range ast.Abilities {
		if tr, ok := ab.(*gameast.Triggered); ok {
			eff = tr.Effect
		}
	}
	if eff == nil {
		t.Fatal("no triggered ability")
	}
	gs := NewGameState(2, rand.New(rand.NewSource(17)), nil)
	gs.Turn, gs.Active = 7, 0
	gs.Phase, gs.Step = "main", "postcombat_main"
	for i := 0; i < 5; i++ {
		gs.Seats[0].Library = append(gs.Seats[0].Library, &Card{Name: "Swamp", Owner: 0, Types: []string{"land"}})
	}
	monarch := addBattlefieldWithAST(gs, 0, "Lost Monarch of Ifnir", 4, 4, ast, "creature", "zombie")
	return gs, monarch, eff
}

func TestLostMonarch_ZombieCombatDamageMills(t *testing.T) {
	gs, monarch, eff := lostMonarchGame(t)
	zombie := &Card{Name: "Gravecrawler", Owner: 0, Types: []string{"creature", "zombie"}}
	gs.Seats[0].Turn.CombatDamageBy = append(gs.Seats[0].Turn.CombatDamageBy, zombie)
	dead := &Card{Name: "Dead Bear", Owner: 0, Types: []string{"creature", "bear"}}
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, dead)
	ResolveEffect(gs, monarch, eff)
	DrainStack(gs)
	if got := len(gs.Seats[0].Library); got != 2 {
		t.Errorf("library has %d cards after the trigger, want 2 (milled three)", got)
	}
	inHand := false
	for _, c := range gs.Seats[0].Hand {
		if c == dead {
			inHand = true
		}
	}
	if !inHand {
		t.Error("the creature card in the graveyard was not returned to hand")
	}
}

func TestLostMonarch_NoZombieDamageDoesNothing(t *testing.T) {
	gs, monarch, eff := lostMonarchGame(t)
	human := &Card{Name: "Thalia's Lieutenant", Owner: 0, Types: []string{"creature", "human", "soldier"}}
	gs.Seats[0].Turn.CombatDamageBy = append(gs.Seats[0].Turn.CombatDamageBy, human)
	ResolveEffect(gs, monarch, eff)
	DrainStack(gs)
	if got := len(gs.Seats[0].Library); got != 5 {
		t.Errorf("library has %d cards, want 5 (no Zombie dealt combat damage)", got)
	}
}
