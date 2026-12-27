package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "creature with power N or greater / less", "toughness N or ...", "mana
// value N or ..." riders the exporter dropped from removal filters
// (astload stat_qualifiers.go + temp_control_target.go write them back as
// filter Extras / ManaValueOp). Retribution of the Meek destroyed every
// creature; Reaver Ambush could exile a 7/7; Wrangle stole anything.
// 4 seats; verbatim prod ast_dataset.jsonl rows.

type statFilterCase struct {
	name string
	// legal reports whether a permanent of power/toughness/mv (pt, pt, mv)
	// matches the printed rider.
	legal func(pt, mv int) bool
	mass  bool
	steal bool
}

var statFilterCases = []statFilterCase{
	{name: "Retribution of the Meek", mass: true, legal: func(pt, mv int) bool { return pt >= 4 }},
	{name: "Citywide Bust", mass: true, legal: func(pt, mv int) bool { return pt >= 4 }},
	{name: "Culling Sun", mass: true, legal: func(pt, mv int) bool { return mv <= 3 }},
	{name: "Pest Control", mass: true, legal: func(pt, mv int) bool { return mv <= 1 }},
	{name: "Stand Up for Yourself", legal: func(pt, mv int) bool { return pt >= 3 }},
	{name: "Bring Down", legal: func(pt, mv int) bool { return pt >= 4 }},
	{name: "Gallant Strike", legal: func(pt, mv int) bool { return pt >= 4 }},
	{name: "Reaver Ambush", legal: func(pt, mv int) bool { return pt <= 3 }},
	{name: "Strangling Soot", legal: func(pt, mv int) bool { return pt <= 3 }},
	{name: "Feed the Cauldron", legal: func(pt, mv int) bool { return mv <= 3 }},
	{name: "Abrupt Decay", legal: func(pt, mv int) bool { return mv <= 3 }},
	{name: "Wrangle", steal: true, legal: func(pt, mv int) bool { return pt <= 4 }},
}

// statBoard is one creature kind put on each opponent's battlefield.
type statBoard struct{ pt, mv int }

