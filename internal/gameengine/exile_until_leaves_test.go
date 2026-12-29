package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// An exile "until this leaves the battlefield" (Cast Out) and an exile
// returned by the source's linked leaves ability (Journey to Nowhere) hold
// the card only while the source stays: when it leaves, the card returns
// to the battlefield under its owner's control (CR 610.3, 610.3c, 607.2a). The AST
// path exiled the card forever. Real rows, CastSpell, four seats; the
// source leaves by destroy, bounce and exile.
func TestExileUntilLeaves_CardReturnsWhenSourceLeaves(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(exileUntilLeavesRows))
	if err != nil {
		t.Fatal(err)
	}
	for _, spell := range []string{"Cast Out", "Journey to Nowhere"} {
		for _, leave := range []string{"destroy", "bounce", "exile"} {
			ast, _ := corpus.Get(spell)
			giantAST, _ := corpus.Get("Hill Giant")
			gs := NewGameState(4, rand.New(rand.NewSource(29)), nil)
			gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 5, "main", "precombat_main"
			giant := &Permanent{Card: &Card{Name: "Hill Giant", AST: giantAST, Owner: 2, Types: []string{"creature", "giant"}, BasePower: 3, BaseToughness: 3},
				Controller: 2, Owner: 2, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
			gs.Seats[2].Battlefield = append(gs.Seats[2].Battlefield, giant)
			giantCard := giant.Card
			c := &Card{Name: spell, AST: ast, Owner: 0, Types: []string{"enchantment"}}
			gs.Seats[0].Hand = append(gs.Seats[0].Hand, c)
			AddMana(gs, gs.Seats[0], "W", 4, "probe")
			if err := CastSpell(gs, 0, c, nil); err != nil {
				t.Fatalf("%s: %v", spell, err)
			}
			DrainStack(gs)
			var src *Permanent
			for _, p := range gs.Seats[0].Battlefield {
				if p.Card == c {
					src = p
				}
			}
			if src == nil {
				t.Fatalf("%s did not enter", spell)
			}
			if !cardInExileOf(gs, giantCard) {
				t.Fatalf("%s: the Hill Giant was not exiled", spell)
			}
			switch leave {
			case "destroy":
				DestroyPermanent(gs, src, nil)
			case "bounce":
				BouncePermanent(gs, src, nil, "hand")
			case "exile":
				ExilePermanent(gs, src, nil)
			}
			DrainStack(gs)
			StateBasedActions(gs)
			back := 0
			for _, p := range gs.Seats[2].Battlefield {
				if p.Card == giantCard {
					back++
					if p.Controller != 2 {
						t.Errorf("%s (%s): the Hill Giant returned under seat %d, want its owner seat 2", spell, leave, p.Controller)
					}
				}
			}
			if back != 1 || cardInExileOf(gs, giantCard) {
				t.Errorf("%s left the battlefield (%s): Hill Giant on seat 2's battlefield %d times, still in exile %v; want back once", spell, leave, back, cardInExileOf(gs, giantCard))
			}
		}
	}
}

