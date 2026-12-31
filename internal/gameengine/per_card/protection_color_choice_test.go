package per_card

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// "Target creature you control gains protection from the color of your
// choice until end of turn." Mother of Runes' per-card handler ignored the
// target and the choice and wrote a flag the protection reader could not
// read, so a removal spell answered by it still resolved. With the handler
// gone the generic grant names the colour as it resolves. Runs with the
// per-card registry loaded; rows are verbatim export entries.
const protectionChoiceRows = `{"name": "Mother of Runes", "oracle_text": "{T}: Target creature you control gains protection from the color of your choice until end of turn.", "type_line": "Creature — Human Cleric", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Mother of Runes", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "protection from the color of your choice", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": null, "raw": "{t}: target creature you control gains protection from the color of your choice until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Swords to Plowshares", "oracle_text": "Exile target creature. Its controller gains life equal to its power.", "type_line": "Instant", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Swords to Plowshares", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}], "layer": null}, "raw": "exile target creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "GainLife", "kind": "gain_life", "amount": "var", "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "its controller gains life equal to its power"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Benevolent Bodyguard", "oracle_text": "Sacrifice this creature: Target creature you control gains protection from the color of your choice until end of turn.", "type_line": "Creature — Human Cleric", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Benevolent Bodyguard", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "protection from the color of your choice", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": null, "raw": "sacrifice this creature: target creature you control gains protection from the color of your choice until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func protectionChoiceGame(t *testing.T, protector string) (*gameengine.GameState, *gameengine.Permanent, *gameengine.Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(protectionChoiceRows))
	if err != nil {
		t.Fatal(err)
	}
	get := func(n string) *gameengine.Card {
		ast, ok := corpus.Get(n)
		if !ok {
			t.Fatalf("fixture missing %q", n)
		}
		return &gameengine.Card{Name: n, AST: ast}
	}
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(702)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	mk := func(seat int, c *gameengine.Card, types ...string) *gameengine.Permanent {
		c.Owner, c.Types = seat, types
		p := &gameengine.Permanent{Card: c, Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(),
			Flags: map[string]int{}, Counters: map[string]int{}}
		gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
		return p
	}
	prot := mk(1, get(protector), "creature")
	wurm := mk(1, &gameengine.Card{Name: "Craw Wurm", BasePower: 6, BaseToughness: 4}, "creature")
	// A white removal spell aimed at the Wurm is on the stack.
	stp := get("Swords to Plowshares")
	stp.Owner, stp.Types, stp.Colors = 0, []string{"instant"}, []string{"W"}
	gameengine.PushStackItem(gs, &gameengine.StackItem{Card: stp, Controller: 0, Kind: "spell", Effect: gameengine.CollectSpellEffectOf(stp),
		Targets: []gameengine.Target{{Kind: gameengine.TargetKindPermanent, Permanent: wurm, Seat: 1}}})
	return gs, prot, wurm
}

func wurmSurvives(gs *gameengine.GameState, wurm *gameengine.Permanent) bool {
	for _, p := range gs.Seats[1].Battlefield {
		if p == wurm {
			return true
		}
	}
	return false
}

func TestProtectionChoice_MotherOfRunesFizzlesRemoval(t *testing.T) {
	gs, mom, wurm := protectionChoiceGame(t, "Mother of Runes")
	if err := gameengine.ActivateAbility(gs, 1, mom, 0, []gameengine.Target{{Kind: gameengine.TargetKindPermanent, Permanent: wurm, Seat: 1}}); err != nil {
		t.Fatalf("activate Mother of Runes: %v", err)
	}
	gameengine.DrainStack(gs)
	if !wurmSurvives(gs, wurm) || gs.Seats[1].Life != 20 {
		t.Fatalf("protection from white should make Swords to Plowshares fizzle (wurm on battlefield=%v, life=%d)", wurmSurvives(gs, wurm), gs.Seats[1].Life)
	}
}

// Sibling (not on the benchmark): Benevolent Bodyguard (sacrifice it).
func TestProtectionChoice_BenevolentBodyguard(t *testing.T) {
	gs, guard, wurm := protectionChoiceGame(t, "Benevolent Bodyguard")
	if err := gameengine.ActivateAbility(gs, 1, guard, 0, []gameengine.Target{{Kind: gameengine.TargetKindPermanent, Permanent: wurm, Seat: 1}}); err != nil {
		t.Fatalf("activate Benevolent Bodyguard: %v", err)
	}
	gameengine.DrainStack(gs)
	if !wurmSurvives(gs, wurm) {
		t.Fatalf("Benevolent Bodyguard's protection from white should save the Wurm")
	}
}
