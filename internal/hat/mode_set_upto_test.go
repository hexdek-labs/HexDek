package hat

// "Choose up to one —" on a triggered ability (modal_header_typed) ran the
// first mode that had any target, with no player decision: Dreamshackle
// Geist tapped its controller's own creature when no opponent had one.
// The controller now chooses through the mode-set decision and may choose
// none (CR 700.2b). Rows verbatim from the live AST export; four seats.

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

func upToPerm(t *testing.T, gs *gameengine.GameState, name string, types []string) *gameengine.Permanent {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(upToRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("%s not in corpus", name)
	}
	p := modeSetPerm(gs, 0, name, types, 2, 2)
	p.Card.AST = ast
	return p
}

func upToTrigger(p *gameengine.Permanent) *gameast.Triggered {
	for _, ab := range p.Card.AST.Abilities {
		if tr, ok := ab.(*gameast.Triggered); ok {
			if me, ok := tr.Effect.(*gameast.ModificationEffect); ok && me.ModKind == "modal_header_typed" {
				return tr
			}
		}
	}
	return nil
}

func TestUpToOne_DreamshackleGeistDeclinesOwnCreature(t *testing.T) {
	for _, tc := range []struct {
		name string
		hat  gameengine.Hat
	}{
		{"greedy", &GreedyHat{}},
		{"yggdrasil", NewYggdrasilHat(nil, 0)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gs := modeSetGame(t, tc.hat)
			geist := upToPerm(t, gs, "Dreamshackle Geist", []string{"creature", "spirit"})
			mine := modeSetPerm(gs, 0, "Bear", []string{"creature", "bear"}, 2, 2)
			gameengine.PushTriggeredAbilityNode(gs, geist, upToTrigger(geist))
			gameengine.DrainStack(gs)
			if mine.Tapped || geist.Tapped {
				t.Errorf("tapped its controller's own creature (bear=%v geist=%v); no opponent has one, so choose none", mine.Tapped, geist.Tapped)
			}
		})
	}
}

func TestUpToOne_DreamshackleGeistTapsOpposingCreature(t *testing.T) {
	gs := modeSetGame(t, NewYggdrasilHat(nil, 0))
	geist := upToPerm(t, gs, "Dreamshackle Geist", []string{"creature", "spirit"})
	opp := modeSetPerm(gs, 2, "Ogre", []string{"creature", "ogre"}, 3, 3)
	gameengine.PushTriggeredAbilityNode(gs, geist, upToTrigger(geist))
	gameengine.DrainStack(gs)
	if !opp.Tapped {
		t.Errorf("the opposing creature was not tapped")
	}
	if geist.Tapped {
		t.Errorf("Geist tapped itself")
	}
}

// Sawblade Slinger (not on the benchmark): the artifact mode is chosen
// when an opponent has an artifact.
func TestUpToOne_SawbladeSlingerDestroysOpposingArtifact(t *testing.T) {
	gs := modeSetGame(t, NewYggdrasilHat(nil, 0))
	saw := upToPerm(t, gs, "Sawblade Slinger", []string{"creature", "human", "archer"})
	relic := modeSetPerm(gs, 3, "Relic", []string{"artifact"}, 0, 0)
	gameengine.PushTriggeredAbilityNode(gs, saw, upToTrigger(saw))
	gameengine.DrainStack(gs)
	if modeSetOnBF(gs, relic) {
		t.Errorf("the opposing artifact survived")
	}
}

const upToRows = `{"name": "Dreamshackle Geist", "oracle_text": "Flying\nAt the beginning of combat on your turn, choose up to one —\n• Tap target creature.\n• Target creature doesn't untap during its controller's next untap step.", "type_line": "Creature — Spirit", "mana_cost": "{1}{U}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Dreamshackle Geist", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "combat_start_yours", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "modal_header_typed", "args": ["up_to", 1], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of combat on your turn, choose up to one -"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "TapEffect", "kind": "tap", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "• tap target creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "TapEffect", "kind": "tap", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "• target creature doesn't untap during its controller's next untap step"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Sawblade Slinger", "oracle_text": "When this creature enters, choose up to one —\n• Destroy target artifact an opponent controls.\n• This creature fights target Zombie an opponent controls.", "type_line": "Creature — Human Archer", "mana_cost": "{3}{G}", "cmc": 4.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Sawblade Slinger", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "modal_header_typed", "args": ["up_to", 1], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, choose up to one -"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": true, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "• destroy target artifact an opponent controls"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Fight", "kind": "fight", "a": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "b": {"__ast_type__": "Filter", "base": "zombie", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": true, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "• this creature fights target zombie an opponent controls"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
