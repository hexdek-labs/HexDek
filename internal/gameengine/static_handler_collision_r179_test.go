package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// r179 — two statics of the same kind printed on ONE card collapsed into
// one. Every per-ModKind register helper keyed its HandlerID on a fixed
// discriminator plus the source permanent (layerHandlerKey), which is
// unique per SOURCE, not per REGISTRATION, so RegisterContinuousEffect's
// idempotency scan silently dropped the second. Real corpus victims:
// Wild Nacatl, Shinechaser, Ramunap Hydra, Minotaur Tactician (two
// "+1/+1 as long as X" clauses each) and Yavimaya Kavu / Sage of Ancient
// Lore (a power CDA and a toughness CDA).
//
// CALIBRATION: against the pre-r179 tree TestR179_TwoSelfBuffStaticsBothApply
// fails at 1/1 — only the FIRST of the two buffs exists.

func r179TwoBuffCard() *gameast.CardAST {
	return &gameast.CardAST{
		Name: "R179 Double Buff",
		Abilities: []gameast.Ability{
			&gameast.Static{Modification: &gameast.Modification{
				ModKind: "self_buff", Args: []interface{}{1, 1}, Layer: "",
			}},
			&gameast.Static{Modification: &gameast.Modification{
				ModKind: "self_buff", Args: []interface{}{4, 4}, Layer: "",
			}},
		},
	}
}

// TestR179_TwoSelfBuffStaticsBothApply — the headline. Asymmetric values
// (+1/+1 and +4/+4) so the failure mode names itself: 1/1 means the
// second registration vanished, 4/4 means the first did, 5/5 is correct.
func TestR179_TwoSelfBuffStaticsBothApply(t *testing.T) {
	gs := newFixtureGame(t)
	p := addBattlefieldWithAST(gs, 0, "R179 Double Buff", 0, 0, r179TwoBuffCard(), "creature")
	RegisterContinuousEffectsForPermanent(gs, p)

	c := GetEffectiveCharacteristics(gs, p)
	if c.Power != 5 || c.Toughness != 5 {
		t.Errorf("two self_buff statics on one permanent = %d/%d, want 5/5 "+
			"(+1/+1 and +4/+4 both apply); a HandlerID collision dropped one",
			c.Power, c.Toughness)
	}
}

// TestR179_CollidingStaticsGetDistinctHandlerIDs — the identity itself,
// not just its P/T consequence. Two registrations, two keys.
func TestR179_CollidingStaticsGetDistinctHandlerIDs(t *testing.T) {
	gs := newFixtureGame(t)
	p := addBattlefieldWithAST(gs, 0, "R179 Double Buff", 0, 0, r179TwoBuffCard(), "creature")
	RegisterContinuousEffectsForPermanent(gs, p)

	ids := map[string]bool{}
	n := 0
	for _, ce := range gs.ContinuousEffects {
		if ce == nil || ce.SourcePerm != p || !strings.HasPrefix(ce.HandlerID, "ast-self-buff") {
			continue
		}
		n++
		ids[ce.HandlerID] = true
	}
	if n != 2 || len(ids) != 2 {
		t.Errorf("registered %d self_buff effects with %d distinct HandlerIDs, want 2 and 2 (%v)",
			n, len(ids), ids)
	}
}

// TestR179_RepeatRegistrationStillDedupes — the HandlerID exists so that
// a permanent reaching BOTH the cast path and ApplyETBDispatch registers
// its statics once (etb_dispatch.go:160 states that contract). The
// ordinal must be stable across calls, not a counter: re-registering the
// same card must still be a no-op, or every blink would double its
// anthem.
func TestR179_RepeatRegistrationStillDedupes(t *testing.T) {
	gs := newFixtureGame(t)
	p := addBattlefieldWithAST(gs, 0, "R179 Double Buff", 0, 0, r179TwoBuffCard(), "creature")
	RegisterContinuousEffectsForPermanent(gs, p)
	before := len(gs.ContinuousEffects)
	RegisterContinuousEffectsForPermanent(gs, p)
	RegisterContinuousEffectsForPermanent(gs, p)
	if got := len(gs.ContinuousEffects); got != before {
		t.Errorf("re-registration added %d effects (%d -> %d); the HandlerID's "+
			"idempotency contract is broken", got-before, before, got)
	}
	if c := GetEffectiveCharacteristics(gs, p); c.Power != 5 || c.Toughness != 5 {
		t.Errorf("after three registrations: %d/%d, want 5/5", c.Power, c.Toughness)
	}
}
