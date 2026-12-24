package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape review r2 (P1) / #1277: per-card triggers whose printed condition
// is "your upkeep" / "whenever you cast" / "whenever a creature you
// control attacks" were put on the stack for EVERY player's event and
// resolved doing nothing. Whether an ability triggers is decided when the
// event happens (CR 603.2), so no stack object may appear for the wrong
// player's event — and the right player's event must still trigger.

func scopeTrig(raw string) *gameast.Triggered {
	return &gameast.Triggered{
		Trigger: gameast.Trigger{Event: "phase"},
		Effect:  &gameast.Draw{Count: *gameast.NumInt(1), Target: gameast.Filter{Base: "self"}},
		Raw:     raw,
	}
}

func perCardPushes(gs *gameengine.GameState, card string) int {
	n := 0
	for _, ev := range gs.EventLog {
		if ev.Kind == "triggered_ability" && ev.Source == card {
			if via, _ := ev.Details["via"].(string); via == "per_card_trigger" {
				n++
			}
		}
	}
	return n
}

func TestPerCardTriggerScope_TheOneRingOnlyInItsControllersUpkeep(t *testing.T) {
	gs := newGame(t, 2)
	ring := addPerm(gs, 0, "The One Ring", "legendary", "artifact")
	ring.Card.AST = &gameast.CardAST{Name: "The One Ring", Abilities: []gameast.Ability{
		&gameast.Keyword{Name: "indestructible"},
		scopeTrig("when ~ enters, if you cast it, you gain protection from everything until your next turn"),
		scopeTrig("at the beginning of your upkeep, you lose 1 life for each burden counter on ~"),
	}}
	ring.Counters["burden"] = 2
	gs.Seats[0].Life, gs.Seats[1].Life = 20, 20

	gs.Active, gs.Phase, gs.Step = 1, "beginning", "upkeep"
	gameengine.FireCardTrigger(gs, "upkeep", map[string]interface{}{"phase": "beginning", "step": "upkeep", "active_seat": 1})
	if got := perCardPushes(gs, "The One Ring"); got != 0 {
		t.Fatalf("The One Ring put %d trigger(s) on the stack in the OPPONENT's upkeep", got)
	}

	gs.Active = 0
	gameengine.FireCardTrigger(gs, "upkeep", map[string]interface{}{"phase": "beginning", "step": "upkeep", "active_seat": 0})
	if got := perCardPushes(gs, "The One Ring"); got != 1 {
		t.Fatalf("The One Ring triggered %d time(s) in its controller's upkeep, want 1", got)
	}
	if gs.Seats[0].Life != 18 {
		t.Fatalf("controller life = %d, want 18 (2 burden counters)", gs.Seats[0].Life)
	}
}

func TestPerCardTriggerScope_BeastWhispererOnlyForItsControllersCasts(t *testing.T) {
	gs := newGame(t, 2)
	bw := addPerm(gs, 0, "Beast Whisperer", "creature")
	bw.Card.AST = &gameast.CardAST{Name: "Beast Whisperer", Abilities: []gameast.Ability{
		scopeTrig("whenever you cast a creature spell, draw a card"),
	}}
	addLibrary(gs, 0, "A", "B", "C")
	bear := &gameengine.Card{Name: "Bear", Owner: 1, Types: []string{"creature"}}
	ctx := map[string]interface{}{"caster_seat": 1, "card": bear, "is_creature": true}
	gameengine.FireCardTrigger(gs, "creature_spell_cast", ctx)
	if got := perCardPushes(gs, "Beast Whisperer"); got != 0 {
		t.Fatalf("Beast Whisperer put %d trigger(s) on the stack for an OPPONENT's creature spell", got)
	}
	mine := &gameengine.Card{Name: "Bear", Owner: 0, Types: []string{"creature"}}
	gameengine.FireCardTrigger(gs, "creature_spell_cast", map[string]interface{}{"caster_seat": 0, "card": mine, "is_creature": true})
	if got := perCardPushes(gs, "Beast Whisperer"); got != 1 {
		t.Fatalf("Beast Whisperer triggered %d time(s) for its controller's spell, want 1", got)
	}
	if len(gs.Seats[0].Hand) != 1 {
		t.Fatalf("Beast Whisperer drew %d, want 1", len(gs.Seats[0].Hand))
	}
}

// A card whose condition is "each upkeep" (or that mixes scopes) must keep
// triggering in every upkeep: the gate only skips when every matching
// condition is scoped to the other side.
func TestPerCardTriggerScope_EachUpkeepAndUnreadableTextStillTrigger(t *testing.T) {
	const name = "Scope Probe Each Upkeep"
	const name2 = "Scope Probe Placeholder"
	calls := map[string]int{}
	h := func(n string) TriggerHandler {
		return func(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) { calls[n]++ }
	}
	t.Cleanup(Reset)
	Global().OnTrigger(name, "upkeep", h(name))
	Global().OnTrigger(name2, "upkeep", h(name2))
	gs := newGame(t, 2)
	p := addPerm(gs, 0, name, "enchantment")
	p.Card.AST = &gameast.CardAST{Name: name, Abilities: []gameast.Ability{
		scopeTrig("at the beginning of each upkeep, that player loses 1 life"),
	}}
	q := addPerm(gs, 0, name2, "enchantment")
	q.Card.AST = &gameast.CardAST{Name: name2, Abilities: []gameast.Ability{
		&gameast.Static{Raw: "<per-card:scope_probe>", Modification: &gameast.Modification{ModKind: "custom"}},
	}}
	gameengine.FireCardTrigger(gs, "upkeep", map[string]interface{}{"active_seat": 1})
	if calls[name] != 1 || calls[name2] != 1 {
		t.Fatalf("opponent's upkeep: each-upkeep=%d placeholder=%d, want 1 and 1", calls[name], calls[name2])
	}
}

