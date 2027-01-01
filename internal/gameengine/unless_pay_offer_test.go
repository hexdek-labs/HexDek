package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// "Counter ... unless its controller pays {N}": the paying player decides
// (unless_pay_offer.go). Before, a counterspell paid for them whenever
// they could and Frost Titan's trigger never let them pay at all.

// unlessHat answers every UnlessPayOffer with pay and records the offers.
type unlessHat struct {
	GreedyHatStub
	pay    bool
	offers []UnlessPayOffer
}

func (h *unlessHat) ChooseUnlessPay(gs *GameState, seatIdx int, offer UnlessPayOffer) bool {
	h.offers = append(h.offers, offer)
	return h.pay
}

// A Hat that declines keeps its mana and its spell is countered, though it
// could pay (4 seats; the victim's controller is seat 2).
func TestUnlessPay_CounterspellAsksTheController(t *testing.T) {
	for _, pay := range []bool{false, true} {
		h := &unlessHat{pay: pay}
		gs, victim := counterUnlessRunHat(t, "Sage's Dousing", 0, 5, h)
		if len(h.offers) != 1 {
			t.Fatalf("pay=%v: offers made = %d, want 1", pay, len(h.offers))
		}
		o := h.offers[0]
		if o.Amount != 3 || o.Stake != StakeCounterSpell || o.Spell == nil || o.Spell.Card != victim || o.Source != "Sage's Dousing" || o.SourceSeat != 0 {
			t.Errorf("pay=%v: offer %+v", pay, o)
		}
		if victimResolved(gs, victim) != pay {
			t.Errorf("pay=%v: victim resolved = %v", pay, victimResolved(gs, victim))
		}
		wantMana := 5
		if pay {
			wantMana = 2
		}
		if gs.Seats[2].ManaPool != wantMana {
			t.Errorf("pay=%v: controller's mana %d, want %d", pay, gs.Seats[2].ManaPool, wantMana)
		}
	}
}

// A player who can't afford the cost is not asked.
func TestUnlessPay_UnaffordableIsNotOffered(t *testing.T) {
	h := &unlessHat{pay: true}
	gs, victim := counterUnlessRunHat(t, "Sage's Dousing", 0, 2, h)
	if len(h.offers) != 0 {
		t.Errorf("offered an unaffordable cost: %+v", h.offers)
	}
	if victimResolved(gs, victim) {
		t.Errorf("the spell resolved although its controller could not pay")
	}
}

// Frost Titan (not on the benchmark): "counter that spell or ability unless
// its controller pays {2}". The targeting player is asked; a yes pays and
// the spell stays, a no (or no mana) counters it. (Resolved at the effect:
// the "becomes the target" trigger's dispatch is a separate gap.)
func TestUnlessPay_FrostTitanLetsTheTargeterPay(t *testing.T) {
	for _, pay := range []bool{true, false} {
		gs := newTestGame(t, 4)
		gs.Turn, gs.Active = 3, 3
		gs.Phase, gs.Step = "main", "precombat_main"
		h := &unlessHat{pay: pay}
		gs.Seats[3].Hat = h
		ft := addBattlefield(gs, 1, "Frost Titan", 6, 6, "creature")
		ft.Card.AST = pronounStunAST(t, "Frost Titan").AST
		spell := &StackItem{ID: 1, Controller: 3, Card: &Card{Name: "Sleep of the Dead", Owner: 3, Types: []string{"sorcery"}}}
		gs.Stack = append(gs.Stack, spell)
		AddMana(gs, gs.Seats[3], "U", 2, "probe")
		trig := ft.Card.AST.Abilities[0].(*gameast.Triggered)
		ResolveEffect(gs, ft, trig.Effect)
		if len(h.offers) != 1 || h.offers[0].Amount != 2 || h.offers[0].Source != "Frost Titan" || h.offers[0].SourceSeat != 1 || h.offers[0].Spell != spell {
			t.Fatalf("pay=%v: offers %+v, want one {2} from Frost Titan", pay, h.offers)
		}
		if spell.Countered == pay {
			t.Errorf("pay=%v: spell countered = %v", pay, spell.Countered)
		}
		wantPool := 2
		if pay {
			wantPool = 0
		}
		if gs.Seats[3].ManaPool != wantPool {
			t.Errorf("pay=%v: pool = %d, want %d", pay, gs.Seats[3].ManaPool, wantPool)
		}
	}
}

func counterUnlessRunHat(t *testing.T, name string, x, oppMana int, h Hat) (*GameState, *Card) {
	t.Helper()
	prev := counterUnlessSeatHat
	counterUnlessSeatHat = h
	defer func() { counterUnlessSeatHat = prev }()
	return counterUnlessRun(t, name, x, oppMana)
}
