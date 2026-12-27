package per_card

import (
	"math/rand"
	"strings"
	"testing"
	"time"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// "Whenever a nontoken creature you control enters …" handlers checked the
// token rule only inside their body, after the trigger was already on the
// stack: every token put a do-nothing trigger on the stack (tape r17
// Guardian Project shape; lane 30 probe found Lonis, Preston, The Great
// Henge, Anafenza Kin-Tree Spirit, Chainer, Genesis Chamber). The shared
// per-card trigger scope gate (PerCardTriggerOutOfScope) now reads the
// nontoken word for enters triggers. 4 seats; verbatim prod rows.

func nontokenEnterAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(nontokenEnterRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get(name)
	if ast == nil {
		t.Fatalf("no AST for %s", name)
	}
	return ast
}

func nontokenEnterGame(t *testing.T, name string) (*gameengine.GameState, *gameengine.Permanent) {
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(5)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	for i := range gs.Seats {
		for j := 0; j < 10; j++ {
			gs.Seats[i].Library = append(gs.Seats[i].Library, &gameengine.Card{Name: "Lib", Owner: i, Types: []string{"creature"}, BasePower: 1, BaseToughness: 1})
		}
	}
	src := &gameengine.Permanent{
		Card:       &gameengine.Card{Name: name, Owner: 0, AST: nontokenEnterAST(t, name), Types: []string{"legendary", "creature"}, BasePower: 2, BaseToughness: 2},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(),
		Counters: map[string]int{}, Flags: map[string]int{},
	}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, src)
	return gs, src
}

func nontokenEnterPushes(gs *gameengine.GameState, name string, from int) int {
	n := 0
	for _, e := range gs.EventLog[from:] {
		if e.Source == name && e.Kind == "stack_push" {
			n++
		}
	}
	return n
}

var nontokenEnterCards = []string{
	"Lonis, Cryptozoologist",
	"Preston, the Vanisher",
	"The Great Henge",
	"Anafenza, Kin-Tree Spirit",
	"Chainer, Nightmare Adept",
	"Genesis Chamber",
}

func TestNontokenEnter_TokenPutsNoTrigger(t *testing.T) {
	for _, name := range nontokenEnterCards {
		t.Run(name, func(t *testing.T) {
			gs, _ := nontokenEnterGame(t, name)
			before := len(gs.EventLog)
			gameengine.CreateCreatureToken(gs, 0, "Soldier Token", []string{"creature", "soldier"}, 1, 1)
			gameengine.DrainStack(gs)
			if n := nontokenEnterPushes(gs, name, before); n != 0 {
				t.Errorf("%s put %d trigger(s) on the stack for a token entering", name, n)
			}
		})
	}
}

// Positive control: a nontoken creature entering (not cast) still triggers.
func TestNontokenEnter_NontokenStillTriggers(t *testing.T) {
	for _, name := range nontokenEnterCards {
		t.Run(name, func(t *testing.T) {
			gs, _ := nontokenEnterGame(t, name)
			before := len(gs.EventLog)
			bear := &gameengine.Permanent{
				Card:       &gameengine.Card{Name: "Grizzly Bears", Owner: 0, Types: []string{"creature", "bear"}, BasePower: 2, BaseToughness: 2},
				Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(),
				Counters: map[string]int{}, Flags: map[string]int{},
			}
			gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, bear)
			gameengine.FirePermanentETBTriggers(gs, bear)
			gameengine.DrainStack(gs)
			if n := nontokenEnterPushes(gs, name, before); n == 0 {
				t.Errorf("%s did not trigger for a nontoken creature entering", name)
			}
		})
	}
}

// Loop bound: Preston copies a nontoken creature that wasn't cast; the
// copy is a token and must not feed Preston again. Exactly one Illusion,
// in bounded time.
func TestNontokenEnter_PrestonCopyDoesNotLoop(t *testing.T) {
	gs, _ := nontokenEnterGame(t, "Preston, the Vanisher")
	done := make(chan struct{})
	go func() {
		defer close(done)
		bear := &gameengine.Permanent{
			Card:       &gameengine.Card{Name: "Grizzly Bears", Owner: 0, Types: []string{"creature", "bear"}, BasePower: 2, BaseToughness: 2},
			Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(),
			Counters: map[string]int{}, Flags: map[string]int{},
		}
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, bear)
		gameengine.FirePermanentETBTriggers(gs, bear)
		gameengine.DrainStack(gs)
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Preston copy loop did not finish in 10s")
	}
	tokens := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() {
			tokens++
		}
	}
	if tokens != 1 {
		t.Errorf("Preston made %d token copies, want 1", tokens)
	}
	if n := nontokenEnterPushes(gs, "Preston, the Vanisher", 0); n != 1 {
		t.Errorf("Preston put %d triggers on the stack, want 1", n)
	}
}

