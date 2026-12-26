package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "That player" / "them" exported as filter base "that" / "them" read as
// the trigger's own source: Spellshock dealt its 2 damage to itself,
// Scytheclaw Raptor shot itself for 4, Liesa drained her controller and
// Memory Erosion milled its controller. They mean the trigger's event
// player (the caster, the drawer). Rows are the verbatim prod
// ast_dataset.jsonl entries.
const thatThemPlayerRows = `
{"name": "Liesa, Shroud of Dusk", "oracle_text": "Rather than pay {2} for each previous time you've cast this spell from the command zone this game, pay 2 life that many times.\nFlying, lifelink\nWhenever a player casts a spell, they lose 2 life.", "type_line": "Legendary Creature — Angel", "mana_cost": "{2}{W}{W}{B}", "cmc": 5.0, "colors": ["B", "W"], "ast": {"__ast_type__": "CardAST", "name": "Liesa, Shroud of Dusk", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["rather_than_pay_{2}_per:previous time you've cast this spell from the command zone this game|sub=pay 2 life that many times"], "layer": null}], "layer": null}, "raw": "rather than pay {2} for each previous time you've cast this spell from the command zone this game, pay 2 life that many times"}, {"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Keyword", "name": "lifelink", "args": [], "raw": "lifelink"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "any_player_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 2, "target": {"__ast_type__": "Filter", "base": "them", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a player casts a spell, they lose 2 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Spellshock", "oracle_text": "Whenever a player casts a spell, this enchantment deals 2 damage to that player.", "type_line": "Enchantment", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Spellshock", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "any_player_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 2, "target": {"__ast_type__": "Filter", "base": "that", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a player casts a spell, this enchantment deals 2 damage to that player"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Scytheclaw Raptor", "oracle_text": "Whenever a player casts a spell, if it's not their turn, this creature deals 4 damage to them.", "type_line": "Creature — Dinosaur", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Scytheclaw Raptor", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "any_player_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["it's not their turn"]}, "body": {"__ast_type__": "Damage", "kind": "damage", "amount": 4, "target": {"__ast_type__": "Filter", "base": "them", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a player casts a spell, if it's not their turn, this creature deals 4 damage to them"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Underworld Dreams", "oracle_text": "Whenever an opponent draws a card, this enchantment deals 1 damage to that player.", "type_line": "Enchantment", "mana_cost": "{B}{B}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Underworld Dreams", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_draw_card", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "that", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an opponent draws a card, this enchantment deals 1 damage to that player"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Memory Erosion", "oracle_text": "Whenever an opponent casts a spell, that player mills two cards.", "type_line": "Enchantment", "mana_cost": "{1}{U}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Memory Erosion", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Mill", "kind": "mill", "count": 2, "target": {"__ast_type__": "Filter", "base": "that", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an opponent casts a spell, that player mills two cards"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func thatThemPlayerGame(t *testing.T, name string) (*GameState, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(thatThemPlayerRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 5, 1
	gs.Phase, gs.Step = "main", "precombat_main"
	for i, s := range gs.Seats {
		s.Life = 40
		for j := 0; j < 10; j++ {
			addLibrary(gs, i, "Island")
		}
	}
	src := addBattlefield(gs, 3, name, 5, 5, "creature")
	src.Card.AST = ast
	return gs, src
}

func checkThatThemLife(t *testing.T, gs *GameState, lost map[int]int) {
	t.Helper()
	for i, s := range gs.Seats {
		if want := 40 - lost[i]; s.Life != want {
			t.Fatalf("seat %d at %d life, want %d", i, s.Life, want)
		}
	}
}

func seat2CastsInstant(gs *GameState) {
	FireCastTriggers(gs, 2, &Card{Name: "Shock", Owner: 2, Types: []string{"instant"}, CMC: 1})
	DrainStack(gs)
}

func TestThatThemPlayer4P_SpellshockDamagesTheCaster(t *testing.T) {
	gs, src := thatThemPlayerGame(t, "Spellshock")
	seat2CastsInstant(gs)
	checkThatThemLife(t, gs, map[int]int{2: 2})
	if src.MarkedDamage != 0 {
		t.Fatalf("Spellshock dealt %d damage to itself", src.MarkedDamage)
	}
}

func TestThatThemPlayer4P_LiesaDrainsTheCaster(t *testing.T) {
	gs, _ := thatThemPlayerGame(t, "Liesa, Shroud of Dusk")
	seat2CastsInstant(gs)
	checkThatThemLife(t, gs, map[int]int{2: 2})
}

func TestThatThemPlayer4P_ScytheclawRaptorShootsTheCasterNotItself(t *testing.T) {
	gs, src := thatThemPlayerGame(t, "Scytheclaw Raptor")
	seat2CastsInstant(gs)
	if src.MarkedDamage != 0 || !permanentOnBattlefield(gs, src) {
		t.Fatalf("Scytheclaw Raptor damaged itself (%d)", src.MarkedDamage)
	}
	checkThatThemLife(t, gs, map[int]int{2: 4})
}

func TestThatThemPlayer4P_UnderworldDreamsDamagesTheDrawer(t *testing.T) {
	gs, _ := thatThemPlayerGame(t, "Underworld Dreams")
	DrawCards(gs, 2, 1, nil)
	DrainStack(gs)
	checkThatThemLife(t, gs, map[int]int{2: 1})
}

func TestThatThemPlayer4P_MemoryErosionMillsTheCaster(t *testing.T) {
	gs, _ := thatThemPlayerGame(t, "Memory Erosion")
	seat2CastsInstant(gs)
	for i, s := range gs.Seats {
		want := 0
		if i == 2 {
			want = 2
		}
		if len(s.Graveyard) != want {
			t.Fatalf("seat %d milled %d, want %d", i, len(s.Graveyard), want)
		}
	}
}
