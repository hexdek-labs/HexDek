package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1513 sweep (the Beast Within class, #1514): single-target removal
// handlers re-picked their "best" target at resolution instead of using
// the one announced at cast. Each test announces the permanent the policy
// pick would NOT choose and checks that it is the one affected.

func spellItem(seat int, name string, target *gameengine.Permanent) *gameengine.StackItem {
	item := &gameengine.StackItem{Kind: "spell", Controller: seat,
		Card: &gameengine.Card{Name: name, Owner: seat, Types: []string{"instant"}}}
	if target != nil {
		item.Targets = []gameengine.Target{{Kind: gameengine.TargetKindPermanent, Permanent: target, Seat: target.Controller}}
	}
	return item
}

func sweepOnBF(gs *gameengine.GameState, p *gameengine.Permanent) bool {
	for _, q := range gs.Seats[p.Controller].Battlefield {
		if q == p {
			return true
		}
	}
	return false
}

func TestAnnouncedTargetSweep_ChainOfVapor(t *testing.T) {
	gs := newGame(t, 2)
	big := addPerm(gs, 1, "Big Threat", "creature")
	big.Card.BasePower, big.Card.BaseToughness, big.Card.CMC = 6, 6, 6
	small := addPerm(gs, 1, "Small Thing", "artifact")
	small.Card.CMC = 1
	chainOfVaporResolve(gs, spellItem(0, "Chain of Vapor", small))
	if sweepOnBF(gs, small) {
		t.Fatal("Chain of Vapor didn't bounce its announced target")
	}
	if !sweepOnBF(gs, big) {
		t.Fatal("Chain of Vapor bounced a permanent it didn't target")
	}
}

func TestAnnouncedTargetSweep_AnguishedUnmaking(t *testing.T) {
	gs := newGame(t, 2)
	big := addPerm(gs, 1, "Big Threat", "creature")
	big.Card.BasePower, big.Card.BaseToughness, big.Card.CMC = 6, 6, 6
	small := addPerm(gs, 1, "Small Thing", "enchantment")
	small.Card.CMC = 1
	anguishedUnmakingResolve(gs, spellItem(0, "Anguished Unmaking", small))
	if sweepOnBF(gs, small) || !sweepOnBF(gs, big) {
		t.Fatalf("Anguished Unmaking exiled the wrong permanent (announced gone=%v, other present=%v)",
			!sweepOnBF(gs, small), sweepOnBF(gs, big))
	}
}

func TestAnnouncedTargetSweep_AbradeUsesTheAnnouncedMode(t *testing.T) {
	gs := newGame(t, 2)
	relic := addPerm(gs, 1, "Mana Vault", "artifact")
	relic.Card.CMC = 1
	bear := addPerm(gs, 1, "Bear", "creature")
	bear.Card.BasePower, bear.Card.BaseToughness = 2, 2
	abradeResolve(gs, spellItem(0, "Abrade", bear))
	if !sweepOnBF(gs, relic) {
		t.Fatal("Abrade destroyed an artifact although it targeted a creature")
	}
	if bear.MarkedDamage != 3 && sweepOnBF(gs, bear) {
		t.Fatalf("Abrade's announced creature has %d damage, want 3", bear.MarkedDamage)
	}
}

func TestAnnouncedTargetSweep_TorchTheTower(t *testing.T) {
	gs := newGame(t, 2)
	big := addPerm(gs, 1, "Big", "creature")
	big.Card.BasePower, big.Card.BaseToughness = 6, 6
	small := addPerm(gs, 1, "Small", "creature")
	small.Card.BasePower, small.Card.BaseToughness = 1, 4
	torchTheTowerResolve(gs, spellItem(0, "Torch the Tower", small))
	if small.MarkedDamage != 2 || big.MarkedDamage != 0 {
		t.Fatalf("damage: announced=%d other=%d, want 2 and 0", small.MarkedDamage, big.MarkedDamage)
	}
}

func TestAnnouncedTargetSweep_GoneTargetDoesNothing(t *testing.T) {
	gs := newGame(t, 2)
	other := addPerm(gs, 1, "Other", "creature")
	other.Card.BasePower, other.Card.BaseToughness = 5, 5
	gone := &gameengine.Permanent{Card: &gameengine.Card{Name: "Gone", Owner: 1, Types: []string{"creature"}}, Controller: 1, Owner: 1}
	chainOfVaporResolve(gs, spellItem(0, "Chain of Vapor", gone))
	if !sweepOnBF(gs, other) {
		t.Fatal("Chain of Vapor's target left the battlefield; it must not bounce something else")
	}
}
