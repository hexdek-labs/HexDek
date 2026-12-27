package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Verbatim prod row.
const urzaLHAR17Row = `{"name": "Urza, Lord High Artificer", "oracle_text": "When Urza enters, create a 0/0 colorless Construct artifact creature token with \"This token gets +1/+1 for each artifact you control.\"\nTap an untapped artifact you control: Add {U}.\n{5}: Shuffle your library, then exile the top card. Until end of turn, you may play that card without paying its mana cost.", "type_line": "Legendary Creature — Human Artificer", "mana_cost": "{2}{U}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Urza, Lord High Artificer", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [0, 0], "types": ["construct"], "color": ["colorless"], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "when ~ enters, create a 0/0 colorless construct artifact creature token with \"this token gets +1/+1 for each artifact you control.\""}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["tap an untapped artifact you control"]}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "tap an untapped artifact you control: add {u}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{5}", "generic": 5, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["shuffle your library, then exile the top card"], "layer": null}, "timing_restriction": null, "raw": "{5}: shuffle your library, then exile the top card"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "may_play_no_cost", "args": ["eot"], "layer": null}], "layer": null}, "raw": "until end of turn, you may play that card without paying its mana cost"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

// Tape r17 g1604 #268-#273 (and T21-T37): Urza, Lord High Artificer's
// "{5}: Shuffle your library, then exile the top card. Until end of turn,
// you may play that card without paying its mana cost" was activated six
// times and each logged parsed_effect_residual with no exile. The handler
// switched on the activated-ability ordinal while ActivateAbility passes
// the AST index (the ETB trigger is index 0), and it would also have paid
// the {5} a second time.
func TestUrzaR17_FiveExilesTheTopCardAndGrantsAFreePlay(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(urzaLHAR17Row))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Urza, Lord High Artificer")
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 17, 2, "main", "precombat_main"
	urza := addPerm(gs, 2, "Urza, Lord High Artificer", "legendary", "creature", "human", "artificer")
	urza.Card.AST = ast
	urza.Card.BasePower, urza.Card.BaseToughness = 1, 4
	addLibrary(gs, 2, "A", "B", "C", "D", "E")
	fiveIdx := -1
	for i, ab := range ast.Abilities {
		if a, ok := ab.(*gameast.Activated); ok && a.Cost.Mana != nil && len(a.Cost.Mana.Symbols) == 1 && a.Cost.Mana.Symbols[0].Generic == 5 {
			fiveIdx = i
		}
	}
	if fiveIdx < 0 {
		t.Fatal("no {5} ability on the prod row")
	}
	gameengine.AddMana(gs, gs.Seats[2], "C", 5, "probe")
	if err := gameengine.ActivateAbility(gs, 2, urza, fiveIdx, nil); err != nil {
		t.Fatalf("activate {5}: %v", err)
	}
	gameengine.DrainStack(gs)
	if got := len(gs.Seats[2].Exile); got != 1 {
		t.Fatalf("%d cards exiled, want 1", got)
	}
	if got := len(gs.Seats[2].Library); got != 4 {
		t.Fatalf("library %d, want 4", got)
	}
	if gs.ZoneCastGrants[gs.Seats[2].Exile[0]] == nil {
		t.Fatal("the exiled card has no free-play permission")
	}
}