func statFilterGame(t *testing.T, name string, board []statBoard) (*GameState, [][]*Permanent) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(statFilterRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get(name)
	if ast == nil {
		t.Fatalf("no AST for %s", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(286)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	perms := make([][]*Permanent, 4)
	for seat := 1; seat < 4; seat++ {
		for _, b := range board {
			p := addBattlefield(gs, seat, "Opp Creature", b.pt, b.pt, "creature")
			p.Card.CMC = b.mv
			p.Owner, p.Card.Owner = seat, seat
			perms[seat] = append(perms[seat], p)
		}
	}
	card := &Card{Name: name, AST: ast, Owner: 0, Types: []string{"sorcery"}, CMC: 3}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	AddMana(gs, gs.Seats[0], "any", 10, "test")
	// With no legal target the cast may be refused; that is correct.
	if err := CastSpell(gs, 0, card, nil); err == nil {
		DrainStack(gs)
	}
	return gs, perms
}

// affected: destroyed/exiled, or (Wrangle) now controlled by the caster.
func statAffected(gs *GameState, p *Permanent, steal bool) bool {
	if steal {
		return p.Controller == 0
	}
	return !permOnBattlefield(gs, p)
}

func TestStatQualifierFilters_NoIllegalObjectAffected(t *testing.T) {
	small, big := statBoard{pt: 2, mv: 1}, statBoard{pt: 5, mv: 5}
	for _, tc := range statFilterCases {
		t.Run(tc.name, func(t *testing.T) {
			// Only objects that do NOT match the rider: nothing may happen.
			illegal := small
			if tc.legal(small.pt, small.mv) {
				illegal = big
			}
			if tc.legal(illegal.pt, illegal.mv) {
				t.Fatalf("case setup: both boards legal")
			}
			gs, perms := statFilterGame(t, tc.name, []statBoard{illegal})
			for seat := 1; seat < 4; seat++ {
				for _, p := range perms[seat] {
					if statAffected(gs, p, tc.steal) {
						t.Errorf("seat %d's %d/%d (mv %d) was hit though it does not match the rider",
							seat, illegal.pt, illegal.pt, illegal.mv)
					}
				}
			}
		})
	}
}

func TestStatQualifierFilters_LegalObjectsStillHit(t *testing.T) {
	small, big := statBoard{pt: 2, mv: 1}, statBoard{pt: 5, mv: 5}
	for _, tc := range statFilterCases {
		t.Run(tc.name, func(t *testing.T) {
			gs, perms := statFilterGame(t, tc.name, []statBoard{small, big})
			hits := 0
			for seat := 1; seat < 4; seat++ {
				for i, p := range perms[seat] {
					b := []statBoard{small, big}[i]
					hit := statAffected(gs, p, tc.steal)
					if hit {
						hits++
					}
					if hit && !tc.legal(b.pt, b.mv) {
						t.Errorf("seat %d's %d/%d (mv %d) was hit though it does not match the rider", seat, b.pt, b.pt, b.mv)
					}
					if tc.mass && !hit && tc.legal(b.pt, b.mv) {
						t.Errorf("seat %d's %d/%d (mv %d) matches the rider but survived", seat, b.pt, b.pt, b.mv)
					}
				}
			}
			if !tc.mass && hits != 1 {
				t.Errorf("targeted spell hit %d objects, want 1", hits)
			}
		})
	}
}

// The rider reads layer-effective power: a 3/3 with a +1/+1 counter is
// power 4 for Retribution of the Meek.
func TestStatQualifierFilters_CurrentPower(t *testing.T) {
	gs := newTestGame(t, 4)
	p := addBattlefield(gs, 1, "Grown Bear", 3, 3, "creature")
	p.Counters["+1/+1"] = 1
	q := addBattlefield(gs, 1, "Bear", 3, 3, "creature")
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(statFilterRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Retribution of the Meek")
	card := &Card{Name: "Retribution of the Meek", AST: ast, Owner: 0, Types: []string{"sorcery"}, CMC: 3}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	AddMana(gs, gs.Seats[0], "any", 10, "test")
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if permOnBattlefield(gs, p) {
		t.Errorf("the 4/4 (3/3 + counter) survived Retribution of the Meek")
	}
	if !permOnBattlefield(gs, q) {
		t.Errorf("the 3/3 was destroyed by Retribution of the Meek")
	}
}

const statFilterRows = `
{"name": "Stand Up for Yourself", "oracle_text": "Destroy target creature with power 3 or greater.", "type_line": "Instant", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Stand Up for Yourself", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target creature with power 3 or greater"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Reaver Ambush", "oracle_text": "Exile target creature with power 3 or less.", "type_line": "Instant", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Reaver Ambush", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}], "layer": null}, "raw": "exile target creature with power 3 or less"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Gallant Strike", "oracle_text": "Destroy target creature with toughness 4 or greater.\nCycling {2} ({2}, Discard this card: Draw a card.)", "type_line": "Instant", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Gallant Strike", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target creature with toughness 4 or greater"}, {"__ast_type__": "Keyword", "name": "cycling", "args": ["{2}"], "raw": "cycling {2}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Bring Down", "oracle_text": "Assist (Another player can pay up to {3} of this spell's cost.)\nDestroy target creature with power 4 or greater.", "type_line": "Sorcery", "mana_cost": "{3}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Bring Down", "abilities": [{"__ast_type__": "Keyword", "name": "assist", "args": [], "raw": "assist"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target creature with power 4 or greater"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Pest Control", "oracle_text": "Destroy all nonland permanents with mana value 1 or less.\nCycling {2} ({2}, Discard this card: Draw a card.)", "type_line": "Sorcery", "mana_cost": "{W}{B}", "cmc": 2.0, "colors": ["B", "W"], "ast": {"__ast_type__": "CardAST", "name": "Pest Control", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "permanent", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["non-land"]}}], "layer": null}, "raw": "destroy all nonland permanents with mana value 1 or less"}, {"__ast_type__": "Keyword", "name": "cycling", "args": ["{2}"], "raw": "cycling {2}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Abrupt Decay", "oracle_text": "This spell can't be countered.\nDestroy target nonland permanent with mana value 3 or less.", "type_line": "Instant", "mana_cost": "{B}{G}", "cmc": 2.0, "colors": ["B", "G"], "ast": {"__ast_type__": "CardAST", "name": "Abrupt Decay", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["uncounterable"], "layer": null}, "raw": "this spell can't be countered"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "permanent", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["non-land"]}}], "layer": null}, "raw": "destroy target nonland permanent with mana value 3 or less"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Feed the Cauldron", "oracle_text": "Destroy target creature with mana value 3 or less. If it's your turn, create a Food token. (It's an artifact with \"{2}, {T}, Sacrifice this token: You gain 3 life.\")", "type_line": "Instant", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Feed the Cauldron", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target creature with mana value 3 or less"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["if it's your turn"], "layer": null}, "raw": "if it's your turn, create a food token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Citywide Bust", "oracle_text": "Destroy all creatures with toughness 4 or greater.", "type_line": "Sorcery", "mana_cost": "{1}{W}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Citywide Bust", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy all creatures with toughness 4 or greater"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Retribution of the Meek", "oracle_text": "Destroy all creatures with power 4 or greater. They can't be regenerated.", "type_line": "Sorcery", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Retribution of the Meek", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy all creatures with power 4 or greater"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "no_regen_tail", "args": [], "layer": null}, "raw": "they can't be regenerated"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Wrangle", "oracle_text": "Gain control of target creature with power 4 or less until end of turn. Untap that creature. It gains haste until end of turn.", "type_line": "Sorcery", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Wrangle", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "temp_control", "args": [], "layer": null}, "raw": "gain control of target creature with power 4 or less until end of turn"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "UntapEffect", "kind": "untap", "target": {"__ast_type__": "Filter", "base": "that_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "untap that creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "pronoun_grant_multi", "args": ["haste"], "layer": null}, "raw": "it gains haste until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Strangling Soot", "oracle_text": "Destroy target creature with toughness 3 or less.\nFlashback {5}{R} (You may cast this card from your graveyard for its flashback cost. Then exile it.)", "type_line": "Instant", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Strangling Soot", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target creature with toughness 3 or less"}, {"__ast_type__": "Keyword", "name": "flashback", "args": ["{5}{r}"], "raw": "flashback {5}{r}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Culling Sun", "oracle_text": "Destroy each creature with mana value 3 or less.", "type_line": "Sorcery", "mana_cost": "{2}{W}{W}{B}", "cmc": 5.0, "colors": ["B", "W"], "ast": {"__ast_type__": "CardAST", "name": "Culling Sun", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy each creature with mana value 3 or less"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
