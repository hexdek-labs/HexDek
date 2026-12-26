package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r11 g1003 #407 / g1004 #478: Scapeshift ("Sacrifice any number of
// lands. Search your library for up to that many land cards, put them onto
// the battlefield tapped, then shuffle.") resolved doing nothing: both
// sentences were unmatched parsed_effect_residual text. Row is the
// verbatim prod entry.
const scapeshiftRow = `{"name": "Scapeshift", "oracle_text": "Sacrifice any number of lands. Search your library for up to that many land cards, put them onto the battlefield tapped, then shuffle.", "type_line": "Sorcery", "mana_cost": "{2}{G}{G}", "cmc": 4.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Scapeshift", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["sacrifice any number of lands"], "layer": null}], "layer": null}, "raw": "sacrifice any number of lands"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["search your library for up to that many land cards, put them onto the battlefield tapped, then shuffle"], "layer": null}], "layer": null}, "raw": "search your library for up to that many land cards, put them onto the battlefield tapped, then shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestScapeshift_SacrificesAndFetchesThatManyLands(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(scapeshiftRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Scapeshift")
	if !ok {
		t.Fatal("no Scapeshift row")
	}
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 22, 0, "main", "precombat_main"
	old := []*Permanent{
		addBasicLand(gs, 0, "forest", "Old Forest"),
		addBasicLand(gs, 0, "forest", "Old Forest"),
		addBasicLand(gs, 0, "mountain", "Old Mountain"),
	}
	old[0].Tapped, old[1].Tapped = true, true
	lib := []*Card{}
	for i := 0; i < 4; i++ {
		lib = append(lib, &Card{Name: "Opt", Owner: 0, Types: []string{"instant"}})
		lib = append(lib, &Card{Name: "New Mountain", Owner: 0, Types: []string{"basic", "land", "mountain"}})
	}
	gs.Seats[0].Library = lib
	card := &Card{Name: "Scapeshift", Owner: 0, Types: []string{"sorcery"}, AST: ast,
		ManaCostString: "{2}{G}{G}", CMC: 4, Colors: []string{"G"}}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	AddMana(gs, gs.Seats[0], "G", 2, "test")
	AddMana(gs, gs.Seats[0], "C", 2, "test")
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatal(err)
	}
	for _, p := range old {
		if permanentOnBattlefield(gs, p) {
			t.Fatalf("%s was not sacrificed", p.Card.Name)
		}
	}
	newLands := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsLand() {
			if p.Card.Name != "New Mountain" {
				t.Fatalf("unexpected land %s on the battlefield", p.Card.Name)
			}
			if !p.Tapped {
				t.Fatal("a fetched land entered untapped")
			}
			newLands++
		}
	}
	if newLands != 3 {
		t.Fatalf("%d lands fetched, want 3 (one per sacrificed land)", newLands)
	}
	libLands := 0
	for _, c := range gs.Seats[0].Library {
		if cardHasType(c, "land") {
			libLands++
		}
	}
	if libLands != 1 {
		t.Fatalf("%d land cards left in the library, want 1", libLands)
	}
}
