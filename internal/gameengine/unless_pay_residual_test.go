package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "That player may pay {2}. If the player doesn't, ..." and "<effect>
// unless they pay {N}" on triggers (unless_pay_residual.go), and Rhystic
// Study / Mystic Remora's printed "you may draw a card unless that player
// pays": the event player decides through OfferUnlessPayment. The
// per_card Smothering Tithe / Rhystic Study / Mystic Remora cast handlers
// that made this choice for them are gone. 4 seats; verbatim live rows.

func unlessResidualGame(t *testing.T, card string, payerHat Hat) (*GameState, *Permanent) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(unlessResidualRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(card)
	if !ok {
		t.Fatalf("no row for %s", card)
	}
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 4, 2
	gs.Phase, gs.Step = "main", "precombat_main"
	for i := range gs.Seats {
		for j := 0; j < 5; j++ {
			gs.Seats[i].Library = append(gs.Seats[i].Library, &Card{Name: "Library Card", Owner: i})
		}
	}
	gs.Seats[2].Hat = payerHat
	p := addBattlefield(gs, 0, card, 0, 0, "enchantment")
	p.Card.AST = ast
	return gs, p
}

func treasures(gs *GameState, seat int) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p.Card != nil && strings.Contains(strings.ToLower(p.Card.DisplayName()), "treasure") {
			n++
		}
	}
	return n
}

// castBy has seat cast a vanilla spell of the given type with {1}, keeping
// extra floating mana.
func castBy(t *testing.T, gs *GameState, seat int, typ string, extra int) {
	t.Helper()
	c := &Card{Name: "Probe " + typ, Owner: seat, Types: []string{typ}, CMC: 1, ManaCostString: "{1}"}
	if typ == "creature" {
		c.BasePower, c.BaseToughness = 1, 1
	}
	gs.Seats[seat].Hand = append(gs.Seats[seat].Hand, c)
	AddMana(gs, gs.Seats[seat], "C", 1+extra, "probe")
	if err := CastSpell(gs, seat, c, nil); err != nil {
		t.Fatalf("cast: %v", err)
	}
	DrainStack(gs)
}

// Smothering Tithe: the drawer may pay {2}; if they don't, a Treasure.
func TestUnlessPayResidual_SmotheringTithe(t *testing.T) {
	for _, pay := range []bool{true, false} {
		h := &unlessHat{pay: pay}
		gs, _ := unlessResidualGame(t, "Smothering Tithe", h)
		AddMana(gs, gs.Seats[2], "C", 2, "probe")
		gs.drawOne(2)
		DrainStack(gs)
		if len(h.offers) != 1 || h.offers[0].Amount != 2 || h.offers[0].Effect != "you create a treasure token" {
			t.Fatalf("pay=%v: offers %+v", pay, h.offers)
		}
		want := 1
		if pay {
			want = 0
		}
		if got := treasures(gs, 0); got != want {
			t.Errorf("pay=%v: Treasures = %d, want %d", pay, got, want)
		}
		if pay && gs.Seats[2].ManaPool != 0 {
			t.Errorf("pay=true: drawer's pool %d, want 0", gs.Seats[2].ManaPool)
		}
	}
}

// Phyrexian Tyranny (not on the benchmark): "that player loses 2 life
// unless they pay {2}".
func TestUnlessPayResidual_PhyrexianTyranny(t *testing.T) {
	for _, pay := range []bool{true, false} {
		h := &unlessHat{pay: pay}
		gs, _ := unlessResidualGame(t, "Phyrexian Tyranny", h)
		AddMana(gs, gs.Seats[2], "C", 2, "probe")
		life := gs.Seats[2].Life
		gs.drawOne(2)
		DrainStack(gs)
		if len(h.offers) != 1 || h.offers[0].Amount != 2 {
			t.Fatalf("pay=%v: offers %+v", pay, h.offers)
		}
		want := life - 2
		if pay {
			want = life
		}
		if gs.Seats[2].Life != want {
			t.Errorf("pay=%v: life %d, want %d", pay, gs.Seats[2].Life, want)
		}
	}
}

