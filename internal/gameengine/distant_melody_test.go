package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r15 #414: Distant Melody ("Choose a creature type. Draw a card for
// each permanent you control of that type.") drew nothing with three
// Wraiths on S2's board (draw_per_unrecognized). Verbatim prod row.
const distantMelodyRow = `{"name": "Distant Melody", "oracle_text": "Choose a creature type. Draw a card for each permanent you control of that type.", "type_line": "Sorcery", "mana_cost": "{3}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Distant Melody", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "choose_quality", "args": ["a creature type"], "layer": null}, "raw": "choose a creature type"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "draw_per", "args": ["permanent you control of that type"], "layer": null}], "layer": null}, "raw": "draw a card for each permanent you control of that type"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestDistantMelody_DrawsPerPermanentOfTheChosenType(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(distantMelodyRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Distant Melody")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 20, 2, "main", "precombat_main"
	for seat := 0; seat < 4; seat++ {
		for i := 0; i < 8; i++ {
			gs.Seats[seat].Library = append(gs.Seats[seat].Library, &Card{Name: "Lib", Owner: seat, Types: []string{"instant"}})
		}
	}
	addBattlefield(gs, 2, "Lord of the Nazgul", 4, 3, "legendary", "creature", "wraith", "noble")
	addBattlefield(gs, 2, "Nazgul", 1, 2, "creature", "wraith", "knight")
	addBattlefield(gs, 2, "Wraith Token", 3, 3, "token", "creature", "wraith")
	addBattlefield(gs, 2, "Elf", 1, 1, "creature", "elf")
	// Another player's Wraiths are not "you control".
	addBattlefield(gs, 1, "Opposing Wraith", 3, 3, "creature", "wraith")
	hand := len(gs.Seats[2].Hand)
	card := &Card{Name: "Distant Melody", Owner: 2, Types: []string{"sorcery"}, TypeLine: "sorcery", AST: ast, CMC: 4, ManaCostString: "{3}{U}"}
	gs.Seats[2].Hand = append(gs.Seats[2].Hand, card)
	AddMana(gs, gs.Seats[2], "U", 1, "test")
	AddMana(gs, gs.Seats[2], "C", 3, "test")
	if err := CastSpell(gs, 2, card, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if got := len(gs.Seats[2].Hand) - hand; got != 3 {
		t.Fatalf("Distant Melody drew %d cards, want 3 (one per Wraith S2 controls)", got)
	}
}
