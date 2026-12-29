package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Whenever you cast a spell with mana value equal to the number of doom
// counters on this enchantment" (Imminent Doom) triggers only on that
// mana value: the rider used to make the raw cast reader reject the
// trigger entirely. Real rows, CastSpell, four seats.
func TestCastTrigger_ManaValueEqualToCounters(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(castCounterRows))
	if err != nil {
		t.Fatal(err)
	}
	doomAST, _ := corpus.Get("Imminent Doom")
	growthAST, _ := corpus.Get("Giant Growth")
	for _, tc := range []struct {
		cost  string
		cmc   int
		fires bool
	}{{"{G}", 1, true}, {"{1}{G}", 2, false}} {
		gs := NewGameState(4, rand.New(rand.NewSource(79)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 6, "main", "precombat_main"
		doom := &Permanent{Card: &Card{Name: "Imminent Doom", AST: doomAST, Owner: 0, Types: []string{"enchantment"}},
			Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{"doom": 1}, Flags: map[string]int{}}
		bear := &Permanent{Card: &Card{Name: "Bear", Owner: 0, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2},
			Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, doom, bear)
		c := &Card{Name: "Giant Growth", AST: growthAST, Owner: 0, Types: []string{"instant"}, Colors: []string{"G"}, ManaCostString: tc.cost, CMC: tc.cmc}
		gs.Seats[0].Hand = append(gs.Seats[0].Hand, c)
		AddMana(gs, gs.Seats[0], "G", tc.cmc, "probe")
		if err := CastSpell(gs, 0, c, []Target{{Kind: TargetKindPermanent, Permanent: bear, Seat: 0}}); err != nil {
			t.Fatalf("cast: %v", err)
		}
		fired := false
		for _, ev := range gs.EventLog {
			if ev.Kind == "trigger_fires" && ev.Source == "Imminent Doom" {
				fired = true
			}
		}
		if fired != tc.fires {
			t.Errorf("Imminent Doom with 1 doom counter, spell of mana value %d: fired=%v, want %v", tc.cmc, fired, tc.fires)
		}
	}
}

// "Whenever you cast a noncreature spell, counter that spell" (Grandmother
// Goby) counters the spell it triggered on, not whatever is on top of the
// stack: with two Gobys, the first trigger to resolve used to counter the
// other Goby trigger and the spell resolved. Real rows, CastSpell, four
// seats.
func TestCastTrigger_CounterThatSpellIsTheTriggeringSpell(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(castCounterRows))
	if err != nil {
		t.Fatal(err)
	}
	gobyAST, _ := corpus.Get("Grandmother Goby")
	growthAST, _ := corpus.Get("Giant Growth")
	gs := NewGameState(4, rand.New(rand.NewSource(83)), nil)
	gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 6, "main", "precombat_main"
	bear := &Permanent{Card: &Card{Name: "Bear", Owner: 0, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, bear)
	for i := 0; i < 2; i++ {
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, &Permanent{
			Card:       &Card{Name: "Grandmother Goby", AST: gobyAST, Owner: 0, Types: []string{"legendary", "creature", "merfolk", "wizard"}, BasePower: 1, BaseToughness: 1},
			Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}})
	}
	c := &Card{Name: "Giant Growth", AST: growthAST, Owner: 0, Types: []string{"instant"}, Colors: []string{"G"}, ManaCostString: "{G}", CMC: 1}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, c)
	AddMana(gs, gs.Seats[0], "G", 1, "probe")
	if err := CastSpell(gs, 0, c, []Target{{Kind: TargetKindPermanent, Permanent: bear, Seat: 0}}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	DrainStack(gs)
	if gs.PowerOf(bear) != 2 {
		t.Errorf("Giant Growth resolved under two Grandmother Gobys (Bear is %d power); it should be countered", gs.PowerOf(bear))
	}
}

const castCounterRows = `{"name": "Grandmother Goby", "oracle_text": "Whenever you cast a noncreature spell, counter that spell. Create a number of 1/1 blue Merfolk creature tokens equal to the amount of mana spent to cast that spell.", "type_line": "Legendary Creature — Merfolk Wizard", "mana_cost": "{2}{U}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Grandmother Goby", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "counter_spell_ability", "args": ["counter that spell"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast a noncreature spell, counter that spell"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["create a number of 1/1 blue merfolk creature tokens equal to the amount of mana spent to cast that spell"], "layer": null}], "layer": null}, "raw": "create a number of 1/1 blue merfolk creature tokens equal to the amount of mana spent to cast that spell"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Giant Growth", "oracle_text": "Target creature gets +3/+3 until end of turn.", "type_line": "Instant", "mana_cost": "{G}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Giant Growth", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Buff", "kind": "buff", "power": 3, "toughness": 3, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}], "layer": null}, "raw": "target creature gets +3/+3 until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Imminent Doom", "oracle_text": "This enchantment enters with a doom counter on it.\nWhenever you cast a spell with mana value equal to the number of doom counters on this enchantment, this enchantment deals that much damage to any target. Then put a doom counter on this enchantment.", "type_line": "Enchantment", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Imminent Doom", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "etb_with_counters", "args": [1, "doom"], "layer": null}, "raw": "this enchantment enters with a doom counter on it"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_any", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Modification", "kind": "cast_trigger_tail", "args": ["a spell with mana value equal to the number of doom counters on this enchantment, this enchantment deals that much damage to any target"], "layer": null}, {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "doom", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast a spell with mana value equal to the number of doom counters on this enchantment, this enchantment deals that much damage to any target. then put a doom counter on this enchantment"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
