package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Tap target <permanent>. It doesn't untap during its controller's next
// untap step." The second sentence exports as a separate
// Static{pronoun_stun} that nothing resolved, so the tapped permanent
// untapped as usual (18 corpus cards: Frost Titan, Junk Winder, Tamiyo,
// Dovin, Sleep of the Dead, Rush of Ice, ...). Rows are the verbatim prod
// ast_dataset.jsonl entries.
const pronounStunRows = `
{"name": "Frost Titan", "oracle_text": "Whenever this creature becomes the target of a spell or ability an opponent controls, counter that spell or ability unless its controller pays {2}.\nWhenever this creature enters or attacks, tap target permanent. It doesn't untap during its controller's next untap step.", "type_line": "Creature — Giant", "mana_cost": "{4}{U}{U}", "cmc": 6.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Frost Titan", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "ally_targeted_by_opp", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "counter_that_spell_unless_pay", "args": [2], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature becomes the target of a spell or ability an opponent controls, counter that spell or ability unless its controller pays {2}"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "enter_or_attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "TapEffect", "kind": "tap", "target": {"__ast_type__": "Filter", "base": "permanent", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature enters or attacks, tap target permanent"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "pronoun_stun", "args": [], "layer": null}, "raw": "it doesn't untap during its controller's next untap step"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Junk Winder", "oracle_text": "Affinity for tokens (This spell costs {1} less to cast for each token you control.)\nWhenever a token you control enters, tap target nonland permanent an opponent controls. It doesn't untap during its controller's next untap step.", "type_line": "Creature — Serpent", "mana_cost": "{5}{U}{U}", "cmc": 7.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Junk Winder", "abilities": [{"__ast_type__": "Keyword", "name": "affinity for tokens", "args": [], "raw": "affinity for tokens"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "token_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "TapEffect", "kind": "tap", "target": {"__ast_type__": "Filter", "base": "permanent", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": true, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["non-land"]}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a token you control enters, tap target nonland permanent an opponent controls"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "pronoun_stun", "args": [], "layer": null}, "raw": "it doesn't untap during its controller's next untap step"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Sleep of the Dead", "oracle_text": "Tap target creature. It doesn't untap during its controller's next untap step.\nEscape—{2}{U}, Exile three other cards from your graveyard. (You may cast this card from your graveyard for its escape cost.)", "type_line": "Sorcery", "mana_cost": "{U}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Sleep of the Dead", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "TapEffect", "kind": "tap", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "tap target creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "pronoun_stun", "args": [], "layer": null}, "raw": "it doesn't untap during its controller's next untap step"}, {"__ast_type__": "Keyword", "name": "escape", "args": ["{2}{u}"], "raw": "escape-{2}{u}, exile three other cards from your graveyard"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func pronounStunAST(t *testing.T, name string) *Card {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(pronounStunRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	return &Card{Name: name, Owner: 0, AST: ast}
}

func pronounStunGame(t *testing.T) (*GameState, *Permanent) {
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	victim := addBattlefield(gs, 1, "Ogre", 3, 3, "creature")
	return gs, victim
}

// assertStunnedOnce: tapped now, still tapped after its controller's next
// untap step, untapped after the one after that.
func assertStunnedOnce(t *testing.T, gs *GameState, p *Permanent) {
	t.Helper()
	if !p.Tapped {
		t.Fatal("the target was not tapped")
	}
	UntapAll(gs, p.Controller)
	if !p.Tapped {
		t.Fatal("the target untapped during its controller's next untap step")
	}
	UntapAll(gs, p.Controller)
	if p.Tapped {
		t.Fatal("the target stayed tapped a second untap step")
	}
}

func TestPronounStun_JunkWinder(t *testing.T) {
	gs, victim := pronounStunGame(t)
	w := addBattlefield(gs, 0, "Junk Winder", 5, 6, "creature")
	w.Card.AST = pronounStunAST(t, "Junk Winder").AST
	CreateTreasureToken(gs, 0)
	DrainStack(gs)
	assertStunnedOnce(t, gs, victim)
}

func TestPronounStun_FrostTitanETB(t *testing.T) {
	gs, victim := pronounStunGame(t)
	ft := addBattlefield(gs, 0, "Frost Titan", 6, 6, "creature")
	ft.Card.AST = pronounStunAST(t, "Frost Titan").AST
	FirePermanentETBTriggers(gs, ft)
	DrainStack(gs)
	assertStunnedOnce(t, gs, victim)
	if ft.Flags["stun"] != 0 {
		t.Fatal("Frost Titan stunned itself")
	}
}

func TestPronounStun_SleepOfTheDeadSpell(t *testing.T) {
	gs, victim := pronounStunGame(t)
	card := pronounStunAST(t, "Sleep of the Dead")
	card.Types, card.CMC, card.Colors, card.ManaCostString = []string{"sorcery"}, 3, []string{"U"}, "{2}{U}"
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	AddMana(gs, gs.Seats[0], "U", 3, "probe")
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatalf("cast: %v", err)
	}
	DrainStack(gs)
	assertStunnedOnce(t, gs, victim)
}
