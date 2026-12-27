package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r19 g1802 #1063/#1778/#1899: Kor Spiritdancer ("Whenever you cast
// an Aura spell, you may draw a card") saw three Auras cast and never
// triggered. The raw cast-trigger reader knew card types and colours but no
// noncreature subtype, and no "X or Y" list, so it failed closed. Verbatim
// prod rows, 4 seats, observer on seat 0.
func TestCastTriggerSubtypeWords(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(castSubtypeWordRows))
	if err != nil {
		t.Fatal(err)
	}
	spell := func(name string, types ...string) *Card {
		return &Card{Name: name, Owner: 0, Types: types}
	}
	aura := spell("Steel of the Godhead", "enchantment", "aura")
	equipment := spell("Swiftfoot Boots", "artifact", "equipment")
	saga := spell("History of Benalia", "enchantment", "saga")
	lesson := spell("Introduction to Prophecy", "sorcery", "lesson")
	plainEnch := spell("Land Tax", "enchantment")
	cases := []struct {
		name  string
		fires []*Card
		quiet []*Card
	}{
		{"Kor Spiritdancer", []*Card{aura}, []*Card{equipment, plainEnch}},
		{"Mister Gutsy", []*Card{aura, equipment}, []*Card{plainEnch, saga}},
		{"Armory Paladin", []*Card{aura, equipment}, []*Card{plainEnch}},
		{"Guru Pathik", []*Card{lesson, saga}, []*Card{aura, plainEnch}},
		{"Aang, the Last Airbender", []*Card{lesson}, []*Card{saga, plainEnch}},
	}
	for _, tc := range cases {
		ast, _ := corpus.Get(tc.name)
		try := func(c *Card, caster int) int {
			gs := NewGameState(4, rand.New(rand.NewSource(19)), nil)
			gs.Active = caster
			obs := &Permanent{Card: &Card{Name: tc.name, AST: ast, Owner: 0, Types: []string{"creature"}, BasePower: 1, BaseToughness: 1},
				Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
			gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, obs)
			fireObserverCastTriggers(gs, caster, c)
			n := 0
			for _, e := range gs.EventLog {
				if e.Kind == "trigger_fires" && e.Source == tc.name && e.Details["event"] == "observer_cast" {
					n++
				}
			}
			return n
		}
		for _, c := range tc.fires {
			if n := try(c, 0); n != 1 {
				t.Errorf("%s: casting %s triggered it %d times, want 1", tc.name, c.Name, n)
			}
			if n := try(c, 2); n != 0 {
				t.Errorf("%s: an opponent casting %s triggered it (%d)", tc.name, c.Name, n)
			}
		}
		for _, c := range tc.quiet {
			if n := try(c, 0); n != 0 {
				t.Errorf("%s: casting %s triggered it (%d), want none", tc.name, c.Name, n)
			}
		}
	}
}

const castSubtypeWordRows = `{"name": "Mister Gutsy", "oracle_text": "Whenever you cast an Aura or Equipment spell, put a +1/+1 counter on this creature.\nWhen this creature dies, create X Junk tokens, where X is the number of +1/+1 counters on it. (They're artifacts with \"{T}, Sacrifice this token: Exile the top card of your library. You may play that card this turn. Activate only as a sorcery.\")", "type_line": "Artifact Creature — Robot Soldier", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Mister Gutsy", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast an aura or equipment spell, put a +1/+1 counter on this creature"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "die", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["create x junk tokens, where x is the number of +1/+1 counters on it"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature dies, create x junk tokens, where x is the number of +1/+1 counters on it"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Kor Spiritdancer", "oracle_text": "This creature gets +2/+2 for each Aura attached to it.\nWhenever you cast an Aura spell, you may draw a card.", "type_line": "Creature — Kor Wizard", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Kor Spiritdancer", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_buff", "args": [2, 2], "layer": null}, "raw": "this creature gets +2/+2 for each aura attached to it"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast an aura spell, you may draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Armory Paladin", "oracle_text": "Trample\nWhenever you cast an Aura or Equipment spell, exile the top card of your library. You may play that card until the end of your next turn.", "type_line": "Creature — Human Knight", "mana_cost": "{1}{R}{W}", "cmc": 3.0, "colors": ["R", "W"], "ast": {"__ast_type__": "CardAST", "name": "Armory Paladin", "abilities": [{"__ast_type__": "Keyword", "name": "trample", "args": [], "raw": "trample"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "library_top", "quantifier": "one", "count": 1, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast an aura or equipment spell, exile the top card of your library"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "may_play_exiled", "args": ["until_end_of_next_turn"], "layer": null}], "layer": null}, "raw": "you may play that card until the end of your next turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Guru Pathik", "oracle_text": "When Guru Pathik enters, look at the top five cards of your library. You may reveal a Lesson, Saga, or Shrine card from among them and put it into your hand. Put the rest on the bottom of your library in a random order.\nWhenever you cast a Lesson, Saga, or Shrine spell, put a +1/+1 counter on another target creature you control.", "type_line": "Legendary Creature — Human Monk Ally", "mana_cost": "{2}{G/U}{G/U}", "cmc": 4.0, "colors": ["G", "U"], "ast": {"__ast_type__": "CardAST", "name": "Guru Pathik", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "LookAt", "kind": "look_at", "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "zone": "library_top_n", "count": 1}, "intervening_if": null, "timing_restriction": null, "raw": "when ~ enters, look at the top five cards of your library"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "card", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["lesson, saga, or shrine"]}, "destination": "hand", "count": 1, "optional": true, "shuffle_after": false, "reveal": true, "rest": null}], "layer": null}, "raw": "you may reveal a lesson, saga, or shrine card from among them and put it into your hand"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "library_bottom", "args": [], "layer": null}, "raw": "put the rest on the bottom of your library in a random order"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_any", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["a lesson, saga, or shrine spell, put a +1/+1 counter on another target creature you control"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast a lesson, saga, or shrine spell, put a +1/+1 counter on another target creature you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Aang, the Last Airbender", "oracle_text": "Flying\nWhen Aang enters, airbend up to one other target nonland permanent. (Exile it. While it's exiled, its owner may cast it for {2} rather than its mana cost.)\nWhenever you cast a Lesson spell, Aang gains lifelink until end of turn.", "type_line": "Legendary Creature — Human Avatar Ally", "mana_cost": "{3}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Aang, the Last Airbender", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["airbend up to one other target nonland permanent"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when ~ enters, airbend up to one other target nonland permanent"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "lifelink", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast a lesson spell, ~ gains lifelink until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
