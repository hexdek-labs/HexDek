package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Lane 17: graveyard-only upkeep triggers (Genesis, Nether Spirit, Squee)
// were never fired from the graveyard. Rows are verbatim prod entries.
const graveyardUpkeepRows = `{"name": "Squee, Goblin Nabob", "oracle_text": "At the beginning of your upkeep, you may return this card from your graveyard to your hand.", "type_line": "Legendary Creature \u2014 Goblin", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Squee, Goblin Nabob", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Recurse", "kind": "recurse", "query": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "your_graveyard", "destination": "hand"}}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, you may return this card from your graveyard to your hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Genesis", "oracle_text": "At the beginning of your upkeep, if this creature is in your graveyard, you may pay {2}{G}. If you do, return target creature card from your graveyard to your hand.", "type_line": "Creature \u2014 Incarnation", "mana_cost": "{4}{G}", "cmc": 5.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Genesis", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if this creature is in your graveyard, you may pay {2}{g}"], "layer": null}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "did_prior_action", "args": []}, "body": {"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "owners_hand"}, "else_body": null}]}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, if this creature is in your graveyard, you may pay {2}{g}. if you do, return target creature card from your graveyard to your hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Nether Spirit", "oracle_text": "At the beginning of your upkeep, if this card is the only creature card in your graveyard, you may return this card to the battlefield.", "type_line": "Creature \u2014 Spirit", "mana_cost": "{1}{B}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Nether Spirit", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if this card is the only creature card in your graveyard, you may return this card to the battlefield"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, if this card is the only creature card in your graveyard, you may return this card to the battlefield"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func gyUpkeepCard(t *testing.T, gs *GameState, seat int, name string) *Card {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(graveyardUpkeepRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	c := &Card{Name: name, Owner: seat, Types: []string{"creature"}, AST: ast, BasePower: 2, BaseToughness: 2}
	gs.Seats[seat].Graveyard = append(gs.Seats[seat].Graveyard, c)
	return c
}

func gyUpkeepInZone(z []*Card, c *Card) bool {
	for _, x := range z {
		if x == c {
			return true
		}
	}
	return false
}

func TestGraveyardUpkeep_GenesisNetherSpiritSquee(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 9, 1
	genesis := gyUpkeepCard(t, gs, 1, "Genesis")
	squee := gyUpkeepCard(t, gs, 1, "Squee, Goblin Nabob")
	big := &Card{Name: "Craterhoof Behemoth", Owner: 1, Types: []string{"creature"}, CMC: 8}
	gs.Seats[1].Graveyard = append(gs.Seats[1].Graveyard, big)
	// Another seat's graveyard upkeep cards don't trigger on seat 1's upkeep.
	otherSpirit := gyUpkeepCard(t, gs, 3, "Nether Spirit")
	AddMana(gs, gs.Seats[1], "G", 3, "test")

	FirePhaseTriggers(gs, "beginning", "upkeep")
	DrainStack(gs)

	if !gyUpkeepInZone(gs.Seats[1].Hand, squee) {
		t.Error("Squee didn't return from the graveyard to its owner's hand")
	}
	if !gyUpkeepInZone(gs.Seats[1].Hand, big) {
		t.Error("Genesis didn't return a creature card from the graveyard")
	}
	if !gyUpkeepInZone(gs.Seats[1].Graveyard, genesis) {
		t.Error("Genesis left the graveyard")
	}
	if !gyUpkeepInZone(gs.Seats[3].Graveyard, otherSpirit) {
		t.Error("seat 3's Nether Spirit triggered on seat 1's upkeep")
	}

	// Nether Spirit alone in its owner's graveyard comes back on its upkeep.
	gs.Turn, gs.Active = 10, 3
	FirePhaseTriggers(gs, "beginning", "upkeep")
	DrainStack(gs)
	back := false
	for _, p := range gs.Seats[3].Battlefield {
		if p.Card == otherSpirit {
			back = true
		}
	}
	if !back {
		t.Error("Nether Spirit, the only creature card in its graveyard, didn't return to the battlefield")
	}
}
