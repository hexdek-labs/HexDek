package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1483 item 4: Splendid Reclamation lost "tapped"; Pull Through the Weft
// exported one Reanimate of nonland permanents to the battlefield (the
// printed text sends them to hand, and its land half was lost). Verbatim
// prod AST rows.
const reclamRows = `
{"name": "Splendid Reclamation", "oracle_text": "Return all land cards from your graveyard to the battlefield tapped.", "type_line": "Sorcery", "mana_cost": "{3}{G}", "cmc": 4.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Splendid Reclamation", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "land", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "any_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}], "layer": null}, "raw": "return all land cards from your graveyard to the battlefield tapped"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Pull Through the Weft", "oracle_text": "Return up to two target nonland permanent cards from your graveyard to your hand, then return up to two target land cards from your graveyard to the battlefield tapped.", "type_line": "Sorcery", "mana_cost": "{3}{G}{G}", "cmc": 5.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Pull Through the Weft", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "permanent", "quantifier": "up_to_n", "count": 2, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["non-land"]}, "from_zone": "any_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}], "layer": null}, "raw": "return up to two target nonland permanent cards from your graveyard to your hand, then return up to two target land cards from your graveyard to the battlefield tapped"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func reclamCast(t *testing.T, name string, gs *GameState) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(reclamRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row %q", name)
	}
	card := &Card{Name: name, Owner: 0, Types: []string{"sorcery"}, AST: ast}
	gs.Stack = append(gs.Stack, &StackItem{ID: 1, Controller: 0, Card: card, Effect: collectSpellEffect(card)})
	ResolveStackTop(gs)
}

func reclamGame() *GameState {
	gs := NewGameState(2, rand.New(rand.NewSource(33)), nil)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	return gs
}

func TestReanimateDestination_SplendidReclamationTapped(t *testing.T) {
	gs := reclamGame()
	for _, n := range []string{"Forest", "Island", "Swamp"} {
		gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, &Card{Name: n, Owner: 0, Types: []string{"basic", "land", strings.ToLower(n)}})
	}
	reclamCast(t, "Splendid Reclamation", gs)
	lands := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsLand() {
			lands++
			if !p.Tapped {
				t.Fatalf("%s came back untapped", p.Card.Name)
			}
		}
	}
	if lands != 3 {
		t.Fatalf("%d lands returned, want 3", lands)
	}
}

func TestReanimateDestination_PullThroughTheWeft(t *testing.T) {
	gs := reclamGame()
	gy := &gs.Seats[0].Graveyard
	*gy = append(*gy,
		&Card{Name: "Sol Ring", Owner: 0, Types: []string{"artifact"}},
		&Card{Name: "Grizzly Bears", Owner: 0, Types: []string{"creature"}},
		&Card{Name: "Opt", Owner: 0, Types: []string{"instant"}},
		&Card{Name: "Forest", Owner: 0, Types: []string{"basic", "land", "forest"}},
		&Card{Name: "Island", Owner: 0, Types: []string{"basic", "land", "island"}},
	)
	reclamCast(t, "Pull Through the Weft", gs)
	hand := map[string]bool{}
	for _, c := range gs.Seats[0].Hand {
		hand[c.Name] = true
	}
	if !hand["Sol Ring"] || !hand["Grizzly Bears"] || hand["Opt"] || len(gs.Seats[0].Hand) != 2 {
		t.Fatalf("hand %v, want Sol Ring and Grizzly Bears", hand)
	}
	lands := 0
	for _, p := range gs.Seats[0].Battlefield {
		if !p.IsLand() {
			t.Fatalf("%s (a nonland permanent card) went to the battlefield", p.Card.Name)
		}
		lands++
		if !p.Tapped {
			t.Fatalf("%s came back untapped", p.Card.Name)
		}
	}
	if lands != 2 {
		t.Fatalf("%d lands returned to the battlefield, want 2", lands)
	}
}
