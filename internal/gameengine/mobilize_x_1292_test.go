package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1292 — Avenger of the Fallen: "Mobilize X, where X is the number of
// creature cards in your graveyard." The numeric keyword parse couldn't
// read X and fell back to the card's mana value (3). Row is the verbatim
// prod ast_dataset.jsonl entry (2026-12-23 export).
const avengerOfTheFallenRow = `{"name": "Avenger of the Fallen", "oracle_text": "Deathtouch\nMobilize X, where X is the number of creature cards in your graveyard. (Whenever this creature attacks, create X tapped and attacking 1/1 red Warrior creature tokens. Sacrifice them at the beginning of the next end step.)", "type_line": "Creature — Human Warrior", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Avenger of the Fallen", "abilities": [{"__ast_type__": "Keyword", "name": "deathtouch", "args": [], "raw": "deathtouch"}, {"__ast_type__": "Keyword", "name": "mobilize", "args": ["x, where x is the number of creature cards in your graveyard"], "raw": "mobilize x, where x is the number of creature cards in your graveyard"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestMobilizeX_AvengerCountsCreatureCardsInGraveyard(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(avengerOfTheFallenRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Avenger of the Fallen")
	for _, tc := range []struct{ creatures, want int }{{5, 5}, {0, 0}} {
		gs := sbGame(t)
		av := addBattlefieldWithAST(gs, 0, "Avenger of the Fallen", 2, 4, ast, "creature", "elemental", "warrior")
		av.Card.CMC = 3
		for i := 0; i < tc.creatures; i++ {
			gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, &Card{Name: "Bear", Owner: 0, Types: []string{"creature"}})
		}
		gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, &Card{Name: "Bolt", Owner: 0, Types: []string{"instant"}})
		SetAttackerDefender(av, 1)
		before := len(gs.Seats[0].Battlefield)
		ApplyMobilize(gs, av, 0)
		if got := len(gs.Seats[0].Battlefield) - before; got != tc.want {
			t.Errorf("%d creature cards in graveyard: %d Warriors, want %d", tc.creatures, got, tc.want)
		}
	}
}
