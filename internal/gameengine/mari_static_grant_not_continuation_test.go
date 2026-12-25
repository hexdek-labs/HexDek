package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Mari, the Killing Quill: "Whenever a creature an opponent controls
// dies, exile it with a hit counter on it." is followed by the static
// grant "Assassins, Mercenaries, and Rogues you control have deathtouch
// and '... If you do, draw a card and create two Treasure tokens.'" The
// continuation-sentence rule ran that grant as the trigger's second
// sentence, so every opposing creature death (live since #1570) handed
// Mari's controller two Treasures. Row is the verbatim prod
// ast_dataset.jsonl entry.
const mariRow = `{"name": "Mari, the Killing Quill", "oracle_text": "Whenever a creature an opponent controls dies, exile it with a hit counter on it.\nAssassins, Mercenaries, and Rogues you control have deathtouch and \"Whenever this creature deals combat damage to a player, you may remove a hit counter from a card that player owns in exile. If you do, draw a card and create two Treasure tokens.\"", "type_line": "Legendary Creature — Vampire Assassin", "mana_cost": "{1}{B}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Mari, the Killing Quill", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_creature_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["exile it with a <noun> counter"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature an opponent controls dies, exile it with a hit counter on it"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["assassins, mercenaries, and rogues you control have deathtouch and \"whenever this creature deals combat damage to a player, you may remove a hit counter from a card that player owns in exile"], "layer": null}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "did_prior_action", "args": []}, "body": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}, {"__ast_type__": "CreateToken", "kind": "create_token", "count": 2, "pt": null, "types": ["treasure"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}]}], "layer": null}, "raw": "assassins, mercenaries, and rogues you control have deathtouch and \"whenever this creature deals combat damage to a player, you may remove a hit counter from a card that player owns in exile. if you do, draw a card and create two treasure tokens.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestMari_OpposingDeathMakesNoTreasures(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(mariRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Mari, the Killing Quill")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 5, 1
	gs.Phase, gs.Step = "main", "precombat_main"
	mari := addBattlefield(gs, 0, "Mari, the Killing Quill", 3, 2, "creature")
	mari.Card.AST = ast
	victim := addBattlefield(gs, 2, "Grizzly Bears", 2, 2, "creature")
	DestroyPermanent(gs, victim, nil)
	DrainStack(gs)
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() {
			t.Fatalf("Mari's controller got a %s when an opponent's creature died", p.Card.DisplayName())
		}
	}
}

func TestContinuation_StaticGrantIsNotASecondSentence(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(mariRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Mari, the Killing Quill")
	for i, ab := range ast.Abilities {
		if got := continuationEffects(ast, i); len(got) != 0 {
			t.Fatalf("ability %d (%T) has %d continuation sentences, want 0", i, ab, len(got))
		}
	}
}
