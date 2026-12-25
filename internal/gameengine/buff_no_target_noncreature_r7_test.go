package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r7 g603: Rhonas's Monument ("whenever you cast a creature spell,
// target creature you control gets +2/+2 and gains trample") resolved with
// no creature on its controller's side and buffed the Monument itself.
func TestBuff_TargetedCreatureBuffSkipsNoncreatureSource(t *testing.T) {
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active, gs.Phase = 3, 0, "main"
	mon := addBattlefield(gs, 0, "Rhonas's Monument", 0, 0, "legendary", "artifact")
	addBattlefield(gs, 1, "Opp Bear", 2, 2, "creature")
	target := gameast.Filter{Base: "creature", Quantifier: "one", Targeted: true, YouControl: true}
	resolveBuff(gs, mon, &gameast.Buff{Power: 2, Toughness: 2, Target: target, Duration: "until_end_of_turn"})
	resolveGrantAbility(gs, mon, &gameast.GrantAbility{AbilityName: "trample", Target: target})
	if len(mon.Modifications) != 0 {
		t.Fatalf("the Monument got %d P/T modification(s); a noncreature source is not a target for 'target creature you control'", len(mon.Modifications))
	}
	if len(mon.GrantedAbilities) != 0 {
		t.Fatalf("the Monument was granted %v", mon.GrantedAbilities)
	}
	for _, p := range gs.Seats[1].Battlefield {
		if len(p.Modifications) != 0 {
			t.Fatal("an opponent's creature was buffed by 'target creature you control'")
		}
	}
}

// A creature source still self-buffs on the fallback path (unchanged).
func TestBuff_CreatureSourceFallbackUnchanged(t *testing.T) {
	gs := newTestGame(t, 2)
	src := addBattlefield(gs, 0, "Self Pumper", 2, 2, "creature")
	resolveBuff(gs, src, &gameast.Buff{Power: 1, Toughness: 1, Target: gameast.Filter{Base: "self"}, Duration: "until_end_of_turn"})
	if len(src.Modifications) != 1 {
		t.Fatalf("self buff modifications = %d, want 1", len(src.Modifications))
	}
}
