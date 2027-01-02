package gameengine

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// An Illusion ("When this creature becomes the target of a spell or
// ability, sacrifice it": Phantasmal Bear, Phantasmal Dragon) targeted by
// an ability or a spell is sacrificed by its own trigger, which resolves
// above the ability, and the ability fizzles. The engine did that inside
// the push, before the ride-along legality validator looked at the
// announced targets, so the validator reported the gone Illusion as an
// illegal announced target (judge: game|legality|legality|608.2c,
// Wirewood Symbiote targeting Phantasmal Bear, Titan's Presence). Four
// seats.

func illusionGame(t *testing.T, name string) (*GameState, *Permanent) {
	t.Helper()
	gs := NewGameState(4, rand.New(rand.NewSource(608)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	gs.Legality = NewLegalityValidator(608)
	ill := addBattlefield(gs, 1, name, 2, 2, "creature")
	ill.Card.AST = &gameast.CardAST{Name: name, Abilities: []gameast.Ability{&gameast.Triggered{
		Trigger: gameast.Trigger{Event: "targeted"},
		Effect:  &gameast.Sacrifice{Query: gameast.Filter{Base: "self", Quantifier: "one"}},
		Raw:     "when this creature becomes the target of a spell or ability, sacrifice it",
	}}}
	return gs, ill
}

func assertIllusionFizzledCleanly(t *testing.T, gs *GameState, ill *Permanent) {
	t.Helper()
	if permanentOnBattlefield(gs, ill) {
		t.Fatal("the Illusion's trigger sacrifices it when it becomes a target")
	}
	for _, v := range gs.Legality.Violations {
		t.Errorf("legality violation: rule=%s detail=%s", v.Rule, v.Detail)
	}
}

func TestBecomesTargetLegality_Activation(t *testing.T) {
	gs, bear := illusionGame(t, "Phantasmal Bear")
	src := addBattlefield(gs, 0, "Untapper", 1, 1, "creature")
	src.Card.AST = &gameast.CardAST{Name: "Untapper", Abilities: []gameast.Ability{&gameast.Activated{
		Effect: &gameast.UntapEffect{Target: gameast.Filter{Base: "creature", Quantifier: "one", Targeted: true}},
	}}}
	if err := ActivateAbility(gs, 0, src, 0, []Target{{Kind: TargetKindPermanent, Permanent: bear, Seat: 1}}); err != nil {
		t.Fatal(err)
	}
	assertIllusionFizzledCleanly(t, gs, bear)
}

func TestBecomesTargetLegality_Spell(t *testing.T) {
	gs, dragon := illusionGame(t, "Phantasmal Dragon")
	card := &Card{Name: "Doom Blade", Owner: 0, Types: []string{"instant"},
		AST: &gameast.CardAST{Name: "Doom Blade", Abilities: []gameast.Ability{&gameast.Activated{
			Effect: &gameast.Destroy{Target: gameast.Filter{Base: "creature", Quantifier: "one", Targeted: true}},
		}}}}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	if err := CastSpell(gs, 0, card, []Target{{Kind: TargetKindPermanent, Permanent: dragon, Seat: 1}}); err != nil {
		t.Fatal(err)
	}
	assertIllusionFizzledCleanly(t, gs, dragon)
}
