package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r11 g1001 #206/#345: Saheeli, Sublime Artificer's -2 ("Target
// artifact you control becomes a copy of ...") was activated with no
// artifact under its controller's control, paying 2 loyalty for nothing;
// g1004 #126: Worldwalker Helm ("Create a token that's a copy of target
// artifact token you control") was activated with no artifact token. An
// ability that requires a target can't be activated without a legal one
// (CR 602.2b). Rows are verbatim prod entries.
const activationTargetGateRows = `
{"name": "Worldwalker Helm", "oracle_text": "If you would create one or more artifact tokens, instead create those tokens plus an additional Map token. (It's an artifact with \"{1}, {T}, Sacrifice this token: Target creature you control explores. Activate only as a sorcery.\")\n{1}{U}, {T}: Create a token that's a copy of target artifact token you control.", "type_line": "Artifact", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Worldwalker Helm", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["you would create one or more artifact tokens", "instead create those tokens plus an additional map token"], "layer": null}, "raw": "if you would create one or more artifact tokens, instead create those tokens plus an additional map token"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": [], "color": [], "keywords": [], "is_copy_of": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "{1}{u}, {t}: create a token that's a copy of target artifact token you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Saheeli, Sublime Artificer", "oracle_text": "Whenever you cast a noncreature spell, create a 1/1 colorless Servo artifact creature token.\n−2: Target artifact you control becomes a copy of another target artifact or creature you control until end of turn, except it's an artifact in addition to its other types.", "type_line": "Legendary Planeswalker — Saheeli", "mana_cost": "{1}{U/R}{U/R}", "cmc": 3.0, "colors": ["R", "U"], "ast": {"__ast_type__": "CardAST", "name": "Saheeli, Sublime Artificer", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["colorless", "servo", "artifact"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast a noncreature spell, create a 1/1 colorless servo artifact creature token"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−2"]}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["becomes_copy:subj=target artifact you control;target=another target artifact or creature you control until end of turn"], "layer": null}, "timing_restriction": null, "raw": "−2: target artifact you control becomes a copy of another target artifact or creature you control until end of turn, except it's an artifact in addition to its other types"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func activationGatePerm(t *testing.T, gs *GameState, name string, types ...string) *Permanent {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(activationTargetGateRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no AST row for %q", name)
	}
	p := addBattlefield(gs, 0, name, 0, 0, types...)
	p.Card.AST = ast
	return p
}

func activatedIndex(t *testing.T, p *Permanent) int {
	t.Helper()
	for i, ab := range p.Card.AST.Abilities {
		if _, ok := ab.(*gameast.Activated); ok {
			return i
		}
	}
	t.Fatalf("%s has no activated ability", p.Card.Name)
	return -1
}

func TestActivationTargetGate_SaheeliMinusTwoNeedsAnArtifact(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 13, 0, "main", "precombat_main"
	saheeli := activationGatePerm(t, gs, "Saheeli, Sublime Artificer", "legendary", "planeswalker")
	saheeli.Counters["loyalty"] = 5
	addBattlefield(gs, 0, "Bear", 2, 2, "creature")
	addBattlefield(gs, 2, "Opp Signet", 0, 0, "artifact")
	err := ActivateAbility(gs, 0, saheeli, activatedIndex(t, saheeli), nil)
	if err == nil {
		t.Fatal("Saheeli's -2 was activated with no artifact under its controller's control")
	}
	if saheeli.Counters["loyalty"] != 5 {
		t.Fatalf("loyalty %d after a refused activation, want 5", saheeli.Counters["loyalty"])
	}
}

func TestActivationTargetGate_WorldwalkerHelmNeedsAnArtifactToken(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 9, 0, "main", "precombat_main"
	helm := activationGatePerm(t, gs, "Worldwalker Helm", "artifact")
	AddMana(gs, gs.Seats[0], "U", 1, "test")
	AddMana(gs, gs.Seats[0], "C", 1, "test")
	before := len(gs.Seats[0].Battlefield)
	err := ActivateAbility(gs, 0, helm, activatedIndex(t, helm), nil)
	if err == nil {
		t.Fatal("Worldwalker Helm was activated with no artifact token under its controller's control")
	}
	if helm.Tapped {
		t.Fatal("the refused activation tapped Worldwalker Helm")
	}
	if len(gs.Seats[0].Battlefield) != before {
		t.Fatal("the refused activation created a token")
	}
}

func TestActivationTargetGate_WorldwalkerHelmWithAnArtifactToken(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 9, 0, "main", "precombat_main"
	helm := activationGatePerm(t, gs, "Worldwalker Helm", "artifact")
	addBattlefield(gs, 0, "Treasure", 0, 0, "artifact", "token", "treasure")
	AddMana(gs, gs.Seats[0], "U", 1, "test")
	AddMana(gs, gs.Seats[0], "C", 1, "test")
	if err := ActivateAbility(gs, 0, helm, activatedIndex(t, helm), nil); err != nil {
		t.Fatalf("Worldwalker Helm refused with an artifact token to copy: %v", err)
	}
}

func TestActivationTargetGate_SaheeliMinusTwoWithAnArtifact(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 13, 0, "main", "precombat_main"
	saheeli := activationGatePerm(t, gs, "Saheeli, Sublime Artificer", "legendary", "planeswalker")
	saheeli.Counters["loyalty"] = 5
	addBattlefield(gs, 0, "My Signet", 0, 0, "artifact")
	if err := ActivateAbility(gs, 0, saheeli, activatedIndex(t, saheeli), nil); err != nil {
		t.Fatalf("Saheeli's -2 refused with an artifact to change: %v", err)
	}
}
