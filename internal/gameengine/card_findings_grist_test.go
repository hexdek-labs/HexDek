package gameengine

import (
	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"math/rand"
	"strings"
	"testing"
)

const auditGristRow = `{"name": "Grist, the Hunger Tide", "oracle_text": "As long as Grist isn't on the battlefield, it's a 1/1 Insect creature in addition to its other types.\n+1: Create a 1/1 black and green Insect creature token, then mill a card. If an Insect card was milled this way, put a loyalty counter on Grist and repeat this process.\n−2: You may sacrifice a creature. When you do, destroy target creature or planeswalker.\n−5: Each opponent loses life equal to the number of creature cards in your graveyard.", "type_line": "Legendary Planeswalker — Grist", "mana_cost": "{1}{B}{G}", "cmc": 3.0, "colors": ["B", "G"], "ast": {"__ast_type__": "CardAST", "name": "Grist, the Hunger Tide", "abilities": [{"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as ~ isn't on the battlefield, it's a 1/1 insect creature in addition to its other types"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as ~ isn't on the battlefield, it's a 1/1 insect creature in addition to its other types"], "layer": null}, "raw": "as long as ~ isn't on the battlefield, it's a 1/1 insect creature in addition to its other types"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["+1"]}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["create a 1/1 black and green insect creature token, then mill a card"], "layer": null}, "timing_restriction": null, "raw": "+1: create a 1/1 black and green insect creature token, then mill a card"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["an insect card was milled this way", "put a loyalty counter on ~ and repeat this process"], "layer": null}, "raw": "if an insect card was milled this way, put a loyalty counter on ~ and repeat this process"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−2"]}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "controller"}}, "timing_restriction": null, "raw": "−2: you may sacrifice a creature"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "when_you_do", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when you do, destroy target creature or planeswalker"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−5"]}, "effect": {"__ast_type__": "Modification", "kind": "each_player_effect", "args": ["each opponent loses life equal to the number of creature cards in your graveyard"], "layer": null}, "timing_restriction": null, "raw": "−5: each opponent loses life equal to the number of creature cards in your graveyard"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func auditGristCard(t *testing.T) *Card {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(auditGristRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Grist, the Hunger Tide")
	if !ok {
		t.Fatal("Grist AST missing")
	}
	return &Card{Name: "Grist, the Hunger Tide", Owner: 0, AST: ast, Types: []string{"legendary", "planeswalker", "grist"}, TypeLine: "Legendary Planeswalker \u2014 Grist", CMC: 3, Colors: []string{"B", "G"}}
}

func TestCardFindings_GristZoneFilters(t *testing.T) {
	c := auditGristCard(t)
	for _, tc := range []struct {
		name string
		f    gameast.Filter
		want bool
	}{
		{"creature", gameast.Filter{Base: "creature"}, true},
		{"insect", gameast.Filter{Base: "creature", CreatureTypes: []string{"insect"}}, true},
		{"planeswalker", gameast.Filter{Base: "planeswalker"}, true},
		{"legendary_creature", gameast.Filter{Base: "creature", Extra: []string{"legendary"}}, true},
		{"not_noncreature", gameast.Filter{Base: "noncreature"}, false},
		{"not_human", gameast.Filter{Base: "creature", CreatureTypes: []string{"human"}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if cardMatchesTutorFilter(c, tc.f) != tc.want {
				t.Errorf("AUDIT_MISMATCH: library filter %s want %t", tc.name, tc.want)
			}
			if cardMatchesFilter(c, tc.f) != tc.want {
				t.Errorf("AUDIT_MISMATCH: graveyard filter %s want %t", tc.name, tc.want)
			}
		})
	}
	other := &Card{Name: "Ordinary planeswalker", Types: []string{"legendary", "planeswalker"}, TypeLine: "Legendary Planeswalker"}
	if cardMatchesFilter(other, gameast.Filter{Base: "creature"}) {
		t.Error("AUDIT_MISMATCH: ordinary planeswalker became a creature")
	}
	if CardHasTypeExact(c, "creature") || CardHasTypeExact(c, "insect") || c.BasePower != 0 || c.BaseToughness != 0 {
		t.Error("AUDIT_MISMATCH: printed characteristics mutated")
	}
}

func TestCardFindings_GristSpellClassification(t *testing.T) {
	c := auditGristCard(t)
	if !spellHasWord(c, "creature") || !spellHasWord(c, "planeswalker") {
		t.Error("AUDIT_MISMATCH: Grist spell must be both creature and planeswalker")
	}
	if !CardIsCreatureType(c, "insect") || CardIsCreatureType(c, "grist") {
		t.Error("AUDIT_MISMATCH: incorrect creature subtype of Grist spell")
	}
	gs := NewGameState(2, rand.New(rand.NewSource(72)), nil)
	p := &Permanent{Card: c, Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Flags: map[string]int{}, Counters: map[string]int{"loyalty": 3}}
	gs.Seats[0].Battlefield = []*Permanent{p}
	gs.InvalidateCharacteristicsCache()
	if gs.IsCreatureOf(p) || PermanentIsCreatureType(gs, p, "insect") {
		t.Error("AUDIT_MISMATCH: outside-zone rule leaked onto battlefield")
	}
	if !p.IsPlaneswalker() {
		t.Error("AUDIT_MISMATCH: lost printed planeswalker type")
	}
}
