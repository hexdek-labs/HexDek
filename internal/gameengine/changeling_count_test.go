package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// A changeling is every creature type (CR 702.73a), so "the number of
// Goblins you control" counts it. The shared subtype-noun test read only
// printed subtypes, and Krenko's per-card handler (now deleted) only the
// type line. Rows are verbatim export entries.
const changelingCountRows = `{"name": "Krenko, Mob Boss", "oracle_text": "{T}: Create X 1/1 red Goblin creature tokens, where X is the number of Goblins you control.", "type_line": "Legendary Creature — Goblin Warrior", "mana_cost": "{2}{R}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Krenko, Mob Boss", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": "x", "pt": [1, 1], "types": ["goblin"], "color": ["R"], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "{t}: create x 1/1 red goblin creature tokens, where x is the number of goblins you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Changeling Outcast", "oracle_text": "Changeling (This card is every creature type.)\nThis creature can't block and can't be blocked.", "type_line": "Creature — Shapeshifter", "mana_cost": "{B}", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Changeling Outcast", "abilities": [{"__ast_type__": "Keyword", "name": "changeling", "args": [], "raw": "changeling"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "combat_isolated", "args": [], "layer": null}, "raw": "this creature can't block and can't be blocked"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Wellwisher", "oracle_text": "{T}: You gain 1 life for each Elf on the battlefield.", "type_line": "Creature — Elf", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Wellwisher", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "GainLife", "kind": "gain_life", "amount": "var", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{t}: you gain 1 life for each elf on the battlefield"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func changelingCountPerm(t *testing.T, gs *GameState, seat int, name, typeLine string, pow, tough int) *Permanent {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(changelingCountRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	p := addBattlefieldWithAST(gs, seat, name, pow, tough, ast, "creature")
	p.Card.TypeLine = typeLine
	return p
}

func TestChangelingCount_KrenkoCountsChangeling(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(73)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	krenko := changelingCountPerm(t, gs, 0, "Krenko, Mob Boss", "Legendary Creature — Goblin Warrior", 3, 3)
	changelingCountPerm(t, gs, 0, "Changeling Outcast", "Creature — Shapeshifter", 1, 1)
	addBattlefield(gs, 0, "Llanowar Elves", 1, 1, "creature")
	if err := ActivateAbility(gs, 0, krenko, 0, nil); err != nil {
		t.Fatalf("activate Krenko: %v", err)
	}
	DrainStack(gs)
	tokens := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() {
			tokens++
		}
	}
	if tokens != 2 {
		t.Fatalf("Krenko and Changeling Outcast are two Goblins: want 2 tokens, got %d", tokens)
	}
}

// Sibling (not on the benchmark): Wellwisher gains 1 life for each Elf on
// the battlefield, a changeling included.
func TestChangelingCount_WellwisherCountsChangeling(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(73)), nil)
	gs.Active, gs.Phase, gs.Step = 2, "main", "precombat_main"
	well := changelingCountPerm(t, gs, 2, "Wellwisher", "Creature — Elf", 1, 1)
	changelingCountPerm(t, gs, 3, "Changeling Outcast", "Creature — Shapeshifter", 1, 1)
	before := gs.Seats[2].Life
	if err := ActivateAbility(gs, 2, well, 0, nil); err != nil {
		t.Fatalf("activate Wellwisher: %v", err)
	}
	DrainStack(gs)
	if got := gs.Seats[2].Life - before; got != 2 {
		t.Fatalf("Wellwisher should count itself and the changeling: gained %d, want 2", got)
	}
}
