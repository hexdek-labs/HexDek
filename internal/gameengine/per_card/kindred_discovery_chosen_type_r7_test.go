package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r7 g606: Kindred Discovery (Artificer chosen) put a trigger on the
// stack for every creature that entered or attacked; each resolved without
// a draw. It triggers only for creatures of the chosen type.
func TestKindredDiscoveryR7_OnlyChosenType(t *testing.T) {
	gs := newGame(t, 2)
	kd := addPerm(gs, 0, "Kindred Discovery", "enchantment")
	withText(kd,
		"as this enchantment enters, choose a creature type",
		"whenever a creature you control of the chosen type enters or attacks, draw a card")
	kd.ChosenCreatureType = "artificer"
	addLibrary(gs, 0, "A", "B", "C", "D", "E")
	etb := func(e *gameengine.Permanent) {
		gameengine.FireCardTrigger(gs, "permanent_etb", map[string]interface{}{
			"perm": e, "controller_seat": e.Controller, "card": e.Card,
		})
	}
	thopter := addPerm(gs, 0, "Thopter Token", "artifact", "creature", "thopter")
	thopter.Card.BaseToughness = 1
	etb(thopter)
	fireAttack(gs, thopter)
	if got := perCardPushes(gs, "Kindred Discovery"); got != 0 {
		t.Fatalf("Kindred Discovery put %d trigger(s) on the stack for a Thopter, want 0", got)
	}
	art := addPerm(gs, 0, "Tinkerer", "creature", "human", "artificer")
	art.Card.BaseToughness = 2
	etb(art)
	if got := perCardPushes(gs, "Kindred Discovery"); got != 1 {
		t.Fatalf("Kindred Discovery triggered %d time(s) for an Artificer entering, want 1", got)
	}
	fireAttack(gs, art)
	if got := perCardPushes(gs, "Kindred Discovery"); got != 2 {
		t.Fatalf("Kindred Discovery triggered %d time(s) in total after an Artificer attacked, want 2", got)
	}
}
