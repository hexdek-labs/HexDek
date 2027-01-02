package tournament

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// An activated ability with a beneficial single target ("another target
// creature gains lifelink": Heliod, Sun-Crowned; "target creature gains
// lifelink": Jorubai Murk Lurker; "target creature gets +1/+0": Sacred
// Armory) was never announced, and resolution's neutral pick preferred an
// opponent's creature. The MAS decision board heliod-1-finish: Heliod gave
// an opponent's Colossal Dreadmaw lifelink instead of Walking Ballista.
// Four seats, every opponent with a bigger creature than ours.
func beneficialActivationGame(t *testing.T, eff gameast.Effect, name string) (*gameengine.GameState, *gameengine.Permanent, *gameengine.Permanent) {
	t.Helper()
	gs := gameengine.NewGameStateSeeded(4, 2186, nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	for i := range gs.Seats {
		gs.Seats[i].Hat = hat.NewYggdrasilHatWithNoise(nil, 50, 0)
	}
	src := &gameengine.Permanent{Card: &gameengine.Card{Name: name, Owner: 0, Types: []string{"creature"}, BasePower: 1, BaseToughness: 1,
		AST: &gameast.CardAST{Abilities: []gameast.Ability{&gameast.Activated{Effect: eff}}}}, Owner: 0, Controller: 0}
	ours := &gameengine.Permanent{Card: &gameengine.Card{Name: "Grizzly Bears", Owner: 0, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2},
		Owner: 0, Controller: 0}
	gs.Seats[0].Battlefield = []*gameengine.Permanent{src, ours}
	for s := 1; s < 4; s++ {
		p := &gameengine.Permanent{Card: &gameengine.Card{Name: "Colossal Dreadmaw", Owner: s, Types: []string{"creature"}, BasePower: 6, BaseToughness: 6},
			Owner: s, Controller: s}
		gs.Seats[s].Battlefield = []*gameengine.Permanent{p}
	}
	return gs, src, ours
}

func activateAndResolve(t *testing.T, gs *gameengine.GameState, src *gameengine.Permanent) {
	t.Helper()
	if err := gameengine.ActivateAbility(gs, 0, src, 0, nil); err != nil {
		t.Fatal(err)
	}
	for len(gs.Stack) > 0 {
		gameengine.ResolveStackTop(gs)
	}
}

func TestBeneficialActivationTarget_GrantGoesToOwnCreature(t *testing.T) {
	eff := &gameast.GrantAbility{AbilityName: "lifelink", Duration: "until_end_of_turn",
		Target: gameast.Filter{Base: "creature", Quantifier: "one", Targeted: true}}
	gs, src, ours := beneficialActivationGame(t, eff, "Jorubai Murk Lurker")
	activateAndResolve(t, gs, src)
	if !gs.HasKeywordOf(ours, "lifelink") {
		t.Fatal("the lifelink grant goes to our own creature, not an opponent's")
	}
	for s := 1; s < 4; s++ {
		if gs.HasKeywordOf(gs.Seats[s].Battlefield[0], "lifelink") {
			t.Fatalf("seat %d's creature got our lifelink grant", s)
		}
	}
}

func TestBeneficialActivationTarget_PumpGoesToOwnCreature(t *testing.T) {
	eff := &gameast.Buff{Power: 1, Duration: "until_end_of_turn",
		Target: gameast.Filter{Base: "creature", Quantifier: "one", Targeted: true}}
	gs, src, ours := beneficialActivationGame(t, eff, "Sacred Armory")
	activateAndResolve(t, gs, src)
	if gs.PowerOf(ours)+gs.PowerOf(src) != 4 {
		t.Fatalf("the +1/+0 goes to one of our creatures; ours=%d src=%d", gs.PowerOf(ours), gs.PowerOf(src))
	}
	for s := 1; s < 4; s++ {
		if p := gs.Seats[s].Battlefield[0]; gs.PowerOf(p) != 6 {
			t.Fatalf("seat %d's creature got our pump (power %d)", s, gs.PowerOf(p))
		}
	}
}
