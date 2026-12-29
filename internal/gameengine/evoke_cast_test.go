package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// evokeHat accepts evoke and nothing else.
type evokeHat struct{ GreedyHatStub }

func (*evokeHat) ChooseOptionalCost(_ *GameState, _ int, _ *Card, kind string, _, max int) int {
	if kind == "evoke" {
		return max
	}
	return 0
}

// Evoke is a real cast option (CR 702.74a): Aethersnipe for {1}{U}{U}
// with three mana (its mana cost is six) and Endurance by exiling a green
// card from hand with no mana at all; each enters, its enters trigger
// happens, and it is sacrificed. Real rows, CastSpell, validator on, four
// seats.
func TestEvoke_CastForTheEvokeCost(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(evokeRows))
	if err != nil {
		t.Fatal(err)
	}
	get := func(n string) *Card {
		ast, _ := corpus.Get(n)
		return &Card{Name: n, AST: ast}
	}
	for _, tc := range []struct {
		name, cost string
		cmc, mana  int
	}{
		{"Aethersnipe", "{5}{U}", 6, 3},
		{"Endurance", "{1}{G}{G}", 3, 0},
	} {
		gs := NewGameState(4, rand.New(rand.NewSource(71)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 6, "main", "precombat_main"
		gs.Legality = NewLegalityValidator(71)
		gs.Seats[0].Hat = &evokeHat{}
		giant := get("Hill Giant")
		giant.Owner, giant.Types, giant.BasePower, giant.BaseToughness = 1, []string{"creature", "giant"}, 3, 3
		gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, &Permanent{Card: giant, Controller: 1, Owner: 1,
			Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}})
		c := get(tc.name)
		c.Owner, c.Types, c.ManaCostString, c.CMC = 0, []string{"creature", "elemental"}, tc.cost, tc.cmc
		pitch := get("Giant Growth")
		pitch.Owner, pitch.Types, pitch.Colors, pitch.ManaCostString, pitch.CMC = 0, []string{"instant"}, []string{"G"}, "{G}", 1
		gs.Seats[0].Hand = append(gs.Seats[0].Hand, c, pitch)
		if tc.mana > 0 {
			AddMana(gs, gs.Seats[0], "U", tc.mana, "probe")
		}
		if err := CastSpell(gs, 0, c, nil); err != nil {
			t.Fatalf("%s for its evoke cost: %v", tc.name, err)
		}
		DrainStack(gs)
		StateBasedActions(gs)
		inGY := false
		for _, g := range gs.Seats[0].Graveyard {
			if g == c {
				inGY = true
			}
		}
		if !inGY {
			t.Errorf("%s was evoked but is not in the graveyard (sacrificed on entering)", tc.name)
		}
		if tc.name == "Endurance" {
			exiled := false
			for _, e := range gs.Seats[0].Exile {
				if e == pitch {
					exiled = true
				}
			}
			if !exiled {
				t.Errorf("Endurance's evoke did not exile the green card from hand")
			}
		}
		if tc.name == "Aethersnipe" && len(gs.Seats[1].Battlefield) != 0 {
			t.Errorf("Aethersnipe's enters trigger did not return the Hill Giant")
		}
		if v := violationsByRule(gs.Legality, "601.2f-h"); len(v) != 0 {
			t.Errorf("%s evoke payment flagged: %v", tc.name, v)
		}
	}
}

const evokeRows = `{"name": "Hill Giant", "oracle_text": "", "type_line": "Creature — Giant", "mana_cost": "{3}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Hill Giant", "abilities": [], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Aethersnipe", "oracle_text": "When this creature enters, return target nonland permanent to its owner's hand.\nEvoke {1}{U}{U} (You may cast this spell for its evoke cost. If you do, it's sacrificed when it enters.)", "type_line": "Creature — Elemental", "mana_cost": "{5}{U}", "cmc": 6.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Aethersnipe", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "permanent", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["non-land"]}, "to": "owners_hand"}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, return target nonland permanent to its owner's hand"}, {"__ast_type__": "Keyword", "name": "evoke", "args": ["{1}{u}{u}"], "raw": "evoke {1}{u}{u}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Giant Growth", "oracle_text": "Target creature gets +3/+3 until end of turn.", "type_line": "Instant", "mana_cost": "{G}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Giant Growth", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Buff", "kind": "buff", "power": 3, "toughness": 3, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}], "layer": null}, "raw": "target creature gets +3/+3 until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Endurance", "oracle_text": "Flash\nReach\nWhen this creature enters, up to one target player puts all the cards from their graveyard on the bottom of their library in a random order.\nEvoke—Exile a green card from your hand.", "type_line": "Creature — Elemental Incarnation", "mana_cost": "{1}{G}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Endurance", "abilities": [{"__ast_type__": "Keyword", "name": "flash", "args": [], "raw": "flash"}, {"__ast_type__": "Keyword", "name": "reach", "args": [], "raw": "reach"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["up to one target player puts all the cards from their graveyard on the bottom of their library in a random order"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, up to one target player puts all the cards from their graveyard on the bottom of their library in a random order"}, {"__ast_type__": "Keyword", "name": "evoke", "args": ["exile a green card from your hand"], "raw": "evoke-exile a green card from your hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
