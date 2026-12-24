package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// The generic each_player_effect arm looped over every seat for 1 whatever
// the text said: Ravenous Amulet's "each opponent loses life equal to the
// number of soul counters on this artifact" cost all four players 1 with
// 0 or 3 counters (tape r3 g202 #604-#607), the controller included.
// Rows are verbatim prod ast_dataset.jsonl entries.
const eachPlayerEffectRows = `
{"name": "Tinybones, Trinket Thief", "oracle_text": "At the beginning of each end step, if an opponent discarded a card this turn, you draw a card and you lose 1 life.\n{4}{B}{B}: Each opponent with no cards in hand loses 10 life.", "type_line": "Legendary Creature — Skeleton Rogue", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Tinybones, Trinket Thief", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["an opponent discarded a card this turn"]}, "body": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}, {"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each end step, if an opponent discarded a card this turn, you draw a card and you lose 1 life"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{4}", "generic": 4, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "each_player_effect", "args": ["each opponent with no cards in hand loses 10 life"], "layer": null}, "timing_restriction": null, "raw": "{4}{b}{b}: each opponent with no cards in hand loses 10 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ravenous Amulet", "oracle_text": "{1}, {T}, Sacrifice a creature: Draw a card and put a soul counter on this artifact. Activate only as a sorcery.\n{4}, {T}, Sacrifice this artifact: Each opponent loses life equal to the number of soul counters on this artifact.", "type_line": "Artifact", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Ravenous Amulet", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "soul", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "timing_restriction": "sorcery", "raw": "{1}, {t}, sacrifice a creature: draw a card and put a soul counter on this artifact"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{4}", "generic": 4, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "each_player_effect", "args": ["each opponent loses life equal to the number of soul counters on this artifact"], "layer": null}, "timing_restriction": null, "raw": "{4}, {t}, sacrifice this artifact: each opponent loses life equal to the number of soul counters on this artifact"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Urborg Syphon-Mage", "oracle_text": "{2}{B}, {T}, Discard a card: Each other player loses 2 life. You gain life equal to the life lost this way.", "type_line": "Creature — Human Spellshaper", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Urborg Syphon-Mage", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": 1, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "each_player_effect", "args": ["each other player loses 2 life"], "layer": null}, "timing_restriction": null, "raw": "{2}{b}, {t}, discard a card: each other player loses 2 life"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "GainLife", "kind": "gain_life", "amount": "var", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "you gain life equal to the life lost this way"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func eachPlayerEffectGame(t *testing.T, name string, types []string) (*GameState, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(eachPlayerEffectRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no AST row for %q", name)
	}
	gs := NewGameState(3, rand.New(rand.NewSource(3)), nil)
	gs.Cards = corpus
	gs.Active, gs.Turn = 0, 3
	gs.Phase, gs.Step = "main", "precombat_main"
	for s := 0; s < 3; s++ {
		for i := 0; i < 5; i++ {
			gs.Seats[s].Library = append(gs.Seats[s].Library, &Card{Name: "Forest", Owner: s, Types: []string{"basic", "land", "forest"}})
		}
		gs.Seats[s].Battlefield = append(gs.Seats[s].Battlefield, &Permanent{
			Card:       &Card{Name: "Grizzly Bears", Owner: s, Types: []string{"creature", "bear"}, BasePower: 2, BaseToughness: 2},
			Controller: s, Owner: s, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}})
	}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, &Card{Name: "Forest", Owner: 0, Types: []string{"basic", "land", "forest"}})
	src := &Permanent{Card: &Card{Name: name, AST: ast, Owner: 0, Types: types, BasePower: 1, BaseToughness: 1},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, src)
	for _, c := range []string{"W", "U", "B", "R", "G"} {
		AddMana(gs, gs.Seats[0], c, 3, "test")
	}
	return gs, src
}

func eachPlayerLives(gs *GameState) [3]int {
	return [3]int{gs.Seats[0].Life, gs.Seats[1].Life, gs.Seats[2].Life}
}

func TestEachPlayerEffect_RavenousAmuletOpponentsLoseSoulCounters(t *testing.T) {
	gs, amulet := eachPlayerEffectGame(t, "Ravenous Amulet", []string{"artifact"})
	amulet.Counters["soul"] = 3
	if err := ActivateAbility(gs, 0, amulet, 1, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if got, want := eachPlayerLives(gs), [3]int{20, 17, 17}; got != want {
		t.Fatalf("lives after Ravenous Amulet with 3 soul counters = %v, want %v (each opponent loses 3, you lose nothing)", got, want)
	}
}

func TestEachPlayerEffect_RavenousAmuletNoCountersNoLoss(t *testing.T) {
	gs, amulet := eachPlayerEffectGame(t, "Ravenous Amulet", []string{"artifact"})
	if err := ActivateAbility(gs, 0, amulet, 1, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if got, want := eachPlayerLives(gs), [3]int{20, 20, 20}; got != want {
		t.Fatalf("lives after Ravenous Amulet with no soul counters = %v, want %v", got, want)
	}
}

func TestEachPlayerEffect_EachOtherPlayerLosesTwo(t *testing.T) {
	gs, mage := eachPlayerEffectGame(t, "Urborg Syphon-Mage", []string{"creature", "human", "spellshaper"})
	if err := ActivateAbility(gs, 0, mage, 0, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	lives := eachPlayerLives(gs)
	if lives[1] != 18 || lives[2] != 18 {
		t.Fatalf("opponents' lives %v, want 18 each (each other player loses 2)", lives)
	}
	if lives[0] < 20 {
		t.Fatalf("Urborg Syphon-Mage's controller lost life (%d)", lives[0])
	}
}

func TestEachPlayerEffect_QualifiedSubjectIsNotEveryone(t *testing.T) {
	gs, tb := eachPlayerEffectGame(t, "Tinybones, Trinket Thief", []string{"legendary", "creature", "skeleton", "rogue"})
	// Every opponent has cards in hand; "each opponent with no cards in
	// hand loses 10 life" does nothing, and never hits its controller.
	for s := 1; s < 3; s++ {
		gs.Seats[s].Hand = append(gs.Seats[s].Hand, &Card{Name: "Forest", Owner: s, Types: []string{"land"}})
	}
	if err := ActivateAbility(gs, 0, tb, 1, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if got, want := eachPlayerLives(gs), [3]int{20, 20, 20}; got != want {
		t.Fatalf("lives after Tinybones' ability = %v, want %v", got, want)
	}
}
