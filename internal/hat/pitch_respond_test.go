package hat

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Yggdrasil priced counterspells by mana only, so with no mana open it
// never answered a game-winning Thassa's Oracle with Force of Will's pitch
// cost (MAS decision board force-the-oracle). Rows are verbatim.
const pitchRespondRows = `{"name": "Ponder", "oracle_text": "Look at the top three cards of your library, then put them back in any order. You may shuffle.\nDraw a card.", "type_line": "Sorcery", "mana_cost": "{U}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Ponder", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "LookAt", "kind": "look_at", "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "zone": "library_top_n", "count": 1}], "layer": null}, "raw": "look at the top three cards of your library, then put them back in any order"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Shuffle", "kind": "shuffle", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}}], "layer": null}, "raw": "you may shuffle"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Thassa's Oracle", "oracle_text": "When this creature enters, look at the top X cards of your library, where X is your devotion to blue. Put up to one of them on top of your library and the rest on the bottom of your library in a random order. If X is greater than or equal to the number of cards in your library, you win the game. (Each {U} in the mana costs of permanents you control counts toward your devotion to blue.)", "type_line": "Creature — Merfolk Wizard", "mana_cost": "{U}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Thassa's Oracle", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "LookAt", "kind": "look_at", "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "zone": "library_top_n", "count": 1}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, look at the top x cards of your library, where x is your devotion to blue"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "card_from_revealed", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "top_of_library", "count": 1, "optional": false, "shuffle_after": false, "reveal": false, "rest": "bottom"}], "layer": null}, "raw": "put up to one of them on top of your library and the rest on the bottom of your library in a random order"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["x is greater than or equal to the number of cards in your library", "you win the game"], "layer": null}, "raw": "if x is greater than or equal to the number of cards in your library, you win the game"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Force of Will", "oracle_text": "You may pay 1 life and exile a blue card from your hand rather than pay this spell's mana cost.\nCounter target spell.", "type_line": "Instant", "mana_cost": "{3}{U}{U}", "cmc": 5.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Force of Will", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "rather_than_pay", "args": ["1 life and exile a blue card from your hand", "this spell's mana cost"], "layer": null}, "raw": "you may pay 1 life and exile a blue card from your hand rather than pay this spell's mana cost"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "spell", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "unless": null}], "layer": null}, "raw": "counter target spell"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Force of Negation", "oracle_text": "If it's not your turn, you may exile a blue card from your hand rather than pay this spell's mana cost.\nCounter target noncreature spell. If that spell is countered this way, exile it instead of putting it into its owner's graveyard.", "type_line": "Instant", "mana_cost": "{1}{U}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Force of Negation", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["if it's not your turn"], "layer": null}, "raw": "if it's not your turn, you may exile a blue card from your hand rather than pay this spell's mana cost"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "spell", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["non-creature"]}, "unless": null}], "layer": null}, "raw": "counter target noncreature spell"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "replacement_static", "args": ["if that spell is countered this way, exile"], "layer": null}, "raw": "if that spell is countered this way, exile it instead of putting it into its owner's graveyard"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func TestPitchRespond_ForceOfWillStopsTheOracle(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(pitchRespondRows))
	if err != nil {
		t.Fatal(err)
	}
	gs := newTestGame(t, 4)
	gs.Active, gs.Phase, gs.Step = 1, "main", "precombat_main"
	for i := range gs.Seats {
		gs.Seats[i].Life = 40
	}
	mk := func(n string, owner int, types ...string) *gameengine.Card {
		a, _ := corpus.Get(n)
		return &gameengine.Card{Name: n, Owner: owner, AST: a, Types: types, Colors: []string{"U"}}
	}
	fow := mk("Force of Will", 0, "instant")
	fow.ManaCostString, fow.CMC = "{3}{U}{U}", 5
	gs.Seats[0].Hand = []*gameengine.Card{fow, mk("Ponder", 0, "sorcery")}
	oracle := mk("Thassa's Oracle", 1, "creature", "merfolk", "wizard")
	oracle.ManaCostString, oracle.CMC = "{U}{U}", 2
	gs.Seats[1].Library = gs.Seats[1].Library[:0]
	top := &gameengine.StackItem{Kind: "spell", Controller: 1, Card: oracle}
	gs.Stack = append(gs.Stack, top)
	h := NewYggdrasilHatWithNoise(nil, 50, 0)
	got := h.ChooseResponse(gs, 0, top)
	if got == nil || got.Card != fow {
		name := "nothing"
		if got != nil && got.Card != nil {
			name = got.Card.DisplayName()
		}
		t.Fatalf("Force of Will (pitch cost) answers the Oracle, got %s", name)
	}
}
