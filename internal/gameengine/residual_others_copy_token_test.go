package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Fractured Identity: "Exile target nonland permanent. Each player other
// than its controller creates a token that's a copy of it." Row from a
// candidate export (its per-card placeholder removed); 4 seats.
const fracturedRows = `
{"name": "Fractured Identity", "oracle_text": "Exile target nonland permanent. Each player other than its controller creates a token that's a copy of it.", "type_line": "Sorcery", "mana_cost": "{3}{W}{U}", "cmc": 5.0, "colors": ["U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Fractured Identity", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "permanent", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["non-land"]}, "until": null, "face_down": false}], "layer": null}, "raw": "exile target nonland permanent"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["each player other than its controller creates a token that's a copy of it"], "layer": null}], "layer": null}, "raw": "each player other than its controller creates a token that's a copy of it"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestOthersCopyToken_FracturedIdentity(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(fracturedRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Fractured Identity")
	gs := NewGameState(4, rand.New(rand.NewSource(181)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	giant := addBattlefield(gs, 1, "Hill Giant", 3, 3, "creature", "giant")
	card := &Card{Name: "Fractured Identity", Owner: 0, Types: []string{"sorcery"}, AST: ast}
	PushStackItem(gs, &StackItem{Controller: 0, Card: card, Kind: "spell", Effect: CollectSpellEffectOf(card),
		Targets: []Target{{Kind: TargetKindPermanent, Permanent: giant, Seat: 1}}})
	ResolveStackTop(gs)
	DrainStack(gs)
	if permanentOnBattlefield(gs, giant) {
		t.Fatal("the Giant is exiled")
	}
	for seat := 0; seat < 4; seat++ {
		n := 0
		for _, p := range gs.Seats[seat].Battlefield {
			if p.IsToken() && p.Card.DisplayName() == "Hill Giant" {
				n++
			}
		}
		want := 1
		if seat == 1 {
			want = 0
		}
		if n != want {
			t.Fatalf("seat %d has %d Hill Giant tokens, want %d (everyone but its controller)", seat, n, want)
		}
	}
}
