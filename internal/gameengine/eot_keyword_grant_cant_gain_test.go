package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// creatures_gain_keyword_eot (30 corpus cards: Flawless Maneuver, Akroma's
// Will, Unbreakable Formation, Leonardo ...) and cant_gain_life_typed
// (Roiling Vortex) both fell to resolveModificationEffect's default: a
// parser_gap and no effect. Rows are verbatim prod ast_dataset.jsonl
// entries (export 2026-10-16).
const eotGrantRows = `
{"name": "Flawless Maneuver", "oracle_text": "If you control a commander, you may cast this spell without paying its mana cost.\nCreatures you control gain indestructible until end of turn.", "type_line": "Instant", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Flawless Maneuver", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["if you control a commander"], "layer": null}, "raw": "if you control a commander, you may cast this spell without paying its mana cost"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "creatures_gain_keyword_eot", "args": ["indestructible"], "layer": "6"}, "raw": "creatures you control gain indestructible until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Leonardo, the Balance", "oracle_text": "Whenever a token you control enters, you may put a +1/+1 counter on each creature you control. Do this only once each turn.\n{W}{U}{B}{R}{G}: Creatures you control gain menace, trample, and lifelink until end of turn.\nPartner—Character select (You can have two commanders if both have this ability.)", "type_line": "Legendary Creature — Mutant Ninja Turtle", "mana_cost": "{3}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Leonardo, the Balance", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "token_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "each", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a token you control enters, you may put a +1/+1 counter on each creature you control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "once_per_turn", "args": [], "layer": null}, "raw": "do this only once each turn"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "creatures_gain_keyword_eot", "args": ["menace", "trample", "lifelink"], "layer": "6"}, "timing_restriction": null, "raw": "{w}{u}{b}{r}{g}: creatures you control gain menace, trample, and lifelink until end of turn"}, {"__ast_type__": "Keyword", "name": "partner-character", "args": [], "raw": "partner-character select"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Roiling Vortex", "oracle_text": "At the beginning of each player's upkeep, this enchantment deals 1 damage to them.\nWhenever a player casts a spell, if no mana was spent to cast that spell, this enchantment deals 5 damage to that player.\n{R}: Your opponents can't gain life this turn.", "type_line": "Enchantment", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Roiling Vortex", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "player", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "trigger_tail_fragment", "args": ["'s upkeep, this enchantment deals 1 damage to them"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each player's upkeep, this enchantment deals 1 damage to them"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "any_player_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["no mana was spent to cast that spell"]}, "body": {"__ast_type__": "Damage", "kind": "damage", "amount": 5, "target": {"__ast_type__": "Filter", "base": "that", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a player casts a spell, if no mana was spent to cast that spell, this enchantment deals 5 damage to that player"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "cant_gain_life_typed", "args": ["opponents", "this_turn"], "layer": null}, "timing_restriction": null, "raw": "{r}: your opponents can't gain life this turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func eotGrantCorpus(t *testing.T) *astload.Corpus {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(eotGrantRows)))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// firstActivatedEffect returns the effect of the card's first Activated
// ability whose raw text contains substr.
func firstActivatedEffect(t *testing.T, ast *gameast.CardAST, substr string) gameast.Effect {
	t.Helper()
	for _, ab := range ast.Abilities {
		if a, ok := ab.(*gameast.Activated); ok && strings.Contains(a.Raw, substr) {
			return a.Effect
		}
	}
	t.Fatalf("%s: no activated ability containing %q", ast.Name, substr)
	return nil
}

func TestEOTKeywordGrant_FlawlessManeuverMakesYourCreaturesIndestructible(t *testing.T) {
	corpus := eotGrantCorpus(t)
	gs := newFixtureGame(t)
	mine := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
	theirs := addBattlefield(gs, 1, "Opp Bears", 2, 2, "creature")
	ast, _ := corpus.Get("Flawless Maneuver")
	card := &Card{Name: "Flawless Maneuver", AST: ast, Types: []string{"instant"}, Owner: 0, CMC: 3}
	gs.Seats[0].Hand = []*Card{card}
	gs.Seats[0].ManaPool = 5
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if !gs.HasKeywordOf(mine, "indestructible") {
		t.Errorf("your creature should be indestructible after Flawless Maneuver")
	}
	if gs.HasKeywordOf(theirs, "indestructible") {
		t.Errorf("opponent's creature must not gain indestructible")
	}
	ScanExpiredDurations(gs, "ending", "cleanup")
	gs.InvalidateCharacteristicsCache()
	if gs.HasKeywordOf(mine, "indestructible") {
		t.Errorf("indestructible should end at cleanup (until end of turn)")
	}
}

func TestEOTKeywordGrant_LeonardoGrantsThreeKeywordsWithoutGap(t *testing.T) {
	corpus := eotGrantCorpus(t)
	gs := newFixtureGame(t)
	ast, _ := corpus.Get("Leonardo, the Balance")
	leo := addBattlefieldWithAST(gs, 0, "Leonardo, the Balance", 2, 2, ast, "legendary", "creature")
	bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
	ResolveEffect(gs, leo, firstActivatedEffect(t, ast, "menace"))
	for _, kw := range []string{"menace", "trample", "lifelink"} {
		if !gs.HasKeywordOf(bear, kw) || !gs.HasKeywordOf(leo, kw) {
			t.Errorf("creatures you control should have %s", kw)
		}
	}
	if n := leo.Flags["parser_gap"]; n != 0 {
		t.Errorf("parser_gap flag = %d, want 0", n)
	}
}

func TestCantGainLife_RoilingVortexStopsOpponentsThisTurnOnly(t *testing.T) {
	corpus := eotGrantCorpus(t)
	gs := newFixtureGame(t)
	ast, _ := corpus.Get("Roiling Vortex")
	vortex := addBattlefieldWithAST(gs, 0, "Roiling Vortex", 0, 0, ast, "enchantment")
	ResolveEffect(gs, vortex, firstActivatedEffect(t, ast, "can't gain life"))
	if n := vortex.Flags["parser_gap"]; n != 0 {
		t.Errorf("parser_gap flag = %d, want 0", n)
	}
	opp0 := gs.Seats[1].Life
	if got := GainLife(gs, 1, 5, "test"); got != 0 || gs.Seats[1].Life != opp0 {
		t.Errorf("opponent gained %d life this turn, want 0", got)
	}
	if got := GainLife(gs, 0, 3, "test"); got != 3 {
		t.Errorf("controller should still gain life, gained %d", got)
	}
	gs.Turn++
	if got := GainLife(gs, 1, 5, "test"); got != 5 {
		t.Errorf("next turn the opponent should gain life again, gained %d", got)
	}
}
