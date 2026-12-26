package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r14 g1303 #1669, #1983: Graf Harvest's "Zombies you control have
// menace" (a bare parsed_tail) was never granted, so S2 single-blocked the
// Zombies. Verbatim prod row.
const grafHarvestRow = `{"name": "Graf Harvest", "oracle_text": "Zombies you control have menace. (They can't be blocked except by two or more creatures.)\n{3}{B}, Exile a creature card from your graveyard: Create a 2/2 black Zombie creature token.", "type_line": "Enchantment", "mana_cost": "{B}", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Graf Harvest", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["zombies you control have menace"], "layer": null}, "raw": "zombies you control have menace"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{3}", "generic": 3, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["exile a creature card from your graveyard"]}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [2, 2], "types": ["black", "zombie"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "{3}{b}, exile a creature card from your graveyard: create a 2/2 black zombie creature token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestGrafHarvest_ZombiesYouControlHaveMenace(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(grafHarvestRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Graf Harvest")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 39, 1, "main", "precombat_main"
	graf := addBattlefield(gs, 1, "Graf Harvest", 0, 0, "enchantment")
	graf.Card.AST = ast
	RegisterContinuousEffectsForPermanent(gs, graf)
	zombie := addBattlefield(gs, 1, "Zombie Token", 2, 2, "token", "creature", "zombie")
	bear := addBattlefield(gs, 1, "Bear", 2, 2, "creature", "bear")
	oppZombie := addBattlefield(gs, 2, "Opposing Zombie", 2, 2, "creature", "zombie")
	gs.InvalidateCharacteristicsCache()
	if !gs.HasKeywordOf(zombie, "menace") {
		t.Fatal("Graf Harvest's Zombie token has no menace")
	}
	if gs.HasKeywordOf(bear, "menace") {
		t.Fatal("a non-Zombie got menace")
	}
	if gs.HasKeywordOf(oppZombie, "menace") {
		t.Fatal("another player's Zombie got menace")
	}
	// A lone blocker can't block it (CR 702.111b).
	blocker := addBattlefield(gs, 2, "Lone Blocker", 3, 3, "creature")
	setPermFlag(zombie, flagAttacking, true)
	got := DeclareBlockers(gs, []*Permanent{zombie}, 2)
	for _, b := range got[zombie] {
		if b == blocker && len(got[zombie]) == 1 {
			t.Fatal("the menace Zombie was blocked by a single creature")
		}
	}
}
