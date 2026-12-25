package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r5 g404 #1373-1378 (and r2 g101 #1933): Life // Death resolved with
// no effect. Its AST is a bare <per-card:life> placeholder. Row generated
// by scripts/export_ast_dataset.py from hexdek.dev oracle text.
const lifeDeathRow = `{"name": "Life // Death", "oracle_text": "All lands you control become 1/1 creatures until end of turn. They're still lands.\nReturn target creature card from your graveyard to the battlefield. You lose life equal to its mana value.", "type_line": "Sorcery // Sorcery", "mana_cost": "{G} // {1}{B}", "cmc": 3, "colors": ["B", "G"], "ast": {"__ast_type__": "CardAST", "name": "Life // Death", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["life"], "layer": null}, "raw": "<per-card:life>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func castLifeDeath(t *testing.T, gs *gameengine.GameState) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(lifeDeathRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Life // Death")
	spell := &gameengine.Card{Name: "Life // Death", Owner: 0, Types: []string{"sorcery"}, CMC: 3, ManaCostString: "{G} // {1}{B}", AST: ast}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, spell)
	for _, c := range []string{"G", "B", "C"} {
		gameengine.AddMana(gs, gs.Seats[0], c, 1, "test")
	}
	if err := gameengine.CastSpell(gs, 0, spell, nil); err != nil {
		t.Fatalf("cast: %v", err)
	}
	gameengine.DrainStack(gs)
}

func TestLifeDeath_DeathReturnsACreatureAndCostsItsManaValue(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	gs.Seats[0].Life = 40
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, &gameengine.Card{Name: "Dead Ogre", Owner: 0, Types: []string{"creature"}, CMC: 3, BasePower: 3, BaseToughness: 3})
	castLifeDeath(t, gs)
	back := false
	for _, p := range gs.Seats[0].Battlefield {
		back = back || p.Card.Name == "Dead Ogre"
	}
	if !back {
		t.Fatal("Death didn't return the creature card")
	}
	if gs.Seats[0].Life != 37 {
		t.Fatalf("life %d, want 37 (lose its mana value)", gs.Seats[0].Life)
	}
}

func TestLifeDeath_LifeAnimatesYourLands(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	forest := addPerm(gs, 0, "Forest", "land", "basic")
	castLifeDeath(t, gs)
	if !gs.HasTypeOf(forest, "creature") || !gs.HasTypeOf(forest, "land") {
		t.Fatal("the land isn't a land creature after Life")
	}
	if gs.PowerOf(forest) != 1 || gs.ToughnessOf(forest) != 1 {
		t.Fatalf("the land is %d/%d, want 1/1", gs.PowerOf(forest), gs.ToughnessOf(forest))
	}
}