const nontokenEnterRows = `
{"name": "Lonis, Cryptozoologist", "oracle_text": "Whenever another nontoken creature you control enters, investigate.\n{T}, Sacrifice X Clues: Target opponent reveals the top X cards of their library. You may put a nonland permanent card with mana value X or less from among them onto the battlefield under your control. That player puts the rest on the bottom of their library in a random order.", "type_line": "Legendary Creature — Snake Elf Scout", "mana_cost": "{G}{U}", "cmc": 2.0, "colors": ["G", "U"], "ast": {"__ast_type__": "CardAST", "name": "Lonis, Cryptozoologist", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "nontoken_ally_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": ["clue"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever another nontoken creature you control enters, investigate"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "clues", "quantifier": "one", "count": "x", "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["target opponent reveals the top x cards of their library"], "layer": null}, "timing_restriction": null, "raw": "{t}, sacrifice x clues: target opponent reveals the top x cards of their library"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["you may put a nonland permanent card with mana value x or less from among them onto the battlefield under your control"], "layer": null}], "layer": null}, "raw": "you may put a nonland permanent card with mana value x or less from among them onto the battlefield under your control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["that player puts the rest on the bottom of their library in a random order"], "layer": null}], "layer": null}, "raw": "that player puts the rest on the bottom of their library in a random order"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Preston, the Vanisher", "oracle_text": "Whenever another nontoken creature you control enters, if it wasn't cast, create a token that's a copy of that creature, except it's a 0/1 white Illusion.\n{1}{W}, Sacrifice five Illusions: Exile target nonland permanent.", "type_line": "Legendary Creature — Rabbit Wizard", "mana_cost": "{3}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Preston, the Vanisher", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "nontoken_ally_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["it wasn't cast"]}, "body": {"__ast_type__": "CopyPermanent", "kind": "copy_permanent", "target": {"__ast_type__": "Filter", "base": "that", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "as_token": true}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever another nontoken creature you control enters, if it wasn't cast, create a token that's a copy of that creature, except it's a 0/1 white illusion"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "illusions", "quantifier": "one", "count": 5, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "permanent", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["non-land"]}, "until": null, "face_down": false}, "timing_restriction": null, "raw": "{1}{w}, sacrifice five illusions: exile target nonland permanent"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "The Great Henge", "oracle_text": "This spell costs {X} less to cast, where X is the greatest power among creatures you control.\n{T}: Add {G}{G}. You gain 2 life.\nWhenever a nontoken creature you control enters, put a +1/+1 counter on it and draw a card.", "type_line": "Legendary Artifact", "mana_cost": "{7}{G}{G}", "cmc": 9.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "The Great Henge", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "cost_reduction_var", "args": ["x", "the greatest power among creatures you control"], "layer": null}, "raw": "this spell costs {x} less to cast, where x is the greatest power among creatures you control"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {g}{g}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "GainLife", "kind": "gain_life", "amount": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "you gain 2 life"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "nontoken_ally_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "it", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a nontoken creature you control enters, put a +1/+1 counter on it and draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Anafenza, Kin-Tree Spirit", "oracle_text": "Whenever another nontoken creature you control enters, bolster 1. (Choose a creature with the least toughness among creatures you control and put a +1/+1 counter on it.)", "type_line": "Legendary Creature — Spirit Soldier", "mana_cost": "{W}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Anafenza, Kin-Tree Spirit", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "nontoken_ally_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["least_toughness"]}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever another nontoken creature you control enters, bolster 1"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Chainer, Nightmare Adept", "oracle_text": "Discard a card: You may cast a creature spell from your graveyard this turn. Activate only once each turn.\nWhenever a nontoken creature you control enters, if you didn't cast it from your hand, it gains haste until your next turn.", "type_line": "Legendary Creature — Human Minion", "mana_cost": "{2}{B}{R}", "cmc": 4.0, "colors": ["B", "R"], "ast": {"__ast_type__": "CardAST", "name": "Chainer, Nightmare Adept", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": 1, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["you may cast a creature spell from your graveyard this turn"], "layer": null}, "timing_restriction": "once_per_turn", "raw": "discard a card: you may cast a creature spell from your graveyard this turn"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "nontoken_ally_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if you didn't cast it from your hand, it gains haste until your next turn"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a nontoken creature you control enters, if you didn't cast it from your hand, it gains haste until your next turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Genesis Chamber", "oracle_text": "Whenever a nontoken creature enters, if this artifact is untapped, that creature's controller creates a 1/1 colorless Myr artifact creature token.", "type_line": "Artifact", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Genesis Chamber", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "nontoken_creature_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if this artifact is untapped, that creature's controller creates a 1/1 colorless myr artifact creature token"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a nontoken creature enters, if this artifact is untapped, that creature's controller creates a 1/1 colorless myr artifact creature token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