// When the exiling player leaves the game, its permanents leave with it
// (CR 800.4a). Cast Out's "until this leaves the battlefield" exile ends
// and the card returns to its surviving owner (CR 610.3, 610.3c). Journey
// to Nowhere's return is a triggered ability its departed controller
// would control, so it never happens and the card stays exiled. Real
// rows, CastSpell by seat 1, four seats, seat 1 then leaves.
func TestExileUntilLeaves_ExilerLeavesTheGame(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(exileUntilLeavesRows))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		spell   string
		returns bool
	}{{"Cast Out", true}, {"Journey to Nowhere", false}} {
		ast, _ := corpus.Get(tc.spell)
		giantAST, _ := corpus.Get("Hill Giant")
		gs := NewGameState(4, rand.New(rand.NewSource(37)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 1, 5, "main", "precombat_main"
		giant := &Permanent{Card: &Card{Name: "Hill Giant", AST: giantAST, Owner: 0, Types: []string{"creature", "giant"}, BasePower: 3, BaseToughness: 3},
			Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, giant)
		giantCard := giant.Card
		c := &Card{Name: tc.spell, AST: ast, Owner: 1, Types: []string{"enchantment"}}
		gs.Seats[1].Hand = append(gs.Seats[1].Hand, c)
		AddMana(gs, gs.Seats[1], "W", 4, "probe")
		if err := CastSpell(gs, 1, c, nil); err != nil {
			t.Fatalf("%s: %v", tc.spell, err)
		}
		DrainStack(gs)
		if !cardInExileOf(gs, giantCard) {
			t.Fatalf("%s: the Hill Giant was not exiled", tc.spell)
		}
		gs.Seats[1].Lost = true
		HandleSeatElimination(gs, 1)
		DrainStack(gs)
		StateBasedActions(gs)
		back := 0
		for _, p := range gs.Seats[0].Battlefield {
			if p.Card == giantCard {
				back++
			}
		}
		if tc.returns && (back != 1 || cardInExileOf(gs, giantCard)) {
			t.Errorf("%s's controller left: Hill Giant on its owner's battlefield %d times, in exile %v; want back once", tc.spell, back, cardInExileOf(gs, giantCard))
		}
		if !tc.returns && (back != 0 || !cardInExileOf(gs, giantCard)) {
			t.Errorf("%s's controller left: Hill Giant on its owner's battlefield %d times, in exile %v; want it to stay exiled", tc.spell, back, cardInExileOf(gs, giantCard))
		}
	}
}

// A control change gives the exiling permanent a new timestamp (this
// engine does so on every control change). The card it holds must stay linked to it: ExileLinkageIntegrity
// used to report the card as orphaned (deploy #45 watch, Lunar
// Convocation), and when the new controller loses the exiler the card
// still comes back to its owner. Real rows, CastSpell, four seats.
func TestExileUntilLeaves_ExilerChangesControl(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(exileUntilLeavesRows))
	if err != nil {
		t.Fatal(err)
	}
	for _, spell := range []string{"Cast Out", "Journey to Nowhere"} {
		ast, _ := corpus.Get(spell)
		giantAST, _ := corpus.Get("Hill Giant")
		gs := NewGameState(4, rand.New(rand.NewSource(97)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 5, "main", "precombat_main"
		giant := &Permanent{Card: &Card{Name: "Hill Giant", AST: giantAST, Owner: 1, Types: []string{"creature", "giant"}, BasePower: 3, BaseToughness: 3},
			Controller: 1, Owner: 1, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, giant)
		giantCard := giant.Card
		c := &Card{Name: spell, AST: ast, Owner: 0, Types: []string{"enchantment"}}
		gs.Seats[0].Hand = append(gs.Seats[0].Hand, c)
		AddMana(gs, gs.Seats[0], "W", 4, "probe")
		if err := CastSpell(gs, 0, c, nil); err != nil {
			t.Fatalf("%s: %v", spell, err)
		}
		DrainStack(gs)
		var src *Permanent
		for _, p := range gs.Seats[0].Battlefield {
			if p.Card == c {
				src = p
			}
		}
		if src == nil || !cardInExileOf(gs, giantCard) {
			t.Fatalf("%s: fixture did not exile the Hill Giant", spell)
		}
		if !ApplyControlChange(gs, src, 2) {
			t.Fatalf("%s: control change failed", spell)
		}
		if err := checkExileLinkageIntegrity(gs); err != nil {
			t.Errorf("%s changed control: %v", spell, err)
		}
		DestroyPermanent(gs, src, nil)
		DrainStack(gs)
		back := false
		for _, p := range gs.Seats[1].Battlefield {
			if p.Card == giantCard {
				back = true
			}
		}
		if !back {
			t.Errorf("%s left the battlefield after changing control: the Hill Giant did not return to its owner", spell)
		}
	}
}

const exileUntilLeavesRows = `{"name": "Journey to Nowhere", "oracle_text": "When this enchantment enters, exile target creature.\nWhen this enchantment leaves the battlefield, return the exiled card to the battlefield under its owner's control.", "type_line": "Enchantment", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Journey to Nowhere", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, "intervening_if": null, "timing_restriction": null, "raw": "when this enchantment enters, exile target creature"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "type_leaves_battlefield", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "exiled_card", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "exile", "destination": "battlefield", "controller": "owner", "with_modifications": []}, "intervening_if": null, "timing_restriction": null, "raw": "when this enchantment leaves the battlefield, return the exiled card to the battlefield under its owner's control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Hill Giant", "oracle_text": "", "type_line": "Creature — Giant", "mana_cost": "{3}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Hill Giant", "abilities": [], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Cast Out", "oracle_text": "Flash\nWhen this enchantment enters, exile target nonland permanent an opponent controls until this enchantment leaves the battlefield.\nCycling {W} ({W}, Discard this card: Draw a card.)", "type_line": "Enchantment", "mana_cost": "{3}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Cast Out", "abilities": [{"__ast_type__": "Keyword", "name": "flash", "args": [], "raw": "flash"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "permanent", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": true, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["non-land"]}, "until": null, "face_down": false}, "intervening_if": null, "timing_restriction": null, "raw": "when this enchantment enters, exile target nonland permanent an opponent controls until this enchantment leaves the battlefield"}, {"__ast_type__": "Keyword", "name": "cycling", "args": ["{w}"], "raw": "cycling {w}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
