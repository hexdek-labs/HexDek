package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r18 g1702 #128-#132: Staggering Insight resolved onto Sunset
// Saboteur while it was phased out (Galadriel's Dismissal); r21: Ordeal of
// Thassa onto a phased-out King of the Oathbreakers. A phased-out
// permanent is treated as though it doesn't exist (CR 702.26b), so an Aura
// can't be attached to it. Verbatim prod rows, 4 seats.
func TestAuraNeverAttachesToPhasedOut(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(auraPhasedRows))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Staggering Insight", "Ordeal of Thassa"} {
		ast, _ := corpus.Get(name)
		for _, withLive := range []bool{true, false} {
			gs := NewGameState(4, rand.New(rand.NewSource(10)), nil)
			mk := func(seat int, n string, phased bool) *Permanent {
				p := &Permanent{Card: &Card{Name: n, Owner: seat, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2},
					Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(), Flags: map[string]int{}, Counters: map[string]int{},
					PhasedOut: phased}
				gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
				return p
			}
			ownPhased := mk(3, "Own Phased", true)
			oppPhased := mk(1, "Sunset Saboteur", true)
			var live *Permanent
			if withLive {
				live = mk(2, "Opponent's Live Bear", false)
			}
			aura := &Permanent{Card: &Card{Name: name, AST: ast, Owner: 3, Types: []string{"enchantment", "aura"}},
				Controller: 3, Owner: 3, Timestamp: gs.NextTimestamp(), Flags: map[string]int{}, Counters: map[string]int{}}
			gs.Seats[3].Battlefield = append(gs.Seats[3].Battlefield, aura)
			attachAuraOnETB(gs, aura)
			if aura.AttachedTo == ownPhased || aura.AttachedTo == oppPhased {
				t.Errorf("%s (live creature present=%v) attached to phased-out %s", name, withLive, aura.AttachedTo.Card.Name)
			}
			if withLive && aura.AttachedTo != live {
				t.Errorf("%s: attached to %v, want the only creature that is phased in", name, permNames([]*Permanent{aura.AttachedTo}))
			}
		}
	}
}

const auraPhasedRows = `{"name": "Staggering Insight", "oracle_text": "Enchant creature\nEnchanted creature gets +1/+1 and has lifelink and \"Whenever this creature deals combat damage to a player, draw a card.\"", "type_line": "Enchantment — Aura", "mana_cost": "{W}{U}", "cmc": 2.0, "colors": ["U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Staggering Insight", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "aura_buff_grant", "args": [1, 1, "lifelink and \"whenever this creature deals combat damage to a player, draw a card.\"", {"__ast_type__": "Filter", "base": "enchanted_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "enchanted creature gets +1/+1 and has lifelink and \"whenever this creature deals combat damage to a player, draw a card.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ordeal of Thassa", "oracle_text": "Enchant creature\nWhenever enchanted creature attacks, put a +1/+1 counter on it. Then if it has three or more +1/+1 counters on it, sacrifice this Aura.\nWhen you sacrifice this Aura, draw two cards.", "type_line": "Enchantment — Aura", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Ordeal of Thassa", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "it", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["it has three or more +1/+1 counters on it"]}, "body": {"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "controller"}, "else_body": null}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever enchanted creature attacks, put a +1/+1 counter on it. then if it has three or more +1/+1 counters on it, sacrifice this aura"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "you_sacrifice_type", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when you sacrifice this aura, draw two cards"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
