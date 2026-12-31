package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// A keyword action written as its own sentence of an instant or sorcery
// ("Manifest the top card of your library.", "Investigate.", "Surveil 2.")
// was exported as a Keyword node the spell body never read. Rows are
// verbatim export entries; 4 seats.
const spellKeywordRows = `
{"name": "Hard Evidence", "oracle_text": "Create a 0/3 blue Crab creature token.\nInvestigate. (Create a Clue token. It's an artifact with \"{2}, Sacrifice this token: Draw a card.\")", "type_line": "Sorcery", "mana_cost": "{U}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Hard Evidence", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [0, 3], "types": ["blue", "crab"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}], "layer": null}, "raw": "create a 0/3 blue crab creature token"}, {"__ast_type__": "Keyword", "name": "investigate", "args": ["1"], "raw": "investigate"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Soul Summons", "oracle_text": "Manifest the top card of your library. (Put it onto the battlefield face down as a 2/2 creature. Turn it face up any time for its mana cost if it's a creature card.)", "type_line": "Sorcery", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Soul Summons", "abilities": [{"__ast_type__": "Keyword", "name": "manifest", "args": [], "raw": "manifest the top card of your library"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": true, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func spellKeywordResolve(t *testing.T, name string) *GameState {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(spellKeywordRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(167)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	gs.Seats[0].Library = append(gs.Seats[0].Library, &Card{Name: "Hill Giant", Owner: 0, Types: []string{"creature"}, BasePower: 3, BaseToughness: 3})
	card := &Card{Name: name, Owner: 0, Types: []string{"sorcery"}, AST: ast}
	PushStackItem(gs, &StackItem{Controller: 0, Card: card, Kind: "spell", Effect: CollectSpellEffectOf(card)})
	ResolveStackTop(gs)
	DrainStack(gs)
	return gs
}

func TestSpellKeywordAction_SoulSummonsManifests(t *testing.T) {
	gs := spellKeywordResolve(t, "Soul Summons")
	if len(gs.Seats[0].Library) != 0 || len(gs.Seats[0].Battlefield) != 1 || !IsFaceDown(gs.Seats[0].Battlefield[0]) {
		t.Fatal("the top card is manifested: a face-down permanent, library empty")
	}
	if p := gs.Seats[0].Battlefield[0]; gs.PowerOf(p) != 2 || gs.ToughnessOf(p) != 2 {
		t.Fatalf("a manifested card is a 2/2, got %d/%d", gs.PowerOf(p), gs.ToughnessOf(p))
	}
}

// Sibling (not on the benchmark): Hard Evidence's "Investigate." makes a
// Clue next to the Crab.
func TestSpellKeywordAction_HardEvidenceInvestigates(t *testing.T) {
	gs := spellKeywordResolve(t, "Hard Evidence")
	clues, crabs := 0, 0
	for _, p := range gs.Seats[0].Battlefield {
		switch {
		case strings.Contains(strings.ToLower(p.Card.Name), "clue"):
			clues++
		case strings.Contains(strings.ToLower(p.Card.Name), "crab"):
			crabs++
		}
	}
	if clues != 1 || crabs != 1 {
		t.Fatalf("a Crab and a Clue, got %d Crab %d Clue", crabs, clues)
	}
}
