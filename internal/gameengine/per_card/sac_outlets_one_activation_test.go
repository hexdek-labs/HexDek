package per_card

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Sacrifice outlets: one activation sacrifices one creature (the cost the
// engine pays) and does the printed effect once. Their per-card handlers
// re-did both on top of the engine (Ashnod's Altar sacrificed two creatures
// and made four mana; Viscera Seer sacrificed two and scried twice). The
// parsed ability is the whole card, so the handlers are gone. Real rows,
// production ActivateAbility with the registered handlers, four seats.
const sacOutletRows = `{"name": "Grizzly Bears", "oracle_text": "", "type_line": "Creature — Bear", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Grizzly Bears", "abilities": [], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Hill Giant", "oracle_text": "", "type_line": "Creature — Giant", "mana_cost": "{3}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Hill Giant", "abilities": [], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Woe Strider", "oracle_text": "When this creature enters, create a 0/1 white Goat creature token.\nSacrifice another creature: Scry 1.\nEscape—{3}{B}{B}, Exile four other cards from your graveyard. (You may cast this card from your graveyard for its escape cost.)\nThis creature escapes with two +1/+1 counters on it.", "type_line": "Creature — Horror", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Woe Strider", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [0, 1], "types": ["white", "goat"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, create a 0/1 white goat creature token"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "another", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Scry", "kind": "scry", "count": 1}, "timing_restriction": null, "raw": "sacrifice another creature: scry 1"}, {"__ast_type__": "Keyword", "name": "escape", "args": ["{3}{b}{b}"], "raw": "escape-{3}{b}{b}, exile four other cards from your graveyard"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "etb_with_counters", "args": ["escape"], "layer": null}, "raw": "this creature escapes with two +1/+1 counters on it"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ashnod's Altar", "oracle_text": "Sacrifice a creature: Add {C}{C}.", "type_line": "Artifact", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Ashnod's Altar", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "sacrifice a creature: add {c}{c}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Phyrexian Altar", "oracle_text": "Sacrifice a creature: Add one mana of any color.", "type_line": "Artifact", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Phyrexian Altar", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 1}, "timing_restriction": null, "raw": "sacrifice a creature: add one mana of any color"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Carrion Feeder", "oracle_text": "This creature can't block.\nSacrifice a creature: Put a +1/+1 counter on this creature.", "type_line": "Creature — Zombie", "mana_cost": "{B}", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Carrion Feeder", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["cant_block"], "layer": null}, "raw": "this creature can't block"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "sacrifice a creature: put a +1/+1 counter on this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Altar of Dementia", "oracle_text": "Sacrifice a creature: Target player mills cards equal to the sacrificed creature's power.", "type_line": "Artifact", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Altar of Dementia", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["target player mills cards equal to the sacrificed creature's power"], "layer": null}, "timing_restriction": null, "raw": "sacrifice a creature: target player mills cards equal to the sacrificed creature's power"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Goblin Bombardment", "oracle_text": "Sacrifice a creature: This enchantment deals 1 damage to any target.", "type_line": "Enchantment", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Goblin Bombardment", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "sacrifice a creature: this enchantment deals 1 damage to any target"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Viscera Seer", "oracle_text": "Sacrifice a creature: Scry 1. (Look at the top card of your library. You may put that card on the bottom.)", "type_line": "Creature — Vampire Wizard", "mana_cost": "{B}", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Viscera Seer", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Scry", "kind": "scry", "count": 1}, "timing_restriction": null, "raw": "sacrifice a creature: scry 1"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Yahenni, Undying Partisan", "oracle_text": "Haste\nWhenever a creature an opponent controls dies, put a +1/+1 counter on Yahenni.\nSacrifice another creature: Yahenni gains indestructible until end of turn.", "type_line": "Legendary Creature — Aetherborn Vampire", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Yahenni, Undying Partisan", "abilities": [{"__ast_type__": "Keyword", "name": "haste", "args": [], "raw": "haste"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_creature_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature an opponent controls dies, put a +1/+1 counter on ~"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "another", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "indestructible", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": null, "raw": "sacrifice another creature: ~ gains indestructible until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

type sacOutletCase struct {
	name  string
	types []string
	pt    [2]int
	check func(t *testing.T, gs *gameengine.GameState, src *gameengine.Permanent, poolBefore int, scries int)
	other bool // "sacrifice another creature"
}

func TestSacOutlets_OneActivationOneSacrificeOneEffect(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(sacOutletRows))
	if err != nil {
		t.Fatal(err)
	}
	cases := []sacOutletCase{
		{name: "Ashnod's Altar", types: []string{"artifact"}, check: func(t *testing.T, gs *gameengine.GameState, _ *gameengine.Permanent, before, _ int) {
			if got := gs.Seats[0].ManaPool - before; got != 2 {
				t.Errorf("Ashnod's Altar added %d mana, want 2", got)
			}
		}},
		{name: "Phyrexian Altar", types: []string{"artifact"}, check: func(t *testing.T, gs *gameengine.GameState, _ *gameengine.Permanent, before, _ int) {
			if got := gs.Seats[0].ManaPool - before; got != 1 {
				t.Errorf("Phyrexian Altar added %d mana, want 1", got)
			}
		}},
		{name: "Viscera Seer", types: []string{"creature", "vampire", "wizard"}, pt: [2]int{1, 1}, check: func(t *testing.T, _ *gameengine.GameState, _ *gameengine.Permanent, _, scries int) {
			if scries != 1 {
				t.Errorf("Viscera Seer scried %d times, want 1", scries)
			}
		}},
		{name: "Woe Strider", types: []string{"creature", "horror"}, pt: [2]int{3, 2}, other: true, check: func(t *testing.T, _ *gameengine.GameState, _ *gameengine.Permanent, _, scries int) {
			if scries != 1 {
				t.Errorf("Woe Strider scried %d times, want 1", scries)
			}
		}},
		{name: "Yahenni, Undying Partisan", types: []string{"legendary", "creature", "aetherborn", "vampire"}, pt: [2]int{2, 2}, other: true, check: func(t *testing.T, gs *gameengine.GameState, src *gameengine.Permanent, _, _ int) {
			if !gs.HasKeywordOf(src, "indestructible") {
				t.Errorf("Yahenni did not gain indestructible")
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ast, ok := corpus.Get(tc.name)
			if !ok {
				t.Fatalf("no row for %s", tc.name)
			}
			gs := gameengine.NewGameState(4, rand.New(rand.NewSource(11)), nil)
			gs.Cards = corpus
			gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 6, "main", "precombat_main"
			for s := 0; s < 4; s++ {
				gs.Seats[s].Life = 40
				for i := 0; i < 5; i++ {
					gs.Seats[s].Library = append(gs.Seats[s].Library, &gameengine.Card{Name: "Filler", Owner: s, Types: []string{"land"}})
				}
			}
			src := &gameengine.Permanent{Card: &gameengine.Card{Name: tc.name, AST: ast, Owner: 0, Types: tc.types, BasePower: tc.pt[0], BaseToughness: tc.pt[1]},
				Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
			gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, src)
			for _, n := range []string{"Bear A", "Bear B", "Bear C"} {
				gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, &gameengine.Permanent{
					Card:       &gameengine.Card{Name: n, Owner: 0, Types: []string{"creature", "bear"}, BasePower: 2, BaseToughness: 2},
					Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}})
			}
			creatures := func() int {
				n := 0
				for _, p := range gs.Seats[0].Battlefield {
					if p.IsCreature() {
						n++
					}
				}
				return n
			}
			before, poolBefore := creatures(), gs.Seats[0].ManaPool
			scries := 0
			gs.EventTap = func(_ *gameengine.GameState, ev *gameengine.Event) {
				if ev.Kind == "scry" {
					scries++
				}
			}
			if err := gameengine.ActivateAbility(gs, 0, src, sacOutletAbility(src), nil); err != nil {
				t.Fatalf("activate %s: %v", tc.name, err)
			}
			gameengine.StateBasedActions(gs)
			gameengine.DrainStack(gs)
			if got := before - creatures(); got != 1 {
				t.Errorf("%s: %d creatures left the battlefield for one activation, want 1", tc.name, got)
			}
			if tc.other && !onBattlefieldOf(gs, 0, src) {
				t.Errorf("%s sacrificed itself to \"sacrifice another creature\"", tc.name)
			}
			tc.check(t, gs, src, poolBefore, scries)
		})
	}
}

// sacOutletAbility is the index of the card's (first) activated ability.
func sacOutletAbility(p *gameengine.Permanent) int {
	for i, ab := range p.Card.AST.Abilities {
		if _, ok := ab.(*gameast.Activated); ok {
			return i
		}
	}
	return 0
}

func onBattlefieldOf(gs *gameengine.GameState, seat int, p *gameengine.Permanent) bool {
	for _, q := range gs.Seats[seat].Battlefield {
		if q == p {
			return true
		}
	}
	return false
}
