package gameengine

import (
	"testing"
)

// TestR179_OrdinalDoesNotLeakPastTheStaticLoop — pendingStaticOrdinal is
// scoped exactly like r178's pendingStaticCondition. If it survived the
// loop, the sibling scanners that run after it inside
// RegisterContinuousEffectsForPermanent (registerAttachmentBuffs,
// registerAuraLoses, registerKeywordGrantStatics …) would get a stale
// suffix and lose their own cross-path dedup.
func TestR179_OrdinalDoesNotLeakPastTheStaticLoop(t *testing.T) {
	gs := newFixtureGame(t)
	p := addBattlefieldWithAST(gs, 0, "R179 Double Buff", 0, 0, r179TwoBuffCard(), "creature")
	RegisterContinuousEffectsForPermanent(gs, p)
	if gs.pendingStaticOrdinal != 0 {
		t.Errorf("pendingStaticOrdinal = %d after registration, want 0", gs.pendingStaticOrdinal)
	}
}
