package astload

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// target_controller_1321_test.go — #1321. The Destined Thief's "{U}, {T}:
// Another target creature you control can't be blocked this turn" exported
// with you_control=false, so the AI pointed it at opponents' creatures.

func grantRow(name, raw string, youControl bool) string {
	yc := "false"
	if youControl {
		yc = "true"
	}
	return `{"name":"` + name + `","ast":{"__ast_type__":"CardAST","name":"` + name + `","abilities":[` +
		`{"__ast_type__":"Activated","cost":{"__ast_type__":"Cost","mana":null,"tap":true,"untap":false,"sacrifice":null,"discard":null,"pay_life":null,"exile_self":false,"return_self_to_hand":false,"remove_counters":null,"extra":[]},` +
		`"effect":{"__ast_type__":"GrantAbility","kind":"grant_ability","ability_name":"unblockable","target":{"__ast_type__":"Filter","base":"creature","quantifier":"one","count":null,"targeted":true,"you_control":` + yc + `,"opponent_controls":false,"nontoken":false,"creature_types":[],"color_filter":[],"color_exclude":[],"mana_value_op":null,"mana_value":null,"extra":[]},"duration":"until_end_of_turn"},` +
		`"timing_restriction":null,"raw":"` + raw + `"}],"parse_errors":[],"fully_parsed":true,"faces":[]}}`
}

func grantTarget(t *testing.T, c *Corpus, name string) gameast.Filter {
	t.Helper()
	card, ok := c.Get(name)
	if !ok {
		t.Fatalf("%s not loaded", name)
	}
	return card.Abilities[0].(*gameast.Activated).Effect.(*gameast.GrantAbility).Target
}

func TestTargetController_RecoveredFromText(t *testing.T) {
	c := r140Load(t,
		grantRow("Thief Probe", "{u}, {t}: another target creature you control can't be blocked this turn", false),
		grantRow("Opp Probe", "{t}: target creature an opponent controls can't block this turn", false),
		grantRow("Plain Probe", "{t}: target creature can't block this turn", false),
		grantRow("Two Probe", "{t}: target creature you control fights target creature you don't control", false),
	)
	th := grantTarget(t, c, "Thief Probe")
	if !th.YouControl {
		t.Fatalf("Thief: you_control not recovered: %+v", th)
	}
	hasAnother := false
	for _, e := range th.Extra {
		if e == "another" {
			hasAnother = true
		}
	}
	if !hasAnother {
		t.Fatalf("Thief: 'another' not recovered: %+v", th)
	}
	if op := grantTarget(t, c, "Opp Probe"); !op.OpponentControls || op.YouControl {
		t.Fatalf("Opp: opponent_controls not recovered: %+v", op)
	}
	if pl := grantTarget(t, c, "Plain Probe"); pl.YouControl || pl.OpponentControls {
		t.Fatalf("Plain: a controller was invented: %+v", pl)
	}
	if two := grantTarget(t, c, "Two Probe"); two.YouControl || two.OpponentControls {
		t.Fatalf("two-target text must be left alone: %+v", two)
	}
}
