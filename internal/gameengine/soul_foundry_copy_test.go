package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Soul Foundry: "{X}, {T}: Create a token that's a copy of the exiled
// card." The copy named a card, which the token-copy resolver could not
// find, so it copied the last creature on any battlefield instead.
// Verbatim prod row.
const soulFoundryRow = `{"name": "Soul Foundry", "oracle_text": "Imprint — When this artifact enters, you may exile a creature card from your hand.\n{X}, {T}: Create a token that's a copy of the exiled card. X is the mana value of that card.", "type_line": "Artifact", "mana_cost": "{4}", "cmc": 4.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Soul Foundry", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["imprint", "triggered", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["you may exile a creature card from your hand"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this artifact enters, you may exile a creature card from your hand"}], "layer": null}, "raw": "imprint - when this artifact enters, you may exile a creature card from your hand"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{x}", "generic": 0, "color": [], "is_x": true, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CopyPermanent", "kind": "copy_permanent", "target": {"__ast_type__": "Filter", "base": "the", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "as_token": true}, "timing_restriction": null, "raw": "{x}, {t}: create a token that's a copy of the exiled card"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["x is the mana value of that card"], "layer": null}], "layer": null}, "raw": "x is the mana value of that card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func soulFoundryGame(t *testing.T) (*GameState, *Permanent, int) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(soulFoundryRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Soul Foundry")
	if !ok {
		t.Fatal("no Soul Foundry row")
	}
	idx := -1
	for i, ab := range ast.Abilities {
		if _, ok := ab.(*gameast.Activated); ok {
			idx = i
		}
	}
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 14, 0, "main", "precombat_main"
	foundry := addBattlefield(gs, 0, "Soul Foundry", 0, 0, "artifact")
	foundry.Card.AST = ast
	addBattlefield(gs, 2, "Opposing Dragon", 5, 5, "creature")
	return gs, foundry, idx
}

func foundryTokens(gs *GameState) []*Permanent {
	var out []*Permanent
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() {
			out = append(out, p)
		}
	}
	return out
}

func TestSoulFoundry_CopiesTheImprintedCard(t *testing.T) {
	gs, foundry, idx := soulFoundryGame(t)
	ogre := &Card{Name: "Imprinted Ogre", Owner: 0, Types: []string{"creature"}, CMC: 3, ManaCostString: "{2}{R}", BasePower: 3, BaseToughness: 3}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, ogre)
	if _, err := ApplyImprint(gs, foundry, ogre); err != nil {
		t.Fatal(err)
	}
	AddMana(gs, gs.Seats[0], "C", 3, "test")
	gs.Flags = map[string]int{"x": 3}
	if err := ActivateAbility(gs, 0, foundry, idx, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	toks := foundryTokens(gs)
	if len(toks) != 1 || toks[0].Card.DisplayName() != "Imprinted Ogre" {
		names := []string{}
		for _, p := range toks {
			names = append(names, p.Card.DisplayName())
		}
		t.Fatalf("tokens %v, want one copy of Imprinted Ogre", names)
	}
}

func TestSoulFoundry_NoImprintCopiesNothing(t *testing.T) {
	gs, foundry, idx := soulFoundryGame(t)
	gs.Flags = map[string]int{"x": 0}
	_ = ActivateAbility(gs, 0, foundry, idx, nil)
	DrainStack(gs)
	if toks := foundryTokens(gs); len(toks) != 0 {
		t.Fatalf("Soul Foundry with nothing imprinted made %d token(s) (%s)", len(toks), toks[0].Card.DisplayName())
	}
}
