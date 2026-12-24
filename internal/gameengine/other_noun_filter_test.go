package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "each other Human you control" / "other creatures you control" export
// as Filter{base: "other"} with the noun dropped, and base "other" places
// no type restriction, so Thalia's Lieutenant put +1/+1 counters on lands
// and a Signet (tape r3 g201 #454-#458) and Syr Vondam's "+1/+0 to other
// creatures" went on a Blood Crypt (r3 g205 #623). Rows are verbatim prod
// ast_dataset.jsonl entries.
const otherNounRows = `
{"name": "Syr Vondam, the Lucent", "oracle_text": "Deathtouch, lifelink\nWhenever Syr Vondam enters or attacks, other creatures you control get +1/+0 and gain deathtouch until end of turn.", "type_line": "Legendary Creature — Human Knight", "mana_cost": "{2}{W}{B}{B}", "cmc": 5.0, "colors": ["B", "W"], "ast": {"__ast_type__": "CardAST", "name": "Syr Vondam, the Lucent", "abilities": [{"__ast_type__": "Keyword", "name": "deathtouch", "args": [], "raw": "deathtouch"}, {"__ast_type__": "Keyword", "name": "lifelink", "args": [], "raw": "lifelink"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "enter_or_attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Buff", "kind": "buff", "power": 1, "toughness": 0, "target": {"__ast_type__": "Filter", "base": "other", "quantifier": "one", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "intervening_if": null, "timing_restriction": null, "raw": "whenever syr vondam enters or attacks, other creatures you control get +1/+0 and gain deathtouch until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Thalia's Lieutenant", "oracle_text": "When this creature enters, put a +1/+1 counter on each other Human you control.\nWhenever another Human you control enters, put a +1/+1 counter on this creature.", "type_line": "Creature — Human Soldier", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Thalia's Lieutenant", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "other", "quantifier": "each", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, put a +1/+1 counter on each other human you control"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "another_subtype_enters", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever another human you control enters, put a +1/+1 counter on this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func otherNounAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(otherNounRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return ast
}

// Thalia's Lieutenant: "When this creature enters, put a +1/+1 counter on
// each other Human you control" — Humans only, never lands or artifacts.
func TestOtherNoun_ThaliasLieutenantCountersOnlyHumans(t *testing.T) {
	gs := sbGame(t)
	land := addBattlefield(gs, 0, "Plains", 0, 0, "land")
	signet := addBattlefield(gs, 0, "Selesnya Signet", 0, 0, "artifact")
	human := addBattlefield(gs, 0, "Veteran Ice Climber", 1, 3, "creature", "human", "scout")
	bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature", "bear")
	opp := addBattlefield(gs, 1, "Opposing Human", 1, 1, "creature", "human")
	card := &Card{Name: "Thalia's Lieutenant", Owner: 0, Types: []string{"creature", "human", "soldier"},
		ManaCostString: "{1}{W}", CMC: 2, BasePower: 1, BaseToughness: 1, AST: otherNounAST(t, "Thalia's Lieutenant")}
	sbCast(t, gs, card, 2)
	if n := human.Counters["+1/+1"]; n != 1 {
		t.Errorf("the other Human got %d counters, want 1", n)
	}
	for _, p := range []*Permanent{land, signet, bear, opp} {
		if n := p.Counters["+1/+1"]; n != 0 {
			t.Errorf("%s got %d +1/+1 counters; it is not another Human you control", p.Card.Name, n)
		}
	}
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card.Name == "Thalia's Lieutenant" && p.Counters["+1/+1"] != 0 {
			t.Errorf("Thalia's Lieutenant counted itself (%d counters)", p.Counters["+1/+1"])
		}
	}
}

// Syr Vondam's AST: "other creatures you control get +1/+0" — every other
// creature, never a land, never the source.
func TestOtherNoun_SyrVondamBuffsOtherCreatures(t *testing.T) {
	gs := sbGame(t)
	land := addBattlefield(gs, 0, "Blood Crypt", 0, 0, "land")
	a := addBattlefield(gs, 0, "Queen Marchesa", 3, 3, "creature", "human", "assassin")
	b := addBattlefield(gs, 0, "Assassin Token", 1, 1, "creature", "assassin")
	card := &Card{Name: "Syr Vondam, the Lucent", Owner: 0, Types: []string{"creature", "human", "knight"},
		ManaCostString: "{2}{W}{B}{B}", CMC: 5, BasePower: 4, BaseToughness: 4, AST: otherNounAST(t, "Syr Vondam, the Lucent")}
	sbCast(t, gs, card, 5)
	if got := gs.PowerOf(a); got != 4 {
		t.Errorf("Queen Marchesa power %d, want 4", got)
	}
	if got := gs.PowerOf(b); got != 2 {
		t.Errorf("Assassin Token power %d, want 2", got)
	}
	if got := gs.PowerOf(land); got != 0 {
		t.Errorf("Blood Crypt power %d; a land must not be buffed", got)
	}
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card.Name == "Syr Vondam, the Lucent" && gs.PowerOf(p) != 4 {
			t.Errorf("Syr Vondam buffed itself: power %d", gs.PowerOf(p))
		}
	}
}
