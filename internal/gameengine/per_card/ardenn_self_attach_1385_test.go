package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1385 — Ardenn's attach handler picks the highest-power creature and
// attaches every unattached Equipment to it. A Reconfigure creature-
// Equipment (Lion Sash grows with +1/+1 counters) could be that creature,
// and was then attached to itself: AttachmentConsistency fired on prod
// 4-11 times a day. Rograkh/Ardenn + Lion Sash is a real prod deck.
func TestArdenn_DoesNotAttachEquipmentToItself(t *testing.T) {
	gs := newGame(t, 2)
	addPerm(gs, 0, "Ardenn, Intrepid Archaeologist", "legendary", "creature", "kor", "scout")
	sash := addPerm(gs, 0, "Lion Sash", "artifact", "creature", "equipment", "cat")
	sash.Card.BasePower, sash.Card.BaseToughness = 5, 5
	bears := addPerm(gs, 0, "Grizzly Bears", "creature")
	bears.Card.BasePower, bears.Card.BaseToughness = 2, 2
	sword := addPerm(gs, 0, "Bonesplitter", "artifact", "equipment")
	gameengine.FireCardTrigger(gs, "upkeep_controller", map[string]interface{}{"active_seat": 0})
	if sash.AttachedTo == sash {
		t.Fatalf("Lion Sash was attached to itself")
	}
	if sword.AttachedTo == nil {
		t.Errorf("Bonesplitter was not attached")
	}
}