// Rhystic Study: the caster decides; unpaid, Study's controller draws.
func TestUnlessPayResidual_RhysticStudy(t *testing.T) {
	for _, pay := range []bool{true, false} {
		h := &unlessHat{pay: pay}
		gs, _ := unlessResidualGame(t, "Rhystic Study", h)
		hand := len(gs.Seats[0].Hand)
		castBy(t, gs, 2, "sorcery", 1)
		if len(h.offers) != 1 || h.offers[0].Amount != 1 || h.offers[0].Stake != StakeOpponentDraws {
			t.Fatalf("pay=%v: offers %+v", pay, h.offers)
		}
		drew := len(gs.Seats[0].Hand) - hand
		if drew != map[bool]int{true: 0, false: 1}[pay] {
			t.Errorf("pay=%v: Study's controller drew %d", pay, drew)
		}
	}
}

// Mystic Remora sees noncreature spells only.
func TestUnlessPayResidual_MysticRemora(t *testing.T) {
	h := &unlessHat{pay: false}
	gs, _ := unlessResidualGame(t, "Mystic Remora", h)
	hand := len(gs.Seats[0].Hand)
	castBy(t, gs, 2, "creature", 4)
	if len(h.offers) != 0 || len(gs.Seats[0].Hand) != hand {
		t.Fatalf("creature spell: offers %d, drew %d", len(h.offers), len(gs.Seats[0].Hand)-hand)
	}
	castBy(t, gs, 2, "sorcery", 4)
	if len(h.offers) != 1 || h.offers[0].Amount != 4 || len(gs.Seats[0].Hand) != hand+1 {
		t.Fatalf("sorcery: offers %+v, drew %d", h.offers, len(gs.Seats[0].Hand)-hand)
	}
}

// Isolation Cell (not on the benchmark): "Whenever an opponent casts a
// creature spell, that player loses 2 life unless they pay {2}."
func TestUnlessPayResidual_IsolationCell(t *testing.T) {
	for _, pay := range []bool{true, false} {
		h := &unlessHat{pay: pay}
		gs, _ := unlessResidualGame(t, "Isolation Cell", h)
		life := gs.Seats[2].Life
		castBy(t, gs, 2, "creature", 2)
		if len(h.offers) != 1 || h.offers[0].Amount != 2 {
			t.Fatalf("pay=%v: offers %+v", pay, h.offers)
		}
		want := life - 2
		if pay {
			want = life
		}
		if gs.Seats[2].Life != want {
			t.Errorf("pay=%v: life %d, want %d", pay, gs.Seats[2].Life, want)
		}
	}
}

// Unifying Theory: paying gets the payer the card ("If the player does").
func TestUnlessPayResidual_UnifyingTheoryBenefit(t *testing.T) {
	for _, pay := range []bool{true, false} {
		h := &unlessHat{pay: pay}
		gs, _ := unlessResidualGame(t, "Unifying Theory", h)
		hand := len(gs.Seats[2].Hand)
		castBy(t, gs, 2, "sorcery", 2)
		if len(h.offers) != 1 || h.offers[0].Stake != StakeForgoBenefit {
			t.Fatalf("pay=%v: offers %+v", pay, h.offers)
		}
		drew := len(gs.Seats[2].Hand) - hand
		if drew != map[bool]int{true: 1, false: 0}[pay] {
			t.Errorf("pay=%v: the caster drew %d", pay, drew)
		}
	}
}

