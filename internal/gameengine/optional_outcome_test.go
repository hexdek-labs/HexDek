package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "If you do" after an Optional_ "you may <action>" (optional_outcome.go):
// the did_prior_action gate reads what the optional action reported.
// Verbatim prod ast_dataset.jsonl rows; 4 seats, the source on seat 0.

func optionalIfYouDoTrigger(ab gameast.Ability) *gameast.Triggered {
	if tr, ok := ab.(*gameast.Triggered); ok {
		if seq, ok := tr.Effect.(*gameast.Sequence); ok {
			for _, it := range seq.Items {
				if c, ok := it.(*gameast.Conditional); ok && c.Condition != nil && c.Condition.Kind == "did_prior_action" {
					return tr
				}
			}
		}
		return nil
	}
	// "Raid — When ..." keeps the trigger inside an ability_word static.
	if st, ok := ab.(*gameast.Static); ok && st.Modification != nil && st.Modification.ModKind == "ability_word" {
		for _, a := range st.Modification.Args {
			if inner, ok := a.(gameast.Ability); ok {
				if tr := optionalIfYouDoTrigger(inner); tr != nil {
					return tr
				}
			}
		}
	}
	return nil
}

type optionalIfYouDoCase struct {
	mana, life, library int
}

func optionalIfYouDoRun(t *testing.T, name string, c optionalIfYouDoCase) *GameState {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(optionalIfYouDoRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(36)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "ending", "end"
	for s := 0; s < 4; s++ {
		n := 10
		if s == 0 {
			n = c.library
		}
		for i := 0; i < n; i++ {
			gs.Seats[s].Library = append(gs.Seats[s].Library, &Card{Name: "Filler", Owner: s})
		}
	}
	gs.Seats[0].Hand = []*Card{{Name: "Hand Card", Owner: 0}}
	gs.Seats[0].ManaPool = c.mana
	gs.Seats[0].Life = c.life
	// The first sentence's gates hold: life gained, a creature died, the
	// controller attacked, another Zombie, five mana values in the yard.
	gs.Seats[0].Turn.LifeGained = 1
	gs.Seats[0].Turn.Attacked = true
	gs.TurnDeaths = 1
	for mv := 1; mv <= 5; mv++ {
		gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, &Card{Name: "Spent Spell", Owner: 0, Types: []string{"sorcery"}, CMC: mv})
	}
	addBattlefield(gs, 0, "Other Zombie", 2, 2, "creature", "zombie")
	p := addBattlefieldWithAST(gs, 0, name, 2, 2, ast, "creature")
	var tr *gameast.Triggered
	for _, ab := range ast.Abilities {
		if x := optionalIfYouDoTrigger(ab); x != nil {
			tr = x
		}
	}
	if tr == nil {
		t.Fatalf("%s: no 'if you do' trigger", name)
	}
	PushTriggeredAbilityNode(gs, p, tr)
	DrainStack(gs)
	return gs
}

func optionalIfYouDoCount(gs *GameState, kind string) int {
	n := 0
	for _, e := range gs.EventLog {
		if e.Kind == kind && e.Seat == 0 {
			n++
		}
	}
	return n
}

// "You may pay {N} / N life. If you do, draw a card / create a token":
// paying does the second sentence; being unable to pay does neither.
func TestOptionalIfYouDo_PayThenEffect(t *testing.T) {
	for _, tc := range []struct {
		name       string
		ok, cannot optionalIfYouDoCase
		// did reports whether the second sentence happened.
		did func(gs *GameState) bool
	}{
		{"Markov Purifier", optionalIfYouDoCase{2, 20, 10}, optionalIfYouDoCase{1, 20, 10},
			func(gs *GameState) bool { return len(gs.Seats[0].Hand) == 2 }},
		{"Death-Priest of Myrkul", optionalIfYouDoCase{1, 20, 10}, optionalIfYouDoCase{0, 20, 10},
			func(gs *GameState) bool { return seatHasPermanentNamed(gs, 0, "skeleton") }},
		{"Sanguine Spy", optionalIfYouDoCase{0, 20, 10}, optionalIfYouDoCase{0, 1, 10},
			func(gs *GameState) bool { return len(gs.Seats[0].Hand) == 2 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gs := optionalIfYouDoRun(t, tc.name, tc.ok)
			if !tc.did(gs) {
				t.Errorf("paid (pool %d, life %d -> %d) but the 'if you do' sentence did not happen", tc.ok.mana, tc.ok.life, gs.Seats[0].Life)
			}
			gs = optionalIfYouDoRun(t, tc.name, tc.cannot)
			if tc.did(gs) {
				t.Errorf("could not pay, yet the 'if you do' sentence happened")
			}
			if gs.Seats[0].ManaPool != tc.cannot.mana || gs.Seats[0].Life != tc.cannot.life {
				t.Errorf("an unaffordable payment changed pool %d->%d / life %d->%d (CR 119.4)",
					tc.cannot.mana, gs.Seats[0].ManaPool, tc.cannot.life, gs.Seats[0].Life)
			}
		})
	}
}

