package outcome

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// The judge went stale against #1909 ("creature with mana value N or
// greater/less" riders are enforced): Law-Rune Enforcer's "tap target
// creature with mana value 2 or greater" now finds no legal target on the
// scaffold (every scaffold creature has mana value 0), while the
// interpreter still expected a tap. A mana-value-filtered tap/untap is
// out of the interpreter's scope, as power/toughness riders (Extra)
// already were. Sunstrike Legionnaire ("3 or less") stays in agreement.
// Verbatim prod ast_dataset.jsonl rows.

func TestOutcome_ManaValueFilteredTapAgrees(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(staleTapManaValueRows))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Law-Rune Enforcer", "Sunstrike Legionnaire"} {
		ast, ok := corpus.Get(name)
		if !ok {
			t.Fatalf("no row for %s", name)
		}
		for _, ex := range ExtractEffects(ast) {
			if fd, ran := RunEffect(name, ex.Raw, ex.Effect); ran && fd != nil {
				t.Errorf("%s [%s]: expected %s, actual %s", name, ex.Raw, fd.Expected, fd.Actual)
			}
		}
	}
}

const staleTapManaValueRows = `{"name": "Law-Rune Enforcer", "oracle_text": "{1}, {T}: Tap target creature with mana value 2 or greater.", "type_line": "Creature — Human Soldier", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Law-Rune Enforcer", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "TapEffect", "kind": "tap", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{1}, {t}: tap target creature with mana value 2 or greater"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Sunstrike Legionnaire", "oracle_text": "This creature doesn't untap during your untap step.\nWhenever another creature enters, untap this creature.\n{T}: Tap target creature with mana value 3 or less.", "type_line": "Creature — Human Soldier", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Sunstrike Legionnaire", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "no_untap_conditional", "args": ["this creature doesn't untap during your untap step"], "layer": null}, "raw": "this creature doesn't untap during your untap step"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "another_creature_enters", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "UntapEffect", "kind": "untap", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever another creature enters, untap this creature"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "TapEffect", "kind": "tap", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{t}: tap target creature with mana value 3 or less"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
