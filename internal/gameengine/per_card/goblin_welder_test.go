package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r11 g1002 #165 / g1004 #85: Goblin Welder's {T} ability resolved as
// parsed_effect_residual every upkeep and swapped nothing. Verbatim prod
// row.
const goblinWelderRow = `{"name": "Goblin Welder", "oracle_text": "{T}: Choose target artifact a player controls and target artifact card in that player's graveyard. If both targets are still legal as this ability resolves, that player simultaneously sacrifices the artifact and returns the artifact card to the battlefield.", "type_line": "Creature — Goblin Artificer", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Goblin Welder", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["choose target artifact a player controls and target artifact card in that player's graveyard"], "layer": null}, "timing_restriction": null, "raw": "{t}: choose target artifact a player controls and target artifact card in that player's graveyard"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["both targets are still legal as this ability resolves", "that player simultaneously sacrifices the artifact and returns the artifact card to the battlefield"], "layer": null}, "raw": "if both targets are still legal as this ability resolves, that player simultaneously sacrifices the artifact and returns the artifact card to the battlefield"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func goblinWelderGame(t *testing.T) (*gameengine.GameState, *gameengine.Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(goblinWelderRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Goblin Welder")
	if !ok {
		t.Fatal("no Goblin Welder row")
	}
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 13, 2, "main", "precombat_main"
	welder := addPerm(gs, 2, "Goblin Welder", "creature", "goblin", "artifacer")
	welder.Card.AST = ast
	return gs, welder
}

func TestGoblinWelder_SwapsOwnCheapArtifactForGraveyardBomb(t *testing.T) {
	gs, welder := goblinWelderGame(t)
	signet := addPerm(gs, 2, "Arcane Signet", "artifact")
	signet.Card.CMC = 2
	bomb := &gameengine.Card{Name: "Wurmcoil Engine", Owner: 2, Types: []string{"artifact", "creature"}, CMC: 6,
		ManaCostString: "{6}", BasePower: 6, BaseToughness: 6}
	gs.Seats[2].Graveyard = append(gs.Seats[2].Graveyard, bomb)
	if err := gameengine.ActivateAbility(gs, 2, welder, 0, nil); err != nil {
		t.Fatal(err)
	}
	gameengine.DrainStack(gs)
	onBF := func(name string) bool {
		for _, p := range gs.Seats[2].Battlefield {
			if p.Card.Name == name {
				return true
			}
		}
		return false
	}
	if onBF("Arcane Signet") {
		t.Fatal("Arcane Signet was not sacrificed")
	}
	if !onBF("Wurmcoil Engine") {
		t.Fatal("Wurmcoil Engine was not returned to the battlefield")
	}
	inGY := false
	for _, c := range gs.Seats[2].Graveyard {
		if c.Name == "Arcane Signet" {
			inGY = true
		}
	}
	if !inGY {
		t.Fatal("the sacrificed Signet is not in its owner's graveyard")
	}
}

func TestGoblinWelder_NoGainNoSwap(t *testing.T) {
	gs, welder := goblinWelderGame(t)
	big := addPerm(gs, 2, "Big Relic", "artifact")
	big.Card.CMC = 6
	small := &gameengine.Card{Name: "Small Relic", Owner: 2, Types: []string{"artifact"}, CMC: 1, ManaCostString: "{1}"}
	gs.Seats[2].Graveyard = append(gs.Seats[2].Graveyard, small)
	if err := gameengine.ActivateAbility(gs, 2, welder, 0, nil); err != nil {
		t.Fatal(err)
	}
	gameengine.DrainStack(gs)
	for _, p := range gs.Seats[2].Battlefield {
		if p.Card.Name == "Small Relic" {
			t.Fatal("swapped a mana value 6 artifact for a mana value 1 card")
		}
	}
}
