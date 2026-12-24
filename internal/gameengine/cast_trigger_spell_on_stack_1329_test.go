package gameengine

import "testing"

// cast_trigger_spell_on_stack_1329_test.go — #1329. A spell becomes cast
// with the spell already on the stack; "whenever you cast" triggers go on
// the stack above it. CastSpell was fixed in #1130, but four other cast
// paths (response casts, CastSpellWithCosts, commander casts and
// CastFromZone) still fired the cast triggers BEFORE pushing the spell.
// The trigger batch could drain — and resolve, even kill a player and run
// the orphan sweep — while the spell sat in no zone, so the sweep retired
// the card as lost (Unwind under Y'shtola; Ureni from the command zone).
//
// Each test records, at the moment "spell_cast" fires for the card,
// whether the card is on the stack.

func spellOnStack(gs *GameState, c *Card) bool {
	for _, it := range gs.Stack {
		if it != nil && it.Card == c {
			return true
		}
	}
	return false
}

// watchCastTrigger installs a TriggerHook that records whether card was
// on the stack when its spell_cast trigger fired. The pointed-to value is
// nil if spell_cast never fired.
func watchCastTrigger(t *testing.T, card *Card) **bool {
	t.Helper()
	prev := TriggerHook
	t.Cleanup(func() { TriggerHook = prev })
	var seen *bool
	TriggerHook = func(gs *GameState, ev string, ctx map[string]interface{}) {
		if ev != "spell_cast" {
			return
		}
		if c, _ := ctx["card"].(*Card); c == card && seen == nil {
			v := spellOnStack(gs, card)
			seen = &v
		}
	}
	return &seen
}

func assertOnStackAtCast(t *testing.T, seen **bool, path string) {
	t.Helper()
	if *seen == nil {
		t.Fatalf("%s: spell_cast never fired", path)
	}
	if !**seen {
		t.Fatalf("%s: cast triggers fired while the spell was in no zone (not yet on the stack)", path)
	}
}

func TestCastTriggers_SpellOnStack_ResponseCast(t *testing.T) {
	gs := newFixtureGame(t)
	gs.Active = 0
	pushIncomingSpell(gs, 0, "Lightning Bolt")
	counter := respCounterCard(1, "cost:2", "spell")
	gs.Seats[1].Hand = append(gs.Seats[1].Hand, counter)
	gs.Seats[1].ManaPool = 2
	EnsureTypedPool(gs.Seats[1])
	seen := watchCastTrigger(t, counter)

	PriorityRound(gs)

	assertOnStackAtCast(t, seen, "response cast")
}

func TestCastTriggers_SpellOnStack_CastSpellWithCosts(t *testing.T) {
	gs := newFixtureGame(t)
	gs.Active = 0
	card := addHandCard(gs, 0, "Plain Sorcery", 1, "sorcery")
	gs.Seats[0].ManaPool = 1
	seen := watchCastTrigger(t, card)

	if _, err := CastSpellWithCosts(gs, 0, card, nil, nil, nil, false); err != nil {
		t.Fatalf("CastSpellWithCosts: %v", err)
	}

	assertOnStackAtCast(t, seen, "CastSpellWithCosts")
}

func TestCastTriggers_SpellOnStack_CommanderCast(t *testing.T) {
	gs := newCommanderGame(t, 4, "A", "B", "C", "D")
	gs.Seats[0].ManaPool = 10
	cmdr := gs.Seats[0].CommandZone[0]
	seen := watchCastTrigger(t, cmdr)

	if err := CastCommanderFromCommandZone(gs, 0, "A", 5); err != nil {
		t.Fatalf("CastCommanderFromCommandZone: %v", err)
	}

	assertOnStackAtCast(t, seen, "commander cast")
}

func TestCastTriggers_SpellOnStack_CastFromZone(t *testing.T) {
	gs := newFixtureGame(t)
	gs.Active = 0
	card := &Card{Name: "Graveyard Sorcery", Owner: 0, Types: []string{"sorcery"}, CMC: 1}
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, card)
	gs.Seats[0].ManaPool = 5
	perm := &ZoneCastPermission{
		Zone:              ZoneGraveyard,
		Keyword:           "flashback",
		ManaCost:          1,
		RequireController: 0,
	}
	seen := watchCastTrigger(t, card)

	if _, err := CastFromZone(gs, 0, card, ZoneGraveyard, perm, nil); err != nil {
		t.Fatalf("CastFromZone: %v", err)
	}

	assertOnStackAtCast(t, seen, "CastFromZone")
}
