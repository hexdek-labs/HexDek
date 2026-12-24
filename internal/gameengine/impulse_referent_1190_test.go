package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1190 follow-up — "exile the top N cards of your library. You may play
// them this turn": the permission names the cards the first sentence
// exiled. impulse_play exiled ANOTHER card off the library and granted only
// that one. Rows verbatim from the prod dataset (2026-12).
const impulseReferentRows = `
{"name": "Bonehoard Dracosaur", "oracle_text": "Flying, first strike\nAt the beginning of your upkeep, exile the top two cards of your library. You may play them this turn. If you exiled a land card this way, create a 3/1 red Dinosaur creature token. If you exiled a nonland card this way, create a Treasure token.", "type_line": "Creature — Dinosaur Dragon", "mana_cost": "{3}{R}{R}", "cmc": 5.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Bonehoard Dracosaur", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Keyword", "name": "first strike", "args": [], "raw": "first strike"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "card", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, exile the top two cards of your library"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "impulse_play", "args": ["you may play them this turn"], "layer": null}], "layer": null}, "raw": "you may play them this turn"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["you exiled a land card this way", "create a 3/1 red dinosaur creature token"], "layer": null}, "raw": "if you exiled a land card this way, create a 3/1 red dinosaur creature token"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["you exiled a nonland card this way", "create a treasure token"], "layer": null}, "raw": "if you exiled a nonland card this way, create a treasure token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ecstatic Beauty", "oracle_text": "Exile the top three cards of your library. You may play those cards until end of turn. Put four time counters on each of those cards that has suspend.\nSuspend 4—{R}", "type_line": "Sorcery", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Ecstatic Beauty", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "card", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}], "layer": null}, "raw": "exile the top three cards of your library"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "impulse_play", "args": ["you may play those cards until end of turn"], "layer": null}], "layer": null}, "raw": "you may play those cards until end of turn"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 4, "counter_kind": "time", "target": {"__ast_type__": "Filter", "base": "of", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "put four time counters on each of those cards that has suspend"}, {"__ast_type__": "Keyword", "name": "suspend", "args": ["4", "{r}"], "raw": "suspend 4-{r}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Chandra, Fire Artisan", "oracle_text": "Whenever one or more loyalty counters are removed from Chandra, she deals that much damage to target opponent or planeswalker.\n+1: Exile the top card of your library. You may play it this turn.\n−7: Exile the top seven cards of your library. You may play them this turn.", "type_line": "Legendary Planeswalker — Chandra", "mana_cost": "{2}{R}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Chandra, Fire Artisan", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "counters_removed_from_self", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["she deals that much damage to target opponent or planeswalker"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever one or more loyalty counters are removed from ~, she deals that much damage to target opponent or planeswalker"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["+1"]}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "library_top", "quantifier": "one", "count": 1, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, "timing_restriction": null, "raw": "+1: exile the top card of your library"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "may_play_exiled", "args": ["this_turn"], "layer": null}], "layer": null}, "raw": "you may play it this turn"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−7"]}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "card", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, "timing_restriction": null, "raw": "−7: exile the top seven cards of your library"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "impulse_play", "args": ["you may play them this turn"], "layer": null}], "layer": null}, "raw": "you may play them this turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func impAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(impulseReferentRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("%s not in fixture", name)
	}
	return ast
}

func impLibrary(gs *GameState, n int) []*Card {
	var cards []*Card
	for i := 0; i < n; i++ {
		cards = append(cards, &Card{Name: "Lib " + string(rune('A'+i)), Owner: 0, Types: []string{"sorcery"}, CMC: 1})
	}
	gs.Seats[0].Library = append([]*Card(nil), cards...)
	return cards
}

func impCheck(t *testing.T, gs *GameState, lib []*Card, exiled int, duration string) {
	t.Helper()
	for i, c := range lib {
		in := reInExile(gs, 0, c)
		g := GetZoneCastGrant(gs, c)
		if i < exiled {
			if !in {
				t.Errorf("%s: not exiled", c.Name)
			} else if g == nil || g.Duration != duration || g.RequireController != 0 {
				t.Errorf("%s: grant = %+v, want controller 0, %s", c.Name, g, duration)
			}
			continue
		}
		if in {
			t.Errorf("%s: exiled too (only the top %d should be)", c.Name, exiled)
		}
		if g != nil {
			t.Errorf("%s: granted without being exiled by the ability", c.Name)
		}
	}
}

// Bonehoard Dracosaur: "At the beginning of your upkeep, exile the top two
// cards of your library. You may play them this turn."
func TestImpulseReferent_BonehoardDracosaurTopTwo(t *testing.T) {
	gs := reGame(t)
	d := addBattlefield(gs, 0, "Bonehoard Dracosaur", 5, 5, "creature")
	d.Card.AST = impAST(t, "Bonehoard Dracosaur")
	lib := impLibrary(gs, 4)
	gs.Phase, gs.Step = "beginning", "upkeep"
	FirePhaseTriggers(gs, gs.Phase, gs.Step)
	DrainStack(gs)
	impCheck(t, gs, lib, 2, "until_end_of_turn")
}

// Ecstatic Beauty: "Exile the top three cards of your library. You may play
// those cards until end of turn."
func TestImpulseReferent_EcstaticBeautySpell(t *testing.T) {
	gs := reGame(t)
	lib := impLibrary(gs, 5)
	card := &Card{Name: "Ecstatic Beauty", Owner: 0, Types: []string{"sorcery"},
		ManaCostString: "{2}{R}{R}", CMC: 4, AST: impAST(t, "Ecstatic Beauty")}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	p := EnsureTypedPool(gs.Seats[0])
	*p = ColoredManaPool{R: 2, C: 2}
	gs.Seats[0].ManaPool = 4
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatalf("cast: %v", err)
	}
	DrainStack(gs)
	impCheck(t, gs, lib, 3, "until_end_of_turn")
}

// Nothing exiled this resolution: the old library-top stand-in remains.
func TestImpulseReferent_NoExileKeepsLibraryTop(t *testing.T) {
	gs := reGame(t)
	lib := impLibrary(gs, 2)
	src := addBattlefield(gs, 0, "Impulse Source", 2, 2, "creature")
	resolveModificationEffect(gs, src, &gameast.ModificationEffect{ModKind: "impulse_play", Args: []interface{}{"you may cast that card this turn"}})
	if !reInExile(gs, 0, lib[0]) || GetZoneCastGrant(gs, lib[0]) == nil {
		t.Fatalf("fallback: the library top was not exiled and granted")
	}
}

func TestImpulseReferent_Shapes(t *testing.T) {
	for txt, want := range map[string]bool{
		"you may play them this turn":                                                   true,
		"you may cast it this turn, and mana of any type can be spent to cast that spell": true,
		"you may play those cards until end of turn":                                    true,
		"you may play the exiled cards until the end of your next turn":                 true,
		"you may cast that card by paying life equal to the spell's mana value rather than paying its mana cost": false,
		"you may cast the exiled card without paying its mana cost if it's a spell with mana value 2 or less":    false,
	} {
		if got := impulseReferentRE.MatchString(txt); got != want {
			t.Errorf("impulseReferentRE(%q) = %v, want %v", txt, got, want)
		}
	}
}
