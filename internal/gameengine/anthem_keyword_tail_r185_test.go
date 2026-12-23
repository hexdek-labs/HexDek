package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1191 — "creatures you control get +X/+Y and gain <keyword>" dropped the
// keyword: the exporter keeps only the P/T in the anthem's args. Rows are
// the 2026-10 export's lines for these cards, verbatim.
const anthemTailRows = `
{"name": "Overrun", "oracle_text": "Creatures you control get +3/+3 and gain trample until end of turn. (Each of those creatures can deal excess combat damage to the player or planeswalker it's attacking.)", "type_line": "Sorcery", "mana_cost": "{2}{G}{G}{G}", "cmc": 5.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Overrun", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [3, 3], "layer": null}, "raw": "creatures you control get +3/+3 and gain trample until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Make a Stand", "oracle_text": "Creatures you control get +1/+0 and gain indestructible until end of turn. (Damage and effects that say \"destroy\" don't destroy them.)", "type_line": "Instant", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Make a Stand", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [1, 0], "layer": null}, "raw": "creatures you control get +1/+0 and gain indestructible until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Eldrazi Monument", "oracle_text": "Creatures you control get +1/+1 and have flying and indestructible.\nAt the beginning of your upkeep, sacrifice a creature. If you can't, sacrifice this artifact.", "type_line": "Artifact", "mana_cost": "{5}", "cmc": 5.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Eldrazi Monument", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [1, 1], "layer": null}, "raw": "creatures you control get +1/+1 and have flying and indestructible"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "controller"}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, sacrifice a creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "prev_action_response", "args": ["you", "deny"], "layer": null}, "sacrifice this artifact"], "layer": null}, "raw": "if you can't, sacrifice this artifact"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Oathsworn Giant", "oracle_text": "Vigilance\nOther creatures you control get +0/+2 and have vigilance.", "type_line": "Creature \u2014 Giant Soldier", "mana_cost": "{4}{W}{W}", "cmc": 6.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Oathsworn Giant", "abilities": [{"__ast_type__": "Keyword", "name": "vigilance", "args": [], "raw": "vigilance"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [0, 2, "other"], "layer": null}, "raw": "other creatures you control get +0/+2 and have vigilance"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func anthemTailCorpus(t *testing.T) *astload.Corpus {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(anthemTailRows)))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestAnthemKeywordTail_OverrunGivesTrampleUntilEOT(t *testing.T) {
	for _, tc := range []struct {
		name, kw   string
		pow, tough int
	}{
		{"Overrun", "trample", 3, 3},
		{"Make a Stand", "indestructible", 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			corpus := anthemTailCorpus(t)
			gs := newFixtureGame(t)
			mine := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
			theirs := addBattlefield(gs, 1, "Opp Bears", 2, 2, "creature")
			ast, ok := corpus.Get(tc.name)
			if !ok {
				t.Fatalf("%s missing from fixture", tc.name)
			}
			card := &Card{Name: tc.name, AST: ast, Types: []string{"sorcery"}, Owner: 0, CMC: 5}
			gs.Seats[0].Hand = []*Card{card}
			gs.Seats[0].ManaPool = 5
			if err := CastSpell(gs, 0, card, nil); err != nil {
				t.Fatal(err)
			}
			DrainStack(gs)
			if mine.Power() != 2+tc.pow || mine.Toughness() != 2+tc.tough {
				t.Fatalf("P/T %d/%d, want %d/%d", mine.Power(), mine.Toughness(), 2+tc.pow, 2+tc.tough)
			}
			if !gs.HasKeywordOf(mine, tc.kw) {
				t.Fatalf("your creature lacks %s after %s", tc.kw, tc.name)
			}
			if gs.HasKeywordOf(theirs, tc.kw) {
				t.Fatalf("opponent's creature gained %s", tc.kw)
			}
			ScanExpiredDurations(gs, "ending", "cleanup")
			gs.InvalidateCharacteristicsCache()
			if gs.HasKeywordOf(mine, tc.kw) {
				t.Fatalf("%s should end at cleanup", tc.kw)
			}
		})
	}
}
