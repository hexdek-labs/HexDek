package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Gain control of target <noun> until end of turn." The exporter wrote a
// bare temp_control node with no target, and its handler always stole the
// opponents' highest-power creature: Metallic Mastery took a creature
// instead of an artifact, Claim the Firstborn ignored its mana value
// limit. astload temp_control_target.go rebuilds the sentence with its
// printed target. 4 seats; verbatim prod ast_dataset.jsonl rows.

func tempControlTargetCast(t *testing.T, name string) (gs *GameState, big, small, relic *Permanent) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(tempControlTargetRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get(name)
	if ast == nil {
		t.Fatalf("no AST for %s", name)
	}
	gs = NewGameState(4, rand.New(rand.NewSource(29)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	for i := range gs.Seats {
		gs.Seats[i].Library = []*Card{{Name: "Library Card", Owner: i}}
	}
	addBattlefield(gs, 0, "My Bear", 2, 2, "creature")
	big = addBattlefield(gs, 1, "Big Giant", 6, 6, "creature")
	big.Card.CMC = 6
	big.Tapped = true
	small = addBattlefield(gs, 2, "Small Goblin", 2, 1, "creature")
	small.Card.CMC = 2
	small.Tapped = true
	relic = addBattlefield(gs, 3, "Opponent Relic", 0, 0, "artifact")
	relic.Card.CMC = 4
	relic.Tapped = true
	card := &Card{Name: name, AST: ast, Owner: 0, Types: []string{"sorcery"}, CMC: 3}
	gs.Seats[0].Hand = []*Card{card}
	AddMana(gs, gs.Seats[0], "any", 6, "test")
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	DrainStack(gs)
	return gs, big, small, relic
}

func TestTempControlTarget_StealsThePrintedTarget(t *testing.T) {
	cases := []struct {
		name string
		want string // which opponent permanent is stolen
	}{
		{"Act of Treason", "big"},
		{"Metallic Mastery", "relic"},
		{"Claim the Firstborn", "small"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gs, big, small, relic := tempControlTargetCast(t, tc.name)
			stolen := map[string]*Permanent{"big": big, "small": small, "relic": relic}
			owner := map[string]int{"big": 1, "small": 2, "relic": 3}
			for k, p := range stolen {
				got := p.Controller == 0
				if got != (k == tc.want) {
					t.Errorf("%s: %s controlled by seat 0 = %v, want %v", tc.name, k, got, k == tc.want)
				}
			}
			p := stolen[tc.want]
			if p.Controller != 0 {
				t.FailNow()
			}
			if p.Tapped {
				t.Errorf("%s: the stolen permanent is still tapped", tc.name)
			}
			ExpireTempControlGrants(gs)
			if p.Controller != owner[tc.want] {
				t.Errorf("%s: control did not return at end of turn (controller %d)", tc.name, p.Controller)
			}
		})
	}
}

const tempControlTargetRows = `
{"name": "Act of Treason", "oracle_text": "Gain control of target creature until end of turn. Untap that creature. It gains haste until end of turn. (It can attack and {T} this turn.)", "type_line": "Sorcery", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Act of Treason", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "temp_control", "args": [], "layer": null}, "raw": "gain control of target creature until end of turn"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "UntapEffect", "kind": "untap", "target": {"__ast_type__": "Filter", "base": "that_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "untap that creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "pronoun_grant_multi", "args": ["haste"], "layer": null}, "raw": "it gains haste until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Metallic Mastery", "oracle_text": "Gain control of target artifact until end of turn. Untap that artifact. It gains haste until end of turn.", "type_line": "Sorcery", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Metallic Mastery", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "temp_control", "args": [], "layer": null}, "raw": "gain control of target artifact until end of turn"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "UntapEffect", "kind": "untap", "target": {"__ast_type__": "Filter", "base": "that_thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "untap that artifact"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "pronoun_grant_multi", "args": ["haste"], "layer": null}, "raw": "it gains haste until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Claim the Firstborn", "oracle_text": "Gain control of target creature with mana value 3 or less until end of turn. Untap that creature. It gains haste until end of turn.", "type_line": "Sorcery", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Claim the Firstborn", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "temp_control", "args": [], "layer": null}, "raw": "gain control of target creature with mana value 3 or less until end of turn"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "UntapEffect", "kind": "untap", "target": {"__ast_type__": "Filter", "base": "that_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "untap that creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "pronoun_grant_multi", "args": ["haste"], "layer": null}, "raw": "it gains haste until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
