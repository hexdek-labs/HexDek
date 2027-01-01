package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "N damage to any target" (Lightning Bolt) was never announced: the
// exporter files it as quantifier "any", announceTargets returned nothing
// for that quantifier, and resolution aimed at the first opponent's face
// whatever the player wanted. It is now chosen as the spell is cast (CR
// 601.2c), a lethal opponent first. Rows are verbatim; four seats.
const anyTargetAnnounceRows = `{"name": "Lightning Bolt", "oracle_text": "Lightning Bolt deals 3 damage to any target.", "type_line": "Instant", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Lightning Bolt", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": 3, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "~ deals 3 damage to any target"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Shock", "oracle_text": "Shock deals 2 damage to any target.", "type_line": "Instant", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Shock", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": 2, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "~ deals 2 damage to any target"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func anyTargetAnnounce(t *testing.T, name string, lives [4]int) (*GameState, []Target) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(anyTargetAnnounceRows))
	if err != nil {
		t.Fatal(err)
	}
	a, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(1153)), nil)
	for i := range gs.Seats {
		gs.Seats[i].Life = lives[i]
	}
	addBattlefield(gs, 2, "Vampire Nighthawk", 2, 3, "creature", "vampire")
	c := &Card{Name: name, Owner: 0, AST: a, Types: []string{"instant"}}
	item := &StackItem{Card: c, Controller: 0, Effect: collectSpellEffect(c)}
	f, eff, ok := announceSpellTargetSpec(item)
	if !ok {
		t.Fatalf("%s announces its target", name)
	}
	return gs, AnnounceTargetsForEffect(gs, &Permanent{Card: c, Controller: 0, Owner: 0, Flags: map[string]int{}}, 0, f, eff)
}

func TestAnyTargetAnnounce_LightningBolt(t *testing.T) {
	_, ts := anyTargetAnnounce(t, "Lightning Bolt", [4]int{40, 40, 40, 40})
	if len(ts) != 1 {
		t.Fatalf("Lightning Bolt announces one target, got %d", len(ts))
	}
	_, ts = anyTargetAnnounce(t, "Lightning Bolt", [4]int{40, 3, 40, 40})
	if len(ts) != 1 || ts[0].Kind != TargetKindSeat || ts[0].Seat != 1 {
		t.Fatalf("3 damage to a player at 3 life knocks them out: %+v", ts)
	}
}

// Sibling (not on the benchmark): Shock, 2 damage to any target.
func TestAnyTargetAnnounce_Shock(t *testing.T) {
	_, ts := anyTargetAnnounce(t, "Shock", [4]int{40, 40, 2, 3})
	if len(ts) != 1 || ts[0].Kind != TargetKindSeat || ts[0].Seat != 2 {
		t.Fatalf("Shock takes out the player at 2, not the one at 3: %+v", ts)
	}
}
