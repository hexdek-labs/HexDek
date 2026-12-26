package tournament

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r8 g704: Lost Monarch of Ifnir's "At the beginning of your second
// main phase, if a player was dealt combat damage by a Zombie this turn,
// mill three cards, ..." never fired. The turn runner dispatched only the
// per_card postcombat_main_controller event at the second main phase, never
// the AST phase triggers. Row from the prod ast_dataset.jsonl.
const lostMonarchRow = `{"name": "Lost Monarch of Ifnir", "oracle_text": "Afflict 3 (Whenever this creature becomes blocked, defending player loses 3 life.)\nOther Zombies you control have afflict 3.\nAt the beginning of your second main phase, if a player was dealt combat damage by a Zombie this turn, mill three cards, then you may return a creature card from your graveyard to your hand.", "type_line": "Creature — Zombie Noble", "mana_cost": "{3}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Lost Monarch of Ifnir", "abilities": [{"__ast_type__": "Keyword", "name": "afflict", "args": [3], "raw": "afflict 3"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_you_control_have", "args": ["other zombies", "afflict 3"], "layer": null}, "raw": "other zombies you control have afflict 3"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "beginning_of_ordinal_step", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if a player was dealt combat damage by a zombie this turn, mill three cards, then you may return a creature card from your graveyard to your hand"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your second main phase, if a player was dealt combat damage by a zombie this turn, mill three cards, then you may return a creature card from your graveyard to your hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestLostMonarch_SecondMainTriggerFires(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(lostMonarchRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Lost Monarch of Ifnir")
	if !ok {
		t.Fatal("no Lost Monarch row")
	}
	gs := gameengine.NewGameStateSeeded(2, 7041, nil)
	gs.Active = 0
	gs.Turn = 5
	for i, seat := range gs.Seats {
		seat.Life = 40
		for range 15 {
			seat.Library = append(seat.Library, &gameengine.Card{Name: "Filler Bear", Owner: i, Types: []string{"creature"}})
		}
	}
	lm := &gameengine.Permanent{
		Card: &gameengine.Card{Name: "Lost Monarch of Ifnir", Owner: 0, Types: []string{"creature", "zombie", "noble"},
			BasePower: 4, BaseToughness: 4, AST: ast},
		Controller: 0, Owner: 0, Counters: map[string]int{}, Flags: map[string]int{},
	}
	gs.Seats[0].Battlefield = []*gameengine.Permanent{lm}
	takeTurnImpl(gs, nil)
	hitPlayer, milled := false, false
	for _, ev := range gs.EventLog {
		if ev.Kind == "damage" && ev.Source == "Lost Monarch of Ifnir" && ev.Details["target_kind"] == "player" {
			hitPlayer = true
		}
		if ev.Kind == "mill_batch" && ev.Source == "Lost Monarch of Ifnir" {
			milled = true
		}
	}
	if !hitPlayer {
		t.Skip("Lost Monarch didn't connect this turn; the scenario needs combat damage by a Zombie")
	}
	if !milled {
		t.Fatal("a Zombie dealt combat damage this turn but Lost Monarch's second-main trigger didn't mill")
	}
}
