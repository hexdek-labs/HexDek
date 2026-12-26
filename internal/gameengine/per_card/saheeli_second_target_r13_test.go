package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r13 g1206 #121, #200: Saheeli, Sublime Artificer's −2 ("Target
// artifact you control becomes a copy of another target artifact or
// creature you control") was activated with only Mox Opal (later, only a
// Servo) and lost 2 loyalty for nothing (per_card_failed no_second_target).
// Verbatim prod row.
const saheeliSecondTargetRow = `{"name": "Saheeli, Sublime Artificer", "oracle_text": "Whenever you cast a noncreature spell, create a 1/1 colorless Servo artifact creature token.\n−2: Target artifact you control becomes a copy of another target artifact or creature you control until end of turn, except it's an artifact in addition to its other types.", "type_line": "Legendary Planeswalker — Saheeli", "mana_cost": "{1}{U/R}{U/R}", "cmc": 3.0, "colors": ["R", "U"], "ast": {"__ast_type__": "CardAST", "name": "Saheeli, Sublime Artificer", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["colorless", "servo", "artifact"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast a noncreature spell, create a 1/1 colorless servo artifact creature token"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−2"]}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["becomes_copy:subj=target artifact you control;target=another target artifact or creature you control until end of turn"], "layer": null}, "timing_restriction": null, "raw": "−2: target artifact you control becomes a copy of another target artifact or creature you control until end of turn, except it's an artifact in addition to its other types"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func saheeliSecondTargetBoard(t *testing.T) (*gameengine.GameState, *gameengine.Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(saheeliSecondTargetRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Saheeli, Sublime Artificer")
	gs := newGame(t, 4)
	gs.Active, gs.Turn, gs.Phase, gs.Step = 3, 9, "main", "precombat_main"
	saheeli := addPerm(gs, 3, "Saheeli, Sublime Artificer", "legendary", "planeswalker")
	saheeli.Card.AST = ast
	saheeli.Counters["loyalty"] = 5
	addPerm(gs, 3, "Mox Opal", "legendary", "artifact")
	// Other players' artifacts and creatures are not "you control" targets.
	stampCreaturePT(addPerm(gs, 1, "Opposing Golem", "artifact", "creature"), 3, 3)
	return gs, saheeli
}

func TestSaheeliSublimeR13_MinusTwoNeedsASecondTarget(t *testing.T) {
	gs, saheeli := saheeliSecondTargetBoard(t)
	if err := gameengine.ActivateAbility(gs, 3, saheeli, 1, nil); err == nil {
		t.Fatal("the -2 was activated with only one artifact and nothing else to copy")
	}
	if got := saheeli.Counters["loyalty"]; got != 5 {
		t.Fatalf("loyalty %d, want 5 (no activation)", got)
	}
}

func TestSaheeliSublimeR13_MinusTwoWithTwoTargetsActivates(t *testing.T) {
	gs, saheeli := saheeliSecondTargetBoard(t)
	stampCreaturePT(addPerm(gs, 3, "Bear", "creature"), 2, 2)
	if err := gameengine.ActivateAbility(gs, 3, saheeli, 1, nil); err != nil {
		t.Fatalf("activate -2 with Mox Opal and a creature: %v", err)
	}
	gameengine.DrainStack(gs)
	if got := saheeli.Counters["loyalty"]; got != 3 {
		t.Fatalf("loyalty %d, want 3", got)
	}
}
