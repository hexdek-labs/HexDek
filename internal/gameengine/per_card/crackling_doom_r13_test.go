package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r13 g1205 #1762: Crackling Doom's sacrifice happened but its "deals
// 2 damage to each opponent" did not. Verbatim prod row.
const cracklingDoomRow = `{"name": "Crackling Doom", "oracle_text": "Crackling Doom deals 2 damage to each opponent. Each opponent sacrifices a creature with the greatest power among creatures that player controls.", "type_line": "Instant", "mana_cost": "{R}{W}{B}", "cmc": 3.0, "colors": ["B", "R", "W"], "ast": {"__ast_type__": "CardAST", "name": "Crackling Doom", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": 2, "target": {"__ast_type__": "Filter", "base": "opponent", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "~ deals 2 damage to each opponent"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "each_opponent"}], "layer": null}, "raw": "each opponent sacrifices a creature with the greatest power among creatures that player controls"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestCracklingDoomR13_DamagesEachOpponent(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(cracklingDoomRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Crackling Doom")
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 53, 0, "main", "precombat_main"
	for seat := 0; seat < 4; seat++ {
		addLibrary(gs, seat, "A", "B", "C", "D")
	}
	stampCreaturePT(addPerm(gs, 1, "Beast Whisperer", "creature", "elf", "druid"), 4, 3)
	before := [4]int{gs.Seats[0].Life, gs.Seats[1].Life, gs.Seats[2].Life, gs.Seats[3].Life}
	card := &gameengine.Card{Name: "Crackling Doom", Owner: 0, Types: []string{"instant"}, AST: ast, CMC: 3, ManaCostString: "{R}{W}{B}"}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	for _, c := range []string{"R", "W", "B"} {
		gameengine.AddMana(gs, gs.Seats[0], c, 1, "test")
	}
	if err := gameengine.CastSpell(gs, 0, card, nil); err != nil {
		t.Fatal(err)
	}
	gameengine.DrainStack(gs)
	for seat := 1; seat < 4; seat++ {
		if d := before[seat] - gs.Seats[seat].Life; d != 2 {
			t.Fatalf("opponent seat %d lost %d life, want 2", seat, d)
		}
		if got := gs.Seats[seat].Turn.DamageReceived; got != 2 {
			t.Fatalf("opponent seat %d was dealt %d damage, want 2 (it deals damage, not life loss)", seat, got)
		}
	}
	if gs.Seats[0].Life != before[0] {
		t.Fatalf("the caster lost life")
	}
}
