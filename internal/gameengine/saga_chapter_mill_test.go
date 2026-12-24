package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Saga chapters export as raw text resolved by resolveResidualByText,
// which had no "mill N cards" arm: Awaken the Honored Dead's chapter II
// did nothing (tape r3 g203 #1579-#1580, library stayed at 73). The row is
// the verbatim prod ast_dataset.jsonl entry.
const sagaMillRow = `{"name": "Awaken the Honored Dead", "oracle_text": "(As this Saga enters and after your draw step, add a lore counter. Sacrifice after III.)\nI — Destroy target nonland permanent.\nII — Mill three cards.\nIII — You may discard a card. When you do, return target creature or land card from your graveyard to your hand.", "type_line": "Enchantment — Saga", "mana_cost": "{B}{G}{U}", "cmc": 3.0, "colors": ["B", "G", "U"], "ast": {"__ast_type__": "CardAST", "name": "Awaken the Honored Dead", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "saga_chapter", "args": ["I", "destroy target nonland permanent"], "layer": null}, "raw": "i - destroy target nonland permanent"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "saga_chapter", "args": ["II", "mill three cards"], "layer": null}, "raw": "ii - mill three cards"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "saga_chapter", "args": ["III", "you may discard a card"], "layer": null}, "raw": "iii - you may discard a card"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "saga_chapter", "args": ["III", "when you do, return target creature or land card from your graveyard to your hand"], "layer": null}, "raw": "iii - when you do, return target creature or land card from your graveyard to your hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestSagaMill_AwakenTheHonoredDeadChapterTwoMillsThree(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(sagaMillRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Awaken the Honored Dead")
	gs := sbGame(t)
	gs.Seats[0].Library = append(gs.Seats[0].Library, &Card{Name: "lib4", Owner: 0}, &Card{Name: "lib5", Owner: 0})
	saga := addBattlefieldWithAST(gs, 0, "Awaken the Honored Dead", 0, 0, ast, "enchantment", "saga")
	saga.Counters["lore"] = 1
	before := len(gs.Seats[0].Library)
	AddLoreCounters(gs, saga, 1)
	if got := before - len(gs.Seats[0].Library); got != 3 {
		t.Errorf("chapter II milled %d cards, want 3", got)
	}
	if got := len(gs.Seats[0].Graveyard); got != 3 {
		t.Errorf("graveyard has %d cards after chapter II, want 3", got)
	}
}

func TestSagaMill_CompoundBodyIsNotHalfResolved(t *testing.T) {
	gs := sbGame(t)
	src := addBattlefield(gs, 0, "Probe Saga", 0, 0, "enchantment", "saga")
	if SelfMillFromTail(gs, src, "mill two cards, then draw a card") {
		t.Errorf("a compound body was matched as a plain mill")
	}
	if len(gs.Seats[0].Graveyard) != 0 {
		t.Errorf("compound body milled cards")
	}
}
