package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Graveyard-only step triggers the return scan did not read: Death Spark
// and Krovikan Horror ("with a creature card directly above it"), Nether
// Shadow ("with three or more creature cards above it ... put this card
// onto the battlefield"), Gigapede ("you may discard a card. If you do"),
// Ichorid ("you may exile a black creature card other than this card from
// your graveyard. If you do"), and Krovikan Horror's "the end step" (every
// player's end step, not only its owner's). Rows are the verbatim prod
// ast_dataset.jsonl entries.
const graveyardWordingRows = `{"name": "Death Spark", "oracle_text": "Death Spark deals 1 damage to any target.\nAt the beginning of your upkeep, if this card is in your graveyard with a creature card directly above it, you may pay {1}. If you do, return this card to your hand.", "type_line": "Instant", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Death Spark", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "~ deals 1 damage to any target"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["this card is in your graveyard with a creature card directly above it"]}, "body": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Modification", "kind": "pay_mana_typed", "args": [1], "layer": null}}, "else_body": null}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "did_prior_action", "args": []}, "body": {"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "owners_hand"}, "else_body": null}]}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, if this card is in your graveyard with a creature card directly above it, you may pay {1}. if you do, return this card to your hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ichorid", "oracle_text": "Haste\nAt the beginning of the end step, sacrifice this creature.\nAt the beginning of your upkeep, if this card is in your graveyard, you may exile a black creature card other than this card from your graveyard. If you do, return this card to the battlefield.", "type_line": "Creature — Horror", "mana_cost": "{3}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Ichorid", "abilities": [{"__ast_type__": "Keyword", "name": "haste", "args": [], "raw": "haste"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "controller"}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of the end step, sacrifice this creature"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if this card is in your graveyard, you may exile a black creature card other than this card from your graveyard"], "layer": null}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "did_prior_action", "args": []}, "body": {"__ast_type__": "Modification", "kind": "return_effect", "args": ["return this card to the battlefield"], "layer": null}, "else_body": null}]}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, if this card is in your graveyard, you may exile a black creature card other than this card from your graveyard. if you do, return this card to the battlefield"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Gigapede", "oracle_text": "Shroud (This creature can't be the target of spells or abilities.)\nAt the beginning of your upkeep, if this card is in your graveyard, you may discard a card. If you do, return this card to your hand.", "type_line": "Creature — Insect", "mana_cost": "{3}{G}{G}", "cmc": 5.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Gigapede", "abilities": [{"__ast_type__": "Keyword", "name": "shroud", "args": [], "raw": "shroud"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["this card is in your graveyard"]}, "body": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Discard", "kind": "discard", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "chosen_by": "controller"}}, "else_body": null}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "did_prior_action", "args": []}, "body": {"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "owners_hand"}, "else_body": null}]}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, if this card is in your graveyard, you may discard a card. if you do, return this card to your hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Krovikan Horror", "oracle_text": "At the beginning of the end step, if this card is in your graveyard with a creature card directly above it, you may return this card to your hand.\n{1}, Sacrifice a creature: This creature deals 1 damage to any target.", "type_line": "Creature — Horror Spirit", "mana_cost": "{3}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Krovikan Horror", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["this card is in your graveyard with a creature card directly above it"]}, "body": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "owners_hand"}}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of the end step, if this card is in your graveyard with a creature card directly above it, you may return this card to your hand"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "{1}, sacrifice a creature: this creature deals 1 damage to any target"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Nether Shadow", "oracle_text": "Haste\nAt the beginning of your upkeep, if this card is in your graveyard with three or more creature cards above it, you may put this card onto the battlefield.", "type_line": "Creature — Spirit", "mana_cost": "{B}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Nether Shadow", "abilities": [{"__ast_type__": "Keyword", "name": "haste", "args": [], "raw": "haste"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if this card is in your graveyard with three or more creature cards above it, you may put this card onto the battlefield"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, if this card is in your graveyard with three or more creature cards above it, you may put this card onto the battlefield"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func gyWordingGame(t *testing.T) (*GameState, map[string]*Card) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(graveyardWordingRows))
	if err != nil {
		t.Fatal(err)
	}
	gs := newTestGame(t, 4)
	cards := map[string]*Card{}
	for _, name := range []string{"Death Spark", "Ichorid", "Gigapede", "Krovikan Horror", "Nether Shadow"} {
		ast, ok := corpus.Get(name)
		if !ok {
			t.Fatalf("no row for %s", name)
		}
		cards[name] = &Card{Name: name, Owner: 1, AST: ast}
	}
	return gs, cards
}

func gyCreatureCard(name string, owner int, colors ...string) *Card {
	return &Card{Name: name, Owner: owner, Types: []string{"creature"}, Colors: colors}
}

func cardInZoneR11(zone []*Card, c *Card) bool {
	for _, x := range zone {
		if x == c {
			return true
		}
	}
	return false
}

func cardOnSeatBattlefield(gs *GameState, seat int, c *Card) bool {
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.Card == c {
			return true
		}
	}
	return false
}

func TestGraveyardWordings_DeathSparkWithACreatureDirectlyAbove(t *testing.T) {
	gs, cards := gyWordingGame(t)
	spark := cards["Death Spark"]
	spark.Types = []string{"instant"}
	gs.Active = 1
	gs.Seats[1].Graveyard = []*Card{spark, gyCreatureCard("Bear", 1)}
	AddMana(gs, gs.Seats[1], "R", 1, "probe")
	fireGraveyardPhaseTriggers(gs, "upkeep")
	if !cardInZoneR11(gs.Seats[1].Hand, spark) {
		t.Fatal("Death Spark (creature card directly above it, {1} paid) did not return to hand")
	}
	// Not directly above: a noncreature between them.
	gs2, cards2 := gyWordingGame(t)
	spark2 := cards2["Death Spark"]
	gs2.Active = 1
	gs2.Seats[1].Graveyard = []*Card{spark2, {Name: "Shock", Owner: 1, Types: []string{"instant"}}, gyCreatureCard("Bear", 1)}
	AddMana(gs2, gs2.Seats[1], "R", 1, "probe")
	fireGraveyardPhaseTriggers(gs2, "upkeep")
	if cardInZoneR11(gs2.Seats[1].Hand, spark2) {
		t.Fatal("Death Spark returned without a creature card directly above it")
	}
}

func TestGraveyardWordings_GigapedeDiscardsToReturn(t *testing.T) {
	gs, cards := gyWordingGame(t)
	pede := cards["Gigapede"]
	pede.Types = []string{"creature", "insect"}
	gs.Active = 1
	gs.Seats[1].Graveyard = []*Card{pede}
	gs.Seats[1].Hand = []*Card{{Name: "Filler", Owner: 1, Types: []string{"land"}}}
	fireGraveyardPhaseTriggers(gs, "upkeep")
	if !cardInZoneR11(gs.Seats[1].Hand, pede) || len(gs.Seats[1].Hand) != 1 {
		t.Fatalf("Gigapede: hand %v, want Gigapede alone (discard a card to return it)", gs.Seats[1].Hand)
	}
}

func TestGraveyardWordings_IchoridExilesABlackCreature(t *testing.T) {
	gs, cards := gyWordingGame(t)
	ich := cards["Ichorid"]
	ich.Types, ich.Colors = []string{"creature", "horror"}, []string{"B"}
	ich.BasePower, ich.BaseToughness = 3, 1
	gs.Active = 1
	fodder := gyCreatureCard("Gravecrawler", 1, "B")
	gs.Seats[1].Graveyard = []*Card{ich, gyCreatureCard("Grizzly Bears", 1, "G"), fodder}
	fireGraveyardPhaseTriggers(gs, "upkeep")
	if !cardOnSeatBattlefield(gs, 1, ich) {
		t.Fatal("Ichorid did not return to the battlefield")
	}
	if !cardInZoneR11(gs.Seats[1].Exile, fodder) {
		t.Fatal("Ichorid's cost did not exile the black creature card")
	}
}

func TestGraveyardWordings_NetherShadowThreeCreaturesAbove(t *testing.T) {
	for _, tc := range []struct {
		above int
		want  bool
	}{{3, true}, {2, false}} {
		gs, cards := gyWordingGame(t)
		shadow := cards["Nether Shadow"]
		shadow.Types, shadow.BasePower, shadow.BaseToughness = []string{"creature", "spirit"}, 1, 1
		gs.Active = 1
		gs.Seats[1].Graveyard = []*Card{shadow}
		for i := 0; i < tc.above; i++ {
			gs.Seats[1].Graveyard = append(gs.Seats[1].Graveyard, gyCreatureCard("Bear", 1))
		}
		fireGraveyardPhaseTriggers(gs, "upkeep")
		if got := cardOnSeatBattlefield(gs, 1, shadow); got != tc.want {
			t.Errorf("%d creature cards above: on battlefield = %v, want %v", tc.above, got, tc.want)
		}
	}
}

// "At the beginning of THE end step": Krovikan Horror returns at an
// opponent's end step too.
func TestGraveyardWordings_KrovikanHorrorOnAnyPlayersEndStep(t *testing.T) {
	gs, cards := gyWordingGame(t)
	horror := cards["Krovikan Horror"]
	horror.Types = []string{"creature", "horror", "spirit"}
	gs.Active = 3 // an opponent's turn
	gs.Seats[1].Graveyard = []*Card{horror, gyCreatureCard("Bear", 1)}
	fireGraveyardPhaseTriggers(gs, "end")
	if !cardInZoneR11(gs.Seats[1].Hand, horror) {
		t.Fatal("Krovikan Horror did not return at another player's end step")
	}
}
