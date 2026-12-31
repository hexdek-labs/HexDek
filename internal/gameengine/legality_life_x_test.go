package gameengine

import "testing"

// The §601.2f-h cost-paid check read the X of "As an additional cost to
// cast this spell, pay X life" (Fire Covenant, Toxic Deluge) as X more
// mana: judge seed 7 flagged Fire Covenant with X=4 life as "announced
// total 7 but pool delta shows 3 spent". A real {X} spell still counts X.
func lifeXObservation(name, cost string, base, x, before, after int) *LegalityObservation {
	return &LegalityObservation{
		Kind: "cast", Seat: 1, Card: &Card{Name: name, ManaCostString: cost},
		BaseCostAtAnnounce: base, PoolBefore: before, PoolAfter: after,
		Item: &StackItem{ChosenX: x, CostMeta: map[string]interface{}{"life_paid": x, "additional_cost_paid": true}},
	}
}

func TestLegalityCostPaid_LifeXIsNotMana(t *testing.T) {
	if v := checkLegalityCostPaid(nil, lifeXObservation("Fire Covenant", "{1}{B}{R}", 3, 4, 4, 1)); len(v) != 0 {
		t.Fatalf("Fire Covenant paying 4 life and 3 mana is legal, got %v", v)
	}
	// Sibling (not on the benchmark): Toxic Deluge, {2}{B}, X=6 life.
	if v := checkLegalityCostPaid(nil, lifeXObservation("Toxic Deluge", "{2}{B}", 3, 6, 3, 0)); len(v) != 0 {
		t.Fatalf("Toxic Deluge paying 6 life and 3 mana is legal, got %v", v)
	}
}

func TestLegalityCostPaid_ManaXStillCounted(t *testing.T) {
	obs := &LegalityObservation{Kind: "cast", Seat: 1, Card: &Card{Name: "Fireball", ManaCostString: "{X}{R}"},
		BaseCostAtAnnounce: 1, PoolBefore: 5, PoolAfter: 0, Item: &StackItem{ChosenX: 4}}
	if v := checkLegalityCostPaid(nil, obs); len(v) != 0 {
		t.Fatalf("Fireball X=4 spending 5 is legal, got %v", v)
	}
	obs.PoolAfter = 4 // spent 1 for an X=4 Fireball: under-paid
	if v := checkLegalityCostPaid(nil, obs); len(v) != 1 {
		t.Fatalf("Fireball X=4 spending 1 is under-paid, got %v", v)
	}
}
