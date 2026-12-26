package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Whenever another creature you control enters, put a +1/+1 counter on
// it" put the counter on the observer, not on the creature that entered.
// The entering creature is recorded as the trigger's event object, but
// PickTarget only honoured an event object for "it" when the trigger also
// carried a seat/amount context, so on the battlefield the pronoun fell
// back to the source. Surrak and Goreclaw grew himself, Marauding Raptor
// shot itself.

func observerItGame(t *testing.T, observer string, types []string) (*GameState, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(observerItRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(observer)
	if !ok {
		t.Fatalf("no row for %s", observer)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(11)), nil)
	gs.Cards = corpus
	gs.EventPolicy = EventLogFull
	gs.Active, gs.Turn = 0, 3
	gs.Phase, gs.Step = "main", "precombat_main"
	o := &Permanent{Card: &Card{Name: observer, AST: ast, Owner: 0, Types: types, BasePower: 6, BaseToughness: 6},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, o)
	return gs, o
}

func observerItEnter(gs *GameState, name string, types []string) *Permanent {
	p := &Permanent{Card: &Card{Name: name, Owner: 0, Types: types, BasePower: 3, BaseToughness: 3},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, p)
	FirePermanentETBTriggers(gs, p)
	DrainStack(gs)
	return p
}

func TestObserverETBIt_SurrakCountersTheEnteringCreature(t *testing.T) {
	gs, surrak := observerItGame(t, "Surrak and Goreclaw", []string{"legendary", "creature", "human", "warrior", "bear"})
	bear := observerItEnter(gs, "Grizzly Bears", []string{"creature", "bear"})
	if bear.Counters["+1/+1"] != 1 || surrak.Counters["+1/+1"] != 0 {
		t.Fatalf("entering creature has %d counters, Surrak has %d; want 1 and 0",
			bear.Counters["+1/+1"], surrak.Counters["+1/+1"])
	}
}

func TestObserverETBIt_MaraudingRaptorDamagesTheEnteringCreature(t *testing.T) {
	gs, raptor := observerItGame(t, "Marauding Raptor", []string{"creature", "dinosaur"})
	elf := observerItEnter(gs, "Hill Giant", []string{"creature", "giant"})
	if elf.MarkedDamage != 2 || raptor.MarkedDamage != 0 {
		t.Fatalf("entering creature has %d damage, Raptor has %d; want 2 and 0", elf.MarkedDamage, raptor.MarkedDamage)
	}
}

// Verbatim prod ast_dataset.jsonl rows.
const observerItRows = `
{"name": "Surrak and Goreclaw", "oracle_text": "Trample\nOther creatures you control have trample.\nWhenever another nontoken creature you control enters, put a +1/+1 counter on it. It gains haste until end of turn.", "type_line": "Legendary Creature — Human Bear", "mana_cost": "{4}{G}{G}", "cmc": 6.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Surrak and Goreclaw", "abilities": [{"__ast_type__": "Keyword", "name": "trample", "args": [], "raw": "trample"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "keyword_grant", "args": ["trample", "other"], "layer": null}, "raw": "other creatures you control have trample"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "nontoken_ally_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "it", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever another nontoken creature you control enters, put a +1/+1 counter on it"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "pronoun_grant_multi", "args": ["haste"], "layer": null}, "raw": "it gains haste until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Marauding Raptor", "oracle_text": "Creature spells you cast cost {1} less to cast.\nWhenever another creature you control enters, this creature deals 2 damage to it. If a Dinosaur is dealt damage this way, this creature gets +2/+0 until end of turn.", "type_line": "Creature — Dinosaur", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Marauding Raptor", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "colored_cost_reduce", "args": ["creature", "{1}"], "layer": null}, "raw": "creature spells you cast cost {1} less to cast"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "another_typed_enters", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 2, "target": {"__ast_type__": "Filter", "base": "it", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever another creature you control enters, this creature deals 2 damage to it"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["a dinosaur is dealt damage this way", "this creature gets +2/+0 until end of turn"], "layer": null}, "raw": "if a dinosaur is dealt damage this way, this creature gets +2/+0 until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
