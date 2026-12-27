package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r19 g1804 #1856-#1860: Tezzeret the Seeker's −X put Blasting
// Station onto the battlefield and removed no loyalty (Tezzeret stayed at
// 5). A "−X" loyalty cost was not modeled: LoyaltyCost reported no cost,
// so every −X ability was free and its effect read X = 0. Table over the
// −X walkers' verbatim prod rows; 4 seats, walker on seat 0, no Hat (X is
// one less than the walker's loyalty).

func loyaltyXGame(t *testing.T, name string, loyalty int) (*GameState, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(loyaltyXR19Rows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no row %q", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(19)), nil)
	gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 9, "main", "precombat_main"
	for i, s := range gs.Seats {
		s.Life = 40
		s.Library = []*Card{{Name: "Library Card", Owner: i}}
	}
	pw := &Permanent{Card: &Card{Name: name, AST: ast, Owner: 0, Types: []string{"legendary", "planeswalker"}, TypeLine: "Legendary Planeswalker", Colors: []string{"R"}},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{"loyalty": loyalty}, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, pw)
	return gs, pw
}

func loyaltyXPerm(gs *GameState, seat int, c *Card) *Permanent {
	c.Owner = seat
	p := &Permanent{Card: c, Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
	return p
}

func loyaltyXOnBattlefield(gs *GameState, p *Permanent) bool {
	for _, s := range gs.Seats {
		for _, q := range s.Battlefield {
			if q == p {
				return true
			}
		}
	}
	return false
}

func TestLoyaltyXR19_ChandraFlamecaller(t *testing.T) {
	gs, pw := loyaltyXGame(t, "Chandra, Flamecaller", 4)
	small := loyaltyXPerm(gs, 1, &Card{Name: "Hill Giant", Types: []string{"creature"}, BasePower: 3, BaseToughness: 3, CMC: 4})
	big := loyaltyXPerm(gs, 2, &Card{Name: "Craw Wurm", Types: []string{"creature"}, BasePower: 6, BaseToughness: 4, CMC: 6})
	if err := ActivateAbility(gs, 0, pw, 4, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if got := pw.Counters["loyalty"]; got != 1 {
		t.Fatalf("−X with X=3 from 4 loyalty: loyalty %d, want 1", got)
	}
	if loyaltyXOnBattlefield(gs, small) {
		t.Fatal("X=3 damage to each creature left the 3/3 alive")
	}
	if !loyaltyXOnBattlefield(gs, big) || big.MarkedDamage != 3 {
		t.Fatalf("the 6/4 should survive with 3 damage: on=%v damage=%d", loyaltyXOnBattlefield(gs, big), big.MarkedDamage)
	}
}

func TestLoyaltyXR19_TezzeretTheSeeker(t *testing.T) {
	gs, pw := loyaltyXGame(t, "Tezzeret the Seeker", 5)
	gs.Seats[0].Library = []*Card{
		{Name: "Wurmcoil Engine", Owner: 0, Types: []string{"artifact", "creature"}, TypeLine: "Artifact Creature", CMC: 6, BasePower: 6, BaseToughness: 6},
		{Name: "Blasting Station", Owner: 0, Types: []string{"artifact"}, TypeLine: "Artifact", CMC: 3},
	}
	if err := ActivateAbility(gs, 0, pw, 1, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if got := pw.Counters["loyalty"]; got != 1 {
		t.Fatalf("−X with X=4 from 5 loyalty: loyalty %d, want 1 (tape: stayed at 5)", got)
	}
	found := false
	for _, p := range gs.Seats[0].Battlefield {
		found = found || p.Card.Name == "Blasting Station"
	}
	if !found {
		t.Fatal("X=4: Blasting Station (mana value 3) was not put onto the battlefield")
	}
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card.Name == "Wurmcoil Engine" {
			t.Fatal("X=4: Wurmcoil Engine (mana value 6) was put onto the battlefield")
		}
	}
}

// A walker whose loyalty can't pay a fixed X still activates −X with the
// X it has; once a turn applies.
func TestLoyaltyXR19_OncePerTurn(t *testing.T) {
	gs, pw := loyaltyXGame(t, "Chandra, Flamecaller", 4)
	if err := ActivateAbility(gs, 0, pw, 4, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if err := ActivateAbility(gs, 0, pw, 4, nil); err == nil {
		t.Fatal("a second loyalty ability in one turn was allowed")
	}
	if got := pw.Counters["loyalty"]; got != 1 {
		t.Fatalf("the refused second activation changed loyalty to %d", got)
	}
}

const loyaltyXR19Rows = `{"name": "Chandra, Flamecaller", "oracle_text": "+1: Create two 3/1 red Elemental creature tokens with haste. Exile them at the beginning of the next end step.\n0: Discard all the cards in your hand, then draw that many cards plus one.\n−X: Chandra deals X damage to each creature.", "type_line": "Legendary Planeswalker — Chandra", "mana_cost": "{4}{R}{R}", "cmc": 6.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Chandra, Flamecaller", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["+1"]}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 2, "pt": [3, 1], "types": ["elemental"], "color": ["R"], "keywords": ["haste"], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "+1: create two 3/1 red elemental creature tokens with haste"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "that_thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}], "layer": null}, "raw": "exile them"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "delayed_trigger", "args": ["at the beginning of the next end step"], "layer": null}, "raw": "at the beginning of the next end step"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["0"]}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["discard all the cards in your hand, then draw that many cards plus one"], "layer": null}, "timing_restriction": null, "raw": "0: discard all the cards in your hand, then draw that many cards plus one"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−x"]}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": "x", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "−x: ~ deals x damage to each creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Tezzeret the Seeker", "oracle_text": "+1: Untap up to two target artifacts.\n−X: Search your library for an artifact card with mana value X or less, put it onto the battlefield, then shuffle.\n−5: Artifacts you control become artifact creatures with base power and toughness 5/5 until end of turn.", "type_line": "Legendary Planeswalker — Tezzeret", "mana_cost": "{3}{U}{U}", "cmc": 5.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Tezzeret the Seeker", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["+1"]}, "effect": {"__ast_type__": "UntapEffect", "kind": "untap", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "up_to_n", "count": 2, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "+1: untap up to two target artifacts"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−x"]}, "effect": {"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "battlefield", "count": 1, "optional": false, "shuffle_after": true, "reveal": false, "rest": null}, "timing_restriction": null, "raw": "−x: search your library for an artifact card with mana value x or less, put it onto the battlefield, then shuffle"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−5"]}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["artifacts you control become artifact creatures with base power and toughness 5/5 until end of turn"], "layer": null}, "timing_restriction": null, "raw": "−5: artifacts you control become artifact creatures with base power and toughness 5/5 until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
