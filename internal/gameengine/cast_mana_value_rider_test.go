package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r20 g1903 and r22 g2103/g2105: Ascendant Packleader ("Whenever you
// cast a spell with mana value 4 or greater, put a +1/+1 counter on this
// creature") never got a counter for Ulrich (MV 5), Triumph of the Hordes
// (MV 4) or Ohran Frostfang (MV 5). Every cast trigger with a mana value
// rider was refused by the raw cast-trigger reader. Verbatim prod rows,
// 4 seats, real casts.
func TestCastTriggerManaValueRider(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(castManaValueRows))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		observer string
		caster   int // observer is controlled by seat 1
		mv       int
		want     bool
		colors   []string
	}{
		{"Ascendant Packleader", 1, 4, true, nil},
		{"Ascendant Packleader", 1, 3, false, nil},
		{"Ascendant Packleader", 2, 5, false, nil}, // "you cast"
		{"Tanufel Rimespeaker", 1, 5, true, nil},
		{"Tanufel Rimespeaker", 1, 2, false, nil},
		{"Etherium Spinner", 1, 4, true, nil},
		{"Up the Beanstalk", 1, 5, true, nil},
		{"Up the Beanstalk", 1, 4, false, nil},
		{"Eidolon of the Great Revel", 2, 3, true, nil}, // "a player casts ... 3 or less"
		{"Eidolon of the Great Revel", 1, 2, true, nil},
		{"Eidolon of the Great Revel", 2, 4, false, nil},
		{"Bygone Bishop", 1, 3, true, nil}, // "a creature spell with mana value 3 or less"
		{"Bygone Bishop", 1, 4, false, nil},
		{"Solarium Sentry", 3, 2, true, nil}, // "an opponent casts ... 2 or less"
		{"Solarium Sentry", 1, 2, false, nil},
		{"Solarium Sentry", 3, 3, false, nil},
		// "with mana value 4, 5, or 6": a list, not "exactly 4"; this
		// trigger is still not read (fails closed).
		{"Kozilek's Unsealing", 1, 4, false, nil},
		// "whenever you cast a colorless spell" (same observer gap).
		{"Kozilek's Sentinel", 1, 2, true, nil},
		{"Kozilek's Sentinel", 1, 2, false, []string{"G"}},
	}
	for _, tc := range cases {
		gs := NewGameState(4, rand.New(rand.NewSource(int64(tc.mv))), nil)
		gs.EventPolicy = EventLogFull
		gs.Active, gs.Turn, gs.Phase, gs.Step = tc.caster, 9, "main", "precombat_main"
		for i := 0; i < 4; i++ {
			for j := 0; j < 5; j++ {
				gs.Seats[i].Library = append(gs.Seats[i].Library, &Card{Name: "Filler", Owner: i, Types: []string{"land"}})
			}
		}
		ast, ok := corpus.Get(tc.observer)
		if !ok {
			t.Fatalf("no row for %s", tc.observer)
		}
		types := []string{"creature"}
		if tc.observer == "Up the Beanstalk" || tc.observer == "Kozilek's Unsealing" {
			types = []string{"enchantment"}
		}
		obs := &Permanent{Card: &Card{Name: tc.observer, AST: ast, Owner: 1, Types: types, BasePower: 2, BaseToughness: 2},
			Controller: 1, Owner: 1, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, obs)
		cost := "{" + string(rune('0'+tc.mv)) + "}"
		spell := &Card{Name: "Test Bear", Owner: tc.caster, Types: []string{"creature"}, ManaCostString: cost, CMC: tc.mv, Colors: tc.colors, BasePower: 2, BaseToughness: 2}
		gs.Seats[tc.caster].Hand = append(gs.Seats[tc.caster].Hand, spell)
		AddMana(gs, gs.Seats[tc.caster], "C", tc.mv, "probe")
		if err := CastSpell(gs, tc.caster, spell, nil); err != nil {
			t.Fatalf("%s: cast: %v", tc.observer, err)
		}
		fired := false
		for _, ev := range gs.EventLog {
			if ev.Kind == "trigger_fires" && ev.Source == tc.observer {
				fired = true
			}
		}
		if fired != tc.want {
			t.Errorf("%s: seat %d cast a mana value %d spell: triggered %v, want %v", tc.observer, tc.caster, tc.mv, fired, tc.want)
		}
		if tc.observer == "Ascendant Packleader" && tc.want && obs.Counters["+1/+1"] != 1 {
			t.Errorf("Ascendant Packleader has %d +1/+1 counters after a mana value %d spell, want 1", obs.Counters["+1/+1"], tc.mv)
		}
	}
}

