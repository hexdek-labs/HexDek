package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "Goad target creature" exported as GrantAbility{ability_name: "goad"}
// (19 cards: Maeve, Laser Screwdriver, Jeering Homunculus, Vengeful
// Ancestor, Karazikar, Bhaal …). resolveGrantAbility appended "goad" to
// the target's granted abilities, which goads nothing: goad is a keyword
// action (CR 701.15). 4 seats; verbatim prod ast_dataset.jsonl rows.

func goadGrantAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(goadGrantRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get(name)
	if ast == nil {
		t.Fatalf("no AST for %s", name)
	}
	return ast
}

func goadGrantGame() (*GameState, []*Permanent) {
	gs := NewGameState(4, rand.New(rand.NewSource(73)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	var opp []*Permanent
	for i := range gs.Seats {
		gs.Seats[i].Library = []*Card{{Name: "Library Card", Owner: i}}
		if i > 0 {
			p := addBattlefield(gs, i, "Opponent Creature", 3, 3, "creature")
			p.Owner, p.Card.Owner = i, i
			opp = append(opp, p)
		}
	}
	addBattlefield(gs, 0, "My Creature", 4, 4, "creature")
	return gs, opp
}

func goadedCount(gs *GameState, perms []*Permanent) int {
	n := 0
	for _, p := range perms {
		if IsGoaded(p, gs.Turn) {
			n++
		}
	}
	return n
}

func TestGoadGrant_ActivatedGoads(t *testing.T) {
	for _, tc := range []struct {
		name  string
		types []string
	}{
		{"Maeve, Insidious Singer", []string{"legendary", "creature"}},
		{"Laser Screwdriver", []string{"artifact"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ast := goadGrantAST(t, tc.name)
			gs, opp := goadGrantGame()
			src := addBattlefieldWithAST(gs, 0, tc.name, 2, 2, ast, tc.types...)
			src.SummoningSick = false
			gs.Seats[0].ManaPool = 5
			idx := -1
			for i, ab := range ast.Abilities {
				if a, ok := ab.(*gameast.Activated); ok {
					if g, ok := a.Effect.(*gameast.GrantAbility); ok && g.AbilityName == "goad" {
						idx = i
					}
				}
			}
			if idx < 0 {
				t.Fatalf("no goad ability")
			}
			if err := ActivateAbility(gs, 0, src, idx, nil); err != nil {
				t.Fatalf("activate: %v", err)
			}
			DrainStack(gs)
			if n := goadedCount(gs, opp); n != 1 {
				t.Fatalf("%d opponents' creatures goaded, want 1", n)
			}
			for _, p := range opp {
				if IsGoaded(p, gs.Turn) && !IsGoadedBy(p, 0, gs.Turn) {
					t.Errorf("goaded, but not by seat 0")
				}
			}
			for _, p := range gs.Seats[0].Battlefield {
				if IsGoaded(p, gs.Turn) {
					t.Errorf("%s goaded its controller's own %s", tc.name, p.Card.Name)
				}
			}
		})
	}
}

func TestGoadGrant_ETBTriggerGoads(t *testing.T) {
	ast := goadGrantAST(t, "Jeering Homunculus")
	gs, opp := goadGrantGame()
	card := &Card{Name: "Jeering Homunculus", AST: ast, Owner: 0, Types: []string{"creature"}, BasePower: 2, BaseToughness: 1, CMC: 2}
	gs.Seats[0].Hand = []*Card{card}
	AddMana(gs, gs.Seats[0], "any", 4, "test")
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatalf("cast: %v", err)
	}
	DrainStack(gs)
	if n := goadedCount(gs, opp); n != 1 {
		t.Fatalf("%d opponents' creatures goaded, want 1", n)
	}
}

const goadGrantRows = `
{"name": "Maeve, Insidious Singer", "oracle_text": "{2}{U}: Goad target creature. Whenever that creature attacks one of your opponents this turn, you draw a card. (A goaded creature attacks each combat if able and attacks a player other than you if able, until your next turn.)", "type_line": "Legendary Creature — Siren", "mana_cost": "{2}{U}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Maeve, Insidious Singer", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "goad", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_next_turn"}, "timing_restriction": null, "raw": "{2}{u}: goad target creature"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["one of your opponents this turn, you draw a card"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever that creature attacks one of your opponents this turn, you draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Laser Screwdriver", "oracle_text": "{T}: Add one mana of any color.\n{1}, {T}: Tap target artifact.\n{2}, {T}: Surveil 1. (Look at the top card of your library. You may put that card into your graveyard.)\n{3}, {T}: Goad target creature. (Until your next turn, it attacks each combat if able and attacks a player other than you if able.)", "type_line": "Artifact", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Laser Screwdriver", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 1}, "timing_restriction": null, "raw": "{t}: add one mana of any color"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "TapEffect", "kind": "tap", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{1}, {t}: tap target artifact"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Surveil", "kind": "surveil", "count": 1}, "timing_restriction": null, "raw": "{2}, {t}: surveil 1"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{3}", "generic": 3, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "goad", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_next_turn"}, "timing_restriction": null, "raw": "{3}, {t}: goad target creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Jeering Homunculus", "oracle_text": "When this creature enters, you may goad target creature. (Until your next turn, that creature attacks each combat if able and attacks a player other than you if able.)", "type_line": "Creature — Homunculus", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Jeering Homunculus", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "goad", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_next_turn"}}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, you may goad target creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
