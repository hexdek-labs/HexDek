package gameengine

import (
	"math/rand"
	"testing"

)

// indestructible_layer_r179_test.go — regressions for issue #1088.
//
// destroyPermanentImpl and both §704.5g/h SBA arms asked
// Permanent.IsIndestructible(), which reads only Flags, GrantedAbilities
// and counters. A permanent whose indestructible comes from the layer
// system was destroyed anyway.
//
// The two arms are tested separately because they are separate call sites
// that happened to share a bug — fixing one and assuming the other is the
// mistake this repo keeps making.

func indestructibleGame(t *testing.T) (*GameState, *Permanent) {
	t.Helper()
	gs := NewGameState(2, rand.New(rand.NewSource(1088)), nil)
	victim := &Permanent{
		Card: &Card{Name: "Victim Bear", Owner: 0, Types: []string{"creature", "bear"},
			BasePower: 2, BaseToughness: 2},
		Controller: 0, Owner: 0, Flags: map[string]int{}, Counters: map[string]int{},
		Timestamp: gs.NextTimestamp(),
	}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, victim)
	return gs, victim
}

// grantIndestructibleViaLayer registers a continuous effect granting
// indestructible to one permanent — the shape an anthem or lord uses, and
// the shape IsIndestructible() cannot see.
func grantIndestructibleViaLayer(gs *GameState, target *Permanent) {
	src := &Permanent{
		Card: &Card{Name: "Granter", Owner: 0, Types: []string{"enchantment"}},
		Controller: 0, Owner: 0, Flags: map[string]int{},
		Timestamp: gs.NextTimestamp(),
	}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, src)
	gs.ContinuousEffects = append(gs.ContinuousEffects, &ContinuousEffect{
		Layer:      LayerAbility,
		Timestamp:  gs.NextTimestamp(),
		SourcePerm: src,
		HandlerID:  "r179-test-indestructible-grant",
		ApplyFn: func(gs *GameState, p *Permanent, chars *Characteristics) {
			if p == target {
				chars.Keywords = append(chars.Keywords, "indestructible")
			}
		},
	})
	gs.InvalidateCharacteristicsCache()
}

func r1088OnBattlefield(gs *GameState, p *Permanent) bool {
	for _, q := range gs.Seats[p.Controller].Battlefield {
		if q == p {
			return true
		}
	}
	return false
}

// The headline case: Murder on a creature whose indestructible is granted
// by another permanent.
func TestR179_LayerGrantedIndestructibleSurvivesDestroy(t *testing.T) {
	gs, victim := indestructibleGame(t)
	grantIndestructibleViaLayer(gs, victim)

	if !gs.HasKeywordOf(victim, "indestructible") {
		t.Fatal("fixture broken: the layer grant is not visible to the layer-aware reader")
	}
	// The whole point: the layer-BLIND reader does not see it.
	if victim.IsIndestructible() {
		t.Fatal("fixture broken: IsIndestructible() sees the grant, so this test cannot " +
			"distinguish the two readers")
	}

	DestroyPermanent(gs, victim, nil)
	if !r1088OnBattlefield(gs, victim) {
		t.Error("a layer-granted indestructible creature was destroyed")
	}
}

// The flag fast-path must keep working — Avacyn, Thrun and Ozai set
// Flags["indestructible"] directly and rely on it.
func TestR179_FlagGrantedIndestructibleStillSurvives(t *testing.T) {
	gs, victim := indestructibleGame(t)
	victim.Flags["indestructible"] = 1

	DestroyPermanent(gs, victim, nil)
	if !r1088OnBattlefield(gs, victim) {
		t.Error("a flag-granted indestructible creature was destroyed")
	}
}

// Guard against over-correction: a creature with NO indestructible from
// either source must still die. Without this, a guard that returned true
// unconditionally would pass both tests above.
func TestR179_NonIndestructibleStillDies(t *testing.T) {
	gs, victim := indestructibleGame(t)
	DestroyPermanent(gs, victim, nil)
	if r1088OnBattlefield(gs, victim) {
		t.Error("a creature with no indestructible survived destruction")
	}
}

// §704.5g — lethal marked damage. A separate call site from destroy.
func TestR179_LayerGrantedIndestructibleSurvivesLethalDamageSBA(t *testing.T) {
	gs, victim := indestructibleGame(t)
	grantIndestructibleViaLayer(gs, victim)
	victim.MarkedDamage = 99

	StateBasedActions(gs)
	if !r1088OnBattlefield(gs, victim) {
		t.Error("§704.5g destroyed a layer-granted indestructible creature with lethal damage")
	}
}

// §704.5h — deathtouch damage. The third call site.
func TestR179_LayerGrantedIndestructibleSurvivesDeathtouchSBA(t *testing.T) {
	gs, victim := indestructibleGame(t)
	grantIndestructibleViaLayer(gs, victim)
	victim.MarkedDamage = 1
	victim.Flags["deathtouch_damaged"] = 1

	StateBasedActions(gs)
	if !r1088OnBattlefield(gs, victim) {
		t.Error("§704.5h destroyed a layer-granted indestructible creature with deathtouch damage")
	}
}

// And the matching over-correction guard for the SBA path.
func TestR179_NonIndestructibleStillDiesToLethalDamageSBA(t *testing.T) {
	gs, victim := indestructibleGame(t)
	victim.MarkedDamage = 99

	StateBasedActions(gs)
	if r1088OnBattlefield(gs, victim) {
		t.Error("§704.5g spared a creature with lethal damage and no indestructible")
	}
}
