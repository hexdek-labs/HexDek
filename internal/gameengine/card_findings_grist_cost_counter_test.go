package gameengine

import (
	"github.com/hexdek/hexdek/internal/gameast"
	"math/rand"
	"testing"
)

func TestCardFindings_GristCostsAndCounters(t *testing.T) {
	gs := NewGameState(2, rand.New(rand.NewSource(77)), nil)
	c := auditGristCard(t)
	gs.Seats[1].Battlefield = []*Permanent{{Card: &Card{Name: "Thalia, Guardian of Thraben", Types: []string{"creature"}}, Controller: 1, Owner: 1, Flags: map[string]int{}, Counters: map[string]int{}}}
	if got := CalculateTotalCost(gs, c, 0); got != 3 {
		t.Errorf("AUDIT_MISMATCH: Grist is a creature spell; cost=%d want 3", got)
	}
	control := &Card{Name: "Other Walker", Types: []string{"planeswalker"}, CMC: 3}
	if got := CalculateTotalCost(gs, control, 0); got != 4 {
		t.Errorf("AUDIT_MISMATCH: ordinary noncreature spell cost=%d want 4", got)
	}
	item := &StackItem{Kind: "spell", Card: c, Controller: 0}
	if !CounterCanTarget(&gameast.CounterSpell{Target: gameast.Filter{Base: "creature"}}, item) {
		t.Error("AUDIT_MISMATCH: creature counter cannot target Grist")
	}
	if CounterCanTarget(&gameast.CounterSpell{Target: gameast.Filter{Base: "spell", Extra: []string{"noncreature"}}}, item) {
		t.Error("AUDIT_MISMATCH: noncreature counter can target Grist")
	}
}
