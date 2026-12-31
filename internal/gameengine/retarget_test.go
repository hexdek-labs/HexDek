package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "You may choose new targets for target spell or ability" (Deflecting
// Swat) only logged change_target; nothing moved a stack item's target,
// so a redirected Murder still killed its first target (CR 115.7). Rows
// are verbatim; four seats.
const retargetRows = `{"name": "Murder", "oracle_text": "Destroy target creature.", "type_line": "Instant", "mana_cost": "{1}{B}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Murder", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Deflecting Swat", "oracle_text": "If you control a commander, you may cast this spell without paying its mana cost.\nYou may choose new targets for target spell or ability.", "type_line": "Instant", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Deflecting Swat", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["if you control a commander"], "layer": null}, "raw": "if you control a commander, you may cast this spell without paying its mana cost"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["you may choose new targets for target spell or ability"], "layer": null}], "layer": null}, "raw": "you may choose new targets for target spell or ability"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Redirect", "oracle_text": "You may choose new targets for target spell.", "type_line": "Instant", "mana_cost": "{U}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Redirect", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["you may choose new targets for target spell"], "layer": null}], "layer": null}, "raw": "you may choose new targets for target spell"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func retargetGame(t *testing.T) (*GameState, func(string, int) *Card, *Permanent, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(retargetRows))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(1157)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	wurm := addBattlefield(gs, 0, "Craw Wurm", 6, 4, "creature", "wurm")
	yargle := addBattlefield(gs, 1, "Yargle, Glutton of Urborg", 9, 3, "legendary", "creature", "frog", "spirit")
	return gs, func(n string, owner int) *Card {
		a, ok := corpus.Get(n)
		if !ok {
			t.Fatalf("fixture missing %q", n)
		}
		return &Card{Name: n, Owner: owner, AST: a, Types: []string{"instant"}}
	}, wurm, yargle
}

func retargetOnBF(gs *GameState, p *Permanent) bool {
	for _, s := range gs.Seats {
		for _, q := range s.Battlefield {
			if q == p {
				return true
			}
		}
	}
	return false
}

func retargetRun(t *testing.T, redirect string) (*Permanent, *Permanent, *GameState) {
	gs, get, wurm, yargle := retargetGame(t)
	murder := get("Murder", 0)
	mi := &StackItem{Kind: "spell", Card: murder, Controller: 0, Effect: collectSpellEffect(murder),
		Targets: []Target{{Kind: TargetKindPermanent, Permanent: yargle, Seat: 1}}}
	PushStackItem(gs, mi)
	r := get(redirect, 1)
	PushStackItem(gs, &StackItem{Kind: "spell", Card: r, Controller: 1, Effect: collectSpellEffect(r),
		Targets: []Target{{Kind: TargetKindStackItem, Stack: mi, Seat: -1}}})
	DrainStack(gs)
	return wurm, yargle, gs
}

func TestRetarget_DeflectingSwatRedirectsMurder(t *testing.T) {
	wurm, yargle, gs := retargetRun(t, "Deflecting Swat")
	if !retargetOnBF(gs, yargle) {
		t.Fatal("Murder was redirected away from Yargle")
	}
	if retargetOnBF(gs, wurm) {
		t.Fatal("Murder's new target, Craw Wurm, is destroyed")
	}
}

// Sibling (not on the benchmark): Redirect, "You may choose new targets
// for target spell."
func TestRetarget_Redirect(t *testing.T) {
	wurm, yargle, gs := retargetRun(t, "Redirect")
	if !retargetOnBF(gs, yargle) || retargetOnBF(gs, wurm) {
		t.Fatalf("Redirect moves Murder to Craw Wurm: yargle=%v wurm=%v", retargetOnBF(gs, yargle), retargetOnBF(gs, wurm))
	}
}
