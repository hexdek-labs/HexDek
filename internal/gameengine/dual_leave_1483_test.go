package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1483: "whenever this creature or another <X> leaves the battlefield /
// is returned to your hand" triggers were rebound by #1476 to an event
// nothing dispatched, so they did nothing. Verbatim prod AST rows.

const dualLeaveRows = `
{"name": "Three Tree Scribe", "oracle_text": "Whenever this creature or another creature you control leaves the battlefield without dying, put a +1/+1 counter on target creature you control.", "type_line": "Creature — Frog Druid", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Three Tree Scribe", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "self_and_another", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "permanent_trigger_tail", "args": ["creature you control leaves the battlefield without dying, put a +1/+1 counter on target creature you control"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature or another creature you control leaves the battlefield without dying, put a +1/+1 counter on target creature you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Stormfront Riders", "oracle_text": "Flying\nWhen this creature enters, return two creatures you control to their owner's hand.\nWhenever this creature or another creature is returned to your hand from the battlefield, create a 1/1 white Soldier creature token.", "type_line": "Creature — Human Soldier", "mana_cost": "{4}{W}", "cmc": 5.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Stormfront Riders", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["return two creatures you control to their owner's hand"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, return two creatures you control to their owner's hand"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "self_and_another", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["creature is returned to your hand from the battlefield, create a 1/1 white soldier creature token"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature or another creature is returned to your hand from the battlefield, create a 1/1 white soldier creature token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func dualLeaveAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	if name == "Splinter, the Mentor" {
		return dualSelfAST(t, name)
	}
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(dualLeaveRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return ast
}

func countNamedDL(gs *GameState, seat int, sub string) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.Card != nil && strings.Contains(strings.ToLower(p.Card.DisplayName()), sub) {
			n++
		}
	}
	return n
}

func TestDualLeave_StormfrontRidersBounce(t *testing.T) {
	gs := dualSelfGame(t, 2)
	sr := addBattlefieldWithAST(gs, 0, "Stormfront Riders", 4, 3, dualLeaveAST(t, "Stormfront Riders"), "creature", "human", "soldier")
	_ = sr
	bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature", "bear")
	BouncePermanent(gs, bear, nil, "hand")
	DrainStack(gs)
	if got := countNamedDL(gs, 0, "soldier"); got != 1 {
		t.Fatalf("another creature returned to your hand: %d Soldier tokens, want 1", got)
	}
	// Dying is not being returned to hand.
	bear2 := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature", "bear")
	DestroyPermanent(gs, bear2, nil)
	DrainStack(gs)
	if got := countNamedDL(gs, 0, "soldier"); got != 1 {
		t.Fatalf("a creature dying made a Soldier (%d total, want 1)", got)
	}
	// An opponent's creature returned to ITS owner's hand is not "your hand".
	theirs := addBattlefield(gs, 1, "Their Bear", 2, 2, "creature", "bear")
	BouncePermanent(gs, theirs, nil, "hand")
	DrainStack(gs)
	if got := countNamedDL(gs, 0, "soldier"); got != 1 {
		t.Fatalf("an opponent's creature returned to their hand made a Soldier (%d total, want 1)", got)
	}
	// The Riders itself returned to your hand.
	BouncePermanent(gs, sr, nil, "hand")
	DrainStack(gs)
	if got := countNamedDL(gs, 0, "soldier"); got != 2 {
		t.Fatalf("Stormfront Riders returned to hand: %d Soldier tokens total, want 2", got)
	}
}

func TestDualLeave_ThreeTreeScribeWithoutDying(t *testing.T) {
	gs := dualSelfGame(t, 2)
	scribe := addBattlefieldWithAST(gs, 0, "Three Tree Scribe", 2, 2, dualLeaveAST(t, "Three Tree Scribe"), "creature", "frog", "druid")
	counters := func() int { return scribe.Counters["+1/+1"] }
	dualSelfEnter(gs, scribe)
	if counters() != 0 {
		t.Fatalf("Three Tree Scribe put a counter on entry")
	}
	a := addBattlefield(gs, 0, "Exiled Ally", 1, 1, "creature", "elf")
	ExilePermanent(gs, a, nil)
	DrainStack(gs)
	if counters() != 1 {
		t.Fatalf("another creature you control exiled: %d counters, want 1", counters())
	}
	b := addBattlefield(gs, 0, "Dying Ally", 1, 1, "creature", "elf")
	DestroyPermanent(gs, b, nil)
	DrainStack(gs)
	if counters() != 1 {
		t.Fatalf("a creature dying (not 'without dying') added a counter: %d", counters())
	}
	c := addBattlefield(gs, 1, "Their Creature", 1, 1, "creature", "elf")
	ExilePermanent(gs, c, nil)
	DrainStack(gs)
	if counters() != 1 {
		t.Fatalf("an opponent's creature leaving added a counter: %d", counters())
	}
}

// The Mutagen token itself isn't a predefined token the engine can mint yet
// (filed separately), so this pins that the trigger resolves on the right
// events rather than counting tokens.
func splinterResolutions(gs *GameState) int {
	n := 0
	for _, e := range gs.EventLog {
		if e.Kind == "stack_resolve" && e.Source == "Splinter, the Mentor" {
			n++
		}
	}
	return n
}

func TestDualLeave_SplinterFiresOnAllyLeaving(t *testing.T) {
	gs := dualSelfGame(t, 2)
	sp := addBattlefieldWithAST(gs, 0, "Splinter, the Mentor", 2, 3, dualLeaveAST(t, "Splinter, the Mentor"), "creature", "rat", "legendary")
	tok := addBattlefield(gs, 0, "Soldier Token", 1, 1, "token", "creature", "soldier")
	ExilePermanent(gs, tok, nil)
	DrainStack(gs)
	if got := splinterResolutions(gs); got != 0 {
		t.Fatalf("a token leaving fired Splinter %d times, want 0", got)
	}
	theirs := addBattlefield(gs, 1, "Their Creature", 1, 1, "creature", "elf")
	DestroyPermanent(gs, theirs, nil)
	DrainStack(gs)
	if got := splinterResolutions(gs); got != 0 {
		t.Fatalf("an opponent's creature leaving fired Splinter %d times, want 0", got)
	}
	ally := addBattlefield(gs, 0, "Nontoken Ally", 1, 1, "creature", "elf")
	DestroyPermanent(gs, ally, nil)
	DrainStack(gs)
	if got := splinterResolutions(gs); got != 1 {
		t.Fatalf("another nontoken creature you control left: Splinter fired %d times, want 1", got)
	}
	BouncePermanent(gs, sp, nil, "hand")
	DrainStack(gs)
	if got := splinterResolutions(gs); got != 2 {
		t.Fatalf("Splinter itself left: fired %d times total, want 2", got)
	}
}
