package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1429: Serra's Emissary ("As this creature enters, choose a card type.
// You and creatures you control have protection from the chosen card
// type.") chose nothing (choose["type","card"] had no case) and its
// protection static was never registered. Row is the verbatim prod
// ast_dataset.jsonl entry.
const serrasEmissaryRow = `
{"name": "Serra's Emissary", "oracle_text": "Flying\nAs this creature enters, choose a card type.\nYou and creatures you control have protection from the chosen card type.", "type_line": "Creature — Angel", "mana_cost": "{4}{W}{W}{W}", "cmc": 7.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Serra's Emissary", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose", "args": ["type", "card"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this creature enters, choose a card type"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["you and creatures you control have protection from the chosen card type"], "layer": null}, "raw": "you and creatures you control have protection from the chosen card type"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestSerrasEmissary_ChoosesTypeAndProtects(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(serrasEmissaryRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Serra's Emissary")
	if !ok {
		t.Fatal("no AST row")
	}
	gs := NewGameState(2, rand.New(rand.NewSource(6)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	ogre := addCreature(gs, 1, "Hill Giant", 3, 3)
	addCreature(gs, 1, "Grizzly Bears", 2, 2)
	bear := addCreature(gs, 0, "Elite Vanguard", 2, 1)
	emissary := addCreature(gs, 0, "Serra's Emissary", 4, 4)
	emissary.Card.AST = ast
	FirePermanentETBTriggers(gs, emissary)
	DrainStack(gs)
	gs.InvalidateCharacteristicsCache()

	if emissary.ChosenCardType != "creature" {
		t.Fatalf("chosen card type %q against a creature board, want creature", emissary.ChosenCardType)
	}
	for _, p := range []*Permanent{bear, emissary} {
		_, types, _ := protectionProfileGS(gs, p)
		if _, ok := types["creature"]; !ok {
			t.Fatalf("%s lacks protection from creatures", p.Card.Name)
		}
	}
	if !attackerHasProtectionFromGS(gs, bear, ogre) {
		t.Fatal("an opponent's creature is not stopped by the granted protection")
	}
	_, oppTypes, _ := protectionProfileGS(gs, ogre)
	if _, ok := oppTypes["creature"]; ok {
		t.Fatal("the opponent's creature got the protection too")
	}
	if emissary.Flags["parser_gap"] != 0 {
		t.Fatalf("parser_gap=%d", emissary.Flags["parser_gap"])
	}
}
