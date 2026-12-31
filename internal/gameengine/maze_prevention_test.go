package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Maze of Ith: "Untap target attacking creature. Prevent all combat damage
// that would be dealt to and dealt by that creature this turn." The prevent
// sentence resolved as a global Fog (stopping every creature's damage), and
// the untap skipped an opponent's creature even though it was the announced
// target. Rows are verbatim export entries.
const mazeRows = `{"name": "Maze of Ith", "oracle_text": "{T}: Untap target attacking creature. Prevent all combat damage that would be dealt to and dealt by that creature this turn.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Maze of Ith", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "UntapEffect", "kind": "untap", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["attacking"]}}, "timing_restriction": null, "raw": "{t}: untap target attacking creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Prevent", "kind": "prevent", "amount": "all", "damage_filter": null, "duration": "until_end_of_turn"}], "layer": null}, "raw": "prevent all combat damage that would be dealt to and dealt by that creature this turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Foxfire", "oracle_text": "Untap target attacking creature. Prevent all combat damage that would be dealt to and dealt by that creature this turn.\nDraw a card at the beginning of the next turn's upkeep.", "type_line": "Instant", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Foxfire", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "UntapEffect", "kind": "untap", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["attacking"]}}], "layer": null}, "raw": "untap target attacking creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Prevent", "kind": "prevent", "amount": "all", "damage_filter": null, "duration": "until_end_of_turn"}], "layer": null}, "raw": "prevent all combat damage that would be dealt to and dealt by that creature this turn"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "draw a card"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "next_turn", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "trigger_fragment_upkeep", "args": [], "layer": null}, "intervening_if": null, "raw": "at the beginning of the next turn's upkeep"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func mazeCard(t *testing.T, name string) *Card {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(mazeRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return &Card{Name: name, Owner: 1, AST: ast}
}

func mazeCombat(t *testing.T, answer func(gs *GameState, wurm *Permanent)) (*GameState, *Permanent) {
	t.Helper()
	gs := NewGameState(4, rand.New(rand.NewSource(510)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "combat", "declare_attackers"
	wurm := addBattlefield(gs, 0, "Craw Wurm", 6, 4, "creature")
	angel := addBattlefield(gs, 0, "Serra Angel", 4, 4, "creature")
	for _, a := range []*Permanent{wurm, angel} {
		a.Tapped = true
		setPermFlag(a, flagAttacking, true)
	}
	answer(gs, wurm)
	gs.Step = "combat_damage"
	DealCombatDamageStep(gs, []*Permanent{wurm, angel}, map[*Permanent][]*Permanent{}, false)
	return gs, wurm
}

func TestMazeOfIth_UntapsAndPreventsOnlyThatCreature(t *testing.T) {
	gs, wurm := mazeCombat(t, func(gs *GameState, wurm *Permanent) {
		maze := addBattlefieldWithAST(gs, 1, "Maze of Ith", 0, 0, mazeCard(t, "Maze of Ith").AST, "land")
		if err := ActivateAbility(gs, 1, maze, 0, []Target{{Kind: TargetKindPermanent, Permanent: wurm, Seat: 0}}); err != nil {
			t.Fatalf("activate Maze of Ith: %v", err)
		}
		DrainStack(gs)
	})
	if wurm.Tapped {
		t.Fatalf("Maze of Ith should untap the targeted attacker")
	}
	if gs.Seats[1].Life != 16 {
		t.Fatalf("only Serra Angel's 4 should land, life=%d (want 16)", gs.Seats[1].Life)
	}
}

// Sibling (not on the benchmark): Foxfire, the instant with the same two
// sentences.
func TestMazeOfIth_FoxfireInstant(t *testing.T) {
	gs, wurm := mazeCombat(t, func(gs *GameState, wurm *Permanent) {
		fox := mazeCard(t, "Foxfire")
		fox.Types = []string{"instant"}
		PushStackItem(gs, &StackItem{Card: fox, Controller: 1, Kind: "spell", Effect: collectSpellEffect(fox),
			Targets: []Target{{Kind: TargetKindPermanent, Permanent: wurm, Seat: 0}}})
		ResolveStackTop(gs)
	})
	if wurm.Tapped || gs.Seats[1].Life != 16 {
		t.Fatalf("Foxfire: want the Wurm untapped and only 4 damage (tapped=%v life=%d)", wurm.Tapped, gs.Seats[1].Life)
	}
}
