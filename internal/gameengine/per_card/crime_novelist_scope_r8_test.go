package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r8 g702: Crime Novelist ("Whenever you sacrifice an artifact")
// put a trigger on the stack when an opponent sacrificed a Treasure.
func TestCrimeNovelistR8_OnlyYourSacrifices(t *testing.T) {
	gs := newGame(t, 2)
	cn := addPerm(gs, 0, "Crime Novelist", "creature")
	cn.Card.BaseToughness = 2
	withText(cn, "whenever you sacrifice an artifact, put a +1/+1 counter on this creature and add {r}")
	sac := func(p *gameengine.Permanent) {
		gameengine.FireCardTrigger(gs, "artifact_sacrificed", map[string]interface{}{
			"perm": p, "card": p.Card, "controller_seat": p.Controller, "card_name": p.Card.Name,
		})
	}
	sac(addPerm(gs, 1, "Treasure", "artifact", "treasure"))
	if got := perCardPushes(gs, "Crime Novelist"); got != 0 {
		t.Fatalf("Crime Novelist put %d trigger(s) on the stack for an opponent's sacrifice, want 0", got)
	}
	sac(addPerm(gs, 0, "Clue", "artifact", "clue"))
	if got := perCardPushes(gs, "Crime Novelist"); got != 1 {
		t.Fatalf("Crime Novelist triggered %d time(s) for its controller's sacrifice, want 1", got)
	}
}
