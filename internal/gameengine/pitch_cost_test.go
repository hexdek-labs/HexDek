package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// The pitch alternative cost is read from the card (CR 118.9): Force of
// Negation, "if it's not your turn, you may exile a blue card from your
// hand rather than pay this spell's mana cost", cast by seat 1 with no
// mana against seat 0's Giant Growth counters it and exiles the blue
// card; on seat 1's own turn the alternative isn't there and the cast is
// refused. Real rows, CastSpell, validator on, four seats.
func TestPitchCost_ForceOfNegationFromAnEmptyPool(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(pitchRows))
	if err != nil {
		t.Fatal(err)
	}
	get := func(n string) *Card {
		ast, _ := corpus.Get(n)
		return &Card{Name: n, AST: ast}
	}
	for _, theirTurn := range []bool{true, false} {
		gs := NewGameState(4, rand.New(rand.NewSource(73)), nil)
		gs.Turn, gs.Phase, gs.Step = 6, "main", "precombat_main"
		gs.Active = 0
		if !theirTurn {
			gs.Active = 1
		}
		gs.Legality = NewLegalityValidator(73)
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, &Permanent{Card: &Card{Name: "Bear", Owner: 0, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2},
			Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}})
		growth := get("Giant Growth")
		growth.Owner, growth.Types, growth.Colors, growth.ManaCostString, growth.CMC = 0, []string{"instant"}, []string{"G"}, "{G}", 1
		target := PushStackItem(gs, &StackItem{Card: growth, Controller: 0})
		fon := get("Force of Negation")
		fon.Owner, fon.Types, fon.Colors, fon.ManaCostString, fon.CMC = 1, []string{"instant"}, []string{"U"}, "{1}{U}{U}", 3
		blue := &Card{Name: "Blue Card", Owner: 1, Types: []string{"instant"}, Colors: []string{"U"}}
		gs.Seats[1].Hand = append(gs.Seats[1].Hand, fon, blue)
		err := CastSpell(gs, 1, fon, []Target{{Kind: TargetKindStackItem, Stack: target}})
		if !theirTurn {
			if err == nil {
				t.Errorf("Force of Negation was pitched on its caster's own turn")
			}
			continue
		}
		if err != nil {
			t.Fatalf("Force of Negation pitched on an opponent's turn: %v", err)
		}
		DrainStack(gs)
		if !target.Countered {
			t.Errorf("the pitched Force of Negation did not counter Giant Growth")
		}
		exiled := false
		for _, c := range gs.Seats[1].Exile {
			if c == blue {
				exiled = true
			}
		}
		if !exiled {
			t.Errorf("the blue card was not exiled to pay for Force of Negation")
		}
		if v := violationsByRule(gs.Legality, "601.2f-h"); len(v) != 0 {
			t.Errorf("pitch payment flagged: %v", v)
		}
	}
}

const pitchRows = `{"name": "Giant Growth", "oracle_text": "Target creature gets +3/+3 until end of turn.", "type_line": "Instant", "mana_cost": "{G}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Giant Growth", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Buff", "kind": "buff", "power": 3, "toughness": 3, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}], "layer": null}, "raw": "target creature gets +3/+3 until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Force of Negation", "oracle_text": "If it's not your turn, you may exile a blue card from your hand rather than pay this spell's mana cost.\nCounter target noncreature spell. If that spell is countered this way, exile it instead of putting it into its owner's graveyard.", "type_line": "Instant", "mana_cost": "{1}{U}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Force of Negation", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["if it's not your turn"], "layer": null}, "raw": "if it's not your turn, you may exile a blue card from your hand rather than pay this spell's mana cost"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "spell", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["non-creature"]}, "unless": null}], "layer": null}, "raw": "counter target noncreature spell"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "replacement_static", "args": ["if that spell is countered this way, exile"], "layer": null}, "raw": "if that spell is countered this way, exile it instead of putting it into its owner's graveyard"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
