package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Mirage Mirror through the live dispatcher: the handler paid {2} on top of
// the {2} ActivateAbility already charged, and the AST "copy" node it ran
// afterwards flagged a parser gap (46,392 live obs). Verbatim prod row.
const mirageMirrorRow = `
{"name": "Mirage Mirror", "oracle_text": "{2}: This artifact becomes a copy of target artifact, creature, enchantment, or land until end of turn.", "type_line": "Artifact", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Mirage Mirror", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "becomes_creature_subject", "args": [["copy", "copy of target artifact, creature, enchantment, or land"]], "layer": null}, "timing_restriction": null, "raw": "{2}: this artifact becomes a copy of target artifact, creature, enchantment, or land until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestMirageMirror_LiveActivationCopiesOnceAndPaysOnce(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(mirageMirrorRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Mirage Mirror")
	gs := newGame(t, 2)
	mirror := addPerm(gs, 0, "Mirage Mirror", "artifact")
	mirror.Card.AST = ast
	big := addPerm(gs, 1, "Colossal Dreadmaw", "creature", "dinosaur")
	big.Card.BasePower, big.Card.BaseToughness = 6, 6
	gs.Active = 0
	gs.Seats[0].ManaPool = 2
	idx := -1
	for i, ab := range ast.Abilities {
		if _, ok := ab.(*gameast.Activated); ok {
			idx = i
		}
	}
	if err := gameengine.ActivateAbility(gs, 0, mirror, idx, nil); err != nil {
		t.Fatalf("activate: %v", err)
	}
	gameengine.DrainStack(gs)
	if got := gs.PowerOf(mirror); got != 6 {
		t.Errorf("Mirage Mirror power after copying the 6/6 = %d, want 6 (exactly {2} available)", got)
	}
	if n := mirror.Flags["parser_gap"]; n != 0 {
		t.Errorf("parser_gap flag = %d, want 0", n)
	}
}
