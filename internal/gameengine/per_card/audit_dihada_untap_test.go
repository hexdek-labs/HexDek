package per_card

import "testing"

func TestDihada_MinusElevenRespectsStunCounters(t *testing.T) {
	gs := newGame(t, 2)
	dihada := addPerm(gs, 0, "Dihada, Binder of Wills", "planeswalker")
	stunned := addPerm(gs, 1, "Stunned creature", "creature")
	stunned.Tapped = true
	stunned.Counters = map[string]int{"stun": 1}
	ready := addPerm(gs, 1, "Tapped creature", "creature")
	ready.Tapped = true

	dihadaMinusEleven(gs, dihada)

	if stunned.Controller != 0 || !stunned.Tapped || stunned.Counters["stun"] != 0 {
		t.Fatal("Dihada should gain control of the stunned creature and remove a stun counter")
	}
	if ready.Controller != 0 || ready.Tapped {
		t.Fatal("Dihada should gain control and untap a creature without stun counters")
	}
}
