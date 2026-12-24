package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1191 — "Up to two target creatures each get +X/+Y and gain <keyword>
// until end of turn." Before: the keyword-only arm took the text, granted
// the keyword to ONE creature and dropped the P/T entirely. Rows are the
// prod AST export verbatim.
const upToTwoPumpRows = `
{"name": "Cutthroat Maneuver", "oracle_text": "Up to two target creatures each get +1/+1 and gain lifelink until end of turn.", "type_line": "Instant", "mana_cost": "{3}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Cutthroat Maneuver", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["up to two target creatures each get +1/+1 and gain lifelink until end of turn"], "layer": null}], "layer": null}, "raw": "up to two target creatures each get +1/+1 and gain lifelink until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Press the Advantage", "oracle_text": "Up to two target creatures each get +2/+2 and gain trample until end of turn.", "type_line": "Instant", "mana_cost": "{2}{G}{G}", "cmc": 4.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Press the Advantage", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["up to two target creatures each get +2/+2 and gain trample until end of turn"], "layer": null}], "layer": null}, "raw": "up to two target creatures each get +2/+2 and gain trample until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Coordinated Assault", "oracle_text": "Up to two target creatures each get +1/+0 and gain first strike until end of turn. (They deal combat damage before creatures without first strike.)", "type_line": "Instant", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Coordinated Assault", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["up to two target creatures each get +1/+0 and gain first strike until end of turn"], "layer": null}], "layer": null}, "raw": "up to two target creatures each get +1/+0 and gain first strike until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestUpToTwoTargetsPumpAndKeyword_1191(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(upToTwoPumpRows)))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		pt   [2]int
		kw   string
	}{
		{"Press the Advantage", [2]int{4, 4}, "trample"},
		{"Cutthroat Maneuver", [2]int{3, 3}, "lifelink"},
		{"Coordinated Assault", [2]int{3, 2}, "first strike"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gs := newFixtureGame(t)
			a := addBattlefield(gs, 0, "Bear A", 2, 2, "creature")
			b := addBattlefield(gs, 0, "Bear B", 2, 2, "creature")
			small := addBattlefield(gs, 0, "Squirrel", 1, 1, "creature")
			opp := addBattlefield(gs, 1, "Opp Bear", 2, 2, "creature")
			ast, ok := c.Get(tc.name)
			if !ok {
				t.Fatalf("%s missing from fixture", tc.name)
			}
			card := &Card{Name: tc.name, AST: ast, Owner: 0, Types: []string{"instant"}}
			gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
			gs.Seats[0].ManaPool = 20
			if err := CastSpell(gs, 0, card, nil); err != nil {
				t.Fatalf("cast: %v", err)
			}
			DrainStack(gs)
			gs.InvalidateCharacteristicsCache()
			for _, p := range []*Permanent{a, b} {
				if got := [2]int{gs.PowerOf(p), gs.ToughnessOf(p)}; got != tc.pt {
					t.Errorf("%s: %v, want %v", p.Card.Name, got, tc.pt)
				}
				if !gs.HasKeywordOf(p, tc.kw) {
					t.Errorf("%s lacks %s", p.Card.Name, tc.kw)
				}
			}
			if gs.HasKeywordOf(small, tc.kw) || gs.PowerOf(small) != 1 {
				t.Errorf("a third creature was affected by an up-to-two spell")
			}
			if gs.HasKeywordOf(opp, tc.kw) || gs.PowerOf(opp) != 2 {
				t.Errorf("the opponent's creature was pumped")
			}
		})
	}
}

// Control: one creature on board still gets the full effect.
func TestUpToTwoTargets_OneCreature_1191(t *testing.T) {
	gs := newFixtureGame(t)
	a := addBattlefield(gs, 0, "Bear A", 2, 2, "creature")
	if !resolveResidualByText(gs, a, "up to two target creatures each get +2/+2 and gain trample until end of turn") {
		t.Fatalf("not handled")
	}
	gs.InvalidateCharacteristicsCache()
	if gs.PowerOf(a) != 4 || !gs.HasKeywordOf(a, "trample") {
		t.Fatalf("single creature: %d/%d trample=%v", gs.PowerOf(a), gs.ToughnessOf(a), gs.HasKeywordOf(a, "trample"))
	}
}
