package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r8 g703/g704: Sin, Spira's Punishment's token copies were hand-built
// cards with only P/T, types and colors, named "<card> Token". The Summon:
// Titan Token entered with no lore counter and its chapters did nothing,
// the Icetill Explorer Token's landfall never triggered, and Culling Ritual
// destroyed a Necropolis Fiend Token as a mana value 0 permanent. Rows are
// the verbatim prod ast_dataset.jsonl entries.
const sinCopyRows = `
{"name": "Summon: Titan", "oracle_text": "(As this Saga enters and after your draw step, add a lore counter. Sacrifice after III.)\nI — Mill five cards.\nII — Return all land cards from your graveyard to the battlefield tapped.\nIII — Until end of turn, another target creature you control gains trample and gets +X/+X, where X is the number of lands you control.\nReach, trample", "type_line": "Enchantment Creature — Saga Giant", "mana_cost": "{3}{G}{G}", "cmc": 5.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Summon: Titan", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "saga_chapter", "args": ["I", "mill five cards"], "layer": null}, "raw": "i - mill five cards"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "saga_chapter", "args": ["II", "return all land cards from your graveyard to the battlefield tapped"], "layer": null}, "raw": "ii - return all land cards from your graveyard to the battlefield tapped"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "saga_chapter", "args": ["III", "until end of turn, another target creature you control gains trample and gets +x/+x, where x is the number of lands you control"], "layer": null}, "raw": "iii - until end of turn, another target creature you control gains trample and gets +x/+x, where x is the number of lands you control"}, {"__ast_type__": "Keyword", "name": "reach", "args": [], "raw": "reach"}, {"__ast_type__": "Keyword", "name": "trample", "args": [], "raw": "trample"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func sinCopyCard(t *testing.T, name string, cmc int, types ...string) *gameengine.Card {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(sinCopyRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	return &gameengine.Card{Name: name, Owner: 0, AST: ast, Types: types, CMC: cmc, BasePower: 3, BaseToughness: 3}
}

func TestSin_TokenCopyIsAFullCopyOfTheCard(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	titan := sinCopyCard(t, "Summon: Titan", 6, "enchantment", "creature", "saga", "giant")
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, titan)
	for i := 0; i < 8; i++ {
		addLibrary(gs, 0, "L")
	}
	sin := addPerm(gs, 0, "Sin, Spira's Punishment", "creature", "legendary")
	sinSpirasPunishmentETB(gs, sin)
	gameengine.DrainStack(gs)
	var tok *gameengine.Permanent
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() {
			tok = p
		}
	}
	if tok == nil {
		t.Fatal("no token copy was created")
	}
	if tok.Card.DisplayName() != "Summon: Titan" {
		t.Fatalf("token is named %q, want Summon: Titan", tok.Card.DisplayName())
	}
	if tok.Card.AST == nil || tok.Card.CMC != 6 {
		t.Fatalf("token copy has AST=%v CMC=%d, want the card's abilities and mana value 6", tok.Card.AST != nil, tok.Card.CMC)
	}
	if !tok.Tapped {
		t.Fatal("token copy entered untapped")
	}
	if tok.Counters["lore"] != 1 {
		t.Fatalf("Saga token copy has %d lore counters, want 1", tok.Counters["lore"])
	}
	if got := len(gs.Seats[0].Library); got != 3 {
		t.Fatalf("library %d, want 3: chapter I (mill five) should have resolved", got)
	}
}
