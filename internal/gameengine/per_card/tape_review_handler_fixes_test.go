package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape g7 #616-#621: Yuriko (with Sword of Feast and Famine) hit S2, whose
// hand was empty, and S1 discarded. "That player discards a card."
func TestSwordOfFeastAndFamine_DamagedPlayerDiscards(t *testing.T) {
	gs := newGame(t, 3)
	sword := addPerm(gs, 0, "Sword of Feast and Famine", "artifact", "equipment")
	yuriko := addPerm(gs, 0, "Yuriko, the Tiger's Shadow", "creature")
	sword.AttachedTo = yuriko
	gs.Seats[1].Hand = []*gameengine.Card{{Name: "Debt to the Deathless", Owner: 1}}
	gs.Seats[2].Hand = nil
	swordFeastFamineTrigger(gs, sword, map[string]interface{}{
		"source_seat": 0, "source_card": "Yuriko, the Tiger's Shadow", "defender_seat": 2,
	})
	if len(gs.Seats[1].Hand) != 1 {
		t.Fatal("a player who was not dealt damage discarded")
	}
	gs.Seats[2].Hand = []*gameengine.Card{{Name: "Island", Owner: 2}}
	swordFeastFamineTrigger(gs, sword, map[string]interface{}{
		"source_seat": 0, "source_card": "Yuriko, the Tiger's Shadow", "defender_seat": 2,
	})
	if len(gs.Seats[2].Hand) != 0 || len(gs.Seats[1].Hand) != 1 {
		t.Fatalf("the damaged player should discard: hands S1=%d S2=%d", len(gs.Seats[1].Hand), len(gs.Seats[2].Hand))
	}
}

// Tape g21 #1410-#1479: Court of Embereth made three hasty 1/1 Knights
// (handler written from wrong text). It makes one 3/1 red Knight.
func TestCourtOfEmbereth_OneThreeOneKnight(t *testing.T) {
	gs := newGame(t, 2)
	court := addPerm(gs, 0, "Court of Embereth", "enchantment")
	gameengine.BecomeMonarch(gs, 0)
	before := len(gs.Seats[0].Battlefield)
	courtOfEmberethUpkeep(gs, court, map[string]interface{}{"active_seat": 0})
	var knights []*gameengine.Permanent
	for _, p := range gs.Seats[0].Battlefield[before:] {
		if p.IsCreature() {
			knights = append(knights, p)
		}
	}
	if len(knights) != 1 {
		t.Fatalf("Court made %d Knights, want 1", len(knights))
	}
	if k := knights[0]; k.Card.BasePower != 3 || k.Card.BaseToughness != 1 || k.HasKeyword("haste") {
		t.Fatalf("Knight is %d/%d haste=%v, want 3/1 without haste", k.Card.BasePower, k.Card.BaseToughness, k.HasKeyword("haste"))
	}
}

// Tape g33 #571-#585: one Zombie token drained twice (token_created and
// permanent_etb both registered).
func TestWaywardServant_OneDrainPerZombieToken(t *testing.T) {
	gs := newGame(t, 2)
	ws := addPerm(gs, 0, "Wayward Servant", "creature", "zombie")
	ws.Card.BasePower, ws.Card.BaseToughness = 2, 2
	gs.Seats[1].Life = 40
	// The generic token-creation resolver (resolve.go) mints the token,
	// which fires permanent_etb, then fires token_created for it.
	gameengine.CreateCreatureToken(gs, 0, "Zombie", []string{"creature", "zombie"}, 2, 2)
	gameengine.FireCardTrigger(gs, "token_created", map[string]interface{}{
		"controller_seat": 0, "types": []string{"creature", "zombie"},
	})
	gameengine.DrainStack(gs)
	if got := 40 - gs.Seats[1].Life; got != 1 {
		t.Fatalf("one Zombie token drained %d, want 1", got)
	}
}