const castManaValueRows = `{"name": "Ascendant Packleader", "oracle_text": "This creature enters with a +1/+1 counter on it if you control a permanent with mana value 4 or greater.\nWhenever you cast a spell with mana value 4 or greater, put a +1/+1 counter on this creature.", "type_line": "Creature — Wolf", "mana_cost": "{G}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Ascendant Packleader", "abilities": [{"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "etb_if", "args": ["you control a permanent with mana value 4 or greater"]}, "modification": {"__ast_type__": "Modification", "kind": "etb_with_counters", "args": [1, "+1/+1"], "layer": null}, "raw": "this creature enters with a +1/+1 counter on it if you control a permanent with mana value 4 or greater"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_mana_value", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast a spell with mana value 4 or greater, put a +1/+1 counter on this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Tanufel Rimespeaker", "oracle_text": "Whenever you cast a spell with mana value 4 or greater, draw a card.", "type_line": "Creature — Elemental Wizard", "mana_cost": "{3}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Tanufel Rimespeaker", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_mana_value", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast a spell with mana value 4 or greater, draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Eidolon of the Great Revel", "oracle_text": "Whenever a player casts a spell with mana value 3 or less, this creature deals 2 damage to that player.", "type_line": "Enchantment Creature — Spirit", "mana_cost": "{R}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Eidolon of the Great Revel", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "any_player_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "with_modifier", "args": ["with mana value 3 or less, this creature deals 2 damage to that player"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a player casts a spell with mana value 3 or less, this creature deals 2 damage to that player"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Bygone Bishop", "oracle_text": "Flying\nWhenever you cast a creature spell with mana value 3 or less, investigate. (Create a Clue token. It's an artifact with \"{2}, Sacrifice this token: Draw a card.\")", "type_line": "Creature — Spirit Cleric", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Bygone Bishop", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "with_modifier", "args": ["with mana value 3 or less, investigate"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast a creature spell with mana value 3 or less, investigate"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Up the Beanstalk", "oracle_text": "When this enchantment enters and whenever you cast a spell with mana value 5 or greater, draw a card.", "type_line": "Enchantment", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Up the Beanstalk", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "orphaned_conjunction", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this enchantment enters and"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_mana_value", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast a spell with mana value 5 or greater, draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Kozilek's Unsealing", "oracle_text": "Devoid (This card has no color.)\nWhenever you cast a creature spell with mana value 4, 5, or 6, create two 0/1 colorless Eldrazi Spawn creature tokens with \"Sacrifice this token: Add {C}.\"\nWhenever you cast a creature spell with mana value 7 or greater, draw three cards.", "type_line": "Enchantment", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Kozilek's Unsealing", "abilities": [{"__ast_type__": "Keyword", "name": "devoid", "args": [], "raw": "devoid"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "with_modifier", "args": ["with mana value 4, 5, or 6, create two 0/1 colorless eldrazi spawn creature tokens with \"sacrifice this token: add {c}.\""], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast a creature spell with mana value 4, 5, or 6, create two 0/1 colorless eldrazi spawn creature tokens with \"sacrifice this token: add {c}.\""}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "with_modifier", "args": ["with mana value 7 or greater, draw three cards"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast a creature spell with mana value 7 or greater, draw three cards"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Etherium Spinner", "oracle_text": "Whenever you cast a spell with mana value 4 or greater, create a 1/1 colorless Thopter artifact creature token with flying.", "type_line": "Artifact Creature — Human Wizard", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Etherium Spinner", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_mana_value", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["thopter"], "color": ["colorless"], "keywords": ["flying"], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast a spell with mana value 4 or greater, create a 1/1 colorless thopter artifact creature token with flying"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Solarium Sentry", "oracle_text": "Whenever an opponent casts a spell with mana value 2 or less, you gain 2 life.", "type_line": "Creature — Cat Soldier", "mana_cost": "{G}{W}", "cmc": 2.0, "colors": ["G", "W"], "ast": {"__ast_type__": "CardAST", "name": "Solarium Sentry", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "with_modifier", "args": ["with mana value 2 or less, you gain 2 life"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an opponent casts a spell with mana value 2 or less, you gain 2 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Kozilek's Sentinel", "oracle_text": "Devoid (This card has no color.)\nWhenever you cast a colorless spell, this creature gets +1/+0 until end of turn.", "type_line": "Creature — Eldrazi Drone", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Kozilek's Sentinel", "abilities": [{"__ast_type__": "Keyword", "name": "devoid", "args": [], "raw": "devoid"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_color_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Buff", "kind": "buff", "power": 1, "toughness": 0, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast a colorless spell, this creature gets +1/+0 until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
