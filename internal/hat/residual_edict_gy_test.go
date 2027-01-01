package hat

// Kaya's Guile's modes "each opponent sacrifices a creature of their
// choice" and "exile all opponents' graveyards" (and the same clauses on
// other text-bodied cards) did nothing: the residual text dispatcher knew
// "that player sacrifices ..." but not the group edict, and no
// whole-graveyard exile. Live row; four seats, opponents in seats 1-3.

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

func TestResidual_KayasGuileAllFourModes(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(kayaRow))
	if err != nil {
		t.Fatal(err)
	}
	gs := modeSetGame(t, &GreedyHat{})
	o2 := modeSetPerm(gs, 2, "Ogre", []string{"creature", "ogre"}, 3, 3)
	o3 := modeSetPerm(gs, 3, "Troll", []string{"creature", "troll"}, 2, 2)
	gs.Seats[1].Graveyard = append(gs.Seats[1].Graveyard, &gameengine.Card{Name: "Bones", Owner: 1, Types: []string{"creature"}})
	gs.Seats[3].Graveyard = append(gs.Seats[3].Graveyard, &gameengine.Card{Name: "Dust", Owner: 3, Types: []string{"instant"}})
	life := gs.Seats[0].Life
	gameengine.AddMana(gs, gs.Seats[0], "W", 1, "test")
	gameengine.AddMana(gs, gs.Seats[0], "B", 1, "test")
	gameengine.AddMana(gs, gs.Seats[0], "C", 4, "test")
	modeSetCast(t, gs, corpus, "Kaya's Guile", "{1}{W}{B}", 3, []string{"instant"})
	if modeSetOnBF(gs, o2) || modeSetOnBF(gs, o3) {
		t.Errorf("each opponent did not sacrifice a creature (ogre alive=%v, troll alive=%v)", modeSetOnBF(gs, o2), modeSetOnBF(gs, o3))
	}
	if n := len(gs.Seats[1].Graveyard) + len(gs.Seats[3].Graveyard); n != 0 {
		t.Errorf("%d cards left in opponents' graveyards, want them exiled", n)
	}
	if got := gs.Seats[0].Life - life; got != 4 {
		t.Errorf("gained %d life, want 4", got)
	}
}

const kayaRow = `{"name": "Kaya's Guile", "oracle_text": "Choose two —\n• Each opponent sacrifices a creature of their choice.\n• Exile all opponents' graveyards.\n• Create a 1/1 white and black Spirit creature token with flying.\n• You gain 4 life.\nEntwine {3} (Choose all if you pay the entwine cost.)", "type_line": "Instant", "mana_cost": "{1}{W}{B}", "cmc": 3.0, "colors": ["B", "W"], "ast": {"__ast_type__": "CardAST", "name": "Kaya's Guile", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["choose two — • each opponent sacrifices a creature of their choice. ; • exile all opponents' graveyards. ; • create a 1/1 white and black spirit creature token with flying. ; • you gain 4 life"], "layer": null}, "raw": "choose two — • each opponent sacrifices a creature of their choice. ; • exile all opponents' graveyards. ; • create a 1/1 white and black spirit creature token with flying. ; • you gain 4 life"}, {"__ast_type__": "Keyword", "name": "entwine", "args": ["{3}"], "raw": "entwine {3}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
