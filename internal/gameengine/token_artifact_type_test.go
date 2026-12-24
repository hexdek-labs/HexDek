package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "create a 1/1 colorless Thopter artifact creature token" exports with
// types [thopter] and no "artifact", so the token was not an artifact
// (Pinnacle Emissary's Drones in tape r3 g206 #609 made Gimbal count X=2
// instead of 3). Rows are verbatim prod ast_dataset.jsonl entries.
const tokenArtifactRows = `
{"name": "Nimble Thopterist", "oracle_text": "When this creature enters, create a 1/1 colorless Thopter artifact creature token with flying.", "type_line": "Creature — Vedalken Artificer", "mana_cost": "{3}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Nimble Thopterist", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["thopter"], "color": ["colorless"], "keywords": ["flying"], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, create a 1/1 colorless thopter artifact creature token with flying"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Pinnacle Emissary", "oracle_text": "Whenever you cast an artifact spell, create a 1/1 colorless Drone artifact creature token with flying and \"This token can block only creatures with flying.\"\nWarp {U/R} (You may cast this card from your hand for its warp cost. Exile this creature at the beginning of the next end step, then you may cast it from exile on a later turn.)", "type_line": "Artifact Creature — Robot", "mana_cost": "{1}{U}{R}", "cmc": 3.0, "colors": ["R", "U"], "ast": {"__ast_type__": "CardAST", "name": "Pinnacle Emissary", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["drone"], "color": ["colorless"], "keywords": ["flying"], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast an artifact spell, create a 1/1 colorless drone artifact creature token with flying and \"this token can block only creatures with flying.\""}, {"__ast_type__": "Keyword", "name": "warp", "args": ["{u/r}"], "raw": "warp {u/r}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func tokenArtifactAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(tokenArtifactRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return ast
}

func TestTokenArtifactType_NimbleThopteristMakesArtifactThopter(t *testing.T) {
	gs := sbGame(t)
	card := &Card{Name: "Nimble Thopterist", Owner: 0, Types: []string{"creature", "vedalken", "artificer"},
		ManaCostString: "{2}{U}", CMC: 3, BasePower: 1, BaseToughness: 3, AST: tokenArtifactAST(t, "Nimble Thopterist")}
	sbCast(t, gs, card, 3)
	var tok *Permanent
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() {
			tok = p
		}
	}
	if tok == nil {
		t.Fatal("no Thopter token was created")
	}
	if !tok.IsArtifact() {
		t.Errorf("Thopter token types %v: it is an artifact creature token", tok.Card.Types)
	}
	if !tok.IsCreature() {
		t.Errorf("Thopter token types %v: it is a creature", tok.Card.Types)
	}
}

func TestTokenArtifactType_PinnacleEmissaryDroneIsArtifact(t *testing.T) {
	ast := tokenArtifactAST(t, "Pinnacle Emissary")
	ct := ast.Abilities[0].(*gameast.Triggered).Effect.(*gameast.CreateToken)
	found := false
	for _, ty := range ct.Types {
		if ty == "artifact" {
			found = true
		}
	}
	if !found {
		t.Errorf("Pinnacle Emissary's Drone token types %v: missing artifact", ct.Types)
	}
}
