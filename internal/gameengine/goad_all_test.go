package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r14 g1305 #1564: Disrupt Decorum ("Goad all creatures you don't
// control") goaded only one creature. Verbatim prod row.
const disruptDecorumRow = `{"name": "Disrupt Decorum", "oracle_text": "Goad all creatures you don't control. (Until your next turn, those creatures attack each combat if able and attack a player other than you if able.)", "type_line": "Sorcery", "mana_cost": "{2}{R}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Disrupt Decorum", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "goad", "args": [{"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}], "layer": null}, "raw": "goad all creatures you don't control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestGoadAll_DisruptDecorumGoadsEveryOpposingCreature(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(disruptDecorumRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Disrupt Decorum")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 33, 0, "main", "precombat_main"
	mine := addBattlefield(gs, 0, "My Knight", 2, 2, "creature")
	var theirs []*Permanent
	for seat := 1; seat < 4; seat++ {
		theirs = append(theirs, addBattlefield(gs, seat, "Villager", 1, 1, "creature"))
		theirs = append(theirs, addBattlefield(gs, seat, "Wolf Token", 2, 2, "token", "creature", "wolf"))
	}
	card := &Card{Name: "Disrupt Decorum", Owner: 0, Types: []string{"sorcery"}, AST: ast, CMC: 4, ManaCostString: "{2}{R}{R}"}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	AddMana(gs, gs.Seats[0], "R", 2, "test")
	AddMana(gs, gs.Seats[0], "C", 2, "test")
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	for i, p := range theirs {
		if !CannotAttackGoader(gs, p, 0) {
			t.Fatalf("opposing creature %d (%s, seat %d) was not goaded", i, p.Card.Name, p.Controller)
		}
	}
	if CannotAttackGoader(gs, mine, 0) {
		t.Fatal("the caster's own creature was goaded")
	}
}
