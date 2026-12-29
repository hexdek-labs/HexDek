package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Each creature tapped for convoke pays one generic mana or one mana of
// its colour (CR 702.51a). Convoke only reduced the generic part, so
// Stoke the Flames ({2}{R}{R}) with four red creatures and an empty pool
// failed on its red pips. Green creatures still can't pay {R}{R}, and
// nothing is tapped when the cast fails. Real row, CastSpell with the
// legality validator on, four seats.
func TestConvoke_CreaturesPayColouredPips(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(convokeColourRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Stoke the Flames")
	for _, tc := range []struct {
		colour string
		ok     bool
	}{{"R", true}, {"G", false}} {
		gs := NewGameState(4, rand.New(rand.NewSource(61)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 6, "main", "precombat_main"
		gs.Legality = NewLegalityValidator(61)
		for i := range gs.Seats {
			gs.Seats[i].Life = 40
		}
		var crew []*Permanent
		for i := 0; i < 4; i++ {
			p := &Permanent{Card: &Card{Name: "Elemental Token", Owner: 0, Types: []string{"creature", "elemental"}, Colors: []string{tc.colour}, BasePower: 1, BaseToughness: 1},
				Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
			gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, p)
			crew = append(crew, p)
		}
		c := &Card{Name: "Stoke the Flames", AST: ast, Owner: 0, Types: []string{"instant"}, Colors: []string{"R"}, ManaCostString: "{2}{R}{R}", CMC: 4}
		gs.Seats[0].Hand = append(gs.Seats[0].Hand, c)
		err := CastSpell(gs, 0, c, []Target{{Kind: TargetKindSeat, Seat: 2}})
		tapped := 0
		for _, p := range crew {
			if p.Tapped {
				tapped++
			}
		}
		if tc.ok {
			if err != nil {
				t.Fatalf("Stoke the Flames convoked by four red creatures: %v", err)
			}
			if gs.Seats[2].Life != 36 || tapped != 4 {
				t.Errorf("red convoke: seat 2 at %d life, %d creatures tapped; want 36 and 4", gs.Seats[2].Life, tapped)
			}
			if v := violationsByRule(gs.Legality, "601.2f-h"); len(v) != 0 {
				t.Errorf("legal convoke payment flagged: %v", v)
			}
		} else {
			if err == nil {
				t.Errorf("four green creatures paid Stoke the Flames' {R}{R}")
			}
			if tapped != 0 {
				t.Errorf("failed cast left %d green creatures tapped", tapped)
			}
		}
	}
}

const convokeColourRows = `{"name": "Stoke the Flames", "oracle_text": "Convoke (Your creatures can help cast this spell. Each creature you tap while casting this spell pays for {1} or one mana of that creature's color.)\nStoke the Flames deals 4 damage to any target.", "type_line": "Instant", "mana_cost": "{2}{R}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Stoke the Flames", "abilities": [{"__ast_type__": "Keyword", "name": "convoke", "args": [], "raw": "convoke"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": 4, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "~ deals 4 damage to any target"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
