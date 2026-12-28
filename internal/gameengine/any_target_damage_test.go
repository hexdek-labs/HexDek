package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Any target" damage hits the target chosen when the spell was cast (CR
// 115.4, 608.2b). The exporter writes "any target" as an untargeted filter,
// so the resolver ignored the announced target and its policy hit the
// first opponent: a Shock cast at seat 2 or at a creature hit seat 1. Real
// rows, CastSpell, four seats.
func TestAnyTargetDamage_HitsTheAnnouncedTarget(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(anyTargetRows))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		spell, cost string
		dmg         int
		creature    bool
	}{
		{"Shock", "{R}", 2, false},
		{"Shock", "{R}", 2, true},
		{"Lightning Helix", "{R}{W}", 3, false},
	} {
		ast, _ := corpus.Get(tc.spell)
		gs := NewGameState(4, rand.New(rand.NewSource(23)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 5, "main", "precombat_main"
		for i := range gs.Seats {
			gs.Seats[i].Life = 40
		}
		victim := &Permanent{Card: &Card{Name: "Hill Giant", Owner: 2, Types: []string{"creature", "giant"}, BasePower: 3, BaseToughness: 3},
			Controller: 2, Owner: 2, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		gs.Seats[2].Battlefield = append(gs.Seats[2].Battlefield, victim)
		c := &Card{Name: tc.spell, AST: ast, Owner: 0, Types: []string{"instant"}, ManaCostString: tc.cost, CMC: strings.Count(tc.cost, "{")}
		gs.Seats[0].Hand = append(gs.Seats[0].Hand, c)
		AddMana(gs, gs.Seats[0], "R", 1, "probe")
		if tc.cost == "{R}{W}" {
			AddMana(gs, gs.Seats[0], "W", 1, "probe")
		}
		target := Target{Kind: TargetKindSeat, Seat: 2}
		if tc.creature {
			target = Target{Kind: TargetKindPermanent, Permanent: victim, Seat: 2}
		}
		if err := CastSpell(gs, 0, c, []Target{target}); err != nil {
			t.Fatalf("%s: %v", tc.spell, err)
		}
		for s := 1; s < 4; s++ {
			want := 40
			if s == 2 && !tc.creature {
				want = 40 - tc.dmg
			}
			if gs.Seats[s].Life != want {
				t.Errorf("%s at %s: seat %d at %d life, want %d", tc.spell, map[bool]string{true: "seat 2's Hill Giant", false: "seat 2"}[tc.creature], s, gs.Seats[s].Life, want)
			}
		}
		if tc.creature && victim.MarkedDamage != tc.dmg {
			t.Errorf("%s at the Hill Giant: %d damage marked, want %d", tc.spell, victim.MarkedDamage, tc.dmg)
		}
	}
}

const anyTargetRows = `{"name": "Lightning Helix", "oracle_text": "Lightning Helix deals 3 damage to any target and you gain 3 life.", "type_line": "Instant", "mana_cost": "{R}{W}", "cmc": 2.0, "colors": ["R", "W"], "ast": {"__ast_type__": "CardAST", "name": "Lightning Helix", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Damage", "kind": "damage", "amount": 3, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 3, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}], "layer": null}, "raw": "~ deals 3 damage to any target and you gain 3 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Shock", "oracle_text": "Shock deals 2 damage to any target.", "type_line": "Instant", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Shock", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": 2, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "~ deals 2 damage to any target"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
