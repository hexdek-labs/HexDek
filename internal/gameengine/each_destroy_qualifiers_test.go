package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Steel Hellkite: "{X}: Destroy each nonland permanent with mana value X
// whose controller was dealt combat damage by this creature this turn."
// The filter kept only "each nonland permanent", so the ability destroyed
// every nonland permanent, its own controller's and itself included. Row
// is verbatim; four seats.
const steelHellkiteRows = `{"name": "Steel Hellkite", "oracle_text": "Flying\n{2}: This creature gets +1/+0 until end of turn.\n{X}: Destroy each nonland permanent with mana value X whose controller was dealt combat damage by this creature this turn. Activate only once each turn.", "type_line": "Artifact Creature — Dragon", "mana_cost": "{6}", "cmc": 6.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Steel Hellkite", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Buff", "kind": "buff", "power": 1, "toughness": 0, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": null, "raw": "{2}: this creature gets +1/+0 until end of turn"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{x}", "generic": 0, "color": [], "is_x": true, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "permanent", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["non-land"]}}, "timing_restriction": null, "raw": "{x}: destroy each nonland permanent with mana value x whose controller was dealt combat damage by this creature this turn"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "timing_restriction", "args": ["activate only once"], "layer": null}, "raw": "activate only once each turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func TestEachDestroyQualifiers_SteelHellkite(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(steelHellkiteRows))
	if err != nil {
		t.Fatal(err)
	}
	a, _ := corpus.Get("Steel Hellkite")
	gs := NewGameState(4, rand.New(rand.NewSource(7018)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "postcombat_main"
	kite := addBattlefieldWithAST(gs, 0, "Steel Hellkite", 5, 5, a, "artifact", "creature", "dragon")
	mine := addBattlefield(gs, 0, "Sol Ring", 0, 0, "artifact")
	mine.Card.CMC, mine.Card.ManaCostString = 1, "{1}"
	hitOne := addBattlefield(gs, 1, "Arcane Signet", 0, 0, "artifact")
	hitOne.Card.CMC, hitOne.Card.ManaCostString = 2, "{2}"
	hitOther := addBattlefield(gs, 1, "Mind Stone", 0, 0, "artifact")
	hitOther.Card.CMC, hitOther.Card.ManaCostString = 3, "{3}"
	notHit := addBattlefield(gs, 2, "Fellwar Stone", 0, 0, "artifact")
	notHit.Card.CMC, notHit.Card.ManaCostString = 2, "{2}"
	applyCombatDamageToPlayer(gs, kite, 5, 1)

	var destroy *gameast.Destroy
	for _, ab := range a.Abilities {
		if act, ok := ab.(*gameast.Activated); ok {
			if d, ok := act.Effect.(*gameast.Destroy); ok {
				destroy = d
			}
		}
	}
	gs.Flags["x"] = 2
	ResolveEffect(gs, kite, destroy)
	on := func(p *Permanent) bool {
		for _, s := range gs.Seats {
			for _, q := range s.Battlefield {
				if q == p {
					return true
				}
			}
		}
		return false
	}
	if on(hitOne) {
		t.Fatal("seat 1 was dealt combat damage: its mana-value-2 permanent is destroyed")
	}
	if !on(hitOther) || !on(notHit) || !on(mine) || !on(kite) {
		t.Fatalf("only mana value 2 of a damaged player: mv3=%v unhit=%v mine=%v kite=%v", on(hitOther), on(notHit), on(mine), on(kite))
	}
}
