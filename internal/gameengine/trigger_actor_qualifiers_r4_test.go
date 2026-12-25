package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r4 (g301, g302, g306): a structured trigger actor's qualifiers were
// ignored. Faramir, Steward of Gondor became the monarch for any creature
// entering (its own MV-3 ETB, a non-legendary Thalia's Lieutenant, other
// players' creatures); Twilight Drover took a +1/+1 counter for every
// nontoken creature leaving. Rows are verbatim prod ast_dataset.jsonl
// entries.
const actorQualRows = `
{"name": "Faramir, Steward of Gondor", "oracle_text": "Whenever a legendary creature you control with mana value 4 or greater enters, you become the monarch.\nAt the beginning of your end step, if you're the monarch, create two 1/1 white Human Soldier creature tokens.", "type_line": "Legendary Creature — Human Noble", "mana_cost": "{1}{W}{U}", "cmc": 3.0, "colors": ["U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Faramir, Steward of Gondor", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": 1, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["legendary"]}, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "become_monarch_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a legendary creature you control with mana value 4 or greater enters, you become the monarch"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["you're the monarch"]}, "body": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 2, "pt": [1, 1], "types": ["white", "human", "soldier"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your end step, if you're the monarch, create two 1/1 white human soldier creature tokens"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Twilight Drover", "oracle_text": "Whenever a creature token leaves the battlefield, put a +1/+1 counter on this creature.\n{2}{W}, Remove a +1/+1 counter from this creature: Create two 1/1 white Spirit creature tokens with flying.", "type_line": "Creature — Spirit", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Twilight Drover", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "ltb", "actor": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature token leaves the battlefield, put a +1/+1 counter on this creature"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["remove a +1/+1 counter from this creature"]}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 2, "pt": [1, 1], "types": ["spirit"], "color": ["W"], "keywords": ["flying"], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "{2}{w}, remove a +1/+1 counter from this creature: create two 1/1 white spirit creature tokens with flying"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func actorQualAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(actorQualRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no AST row for %q", name)
	}
	return ast
}

func actorQualGame() *GameState {
	gs := NewGameState(2, rand.New(rand.NewSource(11)), nil)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	return gs
}

func actorQualEnter(gs *GameState, seat int, name, typeLine string, cmc int) *Permanent {
	p := addCreature(gs, seat, name, 2, 2)
	p.Card.TypeLine = typeLine
	p.Card.CMC = cmc
	if strings.Contains(typeLine, "Legendary") {
		p.Card.Types = append(p.Card.Types, "legendary")
	}
	FireObserverETBTriggers(gs, p)
	DrainStack(gs)
	return p
}

func TestActorQualifiers_FaramirNeedsLegendaryMV4YouControl(t *testing.T) {
	gs := actorQualGame()
	faramir := addCreature(gs, 0, "Faramir, Steward of Gondor", 2, 3)
	faramir.Card.AST = actorQualAST(t, "Faramir, Steward of Gondor")
	faramir.Card.TypeLine = "Legendary Creature — Human Noble"
	faramir.Card.Types = append(faramir.Card.Types, "legendary")
	faramir.Card.CMC = 3

	actorQualEnter(gs, 0, "Thalia's Lieutenant", "Creature — Human Soldier", 2)
	if IsMonarch(gs, 0) {
		t.Fatal("a non-legendary MV-2 creature entering made Faramir's controller the monarch")
	}
	actorQualEnter(gs, 0, "Mikaeus, the Lunarch", "Legendary Creature — Human Cleric", 2)
	if IsMonarch(gs, 0) {
		t.Fatal("a legendary MV-2 creature entering made Faramir's controller the monarch")
	}
	actorQualEnter(gs, 1, "Sun Titan Legend", "Legendary Creature — Giant", 6)
	if IsMonarch(gs, 0) || IsMonarch(gs, 1) {
		t.Fatal("an opponent's legendary creature entering triggered Faramir")
	}
	actorQualEnter(gs, 0, "Rafiq of the Many", "Legendary Creature — Human Knight", 4)
	if !IsMonarch(gs, 0) {
		t.Fatal("a legendary MV-4 creature entering under Faramir's controller did not make them the monarch")
	}
}

func TestActorQualifiers_TwilightDroverCountsOnlyTokens(t *testing.T) {
	gs := actorQualGame()
	drover := addCreature(gs, 0, "Twilight Drover", 1, 1)
	drover.Card.AST = actorQualAST(t, "Twilight Drover")

	bear := addCreature(gs, 1, "Grizzly Bears", 2, 2)
	DestroyPermanent(gs, bear, nil)
	DrainStack(gs)
	if got := drover.Counters["+1/+1"]; got != 0 {
		t.Fatalf("Twilight Drover has %d +1/+1 counters after a nontoken creature died, want 0", got)
	}

	tok := addCreature(gs, 1, "Spirit", 1, 1)
	tok.Card.Types = append(tok.Card.Types, "token")
	DestroyPermanent(gs, tok, nil)
	DrainStack(gs)
	if got := drover.Counters["+1/+1"]; got != 1 {
		t.Fatalf("Twilight Drover has %d +1/+1 counters after a creature token died, want 1", got)
	}
}