// The default answer: Tithe's {2} for a Treasure is not paid; Rhystic's {1}
// for a card is; a spell is always saved.
func TestUnlessPay_DefaultDecision(t *testing.T) {
	gs := newTestGame(t, 4)
	AddMana(gs, gs.Seats[2], "C", 5, "probe")
	cases := []struct {
		o    UnlessPayOffer
		want bool
	}{
		{UnlessPayOffer{Amount: 2, Stake: StakeEffect, Effect: "you create a treasure token"}, false},
		{UnlessPayOffer{Amount: 1, Stake: StakeOpponentDraws}, true},
		{UnlessPayOffer{Amount: 4, Stake: StakeOpponentDraws}, false},
		{UnlessPayOffer{Amount: 5, Stake: StakeCounterSpell}, true},
		{UnlessPayOffer{Amount: 1, Stake: StakeEffect, Effect: "that player sacrifices a permanent of their choice"}, true},
		{UnlessPayOffer{Amount: 6, Stake: StakeCounterSpell}, false},
	}
	for i, c := range cases {
		if got := DefaultUnlessPayDecision(gs, 2, c.o); got != c.want {
			t.Errorf("case %d %+v: got %v want %v", i, c.o, got, c.want)
		}
	}
}

const unlessResidualRows = `
{"name": "Smothering Tithe", "oracle_text": "Whenever an opponent draws a card, that player may pay {2}. If the player doesn't, you create a Treasure token. (It's an artifact with \"{T}, Sacrifice this token: Add one mana of any color.\")", "type_line": "Enchantment", "mana_cost": "{3}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Smothering Tithe", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_draw_card", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["that player may pay {2}"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an opponent draws a card, that player may pay {2}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "prev_action_response", "args": ["the_player", "deny"], "layer": null}, "you create a treasure token"], "layer": null}, "raw": "if the player doesn't, you create a treasure token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Rhystic Study", "oracle_text": "Whenever an opponent casts a spell, you may draw a card unless that player pays {1}.", "type_line": "Enchantment", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Rhystic Study", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Modification", "kind": "draw_unless_pay", "args": [1, "opponent"], "layer": null}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an opponent casts a spell, you may draw a card unless that player pays {1}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mystic Remora", "oracle_text": "Cumulative upkeep {1} (At the beginning of your upkeep, put an age counter on this permanent, then sacrifice it unless you pay its upkeep cost for each age counter on it.)\nWhenever an opponent casts a noncreature spell, you may draw a card unless that player pays {4}.", "type_line": "Enchantment", "mana_cost": "{U}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Mystic Remora", "abilities": [{"__ast_type__": "Keyword", "name": "cumulative upkeep", "args": ["{1}"], "raw": "cumulative upkeep {1}"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Modification", "kind": "draw_unless_pay", "args": [4, "opponent"], "layer": null}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an opponent casts a noncreature spell, you may draw a card unless that player pays {4}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Isolation Cell", "oracle_text": "Whenever an opponent casts a creature spell, that player loses 2 life unless they pay {2}.", "type_line": "Artifact", "mana_cost": "{4}", "cmc": 4.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Isolation Cell", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["that player loses 2 life unless they pay {2}"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an opponent casts a creature spell, that player loses 2 life unless they pay {2}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Phyrexian Tyranny", "oracle_text": "Whenever a player draws a card, that player loses 2 life unless they pay {2}.", "type_line": "Enchantment", "mana_cost": "{U}{B}{R}", "cmc": 3.0, "colors": ["B", "R", "U"], "ast": {"__ast_type__": "CardAST", "name": "Phyrexian Tyranny", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "player_draw_card", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["that player loses 2 life unless they pay {2}"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a player draws a card, that player loses 2 life unless they pay {2}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Spelltithe Enforcer", "oracle_text": "Whenever an opponent casts a spell, that player sacrifices a permanent of their choice unless they pay {1}.", "type_line": "Creature — Elephant Wizard", "mana_cost": "{3}{W}{W}", "cmc": 5.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Spelltithe Enforcer", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["that player sacrifices a permanent of their choice unless they pay {1}"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an opponent casts a spell, that player sacrifices a permanent of their choice unless they pay {1}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Unifying Theory", "oracle_text": "Whenever a player casts a spell, that player may pay {2}. If the player does, they draw a card.", "type_line": "Enchantment", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Unifying Theory", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "any_player_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["that player may pay {2}"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a player casts a spell, that player may pay {2}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "prev_action_response", "args": ["the_player", "affirm"], "layer": null}, "they draw a card"], "layer": null}, "raw": "if the player does, they draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
