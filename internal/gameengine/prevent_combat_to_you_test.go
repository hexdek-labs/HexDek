package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Prevent all combat damage that would be dealt to you this turn" resolved
// as a global fog (every player's combat damage stopped) and Inkshield's
// "For each 1 damage prevented this way, create a 2/1 ... Inkling" never
// ran. Rows are verbatim; four seats.
const preventCombatToYouRows = `{"name": "Inkshield", "oracle_text": "Prevent all combat damage that would be dealt to you this turn. For each 1 damage prevented this way, create a 2/1 white and black Inkling creature token with flying.", "type_line": "Instant", "mana_cost": "{3}{W}{B}", "cmc": 5.0, "colors": ["B", "W"], "ast": {"__ast_type__": "CardAST", "name": "Inkshield", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Prevent", "kind": "prevent", "amount": "all", "damage_filter": null, "duration": "until_end_of_turn"}], "layer": null}, "raw": "prevent all combat damage that would be dealt to you this turn"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "per_damage_prevented", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [2, 1], "types": ["inkling"], "color": ["W", "B"], "keywords": ["flying"], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "for each 1 damage prevented this way, create a 2/1 white and black inkling creature token with flying"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Druid's Deliverance", "oracle_text": "Prevent all combat damage that would be dealt to you this turn. Populate. (Create a token that's a copy of a creature token you control.)", "type_line": "Instant", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Druid's Deliverance", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Prevent", "kind": "prevent", "amount": "all", "damage_filter": null, "duration": "until_end_of_turn"}], "layer": null}, "raw": "prevent all combat damage that would be dealt to you this turn"}, {"__ast_type__": "Keyword", "name": "populate", "args": [], "raw": "populate"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func preventCombatToYouCast(t *testing.T, name string) *GameState {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(preventCombatToYouRows))
	if err != nil {
		t.Fatal(err)
	}
	a, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(6151)), nil)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 7, 0, "combat", "declare_attackers"
	for i := range gs.Seats {
		gs.Seats[i].Life = 40
	}
	c := &Card{Name: name, Owner: 1, AST: a, Types: []string{"instant"}}
	PushStackItem(gs, &StackItem{Kind: "spell", Card: c, Controller: 1, Effect: collectSpellEffect(c)})
	DrainStack(gs)
	return gs
}

func inklings(gs *GameState, seat int) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p.IsCreature() {
			n++
		}
	}
	return n
}

func TestPreventCombatToYou_Inkshield(t *testing.T) {
	gs := preventCombatToYouCast(t, "Inkshield")
	wurm := addBattlefield(gs, 0, "Craw Wurm", 6, 4, "creature", "wurm")
	elf := addBattlefield(gs, 0, "Llanowar Elves", 1, 1, "creature", "elf")
	applyCombatDamageToPlayer(gs, wurm, 6, 1)
	applyCombatDamageToPlayer(gs, elf, 1, 1)
	if gs.Seats[1].Life != 40 {
		t.Fatalf("combat damage to Inkshield's caster is prevented: life %d", gs.Seats[1].Life)
	}
	if n := inklings(gs, 1); n != 7 {
		t.Fatalf("one Inkling per damage prevented: %d, want 7", n)
	}
	applyCombatDamageToPlayer(gs, wurm, 6, 2)
	if gs.Seats[2].Life != 34 {
		t.Fatalf("another player is not protected: life %d", gs.Seats[2].Life)
	}
}

// Sibling (not on the benchmark): Druid's Deliverance protects only its
// caster.
func TestPreventCombatToYou_DruidsDeliverance(t *testing.T) {
	gs := preventCombatToYouCast(t, "Druid's Deliverance")
	wurm := addBattlefield(gs, 0, "Craw Wurm", 6, 4, "creature", "wurm")
	applyCombatDamageToPlayer(gs, wurm, 6, 1)
	applyCombatDamageToPlayer(gs, wurm, 6, 2)
	if gs.Seats[1].Life != 40 || gs.Seats[2].Life != 34 {
		t.Fatalf("caster 40 / other 34, got %d / %d", gs.Seats[1].Life, gs.Seats[2].Life)
	}
	if gs.Flags["prevent_all_combat_damage"] != 0 {
		t.Fatal("not a global fog")
	}
}
