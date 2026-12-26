package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r13 g1206 #870, #1137: Gimbal, Gremlin Prodigy's "Artifact creatures
// you control have trample" was not applied: a 9-power Construct token was
// chump-blocked and nothing trampled over. Verbatim prod row.
const gimbalTrampleRow = `{"name": "Gimbal, Gremlin Prodigy", "oracle_text": "Artifact creatures you control have trample.\nAt the beginning of your end step, create a 0/0 red Gremlin artifact creature token. Put X +1/+1 counters on it, where X is the number of differently named artifact tokens you control.", "type_line": "Legendary Creature — Gremlin Artificer", "mana_cost": "{2}{G}{U}{R}", "cmc": 5.0, "colors": ["G", "R", "U"], "ast": {"__ast_type__": "CardAST", "name": "Gimbal, Gremlin Prodigy", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_you_control_have", "args": ["artifact creatures", "trample"], "layer": null}, "raw": "artifact creatures you control have trample"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [0, 0], "types": ["red", "gremlin", "artifact"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your end step, create a 0/0 red gremlin artifact creature token"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": "x", "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "it", "quantifier": "one", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "put x +1/+1 counters on it, where x is the number of differently named artifact tokens you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func gimbalBoard(t *testing.T) (*GameState, *Permanent, *Permanent, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(gimbalTrampleRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Gimbal, Gremlin Prodigy")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 28, 0, "main", "precombat_main"
	gimbal := addBattlefield(gs, 0, "Gimbal, Gremlin Prodigy", 2, 3, "legendary", "creature", "gremlin")
	gimbal.Card.AST = ast
	RegisterContinuousEffectsForPermanent(gs, gimbal)
	construct := addBattlefield(gs, 0, "Construct Token", 9, 9, "token", "artifact", "creature", "construct")
	bear := addBattlefield(gs, 0, "Bear", 2, 2, "creature")
	oppGolem := addBattlefield(gs, 1, "Opposing Golem", 3, 3, "artifact", "creature")
	gs.InvalidateCharacteristicsCache()
	_ = bear
	return gs, construct, bear, oppGolem
}

func TestGimbalTrample_ArtifactCreaturesYouControlHaveTrample(t *testing.T) {
	gs, construct, bear, oppGolem := gimbalBoard(t)
	if !gs.HasKeywordOf(construct, "trample") {
		t.Fatal("Gimbal's artifact creature token does not have trample")
	}
	if gs.HasKeywordOf(bear, "trample") {
		t.Fatal("a non-artifact creature got trample")
	}
	if gs.HasKeywordOf(oppGolem, "trample") {
		t.Fatal("an opponent's artifact creature got trample")
	}
}
