package gameengine

import (
	"math/rand"
	"testing"
)

// A permanent that is a creature only through a layer effect can be
// declared as an attacker (CR 508.1a reads its current characteristics).
// Before this fix canAttackGS rejected anything whose PRINTED types lacked
// "creature", so a Mirage Mirror copying a creature, or an artifact
// animated by March of the Machines, never made the legal attacker pool.

func newFourSeatAttackGame(t *testing.T) *GameState {
	t.Helper()
	gs := NewGameState(4, rand.New(rand.NewSource(7)), nil)
	gs.Active = 0
	gs.Phase, gs.Step = "combat", "declare_attackers"
	return gs
}

func attackedWith(atk []*Permanent, p *Permanent) bool {
	for _, a := range atk {
		if a == p {
			return true
		}
	}
	return false
}

func TestAttack_LayerCopyMakesArtifactACreature_MirageMirror(t *testing.T) {
	gs := newFourSeatAttackGame(t)
	mirror := addBattlefield(gs, 0, "Mirage Mirror", 0, 0, "artifact")
	wurm := addBattlefield(gs, 1, "Craw Wurm", 6, 4, "creature")
	CopyPermanentLayered(gs, mirror, wurm, DurationEndOfTurn)

	if !gs.IsCreatureOf(mirror) {
		t.Fatalf("setup: the copy should make Mirage Mirror a creature")
	}
	if !canAttackGS(gs, mirror) {
		t.Fatalf("Mirage Mirror copying Craw Wurm should be able to attack")
	}
	if atk := DeclareAttackers(gs, 0); !attackedWith(atk, mirror) {
		t.Fatalf("Mirage Mirror copying Craw Wurm did not attack; attackers=%d", len(atk))
	}
}

// Sibling (not on the benchmark): March of the Machines animates a
// noncreature artifact in layer 4; the artifact has been there since the
// turn began, so it can attack.
func TestAttack_Layer4TypeAddCanAttack_MarchOfTheMachines(t *testing.T) {
	gs := newFourSeatAttackGame(t)
	march := addBattlefield(gs, 0, "March of the Machines", 0, 0, "enchantment")
	RegisterMarchOfTheMachines(gs, march)
	ingot := addBattlefield(gs, 0, "Mind Stone", 0, 0, "artifact")
	ingot.Card.CMC = 2

	if !gs.IsCreatureOf(ingot) {
		t.Fatalf("setup: March of the Machines should animate Mind Stone")
	}
	if !canAttackGS(gs, ingot) {
		t.Fatalf("an artifact animated by March of the Machines should be able to attack")
	}
	// A printed creature is unaffected by the change.
	bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
	if !canAttackGS(gs, bear) {
		t.Fatalf("a plain creature should be able to attack")
	}
}
