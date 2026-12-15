package gameengine

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// r178 — optional-cost payment. Every cost string below is verbatim from
// a paid_optional_cost arg in the 2026-10-16 AST dataset.
//
// Calibration: against the pre-r178 tree every "If you do" assertion
// here fails ("body did not run"), because resolvePaidOptionalCost
// handled only "forage" — 2 nodes of 717.

// r178Optional drives the real "you may <cost>. If you do, <body>" shape
// through resolveConditional and reports whether the cost was paid — which
// is exactly the condition under which the body runs.
// TestR178_PaidCostRunsTheBody proves that last link separately.
func r178Optional(gs *GameState, src *Permanent, cost string) (paid bool) {
	before := len(gs.EventLog)
	resolveConditional(gs, src, &gameast.Conditional{
		Condition: &gameast.Condition{Kind: "paid_optional_cost", Args: []interface{}{cost}},
	})
	for _, ev := range gs.EventLog[before:] {
		if ev.Kind == "optional_cost_paid" {
			paid = true
		}
	}
	return paid
}

// TestR178_PaidCostRunsTheBody — the whole point of paying. Before r178
// the gate answered "not paid" for every cost but forage, so the body
// after "If you do" never resolved.
func TestR178_PaidCostRunsTheBody(t *testing.T) {
	gs, src, seat := r178Seat(t)
	AddMana(gs, seat, "C", 1, "test")
	seat.Life = 20
	resolveConditional(gs, src, &gameast.Conditional{
		Condition: &gameast.Condition{Kind: "paid_optional_cost", Args: []interface{}{"pay {1}"}},
		Body:      &gameast.GainLife{Amount: gameast.NumberOrRef{IsInt: true, Int: 4}},
	})
	if seat.Life != 24 {
		t.Errorf("body did not run: life=%d, want 24 (paid {1} to gain 4)", seat.Life)
	}
	if seat.Mana.Total() != 0 {
		t.Errorf("cost was not actually paid: pool=%d, want 0", seat.Mana.Total())
	}

	// And the body must NOT run when the cost cannot be met.
	seat.Life = 20
	resolveConditional(gs, src, &gameast.Conditional{
		Condition: &gameast.Condition{Kind: "paid_optional_cost", Args: []interface{}{"pay {1}"}},
		Body:      &gameast.GainLife{Amount: gameast.NumberOrRef{IsInt: true, Int: 4}},
	})
	if seat.Life != 20 {
		t.Errorf("body ran on an unpaid cost: life=%d, want 20", seat.Life)
	}
}

func r178Seat(t *testing.T) (*GameState, *Permanent, *Seat) {
	t.Helper()
	gs := NewGameState(2, rand.New(rand.NewSource(1178)), nil)
	src := &Permanent{
		Card:       &Card{Name: "R178 Optional", Types: []string{"creature"}, BasePower: 1, BaseToughness: 1},
		Controller: 0, Owner: 0,
	}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, src)
	return gs, src, gs.Seats[0]
}

// TestR178_PayManaOptionalCost — the biggest bucket: 269 nodes / 260
// cards ask the controller to "pay {N}". Paid from the floating pool
// only, the same convention payManaWard already follows.
func TestR178_PayManaOptionalCost(t *testing.T) {
	gs, src, seat := r178Seat(t)

	if r178Optional(gs, src, "pay {1}") {
		t.Error("paid {1} from an empty pool")
	}
	AddMana(gs, seat, "C", 2, "test")
	if !r178Optional(gs, src, "pay {1}") {
		t.Error("declined {1} with 2 colorless floating")
	}
	if got := seat.Mana.Total(); got != 1 {
		t.Errorf("pool after paying {1} = %d, want 1", got)
	}

	// Colored pips must come from the matching color.
	gs2, src2, seat2 := r178Seat(t)
	AddMana(gs2, seat2, "C", 3, "test")
	if r178Optional(gs2, src2, "pay {b}") {
		t.Error("paid a black pip out of colorless mana")
	}
	if got := seat2.Mana.Total(); got != 3 {
		t.Errorf("declined payment still debited the pool: total=%d, want 3", got)
	}
	AddMana(gs2, seat2, "B", 1, "test")
	if !r178Optional(gs2, src2, "pay {b}") {
		t.Error("declined {b} with black floating")
	}
}

// TestR178_DeclinedCostIsAtomic — a cost that cannot be met in full must
// not half-pay. {1}{u} against one blue and nothing else would, pip by
// pip, spend the blue and then fail on the generic.
func TestR178_DeclinedCostIsAtomic(t *testing.T) {
	gs, src, seat := r178Seat(t)
	AddMana(gs, seat, "U", 1, "test")
	if r178Optional(gs, src, "pay {1}{u}") {
		t.Error("paid {1}{u} with a single blue floating")
	}
	if got := seat.Mana.U; got != 1 {
		t.Errorf("the blue pip was spent on a cost that was never paid: U=%d, want 1", got)
	}
}

// TestR178_PayEnergyOptionalCost — {E} is a resource, not mana
// (CR §106.11); 28 nodes ask for it.
func TestR178_PayEnergyOptionalCost(t *testing.T) {
	gs, src, seat := r178Seat(t)
	if r178Optional(gs, src, "pay {e}{e}") {
		t.Error("paid two energy with none banked")
	}
	GainEnergy(gs, 0, 3)
	if !r178Optional(gs, src, "pay {e}{e}") {
		t.Error("declined {e}{e} with 3 energy banked")
	}
	if got := seat.Flags["energy_counters"]; got != 1 {
		t.Errorf("energy after paying 2 of 3 = %d, want 1", got)
	}
	// Mana in the pool must not pay an energy cost.
	AddMana(gs, seat, "C", 5, "test")
	if r178Optional(gs, src, "pay {e}{e}") {
		t.Error("floating mana paid an energy cost")
	}
}

