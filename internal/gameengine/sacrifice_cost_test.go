package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Sacrifice costs read from the cost text (sacrifice_cost.go). Rows are
// the prod AST export verbatim; abilities run through ActivateAbility.
const sacCostRows = `
{"name": "Ruthless Knave", "oracle_text": "{2}{B}, Sacrifice a creature: Create two Treasure tokens. (They're artifacts with \"{T}, Sacrifice this token: Add one mana of any color.\")\nSacrifice three Treasures: Draw a card.", "type_line": "Creature — Orc Pirate", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Ruthless Knave", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 2, "pt": null, "types": ["treasure", "artifact", "token"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "{2}{b}, sacrifice a creature: create two treasure tokens"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "treasures", "quantifier": "one", "count": 3, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "sacrifice three treasures: draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Thraxodemon", "oracle_text": "{3}, {T}, Sacrifice another creature or artifact: Draw a card.", "type_line": "Creature — Demon", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Thraxodemon", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{3}", "generic": 3, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "another", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{3}, {t}, sacrifice another creature or artifact: draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Krark-Clan Engineers", "oracle_text": "{R}, Sacrifice two artifacts: Destroy target artifact.", "type_line": "Creature — Goblin Artificer", "mana_cost": "{3}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Krark-Clan Engineers", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": 2, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{r}, sacrifice two artifacts: destroy target artifact"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mogg Raider", "oracle_text": "Sacrifice a Goblin: Target creature gets +1/+1 until end of turn.", "type_line": "Creature — Goblin", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Mogg Raider", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "goblin", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Buff", "kind": "buff", "power": 1, "toughness": 1, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": null, "raw": "sacrifice a goblin: target creature gets +1/+1 until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Lunatic Pandora", "oracle_text": "{2}, {T}: Surveil 1. (Look at the top card of your library. You may put it into your graveyard.)\n{6}, {T}, Sacrifice Lunatic Pandora: Destroy target nonland permanent.", "type_line": "Legendary Artifact", "mana_cost": "{1}", "cmc": 1.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Lunatic Pandora", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Surveil", "kind": "surveil", "count": 1}, "timing_restriction": null, "raw": "{2}, {t}: surveil 1"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{6}", "generic": 6, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "permanent", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["non-land"]}}, "timing_restriction": null, "raw": "{6}, {t}, sacrifice ~: destroy target nonland permanent"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Zimone and Dina", "oracle_text": "Whenever you draw your second card each turn, target opponent loses 2 life and you gain 2 life.\n{T}, Sacrifice another creature: Draw a card. You may put a land card from your hand onto the battlefield tapped. If you control eight or more lands, repeat this process once.", "type_line": "Legendary Creature — Human Dryad", "mana_cost": "{B}{G}{U}", "cmc": 3.0, "colors": ["B", "G", "U"], "ast": {"__ast_type__": "CardAST", "name": "Zimone and Dina", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "you_whenever", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "ordinal_trigger_tail", "args": ["your second card each turn, target opponent loses 2 life and you gain 2 life"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you draw your second card each turn, target opponent loses 2 life and you gain 2 life"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "another", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{t}, sacrifice another creature: draw a card"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "land_card", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["from_hand"]}, "from_zone": "any_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}}], "layer": null}, "raw": "you may put a land card from your hand onto the battlefield tapped"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "controls_count_threshold", "args": [8, "lands", "or_more"], "layer": null}, "repeat this process once"], "layer": null}, "raw": "if you control eight or more lands, repeat this process once"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Rat King, Verminister", "oracle_text": "Disappear — At the beginning of your end step, if a permanent left the battlefield under your control this turn, create a 1/1 black Rat creature token and put a +1/+1 counter on Rat King.\n{T}, Sacrifice three Rats: Return target creature card and all other cards with the same name as that card from your graveyard to the battlefield tapped.", "type_line": "Legendary Creature — Rat Avatar", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Rat King, Verminister", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["disappear"], "layer": null}, "raw": "disappear - at the beginning of your end step, if a permanent left the battlefield under your control this turn, create a 1/1 black rat creature token and put a +1/+1 counter on rat king"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "rats", "quantifier": "one", "count": 3, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "any_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}, "timing_restriction": null, "raw": "{t}, sacrifice three rats: return target creature card and all other cards with the same name as that card from your graveyard to the battlefield tapped"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Goblin Bombardment", "oracle_text": "Sacrifice a creature: This enchantment deals 1 damage to any target.", "type_line": "Enchantment", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Goblin Bombardment", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "sacrifice a creature: this enchantment deals 1 damage to any target"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func sacSetup(t *testing.T, name string, abilityIdx int, types ...string) (*GameState, *Permanent) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(sacCostRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("%s missing", name)
	}
	if _, ok := ast.Abilities[abilityIdx].(*gameast.Activated); !ok {
		t.Fatalf("%s ability %d is not activated", name, abilityIdx)
	}
	gs := NewGameState(2, nil, nil)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "precombat_main", ""
	for j := 0; j < 10; j++ {
		gs.Seats[0].Library = append(gs.Seats[0].Library, &Card{Name: "Filler", Owner: 0})
		gs.Seats[1].Library = append(gs.Seats[1].Library, &Card{Name: "Filler", Owner: 1})
	}
	p := addBattlefield(gs, 0, name, 2, 2, types...)
	p.Card.AST = ast
	gs.Seats[0].ManaPool = 20
	return gs, p
}

// sacSourceLast moves the source to the end of its controller's
// battlefield, so a matcher that just takes the first permanent picks
// something else.
func sacSourceLast(gs *GameState, src *Permanent) {
	bf := gs.Seats[src.Controller].Battlefield
	out := make([]*Permanent, 0, len(bf))
	for _, p := range bf {
		if p != src {
			out = append(out, p)
		}
	}
	gs.Seats[src.Controller].Battlefield = append(out, src)
}

func sacOnBF(gs *GameState, p *Permanent) bool {
	for _, s := range gs.Seats {
		for _, q := range s.Battlefield {
			if q == p {
				return true
			}
		}
	}
	return false
}

// "{T}, Sacrifice another creature" must not sacrifice the source.
func TestSacrificeCost_AnotherCreature(t *testing.T) {
	gs, zd := sacSetup(t, "Zimone and Dina", 1, "creature", "legendary")
	land := addBattlefield(gs, 0, "Forest", 0, 0, "land")
	fodder := addBattlefield(gs, 0, "Fodder", 1, 1, "creature")
	if err := ActivateAbility(gs, 0, zd, 1, nil); err != nil {
		t.Fatalf("activate: %v", err)
	}
	DrainStack(gs)
	if !sacOnBF(gs, zd) {
		t.Fatalf("Zimone and Dina sacrificed themselves for \"another creature\"")
	}
	if sacOnBF(gs, fodder) {
		t.Fatalf("the other creature was not sacrificed")
	}
	if !sacOnBF(gs, land) {
		t.Fatalf("a land was sacrificed for \"another creature\"")
	}
}

// With no other creature, "another creature" can't be paid.
func TestSacrificeCost_AnotherCreature_Unpayable(t *testing.T) {
	gs, zd := sacSetup(t, "Zimone and Dina", 1, "creature", "legendary")
	addBattlefield(gs, 0, "Forest", 0, 0, "land")
	if err := ActivateAbility(gs, 0, zd, 1, nil); err == nil {
		t.Fatalf("activated with no other creature to sacrifice")
	}
	if !sacOnBF(gs, zd) {
		t.Fatalf("source sacrificed by a refused activation")
	}
}

// "Sacrifice ~" (exported base "thing") sacrifices the source, not some
// other permanent.
func TestSacrificeCost_SelfTilde(t *testing.T) {
	gs, pandora := sacSetup(t, "Lunatic Pandora", 1, "artifact", "legendary")
	land := addBattlefield(gs, 0, "Forest", 0, 0, "land")
	victim := addBattlefield(gs, 1, "Opp Bear", 2, 2, "creature")
	sacSourceLast(gs, pandora)
	if err := ActivateAbility(gs, 0, pandora, 1, []Target{{Kind: TargetKindPermanent, Permanent: victim}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	DrainStack(gs)
	if sacOnBF(gs, pandora) {
		t.Fatalf("Lunatic Pandora was not sacrificed")
	}
	if !sacOnBF(gs, land) {
		t.Fatalf("a land was sacrificed instead of Lunatic Pandora")
	}
}

// "Sacrifice three Treasures" takes three Treasures, and needs three.
func TestSacrificeCost_CountAndSubtype(t *testing.T) {
	gs, knave := sacSetup(t, "Ruthless Knave", 1, "creature")
	bear := addBattlefield(gs, 0, "Bear", 2, 2, "creature")
	var tr []*Permanent
	for i := 0; i < 2; i++ {
		p := addBattlefield(gs, 0, "Treasure", 0, 0, "artifact", "treasure")
		tr = append(tr, p)
	}
	if err := ActivateAbility(gs, 0, knave, 1, nil); err == nil {
		t.Fatalf("\"sacrifice three Treasures\" paid with two")
	}
	if !sacOnBF(gs, bear) || !sacOnBF(gs, tr[0]) || !sacOnBF(gs, tr[1]) || !sacOnBF(gs, knave) {
		t.Fatalf("a refused activation sacrificed something")
	}
	tr = append(tr, addBattlefield(gs, 0, "Treasure", 0, 0, "artifact", "treasure"))
	hand := len(gs.Seats[0].Hand)
	if err := ActivateAbility(gs, 0, knave, 1, nil); err != nil {
		t.Fatalf("activate with three Treasures: %v", err)
	}
	DrainStack(gs)
	for _, p := range tr {
		if sacOnBF(gs, p) {
			t.Fatalf("a Treasure survived \"sacrifice three Treasures\"")
		}
	}
	if !sacOnBF(gs, bear) || !sacOnBF(gs, knave) {
		t.Fatalf("a non-Treasure was sacrificed")
	}
	if len(gs.Seats[0].Hand) != hand+1 {
		t.Fatalf("did not draw")
	}
}

// "Sacrifice two artifacts" takes two artifacts.
func TestSacrificeCost_TwoArtifacts(t *testing.T) {
	gs, kce := sacSetup(t, "Krark-Clan Engineers", 0, "creature")
	a1 := addBattlefield(gs, 0, "Rock 1", 0, 0, "artifact")
	a2 := addBattlefield(gs, 0, "Rock 2", 0, 0, "artifact")
	land := addBattlefield(gs, 0, "Mountain", 0, 0, "land")
	target := addBattlefield(gs, 1, "Opp Rock", 0, 0, "artifact")
	if err := ActivateAbility(gs, 0, kce, 0, []Target{{Kind: TargetKindPermanent, Permanent: target}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	DrainStack(gs)
	if sacOnBF(gs, a1) || sacOnBF(gs, a2) {
		t.Fatalf("both artifacts should be sacrificed")
	}
	if !sacOnBF(gs, land) || !sacOnBF(gs, kce) {
		t.Fatalf("a non-artifact was sacrificed")
	}
}

// "Sacrifice a Goblin" takes a Goblin, not a land.
func TestSacrificeCost_SubtypeOnly(t *testing.T) {
	gs, raider := sacSetup(t, "Mogg Raider", 0, "creature")
	raider.Card.TypeLine = "Creature — Goblin"
	land := addBattlefield(gs, 0, "Mountain", 0, 0, "land")
	elf := addBattlefield(gs, 0, "Elf", 1, 1, "creature")
	elf.Card.TypeLine = "Creature — Elf"
	sacSourceLast(gs, raider)
	if err := ActivateAbility(gs, 0, raider, 0, nil); err != nil {
		t.Fatalf("activate: %v", err)
	}
	DrainStack(gs)
	if sacOnBF(gs, raider) {
		t.Fatalf("the only Goblin (Mogg Raider) should be sacrificed")
	}
	if !sacOnBF(gs, land) || !sacOnBF(gs, elf) {
		t.Fatalf("a non-Goblin was sacrificed")
	}
}

func TestParseSacrificeSpec_Shapes(t *testing.T) {
	for _, tc := range []struct {
		raw   string
		ok    bool
		self  bool
		count int
		other bool
	}{
		{"{6}, {t}, sacrifice ~: destroy target nonland permanent", true, true, 1, false},
		{"{t}, sacrifice another creature: draw a card", true, false, 1, true},
		{"sacrifice three treasures: draw a card", true, false, 3, false},
		{"{2}{w}, sacrifice three other creatures: exile ~", true, false, 3, true},
		{"{3}, {t}, sacrifice another creature or artifact: draw a card", true, false, 1, true},
		{"{1}, sacrifice a creature of the chosen type: x", true, false, 1, false}, // chosenType (sacrifice_chosen_type_test.go)
		{"sacrifice a creature named feral shadow, a creature named breathstealer, and this creature: search", false, false, 0, false},
		{"{3}{b}{b}, {t}, sacrifice x other creatures: return", false, false, 0, false},
		{"{2}, {t}: surveil 1", false, false, 0, false},
		{"equipped creature has \"{1}, sacrifice a creature: draw a card\"", false, false, 0, false},
	} {
		s, ok := parseSacrificeSpec(tc.raw)
		if ok != tc.ok || (ok && (s.self != tc.self || s.count != tc.count || s.excludeSource != tc.other)) {
			t.Errorf("%q: ok=%v self=%v count=%d other=%v", tc.raw, ok, s.self, s.count, s.excludeSource)
		}
	}
}
