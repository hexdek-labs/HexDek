package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r12 g1104 #278: Perplexing Test's "Return all creature tokens to
// their owners' hands" was chosen and logged resolved=true, but nothing
// was bounced; S3's Beast token attacked the next turn. Verbatim prod row.
const perplexingTestRow = `{"name": "Perplexing Test", "oracle_text": "Choose one —\n• Return all creature tokens to their owners' hands.\n• Return all nontoken creatures to their owners' hands.", "type_line": "Instant", "mana_cost": "{3}{U}{U}", "cmc": 5.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Perplexing Test", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["choose one — • return all creature tokens to their owners' hands. ; • return all nontoken creatures to their owners' hands"], "layer": null}, "raw": "choose one — • return all creature tokens to their owners' hands. ; • return all nontoken creatures to their owners' hands"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestPerplexingTest_ReturnsCreatureTokensOrNontoken(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(perplexingTestRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Perplexing Test")
	if !ok {
		t.Fatal("no Perplexing Test row")
	}
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 20, 0, "main", "precombat_main"
	beasts := []*Permanent{
		addBattlefield(gs, 3, "Beast Token", 3, 3, "token", "creature", "beast"),
		addBattlefield(gs, 3, "Beast Token", 3, 3, "token", "creature", "beast"),
		addBattlefield(gs, 2, "Spirit Token", 1, 1, "token", "creature", "spirit"),
	}
	mine := addBattlefield(gs, 0, "My Bear", 2, 2, "creature")
	mine.Owner = 0
	card := &Card{Name: "Perplexing Test", Owner: 0, Types: []string{"instant"}, AST: ast,
		ManaCostString: "{2}{U}", CMC: 3, Colors: []string{"U"}}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	AddMana(gs, gs.Seats[0], "U", 1, "test")
	AddMana(gs, gs.Seats[0], "C", 2, "test")
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	tokensLeft := 0
	for _, p := range beasts {
		if permanentOnBattlefield(gs, p) {
			tokensLeft++
		}
	}
	mineLeft := permanentOnBattlefield(gs, mine)
	// Either mode is a legal choice; whichever was chosen must have
	// happened: all creature tokens gone (mode 1), or every nontoken
	// creature returned (mode 2).
	if tokensLeft != 0 && mineLeft {
		t.Fatalf("Perplexing Test did nothing: %d creature tokens and the nontoken creature are all still on the battlefield", tokensLeft)
	}
}
