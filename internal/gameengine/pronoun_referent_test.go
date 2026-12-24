package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r2 g104 #849-#850: Grappling Kraken ("tap target creature an
// opponent controls and put a stun counter on it") tapped and stunned
// ITSELF: "it" resolved to the source, and the tap fell back to the source.

func krakenEffect() gameast.Effect {
	return &gameast.Sequence{Items: []gameast.Effect{
		&gameast.TapEffect{Target: gameast.Filter{Base: "creature", Quantifier: "one", Targeted: true, OpponentControls: true}},
		&gameast.CounterMod{Op: "put", Count: *gameast.NumInt(1), CounterKind: "stun",
			Target: gameast.Filter{Base: "it", Quantifier: "one"}},
	}}
}

func TestPronoun_ItMeansTheTargetJustChosen(t *testing.T) {
	gs := newMiscGame(t)
	kraken := addMiscBattlefield(gs, 0, "Grappling Kraken", 5, 6, "creature", "kraken")
	foe := addMiscBattlefield(gs, 1, "Foe", 2, 2, "creature")
	ResolveEffect(gs, kraken, krakenEffect())
	if kraken.Tapped || kraken.Counters["stun"] != 0 {
		t.Fatalf("Kraken tapped=%v stun=%d — it hit itself", kraken.Tapped, kraken.Counters["stun"])
	}
	if !foe.Tapped || foe.Counters["stun"] != 1 {
		t.Fatalf("target tapped=%v stun=%d, want tapped with 1 stun counter", foe.Tapped, foe.Counters["stun"])
	}
}

func TestPronoun_TargetedTapWithNoTargetDoesNotTapSource(t *testing.T) {
	gs := newMiscGame(t)
	kraken := addMiscBattlefield(gs, 0, "Grappling Kraken", 5, 6, "creature", "kraken")
	ResolveEffect(gs, kraken, &gameast.TapEffect{Target: gameast.Filter{Base: "creature", Quantifier: "one", Targeted: true, OpponentControls: true}})
	if kraken.Tapped {
		t.Fatal("a targeted tap with no legal target tapped its source")
	}
}

// With no targeted pick earlier in the sequence, "it" keeps meaning the
// source ("gain 2 life and put a +1/+1 counter on it").
func TestPronoun_ItStillMeansSourceWithoutAPriorTarget(t *testing.T) {
	gs := newMiscGame(t)
	src := addMiscBattlefield(gs, 0, "Self Grower", 1, 1, "creature")
	addMiscBattlefield(gs, 1, "Foe", 2, 2, "creature")
	ResolveEffect(gs, src, &gameast.Sequence{Items: []gameast.Effect{
		&gameast.GainLife{Amount: gameast.NumberOrRef{IsInt: true, Int: 2}, Target: gameast.Filter{Base: "self"}},
		&gameast.CounterMod{Op: "put", Count: *gameast.NumInt(1), CounterKind: "+1/+1",
			Target: gameast.Filter{Base: "it", Quantifier: "one"}},
	}})
	if src.Counters["+1/+1"] != 1 {
		t.Fatalf("source has %d +1/+1 counters, want 1", src.Counters["+1/+1"])
	}
}
