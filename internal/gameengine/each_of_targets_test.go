package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "put a +1/+1 counter on each of up to two other target creatures"
// (Angelic Quartermaster) / "it deals 3 damage to each of up to two target
// creatures" (Fire Shrine Keeper): the export decoded "each of" as the noun
// (Filter{base: "of"}), which matches nothing, so these did nothing. The
// same node carries Ancient Bronze Dragon's d20 counters (tape r18 g1701).
// Verbatim prod rows, 4 seats, source on seat 0.
func TestEachOfUpToNTargets(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(eachOfTargetsRows))
	if err != nil {
		t.Fatal(err)
	}
	effectOf := func(name string, idx int) gameast.Effect {
		ast, ok := corpus.Get(name)
		if !ok {
			t.Fatalf("no row %q", name)
		}
		switch a := ast.Abilities[idx].(type) {
		case *gameast.Triggered:
			return a.Effect
		case *gameast.Activated:
			return a.Effect
		}
		t.Fatalf("%s ability %d has no effect", name, idx)
		return nil
	}
	setup := func(name string) (*GameState, *Permanent, []*Permanent, []*Permanent) {
		gs := NewGameState(4, rand.New(rand.NewSource(7)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 9, "main", "precombat_main"
		mk := func(seat int, n string, pow int) *Permanent {
			c := &Card{Name: n, Owner: seat, Types: []string{"creature"}, BasePower: pow, BaseToughness: pow}
			if ast, ok := corpus.Get(n); ok {
				c.AST = ast
			}
			p := &Permanent{Card: c, Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(),
				Counters: map[string]int{}, Flags: map[string]int{}}
			gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
			return p
		}
		src := mk(0, name, 3)
		own := []*Permanent{mk(0, "Own A", 2), mk(0, "Own B", 2), mk(0, "Own C", 2)}
		opp := []*Permanent{mk(1, "Opp A", 5), mk(2, "Opp B", 5), mk(3, "Opp C", 5)}
		return gs, src, own, opp
	}
	count := func(ps []*Permanent, f func(*Permanent) bool) int {
		n := 0
		for _, p := range ps {
			if f(p) {
				n++
			}
		}
		return n
	}

	// Angelic Quartermaster: two OTHER creatures get a +1/+1 counter.
	gs, src, own, opp := setup("Angelic Quartermaster")
	ResolveEffect(gs, src, effectOf("Angelic Quartermaster", 1))
	all := append(append([]*Permanent{}, own...), opp...)
	got := count(all, func(p *Permanent) bool { return p.Counters["+1/+1"] == 1 })
	if got != 2 || src.Counters["+1/+1"] != 0 {
		t.Errorf("Angelic Quartermaster: %d creatures got a counter (itself %d), want 2 others", got, src.Counters["+1/+1"])
	}

	// The Reaper: a -1/-1 counter on each of up to two target creatures.
	gs, src, own, opp = setup("The Reaper, King No More")
	ResolveEffect(gs, src, effectOf("The Reaper, King No More", 0))
	all = append(append([]*Permanent{src}, own...), opp...)
	if got := count(all, func(p *Permanent) bool { return p.Counters["-1/-1"] == 1 }); got != 2 {
		t.Errorf("The Reaper: %d creatures got a -1/-1 counter, want 2", got)
	}

	// Fire Shrine Keeper: 3 damage to each of two target creatures.
	gs, src, own, opp = setup("Fire Shrine Keeper")
	ResolveEffect(gs, src, effectOf("Fire Shrine Keeper", 1))
	all = append(append([]*Permanent{}, own...), opp...)
	if got := count(all, func(p *Permanent) bool { return p.MarkedDamage == 3 }); got != 2 {
		t.Errorf("Fire Shrine Keeper: %d creatures took 3 damage, want 2", got)
	}

	// Omo's "each of up to one target land and up to one target creature"
	// is a mixed list, not this shape: left alone.
	omo, _ := corpus.Get("Omo, Queen of Vesuva")
	if tr, ok := omo.Abilities[0].(*gameast.Triggered); ok {
		if cm, ok := tr.Effect.(*gameast.CounterMod); ok && cm.Target.Base != "of" {
			t.Errorf("Omo's mixed target list was rewritten to base %q", cm.Target.Base)
		}
	}
}

const eachOfTargetsRows = `{"name": "Omo, Queen of Vesuva", "oracle_text": "Whenever Omo enters or attacks, put an everything counter on each of up to one target land and up to one target creature.\nEach land with an everything counter on it is every land type in addition to its other types.\nEach nonland creature with an everything counter on it is every creature type.", "type_line": "Legendary Creature — Shapeshifter Noble", "mana_cost": "{2}{G/U}", "cmc": 3.0, "colors": ["G", "U"], "ast": {"__ast_type__": "CardAST", "name": "Omo, Queen of Vesuva", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "enter_or_attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "everything", "target": {"__ast_type__": "Filter", "base": "of", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever omo enters or attacks, put an everything counter on each of up to one target land and up to one target creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["each land with an everything counter on it is every land type in addition to its other types"], "layer": null}, "raw": "each land with an everything counter on it is every land type in addition to its other types"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "changeling_static", "args": [], "layer": null}, "raw": "each nonland creature with an everything counter on it is every creature type"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Shower of Coals", "oracle_text": "Shower of Coals deals 2 damage to each of up to three targets.\nThreshold — Shower of Coals deals 4 damage to each of those permanents and/or players instead if there are seven or more cards in your graveyard.", "type_line": "Sorcery", "mana_cost": "{3}{R}{R}", "cmc": 5.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Shower of Coals", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": 2, "target": {"__ast_type__": "Filter", "base": "of", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "~ deals 2 damage to each of up to three targets"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "threshold", "args": []}, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["threshold", "condition_only", "~ deals 4 damage to each of those permanents and/or players instead if there are seven or more cards in your graveyard"], "layer": null}, "raw": "threshold - ~ deals 4 damage to each of those permanents and/or players instead if there are seven or more cards in your graveyard"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Fire Shrine Keeper", "oracle_text": "Menace\n{7}{R}, {T}, Sacrifice this creature: It deals 3 damage to each of up to two target creatures.", "type_line": "Creature — Elemental", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Fire Shrine Keeper", "abilities": [{"__ast_type__": "Keyword", "name": "menace", "args": [], "raw": "menace"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{7}", "generic": 7, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 3, "target": {"__ast_type__": "Filter", "base": "of", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "{7}{r}, {t}, sacrifice this creature: it deals 3 damage to each of up to two target creatures"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Angelic Quartermaster", "oracle_text": "Flying\nWhen this creature enters, put a +1/+1 counter on each of up to two other target creatures.", "type_line": "Creature — Angel Soldier", "mana_cost": "{3}{W}{W}", "cmc": 5.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Angelic Quartermaster", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "of", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, put a +1/+1 counter on each of up to two other target creatures"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "The Reaper, King No More", "oracle_text": "When The Reaper enters, put a -1/-1 counter on each of up to two target creatures.\nWhenever a creature an opponent controls with a -1/-1 counter on it dies, you may put that card onto the battlefield under your control. Do this only once each turn.", "type_line": "Legendary Artifact Creature — Scarecrow", "mana_cost": "{2/B}{2/R}{2/G}", "cmc": 6.0, "colors": ["B", "G", "R"], "ast": {"__ast_type__": "CardAST", "name": "The Reaper, King No More", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "-1/-1", "target": {"__ast_type__": "Filter", "base": "of", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when the reaper enters, put a -1/-1 counter on each of up to two target creatures"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "creature_dies", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "that_card", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "battlefield", "count": 1, "optional": false, "shuffle_after": false, "reveal": true, "rest": null}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature an opponent controls with a -1/-1 counter on it dies, you may put that card onto the battlefield under your control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "once_per_turn", "args": [], "layer": null}, "raw": "do this only once each turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ancient Bronze Dragon", "oracle_text": "Flying\nWhenever this creature deals combat damage to a player, roll a d20. When you do, put X +1/+1 counters on each of up to two target creatures, where X is the result.", "type_line": "Creature — Elder Dragon", "mana_cost": "{5}{G}{G}", "cmc": 7.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Ancient Bronze Dragon", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "combat_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "roll_die", "args": [20], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature deals combat damage to a player, roll a d20"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "when_you_do", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": "x", "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "of", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when you do, put x +1/+1 counters on each of up to two target creatures, where x is the result"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
