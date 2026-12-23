package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestFrayingSanityAudit_CountsActualGraveyardEntries(t *testing.T) {
	gs := newGame(t, 2)
	gs.Phase, gs.Step = "main", "precombat_main"
	addLibrary(gs, 1, "Initial mill", "A", "B", "C")
	curse := &gameengine.Card{Name: "Fraying Sanity", Types: []string{"enchantment", "aura", "curse"}, CMC: 3}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, curse)
	gameengine.AddMana(gs, gs.Seats[0], "U", 3, "test")
	if err := gameengine.CastSpell(gs, 0, curse, []gameengine.Target{{Kind: gameengine.TargetKindSeat, Seat: 1}}); err != nil {
		t.Fatal(err)
	}
	discarded := &gameengine.Card{Name: "Discarded", Owner: 1, Types: []string{"sorcery"}}
	gs.Seats[1].Hand = append(gs.Seats[1].Hand, discarded)
	gameengine.DiscardCard(gs, discarded, 1)
	gameengine.MillBatch(gs, []int{1}, 1, nil)
	gameengine.FirePhaseTriggers(gs, "ending", "end_step")
	if got := len(gs.Seats[1].Graveyard); got != 4 {
		t.Fatalf("graveyard contains %d cards, want discard + initial mill + two from curse", got)
	}
}

func TestPlayerAura_GenericAttachmentOnCastAndZoneEntry(t *testing.T) {
	for _, cast := range []bool{true, false} {
		gs := newGame(t, 3)
		gs.Phase, gs.Step = "main", "precombat_main"
		card := &gameengine.Card{
			Name: "Player Aura probe", Types: []string{"enchantment", "aura"}, CMC: 1, ManaCostString: "{1}",
			AST: &gameast.CardAST{Abilities: []gameast.Ability{&gameast.Keyword{Name: "enchant player", Raw: "Enchant player"}}},
		}
		if cast {
			gs.Seats[0].Hand = []*gameengine.Card{card}
			gameengine.AddMana(gs, gs.Seats[0], "C", 1, "fixture")
			err := gameengine.CastSpell(gs, 0, card, []gameengine.Target{{Kind: gameengine.TargetKindSeat, Seat: 1}})
			if err != nil {
				t.Fatal(err)
			}
		} else {
			gs.Seats[0].Library = []*gameengine.Card{card}
			gameengine.MoveCard(gs, card, 0, "library", "battlefield", "player Aura fixture")
		}
		if len(gs.Seats[0].Battlefield) != 1 {
			t.Fatalf("cast=%t: expected the Aura to remain on the battlefield", cast)
		}
		seat, ok := gameengine.EnchantedPlayer(gs, gs.Seats[0].Battlefield[0])
		if !ok || cast && seat != 1 {
			t.Fatalf("cast=%t: unexpected attachment (%d, %t)", cast, seat, ok)
		}
	}
}
