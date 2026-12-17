package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// frodo_lifelink_r179_test.go — regressions for #1119, item 5.
//
// Frodo, Sauron's Bane's Scout form grants itself lifelink. The handler
// wrote Flags["has_lifelink"], and Permanent.HasKeyword reads AST
// keywords, GrantedAbilities, Flags["kw:"+want] and keyword counters —
// never "has_lifelink". The Scout form's lifelink was inert.
//
// The clear half has its own trap: HasKeyword tests PRESENCE of the
// kw: key, not its value, so clearing with `= 0` leaves the keyword
// active. The Rogue form must DELETE it.

func TestR179_FrodoScoutFormHasLifelink(t *testing.T) {
	gs := newGame(t, 2)
	frodo := addCreature(gs, 0, "Frodo, Sauron's Bane", 1, 2)

	// idx 0 — Citizen -> Scout, which grants lifelink.
	gameengine.InvokeActivatedHook(gs, frodo, 0, map[string]interface{}{})

	if !gs.HasKeywordOf(frodo, "lifelink") {
		t.Error("Frodo's Scout form does not have lifelink through the layer-aware reader")
	}
	if !frodo.HasKeyword("lifelink") {
		t.Error("Frodo's Scout form does not have lifelink through the raw reader")
	}
}

// The Rogue form drops it per printed text. This is the half that `= 0`
// would silently get wrong.
func TestR179_FrodoRogueFormLosesLifelink(t *testing.T) {
	gs := newGame(t, 2)
	frodo := addCreature(gs, 0, "Frodo, Sauron's Bane", 1, 2)

	gameengine.InvokeActivatedHook(gs, frodo, 0, map[string]interface{}{}) // Citizen -> Scout (gains lifelink)
	if !gs.HasKeywordOf(frodo, "lifelink") {
		t.Fatal("setup: Scout form should have lifelink")
	}
	gameengine.InvokeActivatedHook(gs, frodo, 1, map[string]interface{}{}) // Scout -> Rogue (drops lifelink)

	if gs.HasKeywordOf(frodo, "lifelink") {
		t.Error("Frodo's Rogue form still has lifelink; the clear used a value, not a delete")
	}
}

// Guard: the starting Citizen form has no lifelink, or both tests above
// pass against a card that simply always has it.
func TestR179_FrodoCitizenFormHasNoLifelink(t *testing.T) {
	gs := newGame(t, 2)
	frodo := addCreature(gs, 0, "Frodo, Sauron's Bane", 1, 2)

	if gs.HasKeywordOf(frodo, "lifelink") {
		t.Error("Frodo's base Citizen form has lifelink before any transformation")
	}
}
