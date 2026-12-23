package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1220 — static anthems were inert on real data: the exporter leaves
// `layer` null on every anthem / token_anthem Static and the layer gate in
// registerASTStaticEffects skipped them. Rows are the 2026-10 export's lines,
// verbatim (layer null), and the permanents enter through the real cast path.
const staticAnthemRows = `
{"name": "Benalish Marshal", "oracle_text": "Other creatures you control get +1/+1.", "type_line": "Creature \u2014 Human Knight", "mana_cost": "{W}{W}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Benalish Marshal", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [1, 1, "other"], "layer": null}, "raw": "other creatures you control get +1/+1"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Black Panther, Most Dangerous", "oracle_text": "Whenever Black Panther is dealt damage, he deals that much damage to any other target.\nPower-up \u2014 {5}{W}{W}: Put two +1/+1 counters on Black Panther. Other creatures you control get +2/+2 until end of turn. (Activate each power-up ability only once. Reduce the cost by his mana cost if he entered this turn.)", "type_line": "Legendary Creature \u2014 Human Warrior Hero", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Black Panther, Most Dangerous", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "dealt_damage", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["he deals that much damage to any other target"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever ~ panther is dealt damage, he deals that much damage to any other target"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{5}", "generic": 5, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 2, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": "power_up", "raw": "{5}{w}{w}: put two +1/+1 counters on ~ panther"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [2, 2, "other"], "layer": null}, "raw": "other creatures you control get +2/+2 until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Elesh Norn, Grand Cenobite", "oracle_text": "Vigilance\nOther creatures you control get +2/+2.\nCreatures your opponents control get -2/-2.", "type_line": "Legendary Creature \u2014 Phyrexian Praetor", "mana_cost": "{5}{W}{W}", "cmc": 7.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Elesh Norn, Grand Cenobite", "abilities": [{"__ast_type__": "Keyword", "name": "vigilance", "args": [], "raw": "vigilance"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [2, 2, "other"], "layer": null}, "raw": "other creatures you control get +2/+2"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [-2, -2, "opponents"], "layer": null}, "raw": "creatures your opponents control get -2/-2"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Eldrazi Monument", "oracle_text": "Creatures you control get +1/+1 and have flying and indestructible.\nAt the beginning of your upkeep, sacrifice a creature. If you can't, sacrifice this artifact.", "type_line": "Artifact", "mana_cost": "{5}", "cmc": 5.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Eldrazi Monument", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [1, 1], "layer": null}, "raw": "creatures you control get +1/+1 and have flying and indestructible"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "controller"}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, sacrifice a creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "prev_action_response", "args": ["you", "deny"], "layer": null}, "sacrifice this artifact"], "layer": null}, "raw": "if you can't, sacrifice this artifact"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Intangible Virtue", "oracle_text": "Creature tokens you control get +1/+1 and have vigilance.", "type_line": "Enchantment", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Intangible Virtue", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "token_anthem", "args": [1, 1, "vigilance"], "layer": null}, "raw": "creature tokens you control get +1/+1 and have vigilance"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Oathsworn Giant", "oracle_text": "Vigilance\nOther creatures you control get +0/+2 and have vigilance.", "type_line": "Creature \u2014 Giant Soldier", "mana_cost": "{4}{W}{W}", "cmc": 6.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Oathsworn Giant", "abilities": [{"__ast_type__": "Keyword", "name": "vigilance", "args": [], "raw": "vigilance"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [0, 2, "other"], "layer": null}, "raw": "other creatures you control get +0/+2 and have vigilance"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Glorious Anthem", "oracle_text": "Creatures you control get +1/+1.", "type_line": "Enchantment", "mana_cost": "{1}{W}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Glorious Anthem", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [1, 1], "layer": null}, "raw": "creatures you control get +1/+1"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func staticAnthemCorpus(t *testing.T) *astload.Corpus {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(staticAnthemRows)))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// castPermanent casts name from seat 0's hand and resolves it.
func castPermanent(t *testing.T, gs *GameState, c *astload.Corpus, name string, types []string, pow, tough int) *Permanent {
	t.Helper()
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("%s missing from fixture", name)
	}
	card := &Card{Name: name, AST: ast, Owner: 0, Types: types, BasePower: pow, BaseToughness: tough}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	gs.Seats[0].ManaPool = 20
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	DrainStack(gs)
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == card {
			gs.InvalidateCharacteristicsCache()
			return p
		}
	}
	t.Fatalf("%s did not reach the battlefield", name)
	return nil
}

func pt(gs *GameState, p *Permanent) [2]int { return [2]int{gs.PowerOf(p), gs.ToughnessOf(p)} }

func TestStaticAnthem_RealRowsApply(t *testing.T) {
	c := staticAnthemCorpus(t)
	for _, tc := range []struct {
		name          string
		types         []string
		mine, theirs  [2]int
		selfUnchanged bool
	}{
		{"Glorious Anthem", []string{"enchantment"}, [2]int{3, 3}, [2]int{2, 2}, false},
		{"Benalish Marshal", []string{"creature"}, [2]int{3, 3}, [2]int{2, 2}, true},
		{"Elesh Norn, Grand Cenobite", []string{"creature", "legendary"}, [2]int{4, 4}, [2]int{0, 0}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gs := newFixtureGame(t)
			mine := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
			theirs := addBattlefield(gs, 1, "Opp Bears", 2, 2, "creature")
			src := castPermanent(t, gs, c, tc.name, tc.types, 3, 3)
			if got := pt(gs, mine); got != tc.mine {
				t.Errorf("your creature %v, want %v", got, tc.mine)
			}
			if got := pt(gs, theirs); got != tc.theirs {
				t.Errorf("opponent's creature %v, want %v", got, tc.theirs)
			}
			if tc.selfUnchanged {
				if got := pt(gs, src); got != [2]int{3, 3} {
					t.Errorf("'other creatures' anthem changed its source: %v", got)
				}
			}
		})
	}
}

func TestStaticAnthem_TokenAnthemOnlyTokens(t *testing.T) {
	c := staticAnthemCorpus(t)
	gs := newFixtureGame(t)
	bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
	tok := CreateCreatureToken(gs, 0, "Soldier", []string{"creature", "soldier"}, 1, 1)
	castPermanent(t, gs, c, "Intangible Virtue", []string{"enchantment"}, 0, 0)
	if got := pt(gs, tok); got != [2]int{2, 2} {
		t.Errorf("token %v, want [2 2]", got)
	}
	if got := pt(gs, bear); got != [2]int{2, 2} {
		t.Errorf("nontoken %v, want [2 2]", got)
	}
}

// Black Panther's "other creatures you control get +2/+2 until end of turn"
// was exported as a Static on the permanent; it must not become a permanent
// anthem.
func TestStaticAnthem_EOTStaticStaysOff(t *testing.T) {
	c := staticAnthemCorpus(t)
	gs := newFixtureGame(t)
	bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
	castPermanent(t, gs, c, "Black Panther, Most Dangerous", []string{"creature", "legendary"}, 4, 4)
	if got := pt(gs, bear); got != [2]int{2, 2} {
		t.Errorf("Black Panther's until-end-of-turn text became a static anthem: bear %v", got)
	}
}

func TestStaticAnthem_KeywordTail(t *testing.T) {
	c := staticAnthemCorpus(t)
	gs := newFixtureGame(t)
	bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
	opp := addBattlefield(gs, 1, "Opp Bears", 2, 2, "creature")
	castPermanent(t, gs, c, "Eldrazi Monument", []string{"artifact"}, 0, 0)
	if got := pt(gs, bear); got != [2]int{3, 3} {
		t.Errorf("Eldrazi Monument anthem: bear %v, want [3 3]", got)
	}
	for _, kw := range []string{"flying", "indestructible"} {
		if !gs.HasKeywordOf(bear, kw) {
			t.Errorf("Eldrazi Monument: your creature lacks %s", kw)
		}
		if gs.HasKeywordOf(opp, kw) {
			t.Errorf("Eldrazi Monument: opponent's creature has %s", kw)
		}
	}
	giant := castPermanent(t, gs, c, "Oathsworn Giant", []string{"creature"}, 3, 4)
	if !gs.HasKeywordOf(bear, "vigilance") || gs.ToughnessOf(bear) != 5 {
		t.Errorf("Oathsworn Giant: bear vigilance=%v toughness=%d, want true/5", gs.HasKeywordOf(bear, "vigilance"), gs.ToughnessOf(bear))
	}
	if gs.HasKeywordOf(opp, "vigilance") {
		t.Errorf("Oathsworn Giant: opponent's creature has vigilance")
	}
	_ = giant
}