func TestPerCardTriggerScope_Classification(t *testing.T) {
	cases := []struct {
		texts []string
		event string
		want  string
	}{
		{[]string{"at the beginning of your upkeep, you lose 1 life"}, "upkeep", "you"},
		{[]string{"at the beginning of combat on your turn, put a +1/+1 counter on target creature you control"}, "combat_begin", "you"},
		{[]string{"at the beginning of each combat, untap it"}, "combat_begin", "unknown"},
		{[]string{"whenever a creature you control attacks alone, it gains double strike until end of turn"}, "creature_attacks", "you"},
		{[]string{"whenever sin enters or attacks, exile a permanent card"}, "creature_attacks", "you"},
		{[]string{"whenever a creature attacks you, draw a card"}, "creature_attacks", "opp"},
		{[]string{"whenever an opponent casts a noncreature spell, you may draw a card unless that player pays {4}"}, "noncreature_spell_cast", "opp"},
		{[]string{"whenever a player casts a spell, ~ deals 1 damage to that player"}, "spell_cast", "unknown"},
		{[]string{"whenever a nontoken creature you control enters, if you didn't cast it from your hand, it gains haste"}, "permanent_etb", "you"},
		{[]string{"whenever a creature enters, you gain 1 life"}, "permanent_etb", "unknown"},
		{[]string{"whenever you cast a spell, scry 1", "whenever an opponent casts a spell, you gain 1 life"}, "spell_cast", "unknown"},
		{[]string{"flying"}, "upkeep", "unknown"},
	}
	for _, tc := range cases {
		var abs []gameast.Ability
		for _, tx := range tc.texts {
			abs = append(abs, scopeTrig(tx))
		}
		c := &gameengine.Card{Name: "Sin, Spira's Punishment", AST: &gameast.CardAST{Name: "x", Abilities: abs}}
		p := &gameengine.Permanent{Card: c, Controller: 0}
		gs := newGame(t, 2)
		seatKey := map[string]string{"upkeep": "active_seat", "combat_begin": "active_seat",
			"creature_attacks": "attacker_seat", "noncreature_spell_cast": "caster_seat",
			"spell_cast": "caster_seat", "permanent_etb": "controller_seat"}[tc.event]
		mineSkipped := gameengine.PerCardTriggerOutOfScope(gs, p, tc.event, map[string]interface{}{seatKey: 0})
		theirsSkipped := gameengine.PerCardTriggerOutOfScope(gs, p, tc.event, map[string]interface{}{seatKey: 1})
		got := "unknown"
		switch {
		case !mineSkipped && theirsSkipped:
			got = "you"
		case mineSkipped && !theirsSkipped:
			got = "opp"
		case mineSkipped && theirsSkipped:
			got = "both-skipped"
		}
		if got != tc.want {
			t.Errorf("%v on %s: got %s, want %s", tc.texts, tc.event, got, tc.want)
		}
	}
}

// Purphoros ("whenever ANOTHER creature you control enters") pushed a
// do-nothing trigger off its own entry (tape g103 #1692) and off every
// opponent's creature.
func TestPerCardTriggerScope_PurphorosNotOffItselfOrOpponents(t *testing.T) {
	gs := newGame(t, 2)
	gs.Seats[1].Life = 20
	p := addPerm(gs, 0, "Purphoros, God of the Forge", "legendary", "enchantment")
	p.Card.AST = &gameast.CardAST{Name: "Purphoros, God of the Forge", Abilities: []gameast.Ability{
		&gameast.Keyword{Name: "indestructible"},
		&gameast.Static{Raw: "as long as your devotion to red is less than five, ~ isn't a creature"},
		scopeTrig("whenever another creature you control enters, ~ deals 2 damage to each opponent"),
		&gameast.Activated{Raw: "{2}{r}: creatures you control get +1/+0 until end of turn"},
	}}
	etb := func(e *gameengine.Permanent) {
		gameengine.FireCardTrigger(gs, "permanent_etb", map[string]interface{}{
			"perm": e, "controller_seat": e.Controller, "card": e.Card,
		})
	}
	etb(p)
	opp := addPerm(gs, 1, "Opposing Bear", "creature")
	etb(opp)
	if got := perCardPushes(gs, "Purphoros, God of the Forge"); got != 0 {
		t.Fatalf("Purphoros put %d trigger(s) on the stack for itself / an opponent's creature", got)
	}
	mine := addPerm(gs, 0, "Friendly Bear", "creature")
	etb(mine)
	if got := perCardPushes(gs, "Purphoros, God of the Forge"); got != 1 {
		t.Fatalf("Purphoros triggered %d time(s) for its controller's creature, want 1", got)
	}
	if gs.Seats[1].Life != 18 {
		t.Fatalf("opponent life %d, want 18", gs.Seats[1].Life)
	}
}
