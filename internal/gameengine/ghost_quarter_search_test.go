package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r12 riders. Rows and helpers: generals_enforcer_tail_test.go.

// g1102 #966: Ghost Quarter destroyed Ancient Den and its controller got
// no basic-land search.
func TestR12_GhostQuarterControllerSearches(t *testing.T) {
	ast := r12RiderAST(t, "Ghost Quarter")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 30, 0, "main", "precombat_main"
	gq := addBattlefield(gs, 0, "Ghost Quarter", 0, 0, "land")
	gq.Card.AST = ast
	gq.Owner = 0
	den := addBattlefield(gs, 2, "Ancient Den", 0, 0, "artifact", "land")
	den.Owner = 2
	gs.Seats[2].Library = []*Card{{Name: "Plains", Owner: 2, Types: []string{"basic", "land", "plains"}}}
	if err := ActivateAbility(gs, 0, gq, activatedIdx(ast, 1), []Target{{Kind: TargetKindPermanent, Permanent: den, Seat: 2}}); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if permanentOnBattlefield(gs, den) {
		t.Fatal("Ancient Den was not destroyed")
	}
	found := false
	for _, p := range gs.Seats[2].Battlefield {
		if p.Card.Name == "Plains" {
			found = true
		}
	}
	if !found {
		t.Fatal("the destroyed land's controller did not fetch a basic")
	}
}


// Assassin's Trophy: the same sentence after a spell's destroy.
const assassinsTrophyRow = `{"name": "Assassin's Trophy", "oracle_text": "Destroy target permanent an opponent controls. Its controller may search their library for a basic land card, put it onto the battlefield, then shuffle.", "type_line": "Instant", "mana_cost": "{B}{G}", "cmc": 2.0, "colors": ["B", "G"], "ast": {"__ast_type__": "CardAST", "name": "Assassin's Trophy", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "permanent", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": true, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target permanent an opponent controls"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "chain_controller_may", "args": ["its controller may search their library for a basic land card, put it onto the battlefield, then shuffle"], "layer": null}, "raw": "its controller may search their library for a basic land card, put it onto the battlefield, then shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestChainControllerSearch_AssassinsTrophy(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(assassinsTrophyRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Assassin's Trophy")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 14, 0, "main", "precombat_main"
	relic := addBattlefield(gs, 3, "Opposing Relic", 0, 0, "artifact")
	relic.Owner = 3
	gs.Seats[3].Library = []*Card{{Name: "Swamp", Owner: 3, Types: []string{"basic", "land", "swamp"}}}
	card := &Card{Name: "Assassin's Trophy", Owner: 0, Types: []string{"instant"}, AST: ast,
		ManaCostString: "{B}{G}", CMC: 2, Colors: []string{"B", "G"}}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	AddMana(gs, gs.Seats[0], "B", 1, "test")
	AddMana(gs, gs.Seats[0], "G", 1, "test")
	if err := CastSpell(gs, 0, card, []Target{{Kind: TargetKindPermanent, Permanent: relic, Seat: 3}}); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if permanentOnBattlefield(gs, relic) {
		t.Fatal("the target was not destroyed")
	}
	found := false
	for _, p := range gs.Seats[3].Battlefield {
		if p.Card.Name == "Swamp" {
			found = true
		}
	}
	if !found {
		t.Fatal("the destroyed permanent's controller did not fetch a basic")
	}
}
