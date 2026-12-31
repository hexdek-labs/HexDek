package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Teferi's Protection: "Until your next turn, your life total can't
// change ... Exile Teferi's Protection." Two gaps: the generic "loses N
// life" resolver subtracted life past the life_cant_change lock (so
// Exsanguinate drained the protected player and its caster gained for
// it), and the placeholder-text spell went to the graveyard instead of
// exiling itself. Rows are verbatim; four seats.
const tpLockRows = `{"name": "Teferi's Protection", "oracle_text": "Until your next turn, your life total can't change and you gain protection from everything. All permanents you control phase out. (While they're phased out, they're treated as though they don't exist. They phase in before you untap during your untap step.)\nExile Teferi's Protection.", "type_line": "Instant", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Teferi's Protection", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["teferis_protection_life_locked"], "layer": null}, "raw": "<per-card:teferis_protection_life_locked>"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["teferis_protection_protection_from_everything"], "layer": null}, "raw": "<per-card:teferis_protection_protection_from_everything>"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["teferis_protection_phase_out_all_yours"], "layer": null}, "raw": "<per-card:teferis_protection_phase_out_all_yours>"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["teferis_protection_exile_self"], "layer": null}, "raw": "<per-card:teferis_protection_exile_self>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Exsanguinate", "oracle_text": "Each opponent loses X life. You gain life equal to the life lost this way.", "type_line": "Sorcery", "mana_cost": "{X}{B}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Exsanguinate", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "LoseLife", "kind": "lose_life", "amount": "x", "target": {"__ast_type__": "Filter", "base": "opponent", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "each opponent loses x life"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "GainLife", "kind": "gain_life", "amount": "var", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "you gain life equal to the life lost this way"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Sovereign's Bite", "oracle_text": "Target player loses 3 life and you gain 3 life.", "type_line": "Sorcery", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Sovereign's Bite", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 3, "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 3, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}], "layer": null}, "raw": "target player loses 3 life and you gain 3 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}
{"name": "Deliver Unto Evil", "oracle_text": "Choose up to four target cards in your graveyard. If you control a Bolas planeswalker, return those cards to your hand. Otherwise, an opponent chooses two of them. Leave the chosen cards in your graveyard and put the rest into your hand.\nExile Deliver Unto Evil.", "type_line": "Sorcery", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Deliver Unto Evil", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["deliver_unto_evil_choose_4_grave"], "layer": null}, "raw": "<per-card:deliver_unto_evil_choose_4_grave>"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["deliver_unto_evil_bolas_full_recur_or_opp_picks_2"], "layer": null}, "raw": "<per-card:deliver_unto_evil_bolas_full_recur_or_opp_picks_2>"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["deliver_unto_evil_self_exile"], "layer": null}, "raw": "<per-card:deliver_unto_evil_self_exile>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func tpLockGame(t *testing.T) (*GameState, func(string, int) *Card) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(tpLockRows))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(702)), nil)
	gs.Active, gs.Phase, gs.Step = 2, "main", "precombat_main"
	for i := range gs.Seats {
		gs.Seats[i].Life = 40
	}
	return gs, func(n string, owner int) *Card {
		a, ok := corpus.Get(n)
		if !ok {
			t.Fatalf("fixture missing %q", n)
		}
		return &Card{Name: n, Owner: owner, AST: a, Types: []string{"instant"}}
	}
}

func tpLockCast(gs *GameState, c *Card, x int, targets []Target) {
	gs.Flags["x"] = x
	PushStackItem(gs, &StackItem{Kind: "spell", Card: c, Controller: c.Owner, Effect: collectSpellEffect(c), Targets: targets, ChosenX: x})
	DrainStack(gs)
}

func tpLockLock(gs *GameState, seat int) {
	if gs.Seats[seat].Flags == nil {
		gs.Seats[seat].Flags = map[string]int{}
	}
	gs.Seats[seat].Flags["life_cant_change"] = 1
}

func TestLifeLock_ExsanguinateSkipsTheLockedPlayer(t *testing.T) {
	gs, get := tpLockGame(t)
	tpLockLock(gs, 0)
	ex := get("Exsanguinate", 2)
	ex.Types = []string{"sorcery"}
	tpLockCast(gs, ex, 1, nil)
	if gs.Seats[0].Life != 40 {
		t.Fatalf("the locked player's life can't change: %d", gs.Seats[0].Life)
	}
	if gs.Seats[1].Life != 39 || gs.Seats[3].Life != 39 {
		t.Fatalf("the other opponents lose 1: %d %d", gs.Seats[1].Life, gs.Seats[3].Life)
	}
	if gs.Seats[2].Life != 42 {
		t.Fatalf("the caster gains only the 2 actually lost: %d", gs.Seats[2].Life)
	}
}

// Sibling (not on the benchmark): Sovereign's Bite on a locked player.
func TestLifeLock_SovereignsBite(t *testing.T) {
	gs, get := tpLockGame(t)
	tpLockLock(gs, 0)
	tpLockCast(gs, get("Sovereign's Bite", 2), 0, []Target{{Kind: TargetKindSeat, Seat: 0}})
	if gs.Seats[0].Life != 40 {
		t.Fatalf("Sovereign's Bite cannot change a locked life total: %d", gs.Seats[0].Life)
	}
}

func tpLockInExile(gs *GameState, c *Card) bool {
	for _, e := range gs.Seats[c.Owner].Exile {
		if e == c {
			return true
		}
	}
	return false
}

func TestLifeLock_TeferisProtectionExilesItself(t *testing.T) {
	gs, get := tpLockGame(t)
	tp := get("Teferi's Protection", 0)
	tpLockCast(gs, tp, 0, nil)
	if !tpLockInExile(gs, tp) {
		t.Fatal("Exile Teferi's Protection.")
	}
}

// Sibling (not on the benchmark): Deliver Unto Evil, also placeholder text
// ending "Exile Deliver Unto Evil."
func TestLifeLock_DeliverUntoEvilExilesItself(t *testing.T) {
	gs, get := tpLockGame(t)
	due := get("Deliver Unto Evil", 0)
	due.Types = []string{"sorcery"}
	tpLockCast(gs, due, 0, nil)
	if !tpLockInExile(gs, due) {
		t.Fatal("Exile Deliver Unto Evil.")
	}
}
