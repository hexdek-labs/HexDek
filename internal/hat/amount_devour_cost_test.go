package hat

// Devour and the "any number" additional costs through the how-many
// decision: Mycoloth never devoured (ApplyDevour had no caller), Torgaar's
// "you may sacrifice any number of creatures. This spell costs {2} less
// for each" and Gorex's "exile any number of creature cards from your
// graveyard" were never offered, so both cost their full {6}{B}{B}. Live
// rows; four seats.

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

func devourCorpus(t *testing.T) *astload.Corpus {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(devourRows))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func castCreature(t *testing.T, gs *gameengine.GameState, name, cost string, cmc int) *gameengine.Permanent {
	t.Helper()
	ast, _ := devourCorpus(t).Get(name)
	c := &gameengine.Card{Name: name, AST: ast, Owner: 0, Types: []string{"creature"}, ManaCostString: cost, CMC: cmc, BasePower: 3, BaseToughness: 3}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, c)
	if err := gameengine.CastSpell(gs, 0, c, nil); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	for len(gs.Stack) > 0 {
		gameengine.ResolveStackTop(gs)
	}
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == c {
			return p
		}
	}
	t.Fatalf("%s did not enter", name)
	return nil
}

// Mycoloth devours the two Saproling tokens: 4 counters.
func TestDevour_MycolothEatsTokens(t *testing.T) {
	gs := modeSetGame(t, &GreedyHat{})
	a, b := tokenPerm(gs, 0, "Saproling"), tokenPerm(gs, 0, "Saproling")
	bear := modeSetPerm(gs, 0, "Bear", []string{"creature", "bear"}, 2, 2)
	gameengine.AddMana(gs, gs.Seats[0], "G", 2, "test")
	gameengine.AddMana(gs, gs.Seats[0], "C", 3, "test")
	myc := castCreature(t, gs, "Mycoloth", "{3}{G}{G}", 5)
	if modeSetOnBF(gs, a) || modeSetOnBF(gs, b) || !modeSetOnBF(gs, bear) {
		t.Errorf("devoured the wrong creatures")
	}
	if got := myc.Counters["+1/+1"]; got != 4 {
		t.Errorf("%d +1/+1 counters, want 4 (devour 2 x 2)", got)
	}
}

// Torgaar with four mana and two tokens: sacrifice both, pay {B}{B}+{2}.
func TestAnyNumberCost_TorgaarSacrificesToAfford(t *testing.T) {
	gs := modeSetGame(t, &GreedyHat{})
	a, b := tokenPerm(gs, 0, "Zombie"), tokenPerm(gs, 0, "Zombie")
	gameengine.AddMana(gs, gs.Seats[0], "B", 2, "test")
	gameengine.AddMana(gs, gs.Seats[0], "C", 2, "test")
	castCreature(t, gs, "Torgaar, Famine Incarnate", "{6}{B}{B}", 8)
	if modeSetOnBF(gs, a) || modeSetOnBF(gs, b) {
		t.Errorf("the tokens were not sacrificed for the reduction")
	}
	if got := gameengine.EnsureTypedPool(gs.Seats[0]).Total(); got != 0 {
		t.Errorf("pool %d, want 0", got)
	}
}

// Gorex (not on the benchmark) with {B}{B} and three creature cards in the
// graveyard: exile them all, cast for {B}{B}.
func TestAnyNumberCost_GorexExilesGraveyardCreatures(t *testing.T) {
	gs := modeSetGame(t, &GreedyHat{})
	for i := 0; i < 3; i++ {
		gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, &gameengine.Card{Name: "Dead Bear", Owner: 0, Types: []string{"creature"}})
	}
	gameengine.AddMana(gs, gs.Seats[0], "B", 2, "test")
	castCreature(t, gs, "Gorex, the Tombshell", "{6}{B}{B}", 8)
	if n := len(gs.Seats[0].Graveyard); n != 0 {
		t.Errorf("%d creature cards left in the graveyard, want them exiled", n)
	}
}

const devourRows = `{"name": "Mycoloth", "oracle_text": "Devour 2 (As this creature enters, you may sacrifice any number of creatures. It enters with twice that many +1/+1 counters on it.)\nAt the beginning of your upkeep, create a 1/1 green Saproling creature token for each +1/+1 counter on this creature.", "type_line": "Creature — Fungus", "mana_cost": "{3}{G}{G}", "cmc": 5.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Mycoloth", "abilities": [{"__ast_type__": "Keyword", "name": "devour", "args": [2], "raw": "devour 2"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["create a 1/1 green saproling creature token for each +1/+1 counter on this creature"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, create a 1/1 green saproling creature token for each +1/+1 counter on this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Torgaar, Famine Incarnate", "oracle_text": "As an additional cost to cast this spell, you may sacrifice any number of creatures. This spell costs {2} less to cast for each creature sacrificed this way.\nWhen Torgaar enters, up to one target player's life total becomes half their starting life total, rounded down.", "type_line": "Legendary Creature — Avatar", "mana_cost": "{6}{B}{B}", "cmc": 8.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Torgaar, Famine Incarnate", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "additional_cost", "args": ["as an additional cost to cast this spell, you may sacrifice any number of creatures. this spell costs {2} less to cast for each creature sacrificed this way"], "layer": null}, "raw": "as an additional cost to cast this spell, you may sacrifice any number of creatures. this spell costs {2} less to cast for each creature sacrificed this way"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["up to one target player's life total becomes half their starting life total, rounded down"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when ~ enters, up to one target player's life total becomes half their starting life total, rounded down"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Gorex, the Tombshell", "oracle_text": "As an additional cost to cast this spell, you may exile any number of creature cards from your graveyard. This spell costs {2} less to cast for each card exiled this way.\nDeathtouch\nWhenever Gorex attacks or dies, choose a card at random exiled with Gorex and put that card into its owner's hand.", "type_line": "Legendary Creature — Zombie Turtle", "mana_cost": "{6}{B}{B}", "cmc": 8.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Gorex, the Tombshell", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "additional_cost", "args": ["as an additional cost to cast this spell, you may exile any number of creature cards from your graveyard. this spell costs {2} less to cast for each card exiled this way"], "layer": null}, "raw": "as an additional cost to cast this spell, you may exile any number of creature cards from your graveyard. this spell costs {2} less to cast for each card exiled this way"}, {"__ast_type__": "Keyword", "name": "deathtouch", "args": [], "raw": "deathtouch"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "or_dies_trigger_tail", "args": ["or dies, choose a card at random exiled with ~ and put that card into its owner's hand"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever ~ attacks or dies, choose a card at random exiled with ~ and put that card into its owner's hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
