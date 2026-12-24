package per_card

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1372 — OnActivated handlers numbered a card's activated abilities from
// 0, but the dispatcher passes the AST ability index (statics and
// triggers count), so activating one ability ran another's effect:
// Walking Ballista's "{4}: put a +1/+1 counter" pinged instead, Drafna's
// bounce made a token copy, Kaito's +1 ran the −2. Rows are verbatim prod
// ast_dataset.jsonl entries.
const handlerIdx1372Rows = `
{"name": "Walking Ballista", "oracle_text": "This creature enters with X +1/+1 counters on it.\n{4}: Put a +1/+1 counter on this creature.\nRemove a +1/+1 counter from this creature: It deals 1 damage to any target.", "type_line": "Artifact Creature — Construct", "mana_cost": "{X}{X}", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Walking Ballista", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "etb_with_counters", "args": ["x", "+1/+1"], "layer": null}, "raw": "this creature enters with x +1/+1 counters on it"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{4}", "generic": 4, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{4}: put a +1/+1 counter on this creature"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["remove a +1/+1 counter from this creature"]}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "remove a +1/+1 counter from this creature: it deals 1 damage to any target"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mikaeus, the Lunarch", "oracle_text": "Mikaeus enters with X +1/+1 counters on it.\n{T}: Put a +1/+1 counter on Mikaeus.\n{T}, Remove a +1/+1 counter from Mikaeus: Put a +1/+1 counter on each other creature you control.", "type_line": "Legendary Creature — Human Cleric", "mana_cost": "{X}{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Mikaeus, the Lunarch", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "etb_with_counters", "args": ["x", "+1/+1"], "layer": null}, "raw": "~ enters with x +1/+1 counters on it"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{t}: put a +1/+1 counter on ~"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["remove a +1/+1 counter from ~"]}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "other", "quantifier": "each", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{t}, remove a +1/+1 counter from ~: put a +1/+1 counter on each other creature you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Kaito Shizuki", "oracle_text": "At the beginning of your end step, if Kaito entered this turn, he phases out.\n+1: Draw a card. Then discard a card unless you attacked this turn.\n−2: Create a 1/1 blue Ninja creature token with \"This token can't be blocked.\"\n−7: You get an emblem with \"Whenever a creature you control deals combat damage to a player, search your library for a blue or black creature card, put it onto the battlefield, then shuffle.\"", "type_line": "Legendary Planeswalker — Kaito", "mana_cost": "{1}{U}{B}", "cmc": 3.0, "colors": ["B", "U"], "ast": {"__ast_type__": "CardAST", "name": "Kaito Shizuki", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if kaito entered this turn, he phases out"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your end step, if kaito entered this turn, he phases out"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["+1"]}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Modification", "kind": "discard_unless_attacked", "args": [], "layer": null}]}, "timing_restriction": null, "raw": "+1: draw a card. then discard a card unless you attacked this turn"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−2"]}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["ninja"], "color": ["U"], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "−2: create a 1/1 blue ninja creature token with \"this token can't be blocked.\""}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−7"]}, "effect": {"__ast_type__": "Modification", "kind": "emblem_typed", "args": ["whenever a creature you control deals combat damage to a player, search your library for a blue or black creature card, put it onto the battlefield, then shuffle."], "layer": null}, "timing_restriction": null, "raw": "−7: you get an emblem with \"whenever a creature you control deals combat damage to a player, search your library for a blue or black creature card, put it onto the battlefield, then shuffle.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Iron Spider, Stark Upgrade", "oracle_text": "Vigilance\n{T}: Put a +1/+1 counter on each artifact creature and/or Vehicle you control.\n{2}, Remove two +1/+1 counters from among artifacts you control: Draw a card.", "type_line": "Legendary Artifact Creature — Spider Hero", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Iron Spider, Stark Upgrade", "abilities": [{"__ast_type__": "Keyword", "name": "vigilance", "args": [], "raw": "vigilance"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "each", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{t}: put a +1/+1 counter on each artifact creature and/or vehicle you control"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["remove two +1/+1 counters from among artifacts you control"]}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{2}, remove two +1/+1 counters from among artifacts you control: draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ghave, Guru of Spores", "oracle_text": "Ghave enters with five +1/+1 counters on it.\n{1}, Remove a +1/+1 counter from a creature you control: Create a 1/1 green Saproling creature token.\n{1}, Sacrifice a creature: Put a +1/+1 counter on target creature.", "type_line": "Legendary Creature — Fungus Shaman", "mana_cost": "{2}{W}{B}{G}", "cmc": 5.0, "colors": ["B", "G", "W"], "ast": {"__ast_type__": "CardAST", "name": "Ghave, Guru of Spores", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "etb_with_counters", "args": [5, "+1/+1"], "layer": null}, "raw": "~ enters with five +1/+1 counters on it"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["remove a +1/+1 counter from a creature you control"]}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["green", "saproling"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "{1}, remove a +1/+1 counter from a creature you control: create a 1/1 green saproling creature token"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{1}, sacrifice a creature: put a +1/+1 counter on target creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Drafna, Founder of Lat-Nam", "oracle_text": "{1}{U}: Return target artifact you control to its owner's hand.\n{3}, {T}: Copy target artifact spell you control. (The copy becomes a token.)", "type_line": "Legendary Creature — Human Artificer Advisor", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Drafna, Founder of Lat-Nam", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "owners_hand"}, "timing_restriction": null, "raw": "{1}{u}: return target artifact you control to its owner's hand"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{3}", "generic": 3, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["copy target artifact spell you control"], "layer": null}, "timing_restriction": null, "raw": "{3}, {t}: copy target artifact spell you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func handlerIdx1372(t *testing.T, name string, types []string, pt [2]int) (*gameengine.GameState, *gameengine.Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(handlerIdx1372Rows)))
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
		for i := 0; i < 10; i++ {
			gs.Seats[s].Library = append(gs.Seats[s].Library, &gameengine.Card{Name: "Forest", Owner: s, Types: []string{"basic", "land", "forest"}})
		}
		gs.Seats[s].Battlefield = append(gs.Seats[s].Battlefield, &gameengine.Permanent{
			Card:       &gameengine.Card{Name: "Grizzly Bears", Owner: s, Types: []string{"creature", "bear"}, BasePower: 2, BaseToughness: 2},
			Controller: s, Owner: s, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}})
	}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, &gameengine.Permanent{
		Card:       &gameengine.Card{Name: "Sol Ring", Owner: 0, Types: []string{"artifact"}},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}})
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, &gameengine.Card{Name: "Forest", Owner: 0, Types: []string{"land"}})
	src := &gameengine.Permanent{Card: &gameengine.Card{Name: name, AST: ast, Owner: 0, Types: types, BasePower: pt[0], BaseToughness: pt[1]},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, src)
	for _, c := range []string{"W", "U", "B", "R", "G", "C"} {
		gameengine.AddMana(gs, gs.Seats[0], c, 3, "test")
	}
	return gs, src
}

func handlerIdx1372Activate(t *testing.T, gs *gameengine.GameState, src *gameengine.Permanent, idx int) {
	t.Helper()
	if err := gameengine.ActivateAbility(gs, 0, src, idx, nil); err != nil {
		t.Fatalf("activate %s #%d: %v", src.Card.DisplayName(), idx, err)
	}
	gameengine.DrainStack(gs)
}

func TestHandlerIdx1372_WalkingBallistaPumpAddsOneCounter(t *testing.T) {
	gs, b := handlerIdx1372(t, "Walking Ballista", []string{"artifact", "creature", "construct"}, [2]int{0, 0})
	b.Counters["+1/+1"] = 2
	handlerIdx1372Activate(t, gs, b, 1)
	if got := b.Counters["+1/+1"]; got != 3 {
		t.Fatalf("Walking Ballista has %d counters after {4}: put a +1/+1 counter (from 2), want 3", got)
	}
	if gs.Seats[1].Life != 20 {
		t.Fatalf("the {4} pump dealt damage (opponent at %d)", gs.Seats[1].Life)
	}
}

func TestHandlerIdx1372_DrafnaBounceReturnsArtifact(t *testing.T) {
	gs, d := handlerIdx1372(t, "Drafna, Founder of Lat-Nam", []string{"legendary", "creature", "human", "artificer"}, [2]int{1, 3})
	handlerIdx1372Activate(t, gs, d, 0)
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() {
			t.Fatalf("Drafna's bounce made a token (%s)", p.Card.DisplayName())
		}
		if p.Card.DisplayName() == "Sol Ring" {
			t.Fatalf("Sol Ring still on the battlefield after Drafna's bounce")
		}
	}
}

func TestHandlerIdx1372_KaitoPlusOneLoyaltyAndLoot(t *testing.T) {
	gs, k := handlerIdx1372(t, "Kaito Shizuki", []string{"legendary", "planeswalker", "kaito"}, [2]int{})
	k.Counters["loyalty"] = 3
	handlerIdx1372Activate(t, gs, k, 1)
	if got := k.Counters["loyalty"]; got != 4 {
		t.Fatalf("Kaito has %d loyalty after +1 from 3, want 4", got)
	}
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() {
			t.Fatalf("Kaito's +1 made a token (%s) — that's the −2", p.Card.DisplayName())
		}
	}
}

func TestHandlerIdx1372_GhaveSacrificesOneCreature(t *testing.T) {
	gs, g := handlerIdx1372(t, "Ghave, Guru of Spores", []string{"legendary", "creature", "fungus", "shaman"}, [2]int{0, 0})
	g.Counters["+1/+1"] = 5
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, &gameengine.Permanent{
		Card:       &gameengine.Card{Name: "Grizzly Bears", Owner: 0, Types: []string{"creature", "bear"}, BasePower: 2, BaseToughness: 2},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}})
	handlerIdx1372Activate(t, gs, g, 2)
	if got := len(gs.Seats[0].Graveyard); got != 1 {
		t.Fatalf("%d creatures sacrificed to Ghave's {1}, sacrifice a creature, want 1", got)
	}
}
