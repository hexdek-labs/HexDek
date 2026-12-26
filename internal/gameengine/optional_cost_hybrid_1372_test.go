package gameengine

import "testing"

// #1372 remainder: Emiel the Blessed's "you may pay {G/W}. If you do, put
// a +1/+1 counter on it" never paid. The optional-cost payer refused every
// hybrid pip, so the gate failed closed. CR 107.4e: a hybrid pip is paid
// with either half. The cost strings are verbatim paid_optional_cost args
// from the prod AST dataset (Emiel, and the six other hybrid ones).

func TestOptionalCostHybrid_EitherHalfPays(t *testing.T) {
	for _, color := range []string{"G", "W"} {
		gs, src, seat := r178Seat(t)
		AddMana(gs, seat, color, 1, "test")
		if !r178Optional(gs, src, "pay {g/w}") {
			t.Errorf("declined {g/w} with {%s} floating", color)
		}
		if got := seat.Mana.Total(); got != 0 {
			t.Errorf("{%s}: %d mana left after paying {g/w}, want 0", color, got)
		}
	}
}

func TestOptionalCostHybrid_WrongColorDeclines(t *testing.T) {
	gs, src, seat := r178Seat(t)
	AddMana(gs, seat, "U", 1, "test")
	AddMana(gs, seat, "C", 2, "test")
	if r178Optional(gs, src, "pay {g/w}") {
		t.Error("paid {g/w} from blue and colorless mana")
	}
	if got := seat.Mana.Total(); got != 3 {
		t.Errorf("a declined hybrid cost debited the pool: %d left, want 3", got)
	}
}

func TestOptionalCostHybrid_MixedWithGenericAndTwoPips(t *testing.T) {
	// {1}{u/r}{u/r}: one red + one blue + one colorless.
	gs, src, seat := r178Seat(t)
	AddMana(gs, seat, "U", 1, "test")
	AddMana(gs, seat, "R", 1, "test")
	AddMana(gs, seat, "C", 1, "test")
	if !r178Optional(gs, src, "pay {1}{u/r}{u/r}") {
		t.Error("declined {1}{u/r}{u/r} with U, R and C floating")
	}
	if got := seat.Mana.Total(); got != 0 {
		t.Errorf("%d mana left, want 0", got)
	}

	// {w/b}{w/b} with a single white is short one pip and must not half-pay.
	gs2, src2, seat2 := r178Seat(t)
	AddMana(gs2, seat2, "W", 1, "test")
	if r178Optional(gs2, src2, "pay {w/b}{w/b}") {
		t.Error("paid {w/b}{w/b} with one white")
	}
	if got := seat2.Mana.W; got != 1 {
		t.Errorf("the white was spent on an unpaid cost: W=%d, want 1", got)
	}
}
