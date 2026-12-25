package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1465 (tape r4): bookkeeping handlers registered as triggers — a
// static's refresh, an "unregister when this leaves" cleanup — put a
// do-nothing triggered ability on the stack for every matching event:
// Solphim on every permanent leaving the battlefield, The Ancient One in
// every upkeep / combat / end step, Lyse Hext on every spell. They are not
// printed triggered abilities; OnStateHook runs them immediately instead.

func perCardStackPushes(gs *gameengine.GameState, card string) int {
	n := 0
	for _, ev := range gs.EventLog {
		if ev.Kind == "stack_push" && ev.Source == card {
			n++
		}
	}
	return n
}

func TestStateHook1465_SolphimLeavesWithoutATrigger(t *testing.T) {
	gs := newGame(t, 2)
	sol := addPerm(gs, 0, "Solphim, Mayhem Dominus", "legendary", "creature")
	fireETB(gs, sol)
	if gs.Seats[0].Flags["noncombat_damage_doubler_count"] != 1 {
		t.Fatalf("Solphim ETB did not set its doubler (count=%d)", gs.Seats[0].Flags["noncombat_damage_doubler_count"])
	}
	ltb := func(p *gameengine.Permanent) {
		gameengine.FireCardTrigger(gs, "permanent_ltb", map[string]interface{}{
			"perm": p, "card": p.Card, "controller_seat": p.Controller,
		})
	}
	other := addPerm(gs, 1, "Opposing Bear", "creature")
	ltb(other)
	if got := perCardStackPushes(gs, "Solphim, Mayhem Dominus"); got != 0 {
		t.Fatalf("Solphim put %d abilities on the stack when another permanent left, want 0", got)
	}
	if gs.Seats[0].Flags["noncombat_damage_doubler_count"] != 1 {
		t.Fatal("Solphim's doubler was dropped when another permanent left")
	}
	ltb(sol)
	if got := perCardStackPushes(gs, "Solphim, Mayhem Dominus"); got != 0 {
		t.Fatalf("Solphim put %d abilities on the stack when it left, want 0 (it has no leaves-the-battlefield ability)", got)
	}
	if gs.Seats[0].Flags["noncombat_damage_doubler_count"] != 0 {
		t.Fatal("Solphim's damage doubler stayed active after it left the battlefield")
	}
}

func TestStateHook1465_TheAncientOneRefreshesWithoutATrigger(t *testing.T) {
	gs := newGame(t, 2)
	ancient := addPerm(gs, 0, "The Ancient One", "legendary", "creature")
	ancient.Flags["descend_8_attack_block_restriction"] = 0
	for _, seat := range []int{0, 1} {
		gs.Active = seat
		gameengine.FireCardTrigger(gs, "upkeep", map[string]interface{}{"active_seat": seat})
		gameengine.FireCardTrigger(gs, "end_step", map[string]interface{}{"active_seat": seat})
	}
	if got := perCardStackPushes(gs, "The Ancient One"); got != 0 {
		t.Fatalf("The Ancient One put %d abilities on the stack across two upkeeps and end steps, want 0", got)
	}
	if ancient.Flags["descend_8_attack_block_restriction"] != 1 {
		t.Fatal("The Ancient One's Descend 8 gate was not refreshed (empty graveyard must restrict it)")
	}
}

func TestStateHook1465_LyseHextCountsSpellsWithoutATrigger(t *testing.T) {
	gs := newGame(t, 2)
	lyse := addPerm(gs, 0, "Lyse Hext", "legendary", "creature")
	gs.Active = 0
	for i := 0; i < 2; i++ {
		spell := &gameengine.Card{Name: "Opt", Owner: 0, Types: []string{"instant"}}
		gs.Seats[0].Turn.Casts = append(gs.Seats[0].Turn.Casts, gameengine.CastRecord{Types: []string{"instant"}})
		gameengine.FireCardTrigger(gs, "spell_cast", map[string]interface{}{"caster_seat": 0, "card": spell})
	}
	if got := perCardStackPushes(gs, "Lyse Hext"); got != 0 {
		t.Fatalf("Lyse Hext put %d abilities on the stack for two spells, want 0 (its double strike is a static ability)", got)
	}
	if !gs.HasKeywordOf(lyse, "double strike") && lyse.Flags["kw:double_strike"] == 0 {
		t.Fatal("Lyse Hext lacks double strike after two noncreature spells")
	}
}
