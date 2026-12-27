package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Verbatim prod row.
const franticSearchR16Row = `{"name": "Frantic Search", "oracle_text": "Draw two cards, then discard two cards. Untap up to three lands.", "type_line": "Instant", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Frantic Search", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Draw", "kind": "draw", "count": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Discard", "kind": "discard", "count": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "chosen_by": "controller"}]}], "layer": null}, "raw": "draw two cards, then discard two cards"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "UntapEffect", "kind": "untap", "target": {"__ast_type__": "Filter", "base": "land", "quantifier": "up_to_n", "count": 3, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "untap up to three lands"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

// Tapes r14 g1302, r15 g1401, r16 g1501 and g1502: Frantic Search drew
// two and discarded two, but "Untap up to three lands" untapped nothing.
// The unit harness passed because the caster was the only seat with lands;
// in a real 4-player game (reproduced with cmd/hexdek-tape seed 1501, S2
// casting it with Command Tower, Fell Mire and Choked Estuary tapped) the
// untargeted "up to three lands" pick ranked every seat's lands, landed on
// other players' (or untapped) lands, and the side-correct filter then
// dropped them, so none of S2's tapped lands untapped.
func TestFranticSearchR16_UntapsTheCastersTappedLandsIn4Player(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(franticSearchR16Row))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Frantic Search")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 16, 2, "beginning", "upkeep"
	for seat := 0; seat < 4; seat++ {
		for i := 0; i < 4; i++ {
			l := addBattlefield(gs, seat, "Land", 0, 0, "land")
			l.Tapped = seat != 2 && i%2 == 0
		}
		addLibrary(gs, seat, "A", "B", "C", "D")
	}
	// S2's own lands: three tapped to cast it, one untapped.
	var mine []*Permanent
	for i, p := range gs.Seats[2].Battlefield {
		if i < 3 {
			p.Tapped = true
			mine = append(mine, p)
		}
	}
	gs.Seats[2].Hand = append(gs.Seats[2].Hand,
		&Card{Name: "Nazgul A", Owner: 2, Types: []string{"creature"}},
		&Card{Name: "Nazgul B", Owner: 2, Types: []string{"creature"}})
	fs := &Card{Name: "Frantic Search", Owner: 2, Types: []string{"instant"}, TypeLine: "instant", AST: ast, CMC: 3, ManaCostString: "{2}{U}"}
	gs.Seats[2].Hand = append(gs.Seats[2].Hand, fs)
	AddMana(gs, gs.Seats[2], "U", 1, "test")
	AddMana(gs, gs.Seats[2], "C", 2, "test")
	if err := CastSpell(gs, 2, fs, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	for i, p := range mine {
		if p.Tapped {
			t.Fatalf("S2's land %d is still tapped after Frantic Search (\"untap up to three lands\")", i)
		}
	}
	untappedOpp := 0
	for seat := 0; seat < 4; seat++ {
		if seat == 2 {
			continue
		}
		for i, p := range gs.Seats[seat].Battlefield {
			if i%2 == 0 && !p.Tapped {
				untappedOpp++
			}
		}
	}
	if untappedOpp != 0 {
		t.Fatalf("Frantic Search untapped %d of the other players' lands", untappedOpp)
	}
}
