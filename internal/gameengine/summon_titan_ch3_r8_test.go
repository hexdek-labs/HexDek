package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r8 g703 #565-#566: Summon: Titan's chapter III ("Until end of turn,
// another target creature you control gains trample and gets +X/+X, where
// X is the number of lands you control") logged saga_chapter_generic
// resolved=false. The residual P/T matcher read "another target creature
// you control gains trample and" as the subject of "gets +x/+x". Row is
// the verbatim prod ast_dataset.jsonl entry.
const summonTitanRow = `{"name": "Summon: Titan", "oracle_text": "(As this Saga enters and after your draw step, add a lore counter. Sacrifice after III.)\nI — Mill five cards.\nII — Return all land cards from your graveyard to the battlefield tapped.\nIII — Until end of turn, another target creature you control gains trample and gets +X/+X, where X is the number of lands you control.\nReach, trample", "type_line": "Enchantment Creature — Saga Giant", "mana_cost": "{3}{G}{G}", "cmc": 5.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Summon: Titan", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "saga_chapter", "args": ["I", "mill five cards"], "layer": null}, "raw": "i - mill five cards"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "saga_chapter", "args": ["II", "return all land cards from your graveyard to the battlefield tapped"], "layer": null}, "raw": "ii - return all land cards from your graveyard to the battlefield tapped"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "saga_chapter", "args": ["III", "until end of turn, another target creature you control gains trample and gets +x/+x, where x is the number of lands you control"], "layer": null}, "raw": "iii - until end of turn, another target creature you control gains trample and gets +x/+x, where x is the number of lands you control"}, {"__ast_type__": "Keyword", "name": "reach", "args": [], "raw": "reach"}, {"__ast_type__": "Keyword", "name": "trample", "args": [], "raw": "trample"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestSummonTitan_ChapterIIIPumpsAnotherCreature(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(summonTitanRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Summon: Titan")
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	titan := addBattlefield(gs, 0, "Summon: Titan", 7, 7, "enchantment", "creature", "saga", "giant")
	titan.Card.AST = ast
	bear := addBattlefield(gs, 0, "Bear", 2, 2, "creature")
	for i := 0; i < 3; i++ {
		addBattlefield(gs, 0, "Forest", 0, 0, "land")
	}
	dispatchGenericSagaChapter(gs, titan, 3)
	DrainStack(gs)
	if got := gs.PowerOf(bear); got != 5 {
		t.Fatalf("Bear power %d, want 5 (+3/+3 for three lands)", got)
	}
	if !gs.HasKeywordOf(bear, "trample") {
		t.Fatal("Bear didn't gain trample")
	}
	if got := gs.PowerOf(titan); got != 7 {
		t.Fatalf("Summon: Titan pumped itself (power %d); the target is another creature", got)
	}
}
