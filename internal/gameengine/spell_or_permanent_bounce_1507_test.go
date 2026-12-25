package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// #1507: Venser, Shaper Savant — "When Venser enters, return target spell
// or permanent to its owner's hand." The exporter keeps only base "spell";
// the loader marks the filter "or_permanent" (astload/spell_or_permanent.go)
// and the resolver falls back to a permanent when no spell is targeted.
func venserBoard(t *testing.T) (*GameState, *Permanent) {
	t.Helper()
	gs := newTestGame(t, 2)
	venser := addBattlefieldWithAST(gs, 0, "Venser, Shaper Savant", 2, 2, &gameast.CardAST{
		Name: "Venser, Shaper Savant",
		Abilities: []gameast.Ability{&gameast.Triggered{
			Trigger: gameast.Trigger{Event: "etb"},
			Effect: &gameast.Bounce{
				Target: gameast.Filter{Base: "spell", Quantifier: "one", Targeted: true, Extra: []string{"or_permanent"}},
				To:     "owners_hand",
			},
			Raw: "when ~ enters, return target spell or permanent to its owner's hand",
		}},
	}, "creature")
	return gs, venser
}

func TestVenser_NoSpellBouncesOpponentPermanent(t *testing.T) {
	gs, venser := venserBoard(t)
	opp := addBattlefield(gs, 1, "Opp Bear", 2, 2, "creature")
	FirePermanentETBTriggers(gs, venser)
	for _, p := range gs.Seats[1].Battlefield {
		if p == opp {
			t.Fatal("Venser with no spell on the stack did not return the opponent's permanent")
		}
	}
	found := false
	for _, c := range gs.Seats[1].Hand {
		found = found || c == opp.Card
	}
	if !found {
		t.Fatal("bounced permanent is not in its owner's hand")
	}
	if !permanentOnBattlefield(gs, venser) {
		t.Fatal("Venser bounced itself instead of the opponent's permanent")
	}
}

func TestVenser_SpellOnStackStillBounced(t *testing.T) {
	gs, venser := venserBoard(t)
	opp := addBattlefield(gs, 1, "Opp Bear", 2, 2, "creature")
	spell := &Card{Name: "Opp Sorcery", Owner: 1, Types: []string{"sorcery"}}
	gs.Stack = append(gs.Stack, &StackItem{ID: 99, Controller: 1, Card: spell})
	FirePermanentETBTriggers(gs, venser)
	inHand := false
	for _, c := range gs.Seats[1].Hand {
		inHand = inHand || c == spell
	}
	if !inHand {
		t.Fatal("the opponent's spell was not returned to its owner's hand")
	}
	if !permanentOnBattlefield(gs, opp) {
		t.Fatal("bounced a permanent as well as the spell")
	}
}
