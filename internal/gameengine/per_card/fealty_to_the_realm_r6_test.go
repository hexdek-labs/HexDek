package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r6 g506 #498: Fealty to the Realm entered but "When this Aura
// enters, you become the monarch" never happened (long-tail placeholder,
// no handler).
func TestFealtyToTheRealm_EnteringMakesYouTheMonarch(t *testing.T) {
	gs := newGame(t, 3)
	gs.Turn, gs.Active = 3, 1
	host := addPerm(gs, 2, "Cosmogrand Zenith", "creature")
	host.Card.BasePower, host.Card.BaseToughness = 2, 2
	aura := addPerm(gs, 1, "Fealty to the Realm", "enchantment", "aura")
	aura.AttachedTo = host
	gameengine.InvokeETBHook(gs, aura)
	if !gameengine.IsMonarch(gs, 1) {
		t.Fatal("Fealty to the Realm's controller did not become the monarch")
	}
}
