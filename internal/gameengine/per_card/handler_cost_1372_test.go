package per_card

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1372 — OnActivated handlers that paid the ability's cost again: the
// engine pays the printed cost when the ability is activated, then the
// handler paid it a second time (and the effect resolved twice).
// Griselbrand paid 14 life and drew 14; Goblin Bombardment sacrificed two
// creatures; Erebos paid 4 life and drew 2; Tevesh Szat's +2 added 4
// loyalty. Rows are verbatim prod ast_dataset.jsonl entries.
const handlerCost1372Rows = `
{"name": "June, Bounty Hunter", "oracle_text": "June can't be blocked as long as you've drawn two or more cards this turn.\n{1}, Sacrifice another creature: Create a Clue token. Activate only during your turn. (It's an artifact with \"{2}, Sacrifice this token: Draw a card.\")", "type_line": "Legendary Creature — Human Mercenary", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "June, Bounty Hunter", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["~ can't be blocked"], "layer": null}, "raw": "~ can't be blocked as long as you've drawn two or more cards this turn"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "another", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": ["clue", "artifact", "token"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": "activate only during your turn", "raw": "{1}, sacrifice another creature: create a clue token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Erebos, God of the Dead", "oracle_text": "Indestructible\nAs long as your devotion to black is less than five, Erebos isn't a creature. (Each {B} in the mana costs of permanents you control counts toward your devotion to black.)\nYour opponents can't gain life.\n{1}{B}, Pay 2 life: Draw a card.", "type_line": "Legendary Enchantment Creature — God", "mana_cost": "{3}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Erebos, God of the Dead", "abilities": [{"__ast_type__": "Keyword", "name": "indestructible", "args": [], "raw": "indestructible"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "devotion_gated_not_creature", "args": [["black"], "five"], "layer": null}, "raw": "as long as your devotion to black is less than five, ~ isn't a creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "replacement_static", "args": [{"__ast_type__": "Replacement", "kind": "replacement", "trigger_event": "opponents_gain_life", "replacement": {"__ast_type__": "Modification", "kind": "no_life_gained", "args": [], "layer": null}}, "your opponents can't gain life"], "layer": null}, "raw": "your opponents can't gain life"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": 2, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{1}{b}, pay 2 life: draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Tevesh Szat, Doom of Fools", "oracle_text": "+2: Create two 0/1 black Thrull creature tokens.\n+1: You may sacrifice another creature or planeswalker. If you do, draw two cards, then draw another card if the sacrificed permanent was a commander.\n−10: Gain control of all commanders. Put all commanders from the command zone onto the battlefield under your control.\nTevesh Szat, Doom of Fools can be your commander.\nPartner", "type_line": "Legendary Planeswalker — Szat", "mana_cost": "{4}{B}", "cmc": 5.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Tevesh Szat, Doom of Fools", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["+2"]}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 2, "pt": [0, 1], "types": ["black", "thrull"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "+2: create two 0/1 black thrull creature tokens"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["+1"]}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "creature or planeswalker. if you do, draw two cards, then draw another card if the sacrificed permanent was a commander", "quantifier": "one", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "controller"}}, "timing_restriction": null, "raw": "+1: you may sacrifice another creature or planeswalker. if you do, draw two cards, then draw another card if the sacrificed permanent was a commander"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−10"]}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["gain control of <demonstrative> <type>"], "layer": null}, "timing_restriction": null, "raw": "−10: gain control of all commanders"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["put all commanders from the command zone onto the battlefield under your control"], "layer": null}], "layer": null}, "raw": "put all commanders from the command zone onto the battlefield under your control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "static_rule_mod", "args": ["can_be_commander"], "layer": null}, "raw": "~ can be your commander"}, {"__ast_type__": "Keyword", "name": "partner", "args": [], "raw": "partner"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Goblin Bombardment", "oracle_text": "Sacrifice a creature: This enchantment deals 1 damage to any target.", "type_line": "Enchantment", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Goblin Bombardment", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "sacrifice a creature: this enchantment deals 1 damage to any target"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Griselbrand", "oracle_text": "Flying, lifelink\nPay 7 life: Draw seven cards.", "type_line": "Legendary Creature — Demon", "mana_cost": "{4}{B}{B}{B}{B}", "cmc": 8.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Griselbrand", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Keyword", "name": "lifelink", "args": [], "raw": "lifelink"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": 7, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 7, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "pay 7 life: draw seven cards"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func handlerCost1372(t *testing.T, name string, types []string, pt [2]int) (*gameengine.GameState, *gameengine.Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(handlerCost1372Rows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no AST row for %q", name)
	}
	gs := gameengine.NewGameState(2, rand.New(rand.NewSource(7)), nil)
	gs.Cards = corpus
	gs.Active, gs.Turn = 0, 3
	gs.Phase, gs.Step = "main", "precombat_main"
	for s := 0; s < 2; s++ {
		for i := 0; i < 20; i++ {
			gs.Seats[s].Library = append(gs.Seats[s].Library, &gameengine.Card{Name: "Forest", Owner: s, Types: []string{"basic", "land", "forest"}})
		}
		for i := 0; i < 2; i++ {
			gs.Seats[s].Battlefield = append(gs.Seats[s].Battlefield, &gameengine.Permanent{
				Card:       &gameengine.Card{Name: "Grizzly Bears", Owner: s, Types: []string{"creature", "bear"}, BasePower: 2, BaseToughness: 2},
				Controller: s, Owner: s, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}})
		}
	}
	src := &gameengine.Permanent{Card: &gameengine.Card{Name: name, AST: ast, Owner: 0, Types: types, BasePower: pt[0], BaseToughness: pt[1]},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, src)
	for _, c := range []string{"W", "U", "B", "R", "G"} {
		gameengine.AddMana(gs, gs.Seats[0], c, 3, "test")
	}
	return gs, src
}

func handlerCost1372Activate(t *testing.T, gs *gameengine.GameState, src *gameengine.Permanent, idx int) {
	t.Helper()
	if err := gameengine.ActivateAbility(gs, 0, src, idx, nil); err != nil {
		t.Fatalf("activate %s #%d: %v", src.Card.DisplayName(), idx, err)
	}
	gameengine.DrainStack(gs)
}

func TestHandlerCost1372_GriselbrandPaysSevenDrawsSeven(t *testing.T) {
	gs, src := handlerCost1372(t, "Griselbrand", []string{"legendary", "creature", "demon"}, [2]int{7, 7})
	handlerCost1372Activate(t, gs, src, 2)
	if got := 20 - gs.Seats[0].Life; got != 7 {
		t.Errorf("Griselbrand cost %d life, want 7", got)
	}
	if got := len(gs.Seats[0].Hand); got != 7 {
		t.Errorf("Griselbrand drew %d cards, want 7", got)
	}
}

func TestHandlerCost1372_GoblinBombardmentOneCreatureOneDamage(t *testing.T) {
	gs, src := handlerCost1372(t, "Goblin Bombardment", []string{"enchantment"}, [2]int{})
	handlerCost1372Activate(t, gs, src, 0)
	creatures := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsCreature() {
			creatures++
		}
	}
	if creatures != 1 {
		t.Errorf("%d of 2 creatures left after one activation, want 1", creatures)
	}
	if got := 20 - gs.Seats[1].Life; got != 1 {
		t.Errorf("opponent took %d damage, want 1", got)
	}
}

func TestHandlerCost1372_ErebosPaysTwoDrawsOne(t *testing.T) {
	gs, src := handlerCost1372(t, "Erebos, God of the Dead", []string{"legendary", "enchantment", "creature", "god"}, [2]int{5, 7})
	handlerCost1372Activate(t, gs, src, 3)
	if got := 20 - gs.Seats[0].Life; got != 2 {
		t.Errorf("Erebos cost %d life, want 2", got)
	}
	if got := len(gs.Seats[0].Hand); got != 1 {
		t.Errorf("Erebos drew %d cards, want 1", got)
	}
}

func TestHandlerCost1372_TeveshPlusTwoAddsTwoLoyalty(t *testing.T) {
	gs, src := handlerCost1372(t, "Tevesh Szat, Doom of Fools", []string{"legendary", "planeswalker", "szat"}, [2]int{})
	src.Counters["loyalty"] = 4
	handlerCost1372Activate(t, gs, src, 0)
	if got := src.Counters["loyalty"]; got != 6 {
		t.Errorf("Tevesh Szat has %d loyalty after +2 from 4, want 6", got)
	}
	thrulls := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() {
			thrulls++
		}
	}
	if thrulls != 2 {
		t.Errorf("Tevesh Szat made %d Thrulls, want 2", thrulls)
	}
}
