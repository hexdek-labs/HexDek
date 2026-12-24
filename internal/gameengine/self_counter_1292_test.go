package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1292 — "put a loyalty counter on Tezzeret" / "put three +1/+1 counters
// on ~" is exported with the counter's recipient as Filter{base: "thing"},
// which matches any permanent: Tezzeret's loyalty counter went on some
// other permanent (an opponent's included), Shang-Chi's +1/+1 counters
// likewise. Rows are verbatim prod ast_dataset.jsonl entries (2026-12-23
// export).
const selfCounterRows = `
{"name": "Thanos, the Mad Titan", "oracle_text": "Deathtouch, lifelink\nPower-up — {C}{W}{U}{B}{R}{G}: Put two +1/+1 counters on Thanos. Choose odd or even. Destroy each other creature with mana value of the chosen quality. (Activate each power-up ability only once. Reduce the cost by his mana cost if he entered this turn. Zero is even.)", "type_line": "Legendary Creature — Eternal Villain", "mana_cost": "{R}{W}{B}", "cmc": 3.0, "colors": ["B", "R", "W"], "ast": {"__ast_type__": "CardAST", "name": "Thanos, the Mad Titan", "abilities": [{"__ast_type__": "Keyword", "name": "deathtouch", "args": [], "raw": "deathtouch"}, {"__ast_type__": "Keyword", "name": "lifelink", "args": [], "raw": "lifelink"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 2, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": "power_up", "raw": "{c}{w}{u}{b}{r}{g}: put two +1/+1 counters on ~"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "choose_quality", "args": ["odd or even"], "layer": null}, "raw": "choose odd or even"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "other", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy each other creature with mana value of the chosen quality"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Tezzeret, Cruel Captain", "oracle_text": "Whenever an artifact you control enters, put a loyalty counter on Tezzeret.\n0: Untap target artifact or creature. If it's an artifact creature, put a +1/+1 counter on it.\n−3: Search your library for an artifact card with mana value 1 or less, reveal it, put it into your hand, then shuffle.\n−7: You get an emblem with \"At the beginning of combat on your turn, put three +1/+1 counters on target artifact you control. If it's not a creature, it becomes a 0/0 Robot artifact creature.\"", "type_line": "Legendary Planeswalker — Tezzeret", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Tezzeret, Cruel Captain", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "artifact_you_control_enters", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "loyalty", "target": {"__ast_type__": "Filter", "base": "thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an artifact you control enters, put a loyalty counter on ~"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["0"]}, "effect": {"__ast_type__": "UntapEffect", "kind": "untap", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "0: untap target artifact or creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "card_type_check", "args": ["type:artifact_creature"], "layer": null}, "put a +1/+1 counter on it"], "layer": null}, "raw": "if it's an artifact creature, put a +1/+1 counter on it"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−3"]}, "effect": {"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "card", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["an artifact card with mana value 1 or less, reveal it"]}, "destination": "hand", "count": 1, "optional": false, "shuffle_after": true, "reveal": false, "rest": null}, "timing_restriction": null, "raw": "−3: search your library for an artifact card with mana value 1 or less, reveal it, put it into your hand, then shuffle"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−7"]}, "effect": {"__ast_type__": "Modification", "kind": "emblem_typed", "args": ["at the beginning of combat on your turn, put three +1/+1 counters on target artifact you control. if it's not a creature, it becomes a 0/0 robot artifact creature."], "layer": null}, "timing_restriction": null, "raw": "−7: you get an emblem with \"at the beginning of combat on your turn, put three +1/+1 counters on target artifact you control. if it's not a creature, it becomes a 0/0 robot artifact creature.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Shang-Chi, Martial Mentor", "oracle_text": "If one or more +1/+1 counters would be put on a creature you control, twice that many +1/+1 counters are put on that creature instead.\nPower-up — {5}{G}{G}: Put three +1/+1 counters on Shang-Chi. (Activate each power-up ability only once. Reduce the cost by his mana cost if he entered this turn.)", "type_line": "Legendary Creature — Human Warrior Hero", "mana_cost": "{3}{G}{G}", "cmc": 5.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Shang-Chi, Martial Mentor", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "counter_replacement_double", "args": ["+1/+1", "a creature you control", "+1/+1", "that creature"], "layer": null}, "raw": "if one or more +1/+1 counters would be put on a creature you control, twice that many +1/+1 counters are put on that creature instead"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{5}", "generic": 5, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 3, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": "power_up", "raw": "{5}{g}{g}: put three +1/+1 counters on ~"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func selfCounterAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(selfCounterRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return ast
}

// Tezzeret, Cruel Captain: an artifact entering puts a loyalty counter on
// Tezzeret, not on another permanent.
func TestSelfCounter_TezzeretLoyaltyGoesOnTezzeret(t *testing.T) {
	ast := selfCounterAST(t, "Tezzeret, Cruel Captain")
	var trig *gameast.Triggered
	for _, ab := range ast.Abilities {
		if tr, ok := ab.(*gameast.Triggered); ok {
			trig = tr
			break
		}
	}
	for seed := int64(0); seed < 6; seed++ {
		gs := sbGame(t)
		tez := addBattlefieldWithAST(gs, 0, "Tezzeret, Cruel Captain", 0, 0, ast, "legendary", "planeswalker", "tezzeret")
		tez.Counters["loyalty"] = 4
		other := addBattlefield(gs, 1, "Ornithopter", 0, 2, "artifact", "creature")
		mine := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
		PushTriggeredAbilityNode(gs, tez, trig)
		DrainStack(gs)
		if tez.Counters["loyalty"] != 5 || other.Counters["loyalty"] != 0 || mine.Counters["loyalty"] != 0 {
			t.Fatalf("loyalty: Tezzeret %d, opponent's artifact %d, own creature %d; want 5/0/0",
				tez.Counters["loyalty"], other.Counters["loyalty"], mine.Counters["loyalty"])
		}
	}
}

// Shang-Chi: "{5}{G}{G}: Put three +1/+1 counters on Shang-Chi."
func TestSelfCounter_ShangChiCountersOnItself(t *testing.T) {
	gs := sbGame(t)
	ast := selfCounterAST(t, "Shang-Chi, Martial Mentor")
	sc := addBattlefieldWithAST(gs, 0, "Shang-Chi, Martial Mentor", 3, 3, ast, "legendary", "creature", "human", "monk")
	big := addBattlefield(gs, 0, "Craw Wurm", 6, 4, "creature")
	opp := addBattlefield(gs, 1, "Hill Giant", 3, 3, "creature")
	idx := -1
	for i, ab := range ast.Abilities {
		if a, ok := ab.(*gameast.Activated); ok && strings.Contains(a.Raw, "three +1/+1") {
			idx = i
		}
	}
	p := EnsureTypedPool(gs.Seats[0])
	*p = ColoredManaPool{Any: 7}
	gs.Seats[0].ManaPool = 7
	if err := ActivateAbility(gs, 0, sc, idx, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if sc.Counters["+1/+1"] != 3 || big.Counters["+1/+1"] != 0 || opp.Counters["+1/+1"] != 0 {
		t.Errorf("+1/+1 counters: Shang-Chi %d, Craw Wurm %d, Hill Giant %d; want 3/0/0",
			sc.Counters["+1/+1"], big.Counters["+1/+1"], opp.Counters["+1/+1"])
	}
}
