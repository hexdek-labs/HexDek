package gameengine

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// graveyard_target_fizzle_1291_test.go — #1291. A single-effect spell that
// targets a card in a graveyard ("return target instant or sorcery card
// from your graveyard to your hand") was countered on resolution as
// no_legal_target: the lazy §608.2b check asked PickTarget, which only
// searches battlefields (Sorceress's Schemes, tape g33).

func gyTargetCast(t *testing.T, base string, withCard bool) (fizzled, returned bool) {
	f, r, err := gyTargetCastErr(t, base, withCard)
	if err != nil {
		t.Fatalf("cast: %v", err)
	}
	return f, r
}

func gyTargetCastErr(t *testing.T, base string, withCard bool) (fizzled, returned bool, castErr error) {
	t.Helper()
	gs := NewGameState(2, rand.New(rand.NewSource(3)), nil)
	gs.EventPolicy = EventLogFull
	gs.Active = 0
	bolt := &Card{Name: "Old Bolt", Owner: 0, Types: []string{"instant"}}
	if withCard {
		gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, bolt)
	}
	gs.Seats[0].Library = []*Card{{Name: "L", Owner: 0}}
	sp := &Card{Name: "Regrowth Probe", Owner: 0, Types: []string{"sorcery"}, AST: &gameast.CardAST{Name: "Regrowth Probe", Abilities: []gameast.Ability{
		&gameast.Static{Modification: &gameast.Modification{ModKind: "typed_spell_effect", Args: []interface{}{
			&gameast.Bounce{Target: gameast.Filter{Base: base, Quantifier: "one", Targeted: true}, To: "owners_hand"}}},
			Raw: "return target instant or sorcery card from your graveyard to your hand"},
	}}}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, sp)
	gs.Seats[0].ManaPool = 5
	EnsureTypedPool(gs.Seats[0])
	if err := CastSpell(gs, 0, sp, nil); err != nil {
		return false, false, err
	}
	for i := 0; i < 10 && len(gs.Stack) > 0; i++ {
		ResolveStackTop(gs)
	}
	for _, ev := range gs.EventLog {
		if ev.Kind == "fizzle" {
			fizzled = true
		}
	}
	for _, c := range gs.Seats[0].Hand {
		if c == bolt {
			returned = true
		}
	}
	return fizzled, returned, nil
}

func TestGraveyardTarget_NoFizzleWithALegalCard(t *testing.T) {
	for _, base := range []string{"instant", "instant or sorcery"} {
		fizzled, returned := gyTargetCast(t, base, true)
		if fizzled {
			t.Fatalf("base %q: spell fizzled although its graveyard target exists", base)
		}
		if !returned {
			t.Fatalf("base %q: the instant was not returned to hand", base)
		}
	}
}

// With no instant in the graveyard there is no legal target, so the spell
// can't be cast at all (CR 601.2c; the cast-time gate, #1291).
func TestGraveyardTarget_NoCardNoCast(t *testing.T) {
	if _, _, err := gyTargetCastErr(t, "instant", false); err == nil {
		t.Fatal("with no instant in the graveyard the spell should not be castable")
	}
}
