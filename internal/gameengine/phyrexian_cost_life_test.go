package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// A Phyrexian pip can be paid with 2 life (CR 107.4f), so a spell whose
// cost is all Phyrexian is castable with an empty pool. CastSpell's
// up-front "pool holds at least the cost" check refused it before the
// life payment was considered. Real rows, CastSpell, four seats; at 2
// life the spell is still refused (paying would not be possible).
func TestPhyrexianCost_PaidWithLifeFromAnEmptyPool(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(phyrexianRows))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		spell, cost string
		life        int
		ok          bool
	}{
		{"Gut Shot", "{R/P}", 40, true},
		{"Mutagenic Growth", "{G/P}", 40, true},
		{"Gut Shot", "{R/P}", 2, false},
	} {
		ast, _ := corpus.Get(tc.spell)
		giantAST, _ := corpus.Get("Hill Giant")
		gs := NewGameState(4, rand.New(rand.NewSource(59)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 4, "main", "precombat_main"
		gs.Seats[0].Life = tc.life
		giant := &Permanent{Card: &Card{Name: "Hill Giant", AST: giantAST, Owner: 1, Types: []string{"creature", "giant"}, BasePower: 3, BaseToughness: 3},
			Controller: 1, Owner: 1, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, giant)
		c := &Card{Name: tc.spell, AST: ast, Owner: 0, Types: []string{"instant"}, ManaCostString: tc.cost, CMC: 1}
		gs.Seats[0].Hand = append(gs.Seats[0].Hand, c)
		err := CastSpell(gs, 0, c, []Target{{Kind: TargetKindPermanent, Permanent: giant, Seat: 1}})
		if tc.ok {
			if err != nil {
				t.Errorf("%s with an empty pool at %d life: %v, want it cast for 2 life", tc.spell, tc.life, err)
				continue
			}
			if gs.Seats[0].Life != tc.life-2 {
				t.Errorf("%s: seat 0 at %d life, want %d", tc.spell, gs.Seats[0].Life, tc.life-2)
			}
		} else if err == nil {
			t.Errorf("%s at %d life was cast, but 2 life can't be paid without dying", tc.spell, tc.life)
		}
	}
}

const phyrexianRows = `{"name": "Hill Giant", "oracle_text": "", "type_line": "Creature — Giant", "mana_cost": "{3}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Hill Giant", "abilities": [], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Gut Shot", "oracle_text": "({R/P} can be paid with either {R} or 2 life.)\nGut Shot deals 1 damage to any target.", "type_line": "Instant", "mana_cost": "{R/P}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Gut Shot", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "~ deals 1 damage to any target"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mutagenic Growth", "oracle_text": "({G/P} can be paid with either {G} or 2 life.)\nTarget creature gets +2/+2 until end of turn.", "type_line": "Instant", "mana_cost": "{G/P}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Mutagenic Growth", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Buff", "kind": "buff", "power": 2, "toughness": 2, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}], "layer": null}, "raw": "target creature gets +2/+2 until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
