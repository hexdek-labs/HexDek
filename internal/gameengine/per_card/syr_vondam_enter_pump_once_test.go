package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Syr Vondam's handler pumps the other creatures when it enters. Now that
// the parsed node reads "other creatures you control" as every other
// creature (#1352), the real-game cast path pushed it as well and the
// creatures got +2/+0 (re-recorded tape r3 seed 205). The handler owns the
// enter trigger.
func TestSyrVondam_OwnsItsEnterTrigger(t *testing.T) {
	if !gameengine.HasETBHook("Syr Vondam, the Lucent") {
		t.Fatal("Syr Vondam's OnETB handler must declare OwnsETBTrigger")
	}
}

// Guard: the enter pump lands exactly once.
const syrVondamRow = `18-{"name": "Syr Vondam, the Lucent", "oracle_text": "Deathtouch, lifelink\nWhenever Syr Vondam enters or attacks, other creatures you control get +1/+0 and gain deathtouch until end of turn.", "type_line": "Legendary Creature — Human Knight", "mana_cost": "{2}{W}{B}{B}", "cmc": 5.0, "colors": ["B", "W"], "ast": {"__ast_type__": "CardAST", "name": "Syr Vondam, the Lucent", "abilities": [{"__ast_type__": "Keyword", "name": "deathtouch", "args": [], "raw": "deathtouch"}, {"__ast_type__": "Keyword", "name": "lifelink", "args": [], "raw": "lifelink"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "enter_or_attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Buff", "kind": "buff", "power": 1, "toughness": 0, "target": {"__ast_type__": "Filter", "base": "other", "quantifier": "one", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "intervening_if": null, "timing_restriction": null, "raw": "whenever syr vondam enters or attacks, other creatures you control get +1/+0 and gain deathtouch until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestSyrVondam_EnterPumpsOtherCreaturesOnce(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(syrVondamRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Syr Vondam, the Lucent")
	gs := newGame(t, 2)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	seat := gs.Seats[0]
	queen := &gameengine.Permanent{Card: &gameengine.Card{Name: "Queen Marchesa", Owner: 0,
		Types: []string{"creature", "human", "assassin"}, BasePower: 3, BaseToughness: 3},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	crypt := &gameengine.Permanent{Card: &gameengine.Card{Name: "Blood Crypt", Owner: 0, Types: []string{"land"}},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	seat.Battlefield = append(seat.Battlefield, queen, crypt)
	syr := &gameengine.Card{Name: "Syr Vondam, the Lucent", Owner: 0, Types: []string{"creature", "human", "knight"},
		BasePower: 4, BaseToughness: 4, AST: ast}
	seat.Hand = []*gameengine.Card{syr}
	pool := gameengine.EnsureTypedPool(seat)
	*pool = gameengine.ColoredManaPool{Any: 5}
	seat.ManaPool = 5
	if err := gameengine.CastSpell(gs, 0, syr, nil); err != nil {
		t.Fatal(err)
	}
	gameengine.DrainStack(gs)
	if got := gs.PowerOf(queen); got != 4 {
		t.Errorf("Queen Marchesa power %d after Syr Vondam entered, want 4 (one +1/+0)", got)
	}
	if !gs.HasKeywordOf(queen, "deathtouch") {
		t.Errorf("Queen Marchesa did not gain deathtouch")
	}
}
