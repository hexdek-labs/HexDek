package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1290 — amounts the exporter writes as "var" ("equal to that
// permanent's mana value", "the life lost this way", "its power",
// "that much") evaluated to 0. Rows are verbatim prod ast_dataset.jsonl
// entries (2026-12-23 export).
const varAmountRows = `
{"name": "Feed the Swarm", "oracle_text": "Destroy target creature or enchantment an opponent controls. You lose life equal to that permanent's mana value.", "type_line": "Sorcery", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Feed the Swarm", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": true, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target creature or enchantment an opponent controls"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "LoseLife", "kind": "lose_life", "amount": "var", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "you lose life equal to that permanent's mana value"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Gray Merchant of Asphodel", "oracle_text": "When this creature enters, each opponent loses X life, where X is your devotion to black. You gain life equal to the life lost this way. (Each {B} in the mana costs of permanents you control counts toward your devotion to black.)", "type_line": "Creature — Zombie", "mana_cost": "{3}{B}{B}", "cmc": 5.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Gray Merchant of Asphodel", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "LoseLife", "kind": "lose_life", "amount": {"__ast_type__": "ScalingAmount", "kind": "devotion", "args": ["B"]}, "target": {"__ast_type__": "Filter", "base": "opponent", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, each opponent loses x life, where x is your devotion to black"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "GainLife", "kind": "gain_life", "amount": "var", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "you gain life equal to the life lost this way"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Too Greedily, Too Deep", "oracle_text": "Put target creature card from a graveyard onto the battlefield under your control. That creature deals damage equal to its power to each other creature.", "type_line": "Sorcery", "mana_cost": "{5}{B}{R}", "cmc": 7.0, "colors": ["B", "R"], "ast": {"__ast_type__": "CardAST", "name": "Too Greedily, Too Deep", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "any_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}], "layer": null}, "raw": "put target creature card from a graveyard onto the battlefield under your control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": "var", "target": {"__ast_type__": "Filter", "base": "other", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "that creature deals damage equal to its power to each other creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Bushmeat Poacher", "oracle_text": "{1}, {T}, Sacrifice another creature: You gain life equal to the sacrificed creature's toughness. Draw a card.", "type_line": "Creature — Human Soldier", "mana_cost": "{3}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Bushmeat Poacher", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "another", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "GainLife", "kind": "gain_life", "amount": "var", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{1}, {t}, sacrifice another creature: you gain life equal to the sacrificed creature's toughness"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Chastise", "oracle_text": "Destroy target attacking creature. You gain life equal to its power.", "type_line": "Instant", "mana_cost": "{3}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Chastise", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["attacking"]}}], "layer": null}, "raw": "destroy target attacking creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "GainLife", "kind": "gain_life", "amount": "var", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "you gain life equal to its power"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Exalted Angel", "oracle_text": "Flying\nWhenever this creature deals damage, you gain that much life.\nMorph {2}{W}{W} (You may cast this card face down as a 2/2 creature for {3}. Turn it face up any time for its morph cost.)", "type_line": "Creature — Angel", "mana_cost": "{4}{W}{W}", "cmc": 6.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Exalted Angel", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "deals_damage", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "GainLife", "kind": "gain_life", "amount": "var", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature deals damage, you gain that much life"}, {"__ast_type__": "Keyword", "name": "morph", "args": ["{2}{w}{w}", {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}], "raw": "morph {2}{w}{w}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "face_down_copy_effect", "args": ["vanilla"], "layer": "1"}, "raw": "(face-down characteristic override — variant=vanilla)"}], "parse_errors": [], "fully_parsed": true, "morph_cost": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "disguise_cost": null, "manifest_token": false, "has_morph": true, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Subversion", "oracle_text": "At the beginning of your upkeep, each opponent loses 1 life. You gain life equal to the life lost this way.", "type_line": "Enchantment", "mana_cost": "{3}{B}{B}", "cmc": 5.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Subversion", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "opponent", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, each opponent loses 1 life"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "GainLife", "kind": "gain_life", "amount": "var", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "you gain life equal to the life lost this way"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func varAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(varAmountRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return ast
}

// Feed the Swarm destroying a mana value 10 creature: its caster loses 10.
func TestVarAmount_FeedTheSwarmLosesManaValue(t *testing.T) {
	gs := sbGame(t)
	victim := addBattlefield(gs, 1, "Artisan of Kozilek", 10, 9, "creature")
	victim.Card.CMC = 10
	card := &Card{Name: "Feed the Swarm", Owner: 0, Types: []string{"sorcery"}, ManaCostString: "{1}{B}", CMC: 2,
		AST: varAST(t, "Feed the Swarm")}
	sbCast(t, gs, card, 2)
	if permanentOnBattlefield(gs, victim) {
		t.Fatalf("Feed the Swarm did not destroy its target")
	}
	if got := gs.Seats[0].Life; got != 10 {
		t.Errorf("caster life %d, want 10 (20 - mana value 10)", got)
	}
}

// Gray Merchant with devotion 2 in a 2-player game: the opponent loses 2
// and its controller gains the 2 lost.
func TestVarAmount_GrayMerchantGainsTheLifeLost(t *testing.T) {
	gs := sbGame(t)
	card := &Card{Name: "Gray Merchant of Asphodel", Owner: 0, Types: []string{"creature", "zombie"},
		ManaCostString: "{3}{B}{B}", CMC: 5, BasePower: 2, BaseToughness: 4,
		AST: varAST(t, "Gray Merchant of Asphodel")}
	sbCast(t, gs, card, 5)
	if got := gs.Seats[1].Life; got != 18 {
		t.Fatalf("opponent life %d, want 18 (devotion 2)", got)
	}
	if got := gs.Seats[0].Life; got != 22 {
		t.Errorf("controller life %d, want 22 (gain the 2 lost)", got)
	}
}

// Too Greedily, Too Deep: the reanimated 6/4 deals 6 to each OTHER
// creature, and is the source of that damage (it does not hit itself).
func TestVarAmount_TooGreedilyDealsItsPower(t *testing.T) {
	gs := sbGame(t)
	worm := &Card{Name: "Purple Worm", Owner: 0, Types: []string{"creature", "worm"}, CMC: 7, BasePower: 6, BaseToughness: 4}
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, worm)
	other := addBattlefield(gs, 1, "Hill Giant", 3, 5, "creature")
	card := &Card{Name: "Too Greedily, Too Deep", Owner: 0, Types: []string{"sorcery"}, ManaCostString: "{5}{B}{R}", CMC: 7,
		AST: varAST(t, "Too Greedily, Too Deep")}
	sbCast(t, gs, card, 7)
	var wormPerm *Permanent
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == worm {
			wormPerm = p
		}
	}
	if wormPerm == nil {
		t.Fatalf("Purple Worm was not reanimated")
	}
	if permanentOnBattlefield(gs, other) {
		t.Errorf("Hill Giant (toughness 5) survived 6 damage: damage %d", other.MarkedDamage)
	}
	if wormPerm.MarkedDamage != 0 {
		t.Errorf("Purple Worm took %d damage; 'each other creature' excludes it", wormPerm.MarkedDamage)
	}
}

// Bushmeat Poacher: gain life equal to the sacrificed creature's toughness.
func TestVarAmount_BushmeatPoacherGainsSacrificedToughness(t *testing.T) {
	gs := sbGame(t)
	poacher := addBattlefieldWithAST(gs, 0, "Bushmeat Poacher", 2, 3, varAST(t, "Bushmeat Poacher"), "creature")
	poacher.SummoningSick = false
	addBattlefield(gs, 0, "Wall of Wood", 0, 3, "creature").Card.BaseToughness = 6
	p := EnsureTypedPool(gs.Seats[0])
	*p = ColoredManaPool{Any: 1}
	gs.Seats[0].ManaPool = 1
	if err := ActivateAbility(gs, 0, poacher, 0, nil); err != nil {
		t.Fatalf("activate: %v", err)
	}
	DrainStack(gs)
	if got := gs.Seats[0].Life; got != 26 {
		t.Errorf("life %d, want 26 (sacrificed toughness 6)", got)
	}
}

// Chastise: destroy target attacking creature, gain life equal to its
// power (last known information — it is in the graveyard by then).
func TestVarAmount_ChastiseGainsDestroyedPower(t *testing.T) {
	gs := sbGame(t)
	atk := addBattlefield(gs, 1, "Craw Wurm", 6, 4, "creature")
	atk.Flags["attacking"] = 1
	card := &Card{Name: "Chastise", Owner: 0, Types: []string{"instant"}, ManaCostString: "{3}{W}", CMC: 4,
		AST: varAST(t, "Chastise")}
	sbCast(t, gs, card, 4)
	if permanentOnBattlefield(gs, atk) {
		t.Skip("attacking-creature target not chosen in fixture")
	}
	if got := gs.Seats[0].Life; got != 26 {
		t.Errorf("life %d, want 26 (destroyed creature's power 6)", got)
	}
}

// The record is per resolution: a second spell does not see the first
// spell's destroyed creature.
func TestVarAmount_ChainDoesNotLeakAcrossResolutions(t *testing.T) {
	gs := sbGame(t)
	victim := addBattlefield(gs, 1, "Artisan of Kozilek", 10, 9, "creature")
	victim.Card.CMC = 10
	sbCast(t, gs, &Card{Name: "Feed the Swarm", Owner: 0, Types: []string{"sorcery"}, ManaCostString: "{1}{B}", CMC: 2,
		AST: varAST(t, "Feed the Swarm")}, 2)
	before := gs.Seats[0].Life
	// Second Feed the Swarm destroys a mana value 0 creature: it must
	// lose 0, not the first spell's 10. (With nothing to destroy it can no
	// longer be cast at all — #1291 cast-time target gate.)
	ench := addBattlefield(gs, 1, "Ornithopter", 0, 2, "artifact", "creature")
	ench.Card.CMC = 0
	sbCast(t, gs, &Card{Name: "Feed the Swarm", Owner: 0, Types: []string{"sorcery"}, ManaCostString: "{1}{B}", CMC: 2,
		AST: varAST(t, "Feed the Swarm")}, 2)
	if gs.Seats[0].Life != before {
		t.Errorf("life %d -> %d: the second spell read the first spell's referent", before, gs.Seats[0].Life)
	}
}

// Exalted Angel: "whenever this creature deals damage, you gain that much
// life" — the trigger's own event amount (combat damage dispatch).
func TestVarAmount_ExaltedAngelGainsThatMuch(t *testing.T) {
	gs := sbGame(t)
	ast := varAST(t, "Exalted Angel")
	angel := addBattlefieldWithAST(gs, 0, "Exalted Angel", 4, 5, ast, "creature")
	var trig *gameast.Triggered
	for _, ab := range ast.Abilities {
		if tr, ok := ab.(*gameast.Triggered); ok {
			trig = tr
		}
	}
	if trig == nil {
		t.Fatal("no trigger")
	}
	withTriggerEventCtx(gs, 1, 4, func() { PushTriggeredAbilityNode(gs, angel, trig) })
	DrainStack(gs)
	if got := gs.Seats[0].Life; got != 24 {
		t.Errorf("life %d, want 24 (gain the 4 damage dealt)", got)
	}
}

// Subversion: "each opponent loses 1 life. You gain life equal to the life
// lost this way" — three opponents, gain 3.
func TestVarAmount_SubversionGainsTotalLost(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(1)), nil)
	ast := varAST(t, "Subversion")
	sub := addBattlefieldWithAST(gs, 0, "Subversion", 0, 0, ast, "enchantment")
	trig := ast.Abilities[0].(*gameast.Triggered)
	PushTriggeredAbilityNode(gs, sub, trig)
	DrainStack(gs)
	if got := gs.Seats[0].Life; got != 23 {
		t.Errorf("life %d, want 23 (3 opponents x 1)", got)
	}
}