// "You may draw a card. If you do, discard a card": drawing loots; an
// empty library draws nothing and so discards nothing.
func TestOptionalIfYouDo_DrawThenDiscard(t *testing.T) {
	for _, name := range []string{"Lamplighter of Selhoff", "Shipwreck Looter", "Marauding Looter"} {
		t.Run(name, func(t *testing.T) {
			gs := optionalIfYouDoRun(t, name, optionalIfYouDoCase{0, 20, 10})
			if optionalIfYouDoCount(gs, "draw") == 0 {
				t.Fatalf("the optional draw did not happen")
			}
			if len(gs.Seats[0].Hand) != 1 || len(gs.Seats[0].Library) != 9 {
				t.Errorf("drew but did not discard: hand %d (want 1), library %d (want 9)", len(gs.Seats[0].Hand), len(gs.Seats[0].Library))
			}
			gs = optionalIfYouDoRun(t, name, optionalIfYouDoCase{0, 20, 0})
			if len(gs.Seats[0].Hand) != 1 {
				t.Errorf("an empty library drew nothing, yet the hand went 1 -> %d", len(gs.Seats[0].Hand))
			}
		})
	}
}

const optionalIfYouDoRows = `
{"name": "Markov Purifier", "oracle_text": "Lifelink\nAt the beginning of your end step, if you gained life this turn, you may pay {2}. If you do, draw a card.", "type_line": "Creature — Vampire Cleric", "mana_cost": "{1}{W}{B}", "cmc": 3.0, "colors": ["B", "W"], "ast": {"__ast_type__": "CardAST", "name": "Markov Purifier", "abilities": [{"__ast_type__": "Keyword", "name": "lifelink", "args": [], "raw": "lifelink"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["you gained life this turn"]}, "body": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Modification", "kind": "pay_mana_typed", "args": [2], "layer": null}}, "else_body": null}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "did_prior_action", "args": []}, "body": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}]}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your end step, if you gained life this turn, you may pay {2}. if you do, draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Death-Priest of Myrkul", "oracle_text": "Skeletons, Vampires, and Zombies you control get +1/+1.\nAt the beginning of your end step, if a creature died this turn, you may pay {1}. If you do, create a 1/1 black Skeleton creature token.", "type_line": "Creature — Tiefling Cleric", "mana_cost": "{2}{B}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Death-Priest of Myrkul", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typelist_anthem", "args": ["+1", "+1"], "layer": null}, "raw": "skeletons, vampires, and zombies you control get +1/+1"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["a creature died this turn"]}, "body": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Modification", "kind": "pay_mana_typed", "args": [1], "layer": null}}, "else_body": null}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "did_prior_action", "args": []}, "body": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["black", "skeleton"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "else_body": null}]}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your end step, if a creature died this turn, you may pay {1}. if you do, create a 1/1 black skeleton creature token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Sanguine Spy", "oracle_text": "Menace, lifelink\n{1}, Sacrifice another creature: Surveil 1. (Look at the top card of your library. You may put that card into your graveyard.)\nAt the beginning of your end step, if there are five or more mana values among cards in your graveyard, you may pay 2 life. If you do, draw a card.", "type_line": "Creature — Vampire Rogue", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Sanguine Spy", "abilities": [{"__ast_type__": "Keyword", "name": "menace", "args": [], "raw": "menace"}, {"__ast_type__": "Keyword", "name": "lifelink", "args": [], "raw": "lifelink"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "another", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Surveil", "kind": "surveil", "count": 1}, "timing_restriction": null, "raw": "{1}, sacrifice another creature: surveil 1"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["there are five or more mana values among cards in your graveyard"]}, "body": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}}, "else_body": null}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "did_prior_action", "args": []}, "body": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}]}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your end step, if there are five or more mana values among cards in your graveyard, you may pay 2 life. if you do, draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Lamplighter of Selhoff", "oracle_text": "When this creature enters, if you control another Zombie, you may draw a card. If you do, discard a card.", "type_line": "Creature — Zombie Horror", "mana_cost": "{4}{U}", "cmc": 5.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Lamplighter of Selhoff", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["you control another zombie"]}, "body": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}}, "else_body": null}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "did_prior_action", "args": []}, "body": {"__ast_type__": "Discard", "kind": "discard", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "chosen_by": "controller"}, "else_body": null}]}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, if you control another zombie, you may draw a card. if you do, discard a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Shipwreck Looter", "oracle_text": "Raid — When this creature enters, if you attacked this turn, you may draw a card. If you do, discard a card.", "type_line": "Creature — Human Pirate", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Shipwreck Looter", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["raid", "triggered", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "you_attacked_this_turn", "args": []}, "body": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}}, "else_body": null}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "did_prior_action", "args": []}, "body": {"__ast_type__": "Discard", "kind": "discard", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "chosen_by": "controller"}, "else_body": null}]}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, if you attacked this turn, you may draw a card. if you do, discard a card"}], "layer": null}, "raw": "raid - when this creature enters, if you attacked this turn, you may draw a card. if you do, discard a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Marauding Looter", "oracle_text": "Raid — At the beginning of your end step, if you attacked this turn, you may draw a card. If you do, discard a card.", "type_line": "Creature — Human Pirate", "mana_cost": "{2}{U}{R}", "cmc": 4.0, "colors": ["R", "U"], "ast": {"__ast_type__": "CardAST", "name": "Marauding Looter", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["raid", "triggered", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "you_attacked_this_turn", "args": []}, "body": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}}, "else_body": null}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "did_prior_action", "args": []}, "body": {"__ast_type__": "Discard", "kind": "discard", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "chosen_by": "controller"}, "else_body": null}]}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your end step, if you attacked this turn, you may draw a card. if you do, discard a card"}], "layer": null}, "raw": "raid - at the beginning of your end step, if you attacked this turn, you may draw a card. if you do, discard a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
