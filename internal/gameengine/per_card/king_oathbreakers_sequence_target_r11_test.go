package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r11 g1002 #1319-#1324: S3 cast Shadow Rift ("Target creature gains
// shadow until end of turn. Draw a card.") on S0's Spirit; King of the
// Oathbreakers ("Whenever King of the Oathbreakers or another Spirit you
// control becomes the target of a spell, it phases out") did nothing. The
// spell's two effects arrive as a Sequence, which the cast-time target
// announcement did not open: the spell went on the stack with
// target_count=0 and picked its target only at resolution, so "becomes
// the target of a spell" never fired. Row is the verbatim prod entry.
const shadowRiftRow = `{"name": "Shadow Rift", "oracle_text": "Target creature gains shadow until end of turn. (It can block or be blocked by only creatures with shadow.)\nDraw a card.", "type_line": "Instant", "mana_cost": "{U}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Shadow Rift", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "shadow", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}], "layer": null}, "raw": "target creature gains shadow until end of turn"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestKingOathbreakersR11_SequenceSpellTargetPhasesOut(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(shadowRiftRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Shadow Rift")
	gs := newGame(t, 4)
	gs.Turn, gs.Active = 38, 3
	gs.Phase, gs.Step = "main", "precombat_main"
	king := stampCreaturePT(addPerm(gs, 0, "King of the Oathbreakers", "legendary", "creature", "spirit", "noble"), 3, 3)
	withText(king, "whenever king of the oathbreakers or another spirit you control becomes the target of a spell, it phases out")
	addLibrary(gs, 3, "A", "B", "C")
	rift := &gameengine.Card{Name: "Shadow Rift", Owner: 3, Types: []string{"instant"}, AST: ast, CMC: 1, Colors: []string{"U"}}
	gs.Seats[3].Hand = append(gs.Seats[3].Hand, rift)
	gameengine.AddMana(gs, gs.Seats[3], "U", 1, "probe")
	if err := gameengine.CastSpell(gs, 3, rift, nil); err != nil {
		t.Fatalf("cast: %v", err)
	}
	if !king.PhasedOut {
		t.Fatal("King of the Oathbreakers became the target of a spell and did not phase out")
	}
}
