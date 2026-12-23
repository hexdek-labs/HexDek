package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Ancient Tomb through the live dispatcher: {C}{C} AND 2 damage, once.
// Verbatim prod ast_dataset.jsonl row (export 2026-10-16).
const ancientTombRow = `
{"name": "Ancient Tomb", "oracle_text": "{T}: Add {C}{C}. This land deals 2 damage to you.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Ancient Tomb", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}{c}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_damage", "args": [2], "layer": null}, "raw": "this land deals 2 damage to you"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestAncientTomb_LiveTapAddsTwoAndDealsTwo(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(ancientTombRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Ancient Tomb")
	gs := newGame(t, 2)
	tomb := addPerm(gs, 0, "Ancient Tomb", "land")
	tomb.Card.AST = ast
	gs.Active = 0
	idx := -1
	for i, ab := range ast.Abilities {
		if _, ok := ab.(*gameast.Activated); ok {
			idx = i
			break
		}
	}
	life := gs.Seats[0].Life
	if err := gameengine.ActivateAbility(gs, 0, tomb, idx, nil); err != nil {
		t.Fatal(err)
	}
	if got := gs.Seats[0].ManaPool; got != 2 {
		t.Errorf("mana after tapping Ancient Tomb = %d, want 2", got)
	}
	if got := life - gs.Seats[0].Life; got != 2 {
		t.Errorf("Ancient Tomb dealt %d damage to its controller, want 2", got)
	}
	if !tomb.Tapped {
		t.Errorf("Ancient Tomb should be tapped")
	}
}
