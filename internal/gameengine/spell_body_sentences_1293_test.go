package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1293 — every sentence of an instant/sorcery resolves, not just the
// first.

// Refocus, verbatim from the prod dataset: "Untap target creature. Draw a
// card." exported as two typed_spell_effect Statics.
const sbRefocusRow = `{"name": "Refocus", "oracle_text": "Untap target creature.\nDraw a card.", "type_line": "Instant", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Refocus", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "UntapEffect", "kind": "untap", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "untap target creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func sbGame(t *testing.T) *GameState {
	t.Helper()
	gs := newFixtureGame(t)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "precombat_main", ""
	gs.Seats[0].Library = []*Card{{Name: "lib1", Owner: 0}, {Name: "lib2", Owner: 0}, {Name: "lib3", Owner: 0}}
	return gs
}

func sbCast(t *testing.T, gs *GameState, card *Card, generic int) {
	t.Helper()
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	p := EnsureTypedPool(gs.Seats[0])
	*p = ColoredManaPool{Any: generic}
	gs.Seats[0].ManaPool = generic
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatalf("cast %s: %v", card.Name, err)
	}
	DrainStack(gs)
}

func sbStatic(kind string, raw string, args ...interface{}) *gameast.Static {
	return &gameast.Static{Modification: &gameast.Modification{ModKind: kind, Args: args}, Raw: raw}
}

func sbSorcery(name string, abs ...gameast.Ability) *Card {
	return &Card{Name: name, Owner: 0, Types: []string{"sorcery"}, ManaCostString: "{1}", CMC: 1,
		AST: &gameast.CardAST{Name: name, Abilities: abs}}
}

var (
	sbGain3 = &gameast.GainLife{Amount: *gameast.NumInt(3), Target: gameast.Filter{Base: "self"}}
	sbDraw1 = &gameast.Draw{Count: *gameast.NumInt(1), Target: gameast.Filter{Base: "self"}}
)

func TestSpellBody_RefocusDrawsAfterUntap(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(sbRefocusRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Refocus")
	gs := sbGame(t)
	bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
	bear.Tapped = true
	card := &Card{Name: "Refocus", Owner: 0, Types: []string{"instant"}, ManaCostString: "{1}{U}", CMC: 2, AST: ast}
	sbCast(t, gs, card, 2)
	if bear.Tapped {
		t.Errorf("first sentence (untap) did not resolve")
	}
	if len(gs.Seats[0].Hand) != 1 {
		t.Errorf("Refocus: hand %d after resolving, want 1 (the draw)", len(gs.Seats[0].Hand))
	}
}

func TestSpellBody_SecondTypedSentenceResolves(t *testing.T) {
	gs := sbGame(t)
	sbCast(t, gs, sbSorcery("Gain And Draw",
		sbStatic("typed_spell_effect", "you gain 3 life", sbGain3),
		sbStatic("typed_spell_effect", "draw a card", sbDraw1)), 1)
	if gs.Seats[0].Life != 23 {
		t.Errorf("life %d, want 23", gs.Seats[0].Life)
	}
	if len(gs.Seats[0].Hand) != 1 {
		t.Errorf("hand %d, want 1: the second sentence did not resolve", len(gs.Seats[0].Hand))
	}
}

// An if_intervening_tail the engine can evaluate is part of the body and
// is gated: "If this spell was cast from your graveyard, draw a card."
// Cast from hand, it must not draw.
func TestSpellBody_EvaluableTailIsGated(t *testing.T) {
	gs := sbGame(t)
	cond := &gameast.Modification{ModKind: "cast_mode_check", Args: []interface{}{"from_graveyard"}}
	sbCast(t, gs, sbSorcery("Graveyard Rider",
		sbStatic("typed_spell_effect", "you gain 3 life", sbGain3),
		sbStatic("if_intervening_tail", "if this spell was cast from your graveyard, draw a card", cond, "draw a card")), 1)
	if gs.Seats[0].Life != 23 {
		t.Errorf("life %d, want 23", gs.Seats[0].Life)
	}
	if len(gs.Seats[0].Hand) != 0 {
		t.Errorf("hand-cast resolved the from-graveyard rider (hand %d)", len(gs.Seats[0].Hand))
	}
}

// A tail whose condition the engine cannot evaluate stays out (the
// handler would assume it true).
func TestSpellBody_UnevaluableTailStaysOut(t *testing.T) {
	gs := sbGame(t)
	sbCast(t, gs, sbSorcery("Wizard Rider",
		sbStatic("typed_spell_effect", "you gain 3 life", sbGain3),
		sbStatic("if_intervening_tail", "if you control a wizard, draw a card", "you control a wizard", "draw a card")), 1)
	if len(gs.Seats[0].Hand) != 0 {
		t.Errorf("unevaluable rider resolved unconditionally (hand %d)", len(gs.Seats[0].Hand))
	}
}

// Modal spells keep their modes to the modal machinery: bullets after the
// first body are modes, not sentences.
func TestSpellBody_ModalBulletsNotChained(t *testing.T) {
	ast := &gameast.CardAST{Name: "Modal", Abilities: []gameast.Ability{
		sbStatic("typed_spell_effect", "• you gain 3 life", sbGain3),
		sbStatic("typed_spell_effect", "• draw a card", sbDraw1),
	}}
	if got := spellBodyWithSentences(ast, 0, sbGain3); got != gameast.Effect(sbGain3) {
		t.Fatalf("modal bullets were chained into the body: %#v", got)
	}
}

// Sentences after a Triggered node belong to it, not to the spell body.
func TestSpellBody_StopsAtTriggered(t *testing.T) {
	ast := &gameast.CardAST{Name: "Trig", Abilities: []gameast.Ability{
		sbStatic("typed_spell_effect", "you gain 3 life", sbGain3),
		&gameast.Triggered{Trigger: gameast.Trigger{Event: "cast_spell"}, Effect: sbDraw1},
		sbStatic("typed_spell_effect", "draw a card", sbDraw1),
	}}
	if got := spellBodyWithSentences(ast, 0, sbGain3); got != gameast.Effect(sbGain3) {
		t.Fatalf("sentence after a Triggered node chained into the spell body: %#v", got)
	}
}