// TestR178_PayLifeNeverSelfKills — CR §118.4 permits paying down to 0,
// but an optional cost that kills its controller is never a line worth
// taking, and the gated body cannot matter to a dead player.
func TestR178_PayLifeNeverSelfKills(t *testing.T) {
	gs, src, seat := r178Seat(t)
	seat.Life = 10
	if !r178Optional(gs, src, "pay 3 life") {
		t.Error("declined 3 life at 10")
	}
	if seat.Life != 7 {
		t.Errorf("life after paying 3 = %d, want 7", seat.Life)
	}
	seat.Life = 3
	if r178Optional(gs, src, "pay 3 life") {
		t.Error("paid 3 life at exactly 3 — that is a self-kill for an optional cost")
	}
	if seat.Life != 3 {
		t.Errorf("declined life payment still cost life: %d, want 3", seat.Life)
	}
}

// TestR178_DiscardOptionalCost — 73 nodes. The hat chooses (CR §701.8);
// with no hat the front of hand stands in.
func TestR178_DiscardOptionalCost(t *testing.T) {
	gs, src, seat := r178Seat(t)
	seat.Hand = nil
	if r178Optional(gs, src, "discard a card") {
		t.Error("discarded from an empty hand")
	}
	seat.Hand = []*Card{{Name: "Mountain", Types: []string{"land"}}}
	if !r178Optional(gs, src, "discard a card") {
		t.Error("declined to discard with a card in hand")
	}
	if len(seat.Hand) != 0 {
		t.Errorf("hand after discarding 1 of 1 = %d, want 0", len(seat.Hand))
	}
	// The discard must be visible to Waste Not / Tergrid / the
	// opponent_discarded_this_turn gate, i.e. it must route through
	// DiscardCard rather than splicing the slice.
	if gs.Flags["discarded_0"] == 0 {
		t.Error("the discard never reached DiscardCard — discard-matters payoffs stay blind")
	}
}

// TestR178_LootOptionalCost — "you may draw a card. If you do, discard a
// card" files the LOOT as the cost and the drawback as the body, the
// same inversion forage has. 26 nodes.
func TestR178_LootOptionalCost(t *testing.T) {
	gs, src, seat := r178Seat(t)
	seat.Library = nil
	if r178Optional(gs, src, "draw a card") {
		t.Error("drew from an empty library")
	}
	seat.Library = []*Card{{Name: "Island", Types: []string{"land"}}}
	if !r178Optional(gs, src, "draw a card") {
		t.Error("declined the loot with a card in library")
	}
}

// TestR178_UnknownCostStillFailsClosed — the burn-down list is the
// instrument. A cost shape this engine cannot pay must keep returning
// handled=false so it stays counted, rather than claiming a payment it
// never made.
func TestR178_UnknownCostStillFailsClosed(t *testing.T) {
	ResetConditionUnrecognizedForTest()
	t.Cleanup(ResetConditionUnrecognizedForTest)
	gs, src, seat := r178Seat(t)
	AddMana(gs, seat, "C", 20, "test")
	seat.Life = 40
	GainEnergy(gs, 0, 20)

	unknown := []string{
		"sacrifice it",
		"exile a creature card from your graveyard",
		"pay {x}",
		"pay {w/b}{w/b}",
		"choose a nonland card from it",
		"have it deal damage equal to its power to target creature",
	}
	for _, cost := range unknown {
		if r178Optional(gs, src, cost) {
			t.Errorf("claimed to pay %q, which this engine cannot pay", cost)
		}
	}
	if got := ConditionUnrecognizedCounts()["paid_optional_cost"]; got != uint64(len(unknown)) {
		t.Errorf("census = %d, want %d — unpayable costs must stay on the burn-down list",
			got, len(unknown))
	}
	// And nothing was spent on the way.
	if seat.Mana.Total() != 20 || seat.Life != 40 || seat.Flags["energy_counters"] != 20 {
		t.Errorf("an unpayable cost spent resources: mana=%d life=%d energy=%d",
			seat.Mana.Total(), seat.Life, seat.Flags["energy_counters"])
	}
}

// TestR178_ControlsCommanderRejectsTokenCopy — CR §903.3a. A token copy
// of a commander shares the name but is not the card, so it must not
// satisfy "you control your commander" nor make Fierce Guardianship and
// friends free. ControlsCommander matched on name alone before r178.
func TestR178_ControlsCommanderRejectsTokenCopy(t *testing.T) {
	gs, _, seat := r178Seat(t)
	gs.CommanderFormat = true
	seat.CommanderNames = []string{"Kenrith, the Returned King"}

	tok := &Permanent{
		Card: &Card{Name: "Kenrith, the Returned King",
			Types: []string{"token", "creature"}},
		Controller: 0, Owner: 0,
	}
	seat.Battlefield = append(seat.Battlefield, tok)
	if ControlsCommander(gs, 0) {
		t.Error("a TOKEN copy of the commander satisfied ControlsCommander (CR 903.3a)")
	}

	real := &Permanent{
		Card:       &Card{Name: "Kenrith, the Returned King", Types: []string{"creature"}},
		Controller: 0, Owner: 0,
	}
	seat.Battlefield = append(seat.Battlefield, real)
	if !ControlsCommander(gs, 0) {
		t.Error("the real commander on the battlefield did not satisfy ControlsCommander")
	}
}
