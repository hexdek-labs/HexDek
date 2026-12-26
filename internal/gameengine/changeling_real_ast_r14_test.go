package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r14 (g1305, g1306): changelings weren't every creature type on the
// real AST shapes. Nazgûl's "each Wraith you control" is Filter base
// "wraith" (not CreatureTypes), so Changeling Outcast got no counters; and
// "create a 2/2 colorless Shapeshifter creature token with changeling"
// exports keywords: [], so the token wasn't a Human for Riders of the
// Mark's affinity. Rows are verbatim prod ast_dataset.jsonl.

func changelingCorpus(t *testing.T) func(string) *gameast.CardAST {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(changelingRows)))
	if err != nil {
		t.Fatal(err)
	}
	return func(n string) *gameast.CardAST {
		a, ok := corpus.Get(n)
		if !ok {
			t.Fatalf("no row %q", n)
		}
		return a
	}
}

func changelingEnter(gs *GameState, seat int, c *Card) *Permanent {
	c.Owner = seat
	p := &Permanent{Card: c, Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
	FirePermanentETBTriggers(gs, p)
	for i := 0; i < 50 && len(gs.Stack) > 0; i++ {
		ResolveStackTop(gs)
	}
	return p
}

func TestChangeling_OutcastIsAWraithForNazgul(t *testing.T) {
	ast := changelingCorpus(t)
	gs := NewGameState(4, rand.New(rand.NewSource(14)), nil)
	gs.Active, gs.Turn, gs.Phase, gs.Step = 1, 5, "main", "precombat_main"
	outcast := changelingEnter(gs, 1, &Card{Name: "Changeling Outcast", AST: ast("Changeling Outcast"),
		Types: []string{"creature", "shapeshifter"}, TypeLine: "Creature — Shapeshifter", BasePower: 1, BaseToughness: 1})
	before := outcast.Counters["+1/+1"]
	changelingEnter(gs, 1, &Card{Name: "Nazgûl", AST: ast("Nazgûl"),
		Types: []string{"creature", "wraith", "knight"}, TypeLine: "Creature — Wraith Knight", BasePower: 1, BaseToughness: 2})
	if outcast.Counters["+1/+1"] == before {
		t.Fatal("Changeling Outcast got no counter from Nazgûl's 'each Wraith you control'")
	}
}

func TestChangeling_TokenWithChangelingCountsForAffinity(t *testing.T) {
	ast := changelingCorpus(t)
	gs := NewGameState(4, rand.New(rand.NewSource(14)), nil)
	gs.Active, gs.Turn, gs.Phase, gs.Step = 1, 5, "main", "precombat_main"
	changelingEnter(gs, 1, &Card{Name: "Irregular Cohort", AST: ast("Irregular Cohort"),
		Types: []string{"creature", "shapeshifter"}, TypeLine: "Creature — Shapeshifter", BasePower: 2, BaseToughness: 2})
	tokens := 0
	for _, p := range gs.Seats[1].Battlefield {
		if p.Card.Name != "Irregular Cohort" {
			tokens++
		}
	}
	if tokens != 1 {
		t.Fatalf("Irregular Cohort made %d tokens, want 1", tokens)
	}
	riders := &Card{Name: "Riders of the Mark", AST: ast("Riders of the Mark"), Owner: 1, Types: []string{"creature", "human", "knight"},
		TypeLine: "Creature — Human Knight", ManaCostString: "{6}{R}", CMC: 7, Colors: []string{"R"}}
	// Irregular Cohort (changeling) + its changeling token = two Humans.
	if got := CalculateTotalCost(gs, riders, 1); got != 5 {
		t.Fatalf("Riders of the Mark costs %d with two changelings, want 5", got)
	}
}

// Verbatim prod ast_dataset.jsonl rows.
const changelingRows = `
{"name": "Nazgûl", "oracle_text": "Deathtouch\nWhen this creature enters, the Ring tempts you.\nWhenever the Ring tempts you, put a +1/+1 counter on each Wraith you control.\nA deck can have up to nine cards named Nazgûl.", "type_line": "Creature — Wraith Knight", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Nazgûl", "abilities": [{"__ast_type__": "Keyword", "name": "deathtouch", "args": [], "raw": "deathtouch"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "ring_tempts_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, the ring tempts you"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "ring_tempts_you", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "wraith", "quantifier": "each", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever the ring tempts you, put a +1/+1 counter on each wraith you control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "deck_can_have_up_to", "args": ["nine"], "layer": null}, "raw": "a deck can have up to nine cards named ~"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Changeling Outcast", "oracle_text": "Changeling (This card is every creature type.)\nThis creature can't block and can't be blocked.", "type_line": "Creature — Shapeshifter", "mana_cost": "{B}", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Changeling Outcast", "abilities": [{"__ast_type__": "Keyword", "name": "changeling", "args": [], "raw": "changeling"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "combat_isolated", "args": [], "layer": null}, "raw": "this creature can't block and can't be blocked"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Irregular Cohort", "oracle_text": "Changeling (This card is every creature type.)\nWhen this creature enters, create a 2/2 colorless Shapeshifter creature token with changeling.", "type_line": "Creature — Shapeshifter", "mana_cost": "{2}{W}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Irregular Cohort", "abilities": [{"__ast_type__": "Keyword", "name": "changeling", "args": [], "raw": "changeling"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [2, 2], "types": ["shapeshifter"], "color": ["colorless"], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, create a 2/2 colorless shapeshifter creature token with changeling"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Riders of the Mark", "oracle_text": "Affinity for Humans (This spell costs {1} less to cast for each Human you control.)\nTrample, haste\nAt the beginning of your end step, if this creature attacked this turn, return it to its owner's hand. If you do, create a number of 1/1 white Human Soldier creature tokens equal to its toughness.", "type_line": "Creature — Human Knight", "mana_cost": "{6}{R}", "cmc": 7.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Riders of the Mark", "abilities": [{"__ast_type__": "Keyword", "name": "affinity for humans", "args": [], "raw": "affinity for humans"}, {"__ast_type__": "Keyword", "name": "trample", "args": [], "raw": "trample"}, {"__ast_type__": "Keyword", "name": "haste", "args": [], "raw": "haste"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["this creature attacked this turn"]}, "body": {"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "that_thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "owners_hand"}, "else_body": null}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "did_prior_action", "args": []}, "body": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["create a number of 1/1 white human soldier creature tokens equal to its toughness"], "layer": null}, "else_body": null}]}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your end step, if this creature attacked this turn, return it to its owner's hand. if you do, create a number of 1/1 white human soldier creature tokens equal to its toughness"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
