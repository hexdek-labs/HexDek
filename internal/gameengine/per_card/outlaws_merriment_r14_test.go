package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Verbatim prod row.
const outlawsMerrimentR14Row = `{"name": "Outlaws' Merriment", "oracle_text": "At the beginning of your upkeep, choose one at random. Create a red and white creature token with those characteristics.\n• 3/1 Human Warrior with trample and haste.\n• 2/1 Human Cleric with lifelink and haste.\n• 1/2 Human Rogue with haste and \"When this token enters, it deals 1 damage to any target.\"", "type_line": "Enchantment", "mana_cost": "{1}{R}{W}{W}", "cmc": 4.0, "colors": ["R", "W"], "ast": {"__ast_type__": "CardAST", "name": "Outlaws' Merriment", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["outlaws_merriment"], "layer": null}, "raw": "<long-tail:outlaws_merriment>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

// Tape r14 g1305 (and r16 g1502): Outlaws' Merriment sat on S0's
// battlefield from T26 and no upkeep trigger or token ever appeared. It
// is a <long-tail> placeholder with no handler.
func TestOutlawsMerrimentR14_MakesATokenInYourUpkeepOnly(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(outlawsMerrimentR14Row))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Outlaws' Merriment")
	gs := newGame(t, 4)
	om := addPerm(gs, 0, "Outlaws' Merriment", "enchantment")
	om.Card.AST = ast
	tokens := func() int {
		n := 0
		for _, p := range gs.Seats[0].Battlefield {
			if p.IsToken() && gameengine.CardIsCreatureType(p.Card, "human") {
				n++
			}
		}
		return n
	}
	gs.Turn, gs.Active, gs.Phase, gs.Step = 29, 1, "beginning", "upkeep"
	gameengine.FirePhaseTriggers(gs, "beginning", "upkeep")
	gameengine.DrainStack(gs)
	if got := tokens(); got != 0 {
		t.Fatalf("%d tokens after an opponent's upkeep, want 0", got)
	}
	gs.Turn, gs.Active = 30, 0
	gameengine.FirePhaseTriggers(gs, "beginning", "upkeep")
	gameengine.DrainStack(gs)
	if got := tokens(); got != 1 {
		t.Fatalf("%d Human tokens after S0's upkeep, want 1", got)
	}
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() && !gs.HasKeywordOf(p, "haste") {
			t.Fatalf("%s lacks haste (all three modes have haste)", p.Card.Name)
		}
	}
}
