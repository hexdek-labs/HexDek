package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "You may <action>" asks the controller (optional_action.go). Before,
// every "may" was taken for every player. 4 seats; verbatim rows.

type optionalHat struct {
	GreedyHatStub
	take   bool
	offers []OptionalActionOffer
}

func (h *optionalHat) ChooseOptionalAction(gs *GameState, seat int, o OptionalActionOffer) bool {
	h.offers = append(h.offers, o)
	return h.take
}

func optionalActionAST(t *testing.T, name string) *Card {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(optionalActionRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	return &Card{Name: name, AST: ast}
}

// Cavalier of Night (not on the benchmark): "When this creature enters,
// you may sacrifice another creature."
func TestOptionalAction_CavalierOfNightSacrifice(t *testing.T) {
	for _, take := range []bool{true, false} {
		h := &optionalHat{take: take}
		gs := newTestGame(t, 4)
		gs.Turn, gs.Active, gs.Phase, gs.Step = 3, 0, "main", "precombat_main"
		gs.Seats[0].Hat = h
		fodder := addBattlefield(gs, 0, "Fodder", 1, 1, "creature")
		addBattlefield(gs, 2, "Victim", 2, 2, "creature")
		cav := addBattlefield(gs, 0, "Cavalier of Night", 4, 5, "creature")
		cav.Card.AST = optionalActionAST(t, "Cavalier of Night").AST
		FirePermanentETBTriggers(gs, cav)
		DrainStack(gs)
		if len(h.offers) == 0 || h.offers[0].Kind != "sacrifice" {
			t.Fatalf("take=%v: offers %+v, want a sacrifice offer", take, h.offers)
		}
		kept := false
		for _, p := range gs.Seats[0].Battlefield {
			if p == fodder {
				kept = true
			}
		}
		if kept == take {
			t.Errorf("take=%v: fodder kept %v", take, kept)
		}
	}
}

// Daggerfang Duo (not on the benchmark): "you may mill two cards".
func TestOptionalAction_DaggerfangDuoMill(t *testing.T) {
	for _, take := range []bool{true, false} {
		h := &optionalHat{take: take}
		gs := newTestGame(t, 4)
		gs.Turn, gs.Active, gs.Phase, gs.Step = 3, 0, "main", "precombat_main"
		gs.Seats[0].Hat = h
		for i := 0; i < 5; i++ {
			gs.Seats[0].Library = append(gs.Seats[0].Library, &Card{Name: "Lib", Owner: 0})
		}
		dd := addBattlefield(gs, 0, "Daggerfang Duo", 3, 1, "creature")
		dd.Card.AST = optionalActionAST(t, "Daggerfang Duo").AST
		FirePermanentETBTriggers(gs, dd)
		DrainStack(gs)
		want := 5
		if take {
			want = 3
		}
		if len(h.offers) != 1 || h.offers[0].Kind != "mill" || len(gs.Seats[0].Library) != want {
			t.Errorf("take=%v: offers %+v, library %d want %d", take, h.offers, len(gs.Seats[0].Library), want)
		}
	}
}

// Rhovanion Rampager (not on the benchmark): "Whenever this creature
// attacks, you may sacrifice another creature. If you do, put a number of
// +1/+1 counters on this creature equal to the sacrificed creature's
// power." The exporter glued the reward into the sacrifice filter
// (astload optional_if_you_do.go). With the default answer a token goes;
// a lone valuable creature does not.
func TestOptionalAction_RhovanionRampagerDefault(t *testing.T) {
	for _, tokenFodder := range []bool{true, false} {
		gs := newTestGame(t, 4)
		gs.Turn, gs.Active, gs.Phase, gs.Step = 3, 0, "combat", "declare_attackers"
		rr := addBattlefield(gs, 0, "Rhovanion Rampager", 4, 4, "creature")
		rr.Card.AST = optionalActionAST(t, "Rhovanion Rampager").AST
		var fodder *Permanent
		if tokenFodder {
			fodder = addBattlefield(gs, 0, "Goblin Token", 2, 2, "creature", "token")
		} else {
			fodder = addBattlefield(gs, 0, "Big Dragon", 5, 5, "creature")
			fodder.Card.CMC = 6
		}
		ab := rr.Card.AST.Abilities[0].(*gameast.Triggered)
		PushTriggeredAbilityNode(gs, rr, ab)
		DrainStack(gs)
		gone := true
		for _, p := range gs.Seats[0].Battlefield {
			if p == fodder {
				gone = false
			}
		}
		if gone != tokenFodder {
			t.Errorf("token=%v: fodder sacrificed %v", tokenFodder, gone)
		}
	}
}

func TestOptionalAction_DefaultDiscardMillDraw(t *testing.T) {
	gs := newTestGame(t, 4)
	s := gs.Seats[0]
	s.Hand = []*Card{{Name: "A"}, {Name: "B"}}
	if DefaultOptionalActionDecision(gs, 0, OptionalActionOffer{Kind: "discard"}) {
		t.Error("discarding from a two-card hand for nothing was taken")
	}
	if !DefaultOptionalActionDecision(gs, 0, OptionalActionOffer{Kind: "discard", Reward: &gameast.Draw{}}) {
		t.Error("discard for a card draw was refused")
	}
	if DefaultOptionalActionDecision(gs, 0, OptionalActionOffer{Kind: "mill"}) {
		t.Error("milling an empty library was taken")
	}
	if DefaultOptionalActionDecision(gs, 0, OptionalActionOffer{Kind: "draw"}) {
		t.Error("drawing from an empty library was taken")
	}
	for i := 0; i < 20; i++ {
		s.Library = append(s.Library, &Card{Name: "L"})
	}
	if !DefaultOptionalActionDecision(gs, 0, OptionalActionOffer{Kind: "mill"}) || !DefaultOptionalActionDecision(gs, 0, OptionalActionOffer{Kind: "draw"}) {
		t.Error("mill / draw with a full library refused")
	}
}

const optionalActionRows = `
{"name": "Rhovanion Rampager", "oracle_text": "Whenever this creature attacks, you may sacrifice another creature. If you do, put a number of +1/+1 counters on this creature equal to the sacrificed creature's power.\nWhen this creature dies, amass Goblins X, where X is this creature's power. (Put X +1/+1 counters on an Army you control. It's also a Goblin. If you don't control an Army, create a 0/0 black Goblin Army creature token first.)", "type_line": "Creature — Wolf", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Rhovanion Rampager", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "creature. if you do, put a number of +1/+1 counters on this creature equal to the sacrificed creature's power", "quantifier": "one", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "controller"}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature attacks, you may sacrifice another creature. if you do, put a number of +1/+1 counters on this creature equal to the sacrificed creature's power"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "die", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["amass-tribe-x"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature dies, amass goblins x, where x is this creature's power"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Cavalier of Night", "oracle_text": "Lifelink\nWhen this creature enters, you may sacrifice another creature. When you do, destroy target creature an opponent controls.\nWhen this creature dies, return target creature card with mana value 3 or less from your graveyard to the battlefield.", "type_line": "Creature — Elemental Knight", "mana_cost": "{2}{B}{B}{B}", "cmc": 5.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Cavalier of Night", "abilities": [{"__ast_type__": "Keyword", "name": "lifelink", "args": [], "raw": "lifelink"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "controller"}}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, you may sacrifice another creature"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "when_you_do", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": true, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when you do, destroy target creature an opponent controls"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "die", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "any_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature dies, return target creature card with mana value 3 or less from your graveyard to the battlefield"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Daggerfang Duo", "oracle_text": "Deathtouch\nWhen this creature enters, you may mill two cards. (You may put the top two cards of your library into your graveyard.)", "type_line": "Creature — Rat Squirrel", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Daggerfang Duo", "abilities": [{"__ast_type__": "Keyword", "name": "deathtouch", "args": [], "raw": "deathtouch"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Mill", "kind": "mill", "count": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, you may mill two cards"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
