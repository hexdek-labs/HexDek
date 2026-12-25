package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1291 — Rapid Hybridization was cast with no creature on any
// battlefield, then fizzled (tape g33 #48-#52). A spell whose body needs a
// target can't be cast without a legal one (CR 601.2c): the cast is
// refused before any cost is paid. Row: rapidHybridizationRow
// (chain_controller_1322_test.go, verbatim prod entry).
func TestCastTargetGate_RapidHybridizationNeedsACreature(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(rapidHybridizationRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Rapid Hybridization")
	gs := sbGame(t)
	card := &Card{Name: "Rapid Hybridization", Owner: 0, Types: []string{"instant"}, ManaCostString: "{U}", CMC: 1, AST: ast}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	p := EnsureTypedPool(gs.Seats[0])
	*p = ColoredManaPool{Any: 1}
	gs.Seats[0].ManaPool = 1
	if err := CastSpell(gs, 0, card, nil); err == nil {
		t.Fatalf("Rapid Hybridization was cast with no creature to target")
	}
	if len(gs.Stack) != 0 {
		t.Errorf("stack has %d items, want 0", len(gs.Stack))
	}
	if EnsureTypedPool(gs.Seats[0]).Total() != 1 {
		t.Errorf("mana was spent on a refused cast")
	}

	// With a creature on the battlefield it can be cast.
	addBattlefield(gs, 1, "Grizzly Bears", 2, 2, "creature")
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Errorf("cast with a legal target refused: %v", err)
	}
}
