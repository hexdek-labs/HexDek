package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r12 g1104 #1306: Winnowing logged condition_unrecognized and the
// caster (all Zombies) sacrificed a Zombie token while the opponent kept
// its Construct, Thopters and Gremlins. Verbatim prod row.
const winnowingRow = `{"name": "Winnowing", "oracle_text": "Convoke (Your creatures can help cast this spell. Each creature you tap while casting this spell pays for {1} or one mana of that creature's color.)\nFor each player, you choose a creature that player controls. Then each player sacrifices all other creatures they control that don't share a creature type with the chosen creature they control.", "type_line": "Sorcery", "mana_cost": "{4}{W}{W}", "cmc": 6.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Winnowing", "abilities": [{"__ast_type__": "Keyword", "name": "convoke", "args": [], "raw": "convoke"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "for_each", "args": ["player"]}, "body": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["you choose a creature that player controls"], "layer": null}, "else_body": null}, {"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "other", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "controller"}]}], "layer": null}, "raw": "for each player, you choose a creature that player controls. then each player sacrifices all other creatures they control that don't share a creature type with the chosen creature they control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestWinnowing_EachPlayerKeepsOneCreatureType(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(winnowingRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Winnowing")
	if !ok {
		t.Fatal("no Winnowing row")
	}
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 37, 1, "main", "precombat_main"
	z1 := addBattlefield(gs, 1, "Zombie Token", 2, 2, "token", "creature", "zombie")
	z2 := addBattlefield(gs, 1, "Varina", 4, 4, "legendary", "creature", "zombie", "wizard")
	construct := addBattlefield(gs, 2, "Stridehangar Automaton", 3, 3, "artifact", "creature", "construct")
	th1 := addBattlefield(gs, 2, "Thopter Token", 1, 1, "token", "artifact", "creature", "thopter")
	th2 := addBattlefield(gs, 2, "Thopter Token", 1, 1, "token", "artifact", "creature", "thopter")
	gremlin := addBattlefield(gs, 2, "Gremlin Token", 2, 2, "token", "creature", "gremlin")
	card := &Card{Name: "Winnowing", Owner: 1, Types: []string{"sorcery"}, AST: ast,
		ManaCostString: "{4}{W}{W}", CMC: 6, Colors: []string{"W"}}
	gs.Seats[1].Hand = append(gs.Seats[1].Hand, card)
	AddMana(gs, gs.Seats[1], "W", 2, "test")
	AddMana(gs, gs.Seats[1], "C", 4, "test")
	if err := CastSpell(gs, 1, card, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if !permanentOnBattlefield(gs, z1) || !permanentOnBattlefield(gs, z2) {
		t.Fatal("the caster's Zombies all share a type and should all survive")
	}
	left := 0
	for _, p := range []*Permanent{construct, th1, th2, gremlin} {
		if permanentOnBattlefield(gs, p) {
			left++
		}
	}
	// The caster chooses for the opponent: the Construct or the Gremlin
	// keeps one creature; a Thopter would keep two. Best for the caster: 1.
	if left != 1 {
		t.Fatalf("opponent kept %d creatures, want 1 (one creature type, chosen by the caster)", left)
	}
}
