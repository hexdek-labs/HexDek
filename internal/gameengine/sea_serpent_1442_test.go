package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1442: "This creature can't attack unless defending player controls an
// Island" (Sea Serpent and ~30 others) was read by nothing. Row is the
// verbatim prod ast_dataset.jsonl entry.
const seaSerpentRows = `
{"name": "Sea Serpent", "oracle_text": "This creature can't attack unless defending player controls an Island.\nWhen you control no Islands, sacrifice this creature.", "type_line": "Creature — Serpent", "mana_cost": "{5}{U}", "cmc": 6.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Sea Serpent", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["conditional_attack", "this creature can't attack unless"], "layer": null}, "raw": "this creature can't attack unless defending player controls an island"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["commitment-sac if no islands"], "layer": null}], "layer": null}, "raw": "when you control no islands, sacrifice this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func seaSerpentGame(t *testing.T) (*GameState, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(seaSerpentRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Sea Serpent")
	if !ok {
		t.Fatal("no AST row")
	}
	gs := NewGameState(3, rand.New(rand.NewSource(29)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "combat", "declare_attackers"
	serpent := addBattlefieldWithAST(gs, 0, "Sea Serpent", 5, 5, ast, "creature", "serpent")
	return gs, serpent
}

func TestSeaSerpent_CantAttackWithoutADefenderIsland(t *testing.T) {
	gs, serpent := seaSerpentGame(t)
	addBattlefield(gs, 1, "Mountain", 0, 0, "land", "mountain")
	if canAttackGS(gs, serpent) {
		t.Error("Sea Serpent can attack though no opponent controls an Island")
	}
	if got := DeclareAttackers(gs, 0); len(got) != 0 {
		t.Errorf("Sea Serpent attacked with no Island on the other side (%d attackers)", len(got))
	}
}

func TestSeaSerpent_AttacksOnlyTheIslandPlayer(t *testing.T) {
	gs, serpent := seaSerpentGame(t)
	addBattlefield(gs, 1, "Mountain", 0, 0, "land", "mountain")
	addBattlefield(gs, 2, "Island", 0, 0, "land", "island")
	if !canAttackGS(gs, serpent) {
		t.Fatal("Sea Serpent can't attack though an opponent controls an Island")
	}
	got := DeclareAttackers(gs, 0)
	if len(got) != 1 {
		t.Fatalf("%d attackers declared, want Sea Serpent", len(got))
	}
	if def, _ := AttackerDefender(serpent); def != 2 {
		t.Errorf("Sea Serpent attacked seat %d, want seat 2 (the Island player)", def)
	}
}
