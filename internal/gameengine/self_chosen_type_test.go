package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r19 g1806 #1254-#1314: a Roaming Throne that chose Wraith doubled
// the Wraiths' triggers (layer-aware) but got none of Nazgûl's "+1/+1
// counter on each Wraith you control" and stayed 4/4 under Lord of the
// Nazgûl's "Wraiths you control have base power and toughness 9/9". Those
// filters read printed types only. Verbatim prod rows, 4 seats.
func TestSelfChosenTypeInPrintedFilters(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(selfChosenTypeRows))
	if err != nil {
		t.Fatal(err)
	}
	perm := func(gs *GameState, seat int, name string, pow int, types ...string) *Permanent {
		c := &Card{Name: name, Owner: seat, Types: types, BasePower: pow, BaseToughness: pow,
			TypeLine: strings.Join(types, " ")}
		if ast, ok := corpus.Get(name); ok {
			c.AST = ast
		}
		p := &Permanent{Card: c, Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(),
			Counters: map[string]int{}, Flags: map[string]int{}}
		gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
		return p
	}
	nazgulCounters := func() gameast.Effect {
		ast, _ := corpus.Get("Nazgûl")
		return ast.Abilities[2].(*gameast.Triggered).Effect
	}
	for _, tc := range []struct {
		name, chosen string
		want         bool
	}{
		{"Roaming Throne", "wraith", true},
		{"Metallic Mimic", "wraith", true},
		{"Roaming Throne", "elf", false},
	} {
		gs := NewGameState(4, rand.New(rand.NewSource(19)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 2, 33, "main", "precombat_main"
		throne := perm(gs, 2, tc.name, 4, "artifact", "creature", "golem")
		throne.ChosenCreatureType = tc.chosen
		RegisterContinuousEffectsForPermanent(gs, throne)
		nazgul := perm(gs, 2, "Nazgûl", 1, "creature", "wraith", "knight")
		other := perm(gs, 3, "Opposing Wraith", 3, "creature", "wraith")

		ResolveEffect(gs, nazgul, nazgulCounters())
		if got := throne.Counters["+1/+1"] > 0; got != tc.want {
			t.Errorf("%s choosing %s: got a Nazgûl counter = %v, want %v", tc.name, tc.chosen, got, tc.want)
		}
		if nazgul.Counters["+1/+1"] != 1 || other.Counters["+1/+1"] != 0 {
			t.Errorf("%s: Nazgûl counters went to the wrong creatures (Nazgûl %d, opponent's Wraith %d)",
				tc.name, nazgul.Counters["+1/+1"], other.Counters["+1/+1"])
		}

		// Lord of the Nazgûl's "Wraiths you control have base power and
		// toughness 9/9 until end of turn".
		resolveGroupBasePTResidual(gs, nazgul, "wraiths you control have base power and toughness 9/9 until end of turn")
		gs.InvalidateCharacteristicsCache()
		base := gs.PowerOf(throne) - throne.Counters["+1/+1"]
		if got := base == 9; got != tc.want {
			t.Errorf("%s choosing %s: base power %d, want 9 = %v", tc.name, tc.chosen, base, tc.want)
		}
	}
}

const selfChosenTypeRows = `{"name": "Metallic Mimic", "oracle_text": "As this creature enters, choose a creature type.\nThis creature is the chosen type in addition to its other types.\nEach other creature you control of the chosen type enters with an additional +1/+1 counter on it.", "type_line": "Artifact Creature — Shapeshifter", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Metallic Mimic", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose_creature_type_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this creature enters, choose a creature type"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "chosen_type_added", "args": [], "layer": "4"}, "raw": "this creature is the chosen type in addition to its other types"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "each_other_qualified_rider", "args": [], "layer": null}, "raw": "each other creature you control of the chosen type enters with an additional +1/+1 counter on it"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Roaming Throne", "oracle_text": "Ward {2}\nAs this creature enters, choose a creature type.\nThis creature is the chosen type in addition to its other types.\nIf a triggered ability of another creature you control of the chosen type triggers, it triggers an additional time.", "type_line": "Artifact Creature — Golem", "mana_cost": "{4}", "cmc": 4.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Roaming Throne", "abilities": [{"__ast_type__": "Keyword", "name": "ward", "args": ["{2}"], "raw": "ward {2}"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose_creature_type_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this creature enters, choose a creature type"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "chosen_type_added", "args": [], "layer": "4"}, "raw": "this creature is the chosen type in addition to its other types"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["a triggered ability of another creature you control of the chosen type triggers", "it triggers an additional time"], "layer": null}, "raw": "if a triggered ability of another creature you control of the chosen type triggers, it triggers an additional time"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Nazgûl", "oracle_text": "Deathtouch\nWhen this creature enters, the Ring tempts you.\nWhenever the Ring tempts you, put a +1/+1 counter on each Wraith you control.\nA deck can have up to nine cards named Nazgûl.", "type_line": "Creature — Wraith Knight", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Nazgûl", "abilities": [{"__ast_type__": "Keyword", "name": "deathtouch", "args": [], "raw": "deathtouch"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "ring_tempts_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, the ring tempts you"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "ring_tempts_you", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "wraith", "quantifier": "each", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever the ring tempts you, put a +1/+1 counter on each wraith you control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "deck_can_have_up_to", "args": ["nine"], "layer": null}, "raw": "a deck can have up to nine cards named ~"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
