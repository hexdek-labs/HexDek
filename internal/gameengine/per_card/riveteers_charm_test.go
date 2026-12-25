package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1473 (tape r4 g304): Riveteers Charm resolved with no mode and no
// effect — its AST is a <long-tail:riveteers_charm> placeholder with no
// handler. Row is the verbatim prod ast_dataset.jsonl entry.
const riveteersCharmRow = `{"name": "Riveteers Charm", "oracle_text": "Choose one —\n• Target opponent sacrifices a creature or planeswalker they control with the greatest mana value among creatures and planeswalkers they control.\n• Exile the top three cards of your library. Until your next end step, you may play those cards.\n• Exile target player's graveyard.", "type_line": "Instant", "mana_cost": "{B}{R}{G}", "cmc": 3.0, "colors": ["B", "G", "R"], "ast": {"__ast_type__": "CardAST", "name": "Riveteers Charm", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["riveteers_charm"], "layer": null}, "raw": "<long-tail:riveteers_charm>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func castRiveteersCharm(t *testing.T, gs *gameengine.GameState) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(riveteersCharmRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Riveteers Charm")
	spell := &gameengine.Card{Name: "Riveteers Charm", Owner: 0, Types: []string{"instant"}, CMC: 3, ManaCostString: "{B}{R}{G}", AST: ast}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, spell)
	for _, c := range []string{"B", "R", "G"} {
		gameengine.AddMana(gs, gs.Seats[0], c, 1, "test")
	}
	if err := gameengine.CastSpell(gs, 0, spell, nil); err != nil {
		t.Fatalf("cast Riveteers Charm: %v", err)
	}
	gameengine.DrainStack(gs)
}

func TestRiveteersCharm_EdictsTheBiggestCreature(t *testing.T) {
	gs := newGame(t, 2)
	gs.Phase, gs.Step = "main", "precombat_main"
	big := addPerm(gs, 1, "Big Dragon", "creature")
	big.Card.CMC, big.Card.ManaCostString, big.Card.BaseToughness = 6, "{4}{R}{R}", 6
	small := addPerm(gs, 1, "Llanowar Elves", "creature")
	small.Card.CMC, small.Card.ManaCostString, small.Card.BaseToughness = 1, "{G}", 1
	castRiveteersCharm(t, gs)
	for _, p := range gs.Seats[1].Battlefield {
		if p == big {
			t.Fatal("Riveteers Charm left the opponent's greatest-mana-value creature")
		}
	}
	kept := false
	for _, p := range gs.Seats[1].Battlefield {
		kept = kept || p == small
	}
	if !kept {
		t.Fatal("Riveteers Charm sacrificed more than the greatest-mana-value creature")
	}
}

func TestRiveteersCharm_ExilesAStockedGraveyard(t *testing.T) {
	gs := newGame(t, 2)
	gs.Phase, gs.Step = "main", "precombat_main"
	for i := 0; i < 6; i++ {
		gs.Seats[1].Graveyard = append(gs.Seats[1].Graveyard, &gameengine.Card{Name: "Junk", Owner: 1, Types: []string{"instant"}})
	}
	castRiveteersCharm(t, gs)
	if len(gs.Seats[1].Graveyard) != 0 {
		t.Fatalf("opponent graveyard has %d cards, want 0 (exiled)", len(gs.Seats[1].Graveyard))
	}
}

func TestRiveteersCharm_ImpulsesThreeOtherwise(t *testing.T) {
	gs := newGame(t, 2)
	gs.Phase, gs.Step = "main", "precombat_main"
	addLibrary(gs, 0, "A", "B", "C", "D")
	castRiveteersCharm(t, gs)
	if len(gs.Seats[0].Library) != 1 {
		t.Fatalf("library %d, want 1 (top three exiled)", len(gs.Seats[0].Library))
	}
	granted := 0
	for _, c := range gs.Seats[0].Exile {
		if gameengine.GetZoneCastGrant(gs, c) != nil {
			granted++
		}
	}
	if granted != 3 {
		t.Fatalf("%d exiled cards playable, want 3", granted)
	}
}
