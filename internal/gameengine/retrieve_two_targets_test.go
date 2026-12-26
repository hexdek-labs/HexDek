package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r15 #464: Retrieve ("Return up to one target creature card and up to
// one target noncreature permanent card from your graveyard to your hand")
// returned Duty Beyond Death, an instant. Verbatim prod row.
const retrieveRow = `{"name": "Retrieve", "oracle_text": "Return up to one target creature card and up to one target noncreature permanent card from your graveyard to your hand. Exile Retrieve.", "type_line": "Sorcery", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Retrieve", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Recurse", "kind": "recurse", "query": {"__ast_type__": "Filter", "base": "card", "quantifier": "up_to_n", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "your_graveyard", "destination": "hand"}], "layer": null}, "raw": "return up to one target creature card and up to one target noncreature permanent card from your graveyard to your hand"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}], "layer": null}, "raw": "exile ~"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestRetrieve_ReturnsACreatureAndANoncreaturePermanent(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(retrieveRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Retrieve")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 22, 0, "main", "precombat_main"
	instant := &Card{Name: "Duty Beyond Death", Owner: 0, Types: []string{"instant"}, TypeLine: "instant"}
	instant2 := &Card{Name: "Swords to Plowshares", Owner: 0, Types: []string{"instant"}, TypeLine: "instant"}
	bear := &Card{Name: "Bear", Owner: 0, Types: []string{"creature", "bear"}, TypeLine: "creature \u2014 bear"}
	oath := &Card{Name: "Oath of Druids", Owner: 0, Types: []string{"enchantment"}, TypeLine: "enchantment"}
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, instant, instant2, bear, oath)
	card := &Card{Name: "Retrieve", Owner: 0, Types: []string{"sorcery"}, TypeLine: "sorcery", AST: ast, CMC: 3, ManaCostString: "{2}{G}"}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	AddMana(gs, gs.Seats[0], "G", 1, "test")
	AddMana(gs, gs.Seats[0], "C", 2, "test")
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	inHand := map[*Card]bool{}
	for _, c := range gs.Seats[0].Hand {
		inHand[c] = true
	}
	if inHand[instant] || inHand[instant2] {
		t.Fatal("Retrieve returned an instant")
	}
	if !inHand[bear] {
		t.Fatal("Retrieve did not return the creature card")
	}
	if !inHand[oath] {
		t.Fatal("Retrieve did not return the noncreature permanent card")
	}
}
