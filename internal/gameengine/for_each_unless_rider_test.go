package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "For each <thing>, <effect> unless <someone> pays" spells (the
// for_each_rider only logged) and cast triggers' "counter it unless that
// player pays {N}" (countered outright) go through the shared unless-pay
// decision (for_each_unless_rider.go, counter_unless_trigger.go). 4 seats;
// verbatim live rows.

func fvCard(t *testing.T, name string, types ...string) *Card {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(fvRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	return &Card{Name: name, Owner: 0, AST: ast, Types: types}
}

func fvGame(t *testing.T, h Hat) *GameState {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 3, 0, "main", "precombat_main"
	for i := 1; i < 4; i++ {
		gs.Seats[i].Hat = h
	}
	return gs
}

func fvCast(t *testing.T, gs *GameState, c *Card, mana, x int) {
	t.Helper()
	c.CMC, c.ManaCostString = mana, "{"+string(rune('0'+mana))+"}"
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, c)
	AddMana(gs, gs.Seats[0], "C", mana+x, "probe")
	if x > 0 {
		c.ManaCostString = "{X}" + c.ManaCostString
		gs.Seats[0].Hat = &fvXHat{x: x}
	}
	if err := CastSpell(gs, 0, c, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
}

type fvXHat struct {
	GreedyHatStub
	x int
}

func (h *fvXHat) ChooseX(*GameState, int, *Card, int) int { return h.x }

func fvOnBF(gs *GameState, p *Permanent) bool {
	for _, q := range gs.Seats[p.Controller].Battlefield {
		if q == p {
			return true
		}
	}
	return false
}

// Fade Away: each creature's controller pays {1} or sacrifices a
// permanent; one player pays, one declines.
func TestForEachUnless_FadeAway(t *testing.T) {
	payer := &unlessHat{pay: true}
	decliner := &unlessHat{pay: false}
	gs := fvGame(t, nil)
	gs.Seats[1].Hat, gs.Seats[2].Hat = payer, decliner
	a := addBattlefield(gs, 1, "Bear A", 2, 2, "creature")
	b := addBattlefield(gs, 2, "Bear B", 2, 2, "creature")
	AddMana(gs, gs.Seats[1], "C", 1, "probe")
	AddMana(gs, gs.Seats[2], "C", 1, "probe")
	fvCast(t, gs, fvCard(t, "Fade Away", "sorcery"), 3, 0)
	if len(payer.offers) != 1 || len(decliner.offers) != 1 {
		t.Fatalf("offers %d %d, want 1 each", len(payer.offers), len(decliner.offers))
	}
	if !fvOnBF(gs, a) || fvOnBF(gs, b) {
		t.Errorf("payer's creature kept %v, decliner's sacrificed %v", fvOnBF(gs, a), !fvOnBF(gs, b))
	}
}

// Cut the Tethers (not on the benchmark): Spirits only.
func TestForEachUnless_CutTheTethers(t *testing.T) {
	h := &unlessHat{pay: false}
	gs := fvGame(t, h)
	spirit := addBattlefield(gs, 2, "Spirit", 1, 1, "creature", "spirit")
	bear := addBattlefield(gs, 2, "Bear", 2, 2, "creature")
	AddMana(gs, gs.Seats[2], "C", 3, "probe")
	fvCast(t, gs, fvCard(t, "Cut the Tethers", "sorcery"), 3, 0)
	if len(h.offers) != 1 || h.offers[0].Amount != 3 {
		t.Fatalf("offers %+v, want one {3}", h.offers)
	}
	if fvOnBF(gs, spirit) || !fvOnBF(gs, bear) {
		t.Errorf("spirit on battlefield %v, bear %v", fvOnBF(gs, spirit), fvOnBF(gs, bear))
	}
}

// Cleansing: "unless any player pays 1 life" — another player pays for
// each land.
func TestForEachUnless_CleansingAnyPlayer(t *testing.T) {
	h := &unlessHat{pay: true}
	gs := fvGame(t, h)
	land := addBattlefield(gs, 2, "Plains", 0, 0, "land")
	life := gs.Seats[1].Life
	fvCast(t, gs, fvCard(t, "Cleansing", "sorcery"), 3, 0)
	if !fvOnBF(gs, land) || gs.Seats[1].Life != life-1 {
		t.Errorf("land kept %v, seat 1 life %d (want %d)", fvOnBF(gs, land), gs.Seats[1].Life, life-1)
	}
}

// Killing Wave: X life, X from the spell.
func TestForEachUnless_KillingWaveLife(t *testing.T) {
	h := &unlessHat{pay: true}
	gs := fvGame(t, h)
	gs.Seats[2].Life = 30
	bear := addBattlefield(gs, 2, "Bear", 2, 2, "creature")
	fvCast(t, gs, fvCard(t, "Killing Wave", "sorcery"), 1, 3)
	if len(h.offers) != 1 || h.offers[0].Life != 3 {
		t.Fatalf("offers %+v, want one 3-life offer", h.offers)
	}
	if !fvOnBF(gs, bear) || gs.Seats[2].Life != 27 {
		t.Errorf("bear kept %v life %d", fvOnBF(gs, bear), gs.Seats[2].Life)
	}
}

// Nether Void: "Whenever a player casts a spell, counter it unless that
// player pays {3}."
func TestCounterItUnless_NetherVoid(t *testing.T) {
	for _, pay := range []bool{true, false} {
		h := &unlessHat{pay: pay}
		gs := fvGame(t, h)
		gs.Active = 2
		nv := addBattlefield(gs, 0, "Nether Void", 0, 0, "enchantment")
		nv.Card.AST = fvCard(t, "Nether Void").AST
		bear := &Card{Name: "Grizzly Bears", Owner: 2, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2, CMC: 2, ManaCostString: "{2}"}
		gs.Seats[2].Hand = append(gs.Seats[2].Hand, bear)
		AddMana(gs, gs.Seats[2], "C", 5, "probe")
		if err := CastSpell(gs, 2, bear, nil); err != nil {
			t.Fatal(err)
		}
		DrainStack(gs)
		if len(h.offers) != 1 || h.offers[0].Amount != 3 || h.offers[0].Stake != StakeCounterSpell {
			t.Fatalf("pay=%v: offers %+v", pay, h.offers)
		}
		resolved := false
		for _, p := range gs.Seats[2].Battlefield {
			if p.Card == bear {
				resolved = true
			}
		}
		if resolved != pay {
			t.Errorf("pay=%v: bear resolved %v", pay, resolved)
		}
	}
}

// Whirlwind Denial: each spell an opponent controls, countered unless its
// controller pays {4}.
func TestForEachUnless_WhirlwindDenial(t *testing.T) {
	h := &unlessHat{pay: false}
	gs := fvGame(t, h)
	theirs := &StackItem{ID: 1, Controller: 2, Card: &Card{Name: "Opp Spell", Owner: 2, Types: []string{"sorcery"}}}
	mine := &StackItem{ID: 2, Controller: 0, Card: &Card{Name: "My Spell", Owner: 0, Types: []string{"sorcery"}}}
	gs.Stack = append(gs.Stack, theirs, mine)
	AddMana(gs, gs.Seats[2], "C", 4, "probe")
	c := fvCard(t, "Whirlwind Denial", "instant")
	c.CMC, c.ManaCostString = 3, "{3}"
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, c)
	AddMana(gs, gs.Seats[0], "C", 3, "probe")
	if err := CastSpell(gs, 0, c, nil); err != nil {
		t.Fatal(err)
	}
	ResolveStackTop(gs)
	if len(h.offers) != 1 || h.offers[0].Amount != 4 || h.offers[0].Spell != theirs {
		t.Fatalf("offers %+v, want one {4} for the opponent's spell", h.offers)
	}
	if !theirs.Countered || mine.Countered {
		t.Errorf("opponent's countered %v, mine countered %v", theirs.Countered, mine.Countered)
	}
}

// A charm's counter mode "unless its controller pays {N}" asks that
// controller (Supreme Will, Soul Read, Izzet Charm — not on the
// benchmark).
func TestModalCounterUnless_Charms(t *testing.T) {
	for _, name := range []string{"Supreme Will", "Soul Read", "Izzet Charm"} {
		for _, pay := range []bool{true, false} {
			h := &unlessHat{pay: pay}
			gs := fvGame(t, h)
			theirs := &StackItem{ID: 1, Controller: 2, Card: &Card{Name: "Opp Sorcery", Owner: 2, Types: []string{"sorcery"}, CMC: 3}}
			gs.Stack = append(gs.Stack, theirs)
			AddMana(gs, gs.Seats[2], "C", 5, "probe")
			c := fvCard(t, name, "instant")
			c.CMC, c.ManaCostString = 3, "{3}"
			gs.Seats[0].Hand = append(gs.Seats[0].Hand, c)
			AddMana(gs, gs.Seats[0], "C", 3, "probe")
			if err := CastSpell(gs, 0, c, nil); err != nil {
				t.Fatal(err)
			}
			ResolveStackTop(gs)
			if len(h.offers) != 1 || h.offers[0].Spell != theirs {
				t.Fatalf("%s pay=%v: offers %+v", name, pay, h.offers)
			}
			if theirs.Countered == pay {
				t.Errorf("%s pay=%v: countered %v", name, pay, theirs.Countered)
			}
		}
	}
}

// Umbilicus (not on the benchmark): "At the beginning of each player's
// upkeep, that player may pay 2 life. If they don't, they return a
// permanent they control to its owner's hand."
func TestUpkeepMayPay_Umbilicus(t *testing.T) {
	for _, pay := range []bool{true, false} {
		h := &unlessHat{pay: pay}
		gs := fvGame(t, h)
		u := addBattlefield(gs, 0, "Umbilicus", 0, 0, "artifact")
		u.Card.AST = fvCard(t, "Umbilicus").AST
		bear := addBattlefield(gs, 2, "Bear", 2, 2, "creature")
		life := gs.Seats[2].Life
		gs.Active, gs.Phase, gs.Step = 2, "beginning", "upkeep"
		FirePhaseTriggers(gs, "beginning", "upkeep")
		DrainStack(gs)
		if len(h.offers) != 1 || h.offers[0].Life != 2 {
			t.Fatalf("pay=%v: offers %+v, want one 2-life offer", pay, h.offers)
		}
		wantLife := life
		if pay {
			wantLife = life - 2
		}
		if gs.Seats[2].Life != wantLife || fvOnBF(gs, bear) != pay {
			t.Errorf("pay=%v: life %d (want %d), bear on battlefield %v", pay, gs.Seats[2].Life, wantLife, fvOnBF(gs, bear))
		}
	}
}

const fvRows = `
{"name": "Umbilicus", "oracle_text": "At the beginning of each player's upkeep, that player may pay 2 life. If they don't, they return a permanent they control to its owner's hand.", "type_line": "Artifact", "mana_cost": "{4}", "cmc": 4.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Umbilicus", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "player", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "trigger_tail_fragment", "args": ["'s upkeep, that player may pay 2 life"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each player's upkeep, that player may pay 2 life"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "prev_action_response", "args": ["they", "deny"], "layer": null}, "they return a permanent they control to its owner's hand"], "layer": null}, "raw": "if they don't, they return a permanent they control to its owner's hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Supreme Will", "oracle_text": "Choose one —\n• Counter target spell unless its controller pays {3}.\n• Look at the top four cards of your library. Put one of them into your hand and the rest on the bottom of your library in any order.", "type_line": "Instant", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Supreme Will", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["choose one — • counter target spell unless its controller pays {3}. ; • look at the top four cards of your library. put one of them into your hand and the rest on the bottom of your library in any order"], "layer": null}, "raw": "choose one — • counter target spell unless its controller pays {3}. ; • look at the top four cards of your library. put one of them into your hand and the rest on the bottom of your library in any order"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Soul Read", "oracle_text": "Choose one —\n• Counter target spell unless its controller pays {4}.\n• Draw two cards.", "type_line": "Instant", "mana_cost": "{3}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Soul Read", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["choose one — • counter target spell unless its controller pays {4}. ; • draw two cards"], "layer": null}, "raw": "choose one — • counter target spell unless its controller pays {4}. ; • draw two cards"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Izzet Charm", "oracle_text": "Choose one —\n• Counter target noncreature spell unless its controller pays {2}.\n• Izzet Charm deals 2 damage to target creature.\n• Draw two cards, then discard two cards.", "type_line": "Instant", "mana_cost": "{U}{R}", "cmc": 2.0, "colors": ["R", "U"], "ast": {"__ast_type__": "CardAST", "name": "Izzet Charm", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["choose one — • counter target noncreature spell unless its controller pays {2}. ; • ~ deals 2 damage to target creature. ; • draw two cards, then discard two cards"], "layer": null}, "raw": "choose one — • counter target noncreature spell unless its controller pays {2}. ; • ~ deals 2 damage to target creature. ; • draw two cards, then discard two cards"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Cleansing", "oracle_text": "For each land, destroy that land unless any player pays 1 life.", "type_line": "Sorcery", "mana_cost": "{W}{W}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Cleansing", "abilities": [{"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "for_each", "args": ["land", "destroy that land unless any player pays 1 life"]}, "modification": {"__ast_type__": "Modification", "kind": "for_each_rider", "args": ["land", "destroy that land unless any player pays 1 life"], "layer": null}, "raw": "for each land, destroy that land unless any player pays 1 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Nether Void", "oracle_text": "Whenever a player casts a spell, counter it unless that player pays {3}.", "type_line": "World Enchantment", "mana_cost": "{3}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Nether Void", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "any_player_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "counter_spell_ability", "args": ["counter it unless that player pays {3}"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a player casts a spell, counter it unless that player pays {3}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Killing Wave", "oracle_text": "For each creature, its controller sacrifices it unless they pay X life.", "type_line": "Sorcery", "mana_cost": "{X}{B}", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Killing Wave", "abilities": [{"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "for_each", "args": ["creature", "its controller sacrifices it unless they pay x life"]}, "modification": {"__ast_type__": "Modification", "kind": "for_each_rider", "args": ["creature", "its controller sacrifices it unless they pay x life"], "layer": null}, "raw": "for each creature, its controller sacrifices it unless they pay x life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "In the Eye of Chaos", "oracle_text": "Whenever a player casts an instant spell, counter it unless that player pays {X}, where X is its mana value.", "type_line": "World Enchantment", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "In the Eye of Chaos", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "any_player_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "counter_spell_ability", "args": ["counter it unless that player pays {x}, where x is its mana value"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a player casts an instant spell, counter it unless that player pays {x}, where x is its mana value"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Cut the Tethers", "oracle_text": "For each Spirit, return it to its owner's hand unless that player pays {3}.", "type_line": "Sorcery", "mana_cost": "{2}{U}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Cut the Tethers", "abilities": [{"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "for_each", "args": ["spirit", "return it to its owner's hand unless that player pays {3}"]}, "modification": {"__ast_type__": "Modification", "kind": "for_each_rider", "args": ["spirit", "return it to its owner's hand unless that player pays {3}"], "layer": null}, "raw": "for each spirit, return it to its owner's hand unless that player pays {3}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Whirlwind Denial", "oracle_text": "For each spell and ability your opponents control, counter it unless its controller pays {4}.", "type_line": "Instant", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Whirlwind Denial", "abilities": [{"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "for_each", "args": ["spell and ability your opponents control", "counter it unless its controller pays {4}"]}, "modification": {"__ast_type__": "Modification", "kind": "for_each_rider", "args": ["spell and ability your opponents control", "counter it unless its controller pays {4}"], "layer": null}, "raw": "for each spell and ability your opponents control, counter it unless its controller pays {4}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Fade Away", "oracle_text": "For each creature, its controller sacrifices a permanent of their choice unless they pay {1}.", "type_line": "Sorcery", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Fade Away", "abilities": [{"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "for_each", "args": ["creature", "its controller sacrifices a permanent of their choice unless they pay {1}"]}, "modification": {"__ast_type__": "Modification", "kind": "for_each_rider", "args": ["creature", "its controller sacrifices a permanent of their choice unless they pay {1}"], "layer": null}, "raw": "for each creature, its controller sacrifices a permanent of their choice unless they pay {1}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
