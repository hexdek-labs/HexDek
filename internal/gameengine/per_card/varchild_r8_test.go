package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1513 / tape r8 g702: Varchild, Betrayer of Kjeldor hit players three
// times and no Survivor tokens were ever created (the card exports as a
// <long-tail> placeholder with no handler).
func TestVarchildR8_SurvivorsThenGainControl(t *testing.T) {
	gs := newGame(t, 2)
	gs.Active = 0
	v := addPerm(gs, 0, varchildName, "legendary", "creature")
	v.Card.BasePower, v.Card.BaseToughness = 3, 1
	v.Card.AST = &gameast.CardAST{Name: varchildName, Abilities: []gameast.Ability{
		&gameast.Static{Raw: "<long-tail:varchild_betrayer_of_kjeldor>", Modification: &gameast.Modification{ModKind: "custom"}},
	}}
	gameengine.FireCardTrigger(gs, "combat_damage_player", map[string]interface{}{
		"source_seat": 0, "source_card": varchildName, "defender_seat": 1, "amount": 3, "source_perm": v,
	})
	gameengine.DrainStack(gs)
	var survivors []*gameengine.Permanent
	for _, p := range gs.Seats[1].Battlefield {
		if p.Card != nil && cardIsSurvivor(p.Card) {
			survivors = append(survivors, p)
		}
	}
	if len(survivors) != 3 {
		t.Fatalf("damaged player has %d Survivors, want 3", len(survivors))
	}
	if survivors[0].Flags["cant_block"] == 0 {
		t.Fatal("Survivors an opponent controls can't block")
	}
	gameengine.DestroyPermanent(gs, v, nil)
	gameengine.DrainStack(gs)
	got := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card != nil && cardIsSurvivor(p.Card) {
			got++
		}
	}
	if got != 3 {
		t.Fatalf("Varchild's controller controls %d Survivors after it left, want 3", got)
	}
}
