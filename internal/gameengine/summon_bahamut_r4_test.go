package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r4 g303 #1475-1476: Summon: Bahamut's chapter IV ("Mega Flare —
// This creature deals damage equal to the total mana value of other
// permanents you control to each opponent") resolved with no damage: the
// chapter's ability name blocked the residual resolver, and "total mana
// value of other permanents you control" was not a count it knew. Row is
// the verbatim prod ast_dataset.jsonl entry.
const summonBahamutRow = `
{"name": "Summon: Bahamut", "oracle_text": "(As this Saga enters and after your draw step, add a lore counter. Sacrifice after IV.)\nI, II — Destroy up to one target nonland permanent.\nIII — Draw two cards.\nIV — Mega Flare — This creature deals damage equal to the total mana value of other permanents you control to each opponent.\nFlying", "type_line": "Enchantment Creature — Saga Dragon", "mana_cost": "{9}", "cmc": 9.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Summon: Bahamut", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "saga_chapter", "args": [["I", "II"], "destroy up to one target nonland permanent"], "layer": null}, "raw": "i, ii - destroy up to one target nonland permanent"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "saga_chapter", "args": ["III", "draw two cards"], "layer": null}, "raw": "iii - draw two cards"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "saga_chapter", "args": ["IV", "mega flare - this creature deals damage equal to the total mana value of other permanents you control to each opponent"], "layer": null}, "raw": "iv - mega flare - this creature deals damage equal to the total mana value of other permanents you control to each opponent"}, {"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestSummonBahamut_MegaFlare(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(summonBahamutRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Summon: Bahamut")
	if !ok {
		t.Fatal("no AST row")
	}
	gs := NewGameState(3, rand.New(rand.NewSource(14)), nil)
	gs.Turn, gs.Active = 6, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	bahamut := addCreature(gs, 0, "Summon: Bahamut", 9, 9)
	bahamut.Card.Types = []string{"enchantment", "creature", "saga", "dragon"}
	bahamut.Card.CMC = 9
	bahamut.Card.AST = ast
	ring := addCreature(gs, 0, "Sol Ring", 0, 0)
	ring.Card.Types = []string{"artifact"}
	ring.Card.CMC = 1
	giant := addCreature(gs, 0, "Hill Giant", 3, 3)
	giant.Card.CMC = 4
	bahamut.Counters["lore"] = 4
	dispatchGenericSagaChapter(gs, bahamut, 4)
	DrainStack(gs)
	for _, opp := range []int{1, 2} {
		if got := gs.Seats[opp].Life; got != 15 {
			t.Fatalf("seat %d life %d after Mega Flare, want 15 (Sol Ring 1 + Hill Giant 4)", opp, got)
		}
	}
	if gs.Seats[0].Life != 20 {
		t.Fatalf("controller took damage: life %d", gs.Seats[0].Life)
	}
}
