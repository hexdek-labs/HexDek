package astload

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r7 g601/g606: Bow of Nylea's "2 damage to target creature with
// flying" and Urdnan's "target attacking creature with a +1/+1 counter on
// it" lost their riders in the export. Rows from the prod
// ast_dataset.jsonl.
const targetQualifierRows = `{"name": "Bow of Nylea", "oracle_text": "Attacking creatures you control have deathtouch.\n{1}{G}, {T}: Choose one —\n• Put a +1/+1 counter on target creature.\n• Bow of Nylea deals 2 damage to target creature with flying.\n• You gain 3 life.\n• Put up to four target cards from your graveyard on the bottom of your library in any order.", "type_line": "Legendary Enchantment Artifact", "mana_cost": "{1}{G}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Bow of Nylea", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "attacking_ally_have_kw", "args": ["deathtouch"], "layer": null}, "raw": "attacking creatures you control have deathtouch"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Damage", "kind": "damage", "amount": 2, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 3, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Modification", "kind": "put_effect", "args": ["put up to four target cards from your graveyard on the bottom of your library in any order"], "layer": null}], "pick": 1, "or_more": false}, "timing_restriction": null, "raw": "{1}{g}, {t}: choose one — • put a +1/+1 counter on target creature. ; • ~ deals 2 damage to target creature with flying. ; • you gain 3 life. ; • put up to four target cards from your graveyard on the bottom of your library in any order"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Urdnan, Dromoka Warrior", "oracle_text": "When Urdnan enters, put a +1/+1 counter on target creature.\nWhenever you attack, target attacking creature with a +1/+1 counter on it gains first strike until end of turn. If that creature has two or more +1/+1 counters on it, it gains double strike until end of turn instead.", "type_line": "Legendary Creature — Human Warrior", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Urdnan, Dromoka Warrior", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when ~ enters, put a +1/+1 counter on target creature"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "you_attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "first strike", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["attacking"]}, "duration": "until_end_of_turn"}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you attack, target attacking creature with a +1/+1 counter on it gains first strike until end of turn"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["that creature has two or more +1/+1 counters on it", "it gains double strike until end of turn instead"], "layer": null}, "raw": "if that creature has two or more +1/+1 counters on it, it gains double strike until end of turn instead"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func hasExtraT(f gameast.Filter, e string) bool {
	for _, x := range f.Extra {
		if x == e {
			return true
		}
	}
	return false
}

func TestTargetCreatureQualifiers_BowOfNyleaModeTwoOnly(t *testing.T) {
	corpus, err := LoadReader(strings.NewReader(targetQualifierRows))
	if err != nil {
		t.Fatal(err)
	}
	bow, ok := corpus.Get("Bow of Nylea")
	if !ok {
		t.Fatal("no Bow of Nylea row")
	}
	act := bow.Abilities[1].(*gameast.Activated)
	ch := act.Effect.(*gameast.Choice)
	counter := ch.Options[0].(*gameast.CounterMod)
	dmg := ch.Options[1].(*gameast.Damage)
	if !hasExtraT(dmg.Target, "flying") {
		t.Fatalf("Bow mode 2 target extras %v, want flying", dmg.Target.Extra)
	}
	if hasExtraT(counter.Target, "flying") {
		t.Fatal("the flying rider leaked into Bow mode 1 (put a +1/+1 counter on target creature)")
	}
}

func TestTargetCreatureQualifiers_UrdnanCounterRider(t *testing.T) {
	corpus, err := LoadReader(strings.NewReader(targetQualifierRows))
	if err != nil {
		t.Fatal(err)
	}
	u, ok := corpus.Get("Urdnan, Dromoka Warrior")
	if !ok {
		t.Fatal("no Urdnan row")
	}
	etb := u.Abilities[0].(*gameast.Triggered).Effect.(*gameast.CounterMod)
	if len(etb.Target.Extra) != 0 {
		t.Fatalf("Urdnan's ETB 'target creature' got extras %v", etb.Target.Extra)
	}
	g := u.Abilities[1].(*gameast.Triggered).Effect.(*gameast.GrantAbility)
	if !hasExtraT(g.Target, "with_counter:+1/+1") || !hasExtraT(g.Target, "attacking") {
		t.Fatalf("Urdnan attack target extras %v, want attacking + with_counter:+1/+1", g.Target.Extra)
	}
}
