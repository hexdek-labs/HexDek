package tournament

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// shocklandAST is the corpus parse of "As this land enters, you may pay 2
// life. If you don't, it enters tapped." (ast_dataset.jsonl, Stomping
// Ground / Overgrown Tomb): an etb_as trigger whose body pays the
// optional cost and then loses the life again.
func shocklandAST(name string) *gameast.CardAST {
	return &gameast.CardAST{Name: name, Abilities: []gameast.Ability{
		&gameast.Triggered{
			Trigger: gameast.Trigger{Event: "etb_as"},
			Effect: &gameast.Conditional{
				Condition: &gameast.Condition{Kind: "paid_optional_cost", Args: []interface{}{"pay 2 life"}},
				Body:      &gameast.LoseLife{Amount: *gameast.NumInt(2), Target: gameast.Filter{Base: "self"}},
				ElseBody:  &gameast.ModificationEffect{ModKind: "self_enters_tapped"},
			},
		},
	}}
}

func shocklandCard(name string) *gameengine.Card {
	return &gameengine.Card{
		Name: name, Types: []string{"land", "swamp", "forest"},
		TypeLine: "Land — Swamp Forest",
		AST:      shocklandAST(name),
	}
}

// Tape g45 #585-#593: Overgrown Tomb played from hand cost 6 life (33 -> 27):
// once for the entry replacement, then twice more when the parsed etb_as
// "trigger" resolved. A shockland costs 2.
func TestShocklandParsedTrigger_LandPlayChargesOnce(t *testing.T) {
	gs := gameengine.NewGameStateSeeded(4, 265102, nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	player := gs.Seats[0]
	player.Life = 40
	player.Hat = hat.NewYggdrasilHatWithNoise(nil, 0, 0)
	player.Hand = []*gameengine.Card{shocklandCard("Overgrown Tomb")}
	if !tryPlayLand(gs, 0) {
		t.Fatal("land play failed")
	}
	drainStack(gs)
	if player.Life != 38 {
		t.Fatalf("life %d after an untapped shockland, want 38 (one 2-life payment)", player.Life)
	}
	if len(player.Battlefield) != 1 || player.Battlefield[0].Tapped {
		t.Fatalf("shockland paid for should be untapped: %v", player.Battlefield)
	}
}

// The same land put onto the battlefield by an effect (a fetch, a ramp
// spell) also pays once.
func TestShocklandParsedTrigger_PutOntoBattlefieldChargesOnce(t *testing.T) {
	gs := gameengine.NewGameStateSeeded(4, 265102, nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	player := gs.Seats[0]
	player.Life = 40
	player.Hat = hat.NewYggdrasilHatWithNoise(nil, 0, 0)
	land := shocklandCard("Overgrown Tomb")
	player.Library = []*gameengine.Card{land}
	gameengine.MoveCard(gs, land, 0, "library", "battlefield", "test fetch")
	drainStack(gs)
	if player.Life != 38 && !(player.Life == 40 && len(player.Battlefield) == 1 && player.Battlefield[0].Tapped) {
		t.Fatalf("life %d after a shockland entered; want one 2-life payment (38) or a declined payment (40, tapped)", player.Life)
	}
}
