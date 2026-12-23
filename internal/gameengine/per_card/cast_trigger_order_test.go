package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1130 — cast triggers fired (and their batch drained) before the spell
// was pushed onto the stack, so every "copy that spell" per_card handler
// found nothing ("spell_not_on_stack"). Riku of Two Reflections copying a
// sorcery through the real CastSpell must now produce the copy.
func TestCastTriggerOrder_RikuCopiesTheSorcery(t *testing.T) {
	gs := newGame(t, 2)
	addPerm(gs, 0, "Riku of Two Reflections", "legendary", "creature")
	for i := 0; i < 10; i++ {
		gs.Seats[0].Library = append(gs.Seats[0].Library, &gameengine.Card{Name: "Filler", Owner: 0})
	}
	divination := &gameengine.Card{
		Name: "Divination", Owner: 0, Types: []string{"sorcery"}, CMC: 3,
		AST: &gameast.CardAST{Name: "Divination", Abilities: []gameast.Ability{
			&gameast.Static{Modification: &gameast.Modification{
				ModKind: "typed_spell_effect",
				Args:    []interface{}{&gameast.Draw{Count: *gameast.NumInt(2)}},
			}, Raw: "draw two cards"},
		}},
	}
	gs.Seats[0].Hand = []*gameengine.Card{divination}
	gs.Seats[0].ManaPool = 6 // 3 for the spell + 3 for Riku's copy
	if err := gameengine.CastSpell(gs, 0, divination, nil); err != nil {
		t.Fatal(err)
	}
	gameengine.DrainStack(gs)
	for _, ev := range gs.EventLog {
		if ev.Kind == "per_card_failed" {
			if r, _ := ev.Details["reason"].(string); r == "spell_not_on_stack" {
				t.Fatalf("Riku could not find the spell it triggered on: spell_not_on_stack")
			}
		}
	}
	if got := len(gs.Seats[0].Hand); got != 4 {
		t.Errorf("Divination + Riku's copy should draw 4, hand = %d", got)
	}
}
