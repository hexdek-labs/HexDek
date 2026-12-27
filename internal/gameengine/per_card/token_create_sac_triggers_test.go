package per_card

import (
	"strings"
	"testing"
	"time"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r20 g1902 / r21: Mirkwood Bats ("Whenever you create or sacrifice a
// token, each opponent loses 1 life") saw ~10 tokens made and sacrificed
// and no one lost life. token_created reached per_card handlers only, and
// the sacrifice dispatcher knew no "token" / Clue / Food wording. Verbatim
// prod rows, 4 seats, full per_card registry installed.
func TestTokenCreateAndSacrificeTriggers(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(tokenTriggerRows))
	if err != nil {
		t.Fatal(err)
	}
	setup := func(name string) (*gameengine.GameState, *gameengine.Permanent) {
		gs := newGame(t, 4)
		gs.Active, gs.Turn = 0, 33
		gs.Phase, gs.Step = "main", "precombat_main"
		for s := range gs.Seats {
			gs.Seats[s].Life = 40
		}
		ast, _ := corpus.Get(name)
		p := addPerm(gs, 0, name, "creature")
		p.Card.AST = ast
		p.Card.BasePower, p.Card.BaseToughness = 2, 2
		return gs, p
	}
	makeToken := func(gs *gameengine.GameState, src *gameengine.Permanent, types ...string) *gameengine.Permanent {
		before := map[*gameengine.Permanent]bool{}
		for _, p := range gs.Seats[0].Battlefield {
			before[p] = true
		}
		pt := [2]int{1, 1}
		gameengine.ResolveEffect(gs, src, &gameast.CreateToken{Count: *gameast.NumInt(1), PT: &pt, Types: types})
		gameengine.DrainStack(gs)
		for _, p := range gs.Seats[0].Battlefield {
			if !before[p] && p.IsToken() {
				return p
			}
		}
		t.Fatalf("no token was created")
		return nil
	}
	oppLoss := func(gs *gameengine.GameState) int {
		n := 0
		for s := 1; s < 4; s++ {
			n += 40 - gs.Seats[s].Life
		}
		return n
	}

	// Mirkwood Bats: create one (3 opponents lose 1), sacrifice it (3 more).
	gs, bats := setup("Mirkwood Bats")
	tok := makeToken(gs, bats, "spirit")
	if got := oppLoss(gs); got != 3 {
		t.Errorf("Mirkwood Bats: opponents lost %d after a token was created, want 3", got)
	}
	gameengine.SacrificePermanent(gs, tok, "test")
	gameengine.DrainStack(gs)
	if got := oppLoss(gs); got != 6 {
		t.Errorf("Mirkwood Bats: opponents lost %d after the token was sacrificed, want 6", got)
	}
	// A nontoken sacrifice does nothing.
	other := addPerm(gs, 0, "Nontoken Bear", "creature")
	gameengine.SacrificePermanent(gs, other, "test")
	gameengine.DrainStack(gs)
	if got := oppLoss(gs); got != 6 {
		t.Errorf("Mirkwood Bats: a nontoken sacrifice triggered it (loss %d)", got)
	}

	// The Sackville-Bagginses: "whenever you sacrifice a token, target
	// opponent loses 1 life".
	gs, sb := setup("The Sackville-Bagginses")
	tok = makeToken(gs, sb, "spirit")
	gameengine.SacrificePermanent(gs, tok, "test")
	gameengine.DrainStack(gs)
	if got := oppLoss(gs); got != 1 {
		t.Errorf("The Sackville-Bagginses: opponents lost %d after a token sacrifice, want 1", got)
	}

	// Graf Mole: "whenever you sacrifice a Clue, you gain 3 life".
	gs, mole := setup("Graf Mole")
	clue := makeToken(gs, mole, "artifact", "clue")
	clue.Card.Types = []string{"token", "artifact", "clue"}
	gameengine.SacrificePermanent(gs, clue, "test")
	gameengine.DrainStack(gs)
	if got := gs.Seats[0].Life; got != 43 {
		t.Errorf("Graf Mole: life %d after sacrificing a Clue, want 43", got)
	}

	// Staff of the Storyteller: a story counter per creature-token event.
	gs, staff := setup("Staff of the Storyteller")
	makeToken(gs, staff, "spirit")
	if got := staff.Counters["story"]; got != 1 {
		t.Errorf("Staff of the Storyteller: %d story counters after a creature token, want 1", got)
	}
}

// Loop bound: a "whenever you create ... tokens" trigger whose effect makes
// tokens (Akim, the Soaring Wind) is not fired from the event it would
// cause again, so a board of token payoffs settles in bounded time.
func TestTokenCreatedTriggersBounded(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(tokenTriggerRows))
	if err != nil {
		t.Fatal(err)
	}
	gs := newGame(t, 4)
	gs.Active, gs.Turn = 0, 10
	for _, name := range []string{"Akim, the Soaring Wind", "Mirkwood Bats", "Staff of the Storyteller"} {
		ast, _ := corpus.Get(name)
		p := addPerm(gs, 0, name, "creature")
		p.Card.AST = ast
	}
	src := gs.Seats[0].Battlefield[0]
	done := make(chan struct{})
	go func() {
		pt := [2]int{1, 1}
		for i := 0; i < 20; i++ {
			gameengine.ResolveEffect(gs, src, &gameast.CreateToken{Count: *gameast.NumInt(1), PT: &pt, Types: []string{"spirit"}})
			gameengine.DrainStack(gs)
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(20 * time.Second):
		t.Fatal("token-created triggers did not settle within 20s")
	}
	akim := 0
	for _, e := range gs.EventLog {
		if e.Kind == "trigger_fires" && e.Source == "Akim, the Soaring Wind" && e.Details["event"] == "token_created" {
			akim++
		}
	}
	if akim != 0 {
		t.Errorf("Akim's token-making trigger fired %d times from token_created", akim)
	}
	if n := len(gs.Seats[0].Battlefield); n > 40 {
		t.Errorf("%d permanents after 20 single-token events: a trigger made more tokens", n)
	}
}

const tokenTriggerRows = `{"name": "Mirkwood Bats", "oracle_text": "Flying\nWhenever you create or sacrifice a token, each opponent loses 1 life.", "type_line": "Creature — Bat", "mana_cost": "{3}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Mirkwood Bats", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "sacrifices_filtered", "actor": {"__ast_type__": "Filter", "base": "you", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "opponent", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you create or sacrifice a token, each opponent loses 1 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Staff of the Storyteller", "oracle_text": "When this artifact enters, create a 1/1 white Spirit creature token with flying.\nWhenever you create one or more creature tokens, put a story counter on this artifact.\n{W}, {T}, Remove a story counter from this artifact: Draw a card.", "type_line": "Artifact", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Staff of the Storyteller", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["spirit"], "color": ["W"], "keywords": ["flying"], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "when this artifact enters, create a 1/1 white spirit creature token with flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "you_create_one_or_more_tokens", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "story", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you create one or more creature tokens, put a story counter on this artifact"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["remove a story counter from this artifact"]}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{w}, {t}, remove a story counter from this artifact: draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Rosie Cotton of South Lane", "oracle_text": "When Rosie Cotton enters, create a Food token. (It's an artifact with \"{2}, {T}, Sacrifice this token: You gain 3 life.\")\nWhenever you create a token, put a +1/+1 counter on target creature you control other than Rosie Cotton.", "type_line": "Legendary Creature — Halfling Peasant", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Rosie Cotton of South Lane", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": ["food", "artifact", "token"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "when rosie cotton enters, create a food token"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "create_token", "actor": {"__ast_type__": "Filter", "base": "you", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you create a token, put a +1/+1 counter on target creature you control other than rosie cotton"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Graf Mole", "oracle_text": "Whenever you sacrifice a Clue, you gain 3 life.", "type_line": "Creature — Mole Beast", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Graf Mole", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "sacrifice_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 3, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you sacrifice a clue, you gain 3 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "The Sackville-Bagginses", "oracle_text": "When The Sackville-Bagginses enter, you may sacrifice another creature or artifact. If you do, draw a card and create a Treasure token.\nWhenever you sacrifice a token, target opponent loses 1 life.", "type_line": "Legendary Creature — Halfling Citizen", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "The Sackville-Bagginses", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Modification", "kind": "trigger_clause", "args": ["when ~ enter, you may sacrifice another creature or artifact"], "layer": null}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "did_prior_action", "args": []}, "body": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}, {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": ["treasure", "artifact", "token"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}]}], "layer": null}, "raw": "when ~ enter, you may sacrifice another creature or artifact. if you do, draw a card and create a treasure token"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "sacrifice_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "opponent", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you sacrifice a token, target opponent loses 1 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Akim, the Soaring Wind", "oracle_text": "Flying\nWhenever you create one or more tokens for the first time each turn, create a 1/1 white Bird creature token with flying.\n{3}{U}{R}{W}: Creature tokens you control gain double strike until end of turn.", "type_line": "Legendary Creature — Bird Dinosaur", "mana_cost": "{2}{U}{R}{W}", "cmc": 5.0, "colors": ["R", "U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Akim, the Soaring Wind", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "you_create_one_or_more_tokens", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["bird"], "color": ["W"], "keywords": ["flying"], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you create one or more tokens for the first time each turn, create a 1/1 white bird creature token with flying"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{3}", "generic": 3, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["creature tokens you control gain double strike until end of turn"], "layer": null}, "timing_restriction": null, "raw": "{3}{u}{r}{w}: creature tokens you control gain double strike until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
