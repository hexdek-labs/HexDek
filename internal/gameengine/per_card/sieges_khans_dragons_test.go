package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// The five Fate Reforged Sieges, verbatim prod ast_dataset.jsonl rows
// (export 2026-10-16). Each was a blank enchantment: the Khans/Dragons
// choice flagged a parser gap and neither mode ever ran.
const siegeRows = `
{"name": "Outpost Siege", "oracle_text": "As this enchantment enters, choose Khans or Dragons.\n• Khans — At the beginning of your upkeep, exile the top card of your library. Until end of turn, you may play that card.\n• Dragons — Whenever a creature you control leaves the battlefield, this enchantment deals 1 damage to any target.", "type_line": "Enchantment", "mana_cost": "{3}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Outpost Siege", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose", "args": ["faction", "khans_or_dragons"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this enchantment enters, choose khans or dragons"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["modal-option: khans - at the beginning of your upkeep, exile the top card of your library"], "layer": null}], "layer": null}, "raw": "• khans - at the beginning of your upkeep, exile the top card of your library"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "play_exiled_cards", "args": ["eot"], "layer": null}], "layer": null}, "raw": "until end of turn, you may play that card"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["modal-option: dragons - whenever a creature you control leaves the battlefield, this enchantment deals 1 damage to any target"], "layer": null}], "layer": null}, "raw": "• dragons - whenever a creature you control leaves the battlefield, this enchantment deals 1 damage to any target"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Citadel Siege", "oracle_text": "As this enchantment enters, choose Khans or Dragons.\n• Khans — At the beginning of combat on your turn, put two +1/+1 counters on target creature you control.\n• Dragons — At the beginning of combat on each opponent's turn, tap target creature that player controls.", "type_line": "Enchantment", "mana_cost": "{2}{W}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Citadel Siege", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose", "args": ["faction", "khans_or_dragons"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this enchantment enters, choose khans or dragons"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["modal-option: khans - at the beginning of combat on your turn, put two +1/+1 counters on target creature you control"], "layer": null}], "layer": null}, "raw": "• khans - at the beginning of combat on your turn, put two +1/+1 counters on target creature you control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["modal-option: dragons - at the beginning of combat on each opponent's turn, tap target creature that player controls"], "layer": null}], "layer": null}, "raw": "• dragons - at the beginning of combat on each opponent's turn, tap target creature that player controls"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Frontier Siege", "oracle_text": "As this enchantment enters, choose Khans or Dragons.\n• Khans — At the beginning of each of your main phases, add {G}{G}.\n• Dragons — Whenever a creature you control with flying enters, you may have it fight target creature you don't control.", "type_line": "Enchantment", "mana_cost": "{3}{G}", "cmc": 4.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Frontier Siege", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose", "args": ["faction", "khans_or_dragons"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this enchantment enters, choose khans or dragons"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["modal-option: khans - at the beginning of each of your main phases, add {g}{g}"], "layer": null}], "layer": null}, "raw": "• khans - at the beginning of each of your main phases, add {g}{g}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["modal-option: dragons - whenever a creature you control with flying enters, you may have it fight target creature you don't control"], "layer": null}], "layer": null}, "raw": "• dragons - whenever a creature you control with flying enters, you may have it fight target creature you don't control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Monastery Siege", "oracle_text": "As this enchantment enters, choose Khans or Dragons.\n• Khans — At the beginning of your draw step, draw an additional card, then discard a card.\n• Dragons — Spells your opponents cast that target you or a permanent you control cost {2} more to cast.", "type_line": "Enchantment", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Monastery Siege", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose", "args": ["faction", "khans_or_dragons"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this enchantment enters, choose khans or dragons"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["modal-option: khans - at the beginning of your draw step, draw an additional card, then discard a card"], "layer": null}], "layer": null}, "raw": "• khans - at the beginning of your draw step, draw an additional card, then discard a card"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["modal-option: dragons - spells your opponents cast that target you or a permanent you control cost {2} more to cast"], "layer": null}], "layer": null}, "raw": "• dragons - spells your opponents cast that target you or a permanent you control cost {2} more to cast"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Palace Siege", "oracle_text": "As this enchantment enters, choose Khans or Dragons.\n• Khans — At the beginning of your upkeep, return target creature card from your graveyard to your hand.\n• Dragons — At the beginning of your upkeep, each opponent loses 2 life and you gain 2 life.", "type_line": "Enchantment", "mana_cost": "{3}{B}{B}", "cmc": 5.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Palace Siege", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose", "args": ["faction", "khans_or_dragons"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this enchantment enters, choose khans or dragons"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["modal-option: khans - at the beginning of your upkeep, return target creature card from your graveyard to your hand"], "layer": null}], "layer": null}, "raw": "• khans - at the beginning of your upkeep, return target creature card from your graveyard to your hand"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["modal-option: dragons - at the beginning of your upkeep, each opponent loses 2 life"], "layer": null}, {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}], "layer": null}, "raw": "• dragons - at the beginning of your upkeep, each opponent loses 2 life and you gain 2 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func siegeGame(t *testing.T, name string) (*gameengine.GameState, *gameengine.Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(siegeRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	gs := newGame(t, 2)
	for s := 0; s < 2; s++ {
		for i := 0; i < 10; i++ {
			gs.Seats[s].Library = append(gs.Seats[s].Library, &gameengine.Card{Name: "Filler", Owner: s, Types: []string{"sorcery"}})
		}
	}
	card := &gameengine.Card{Name: name, AST: ast, Types: []string{"enchantment"}, Owner: 0, CMC: 4}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	gs.Seats[0].ManaPool = 4
	if err := gameengine.CastSpell(gs, 0, card, nil); err != nil {
		t.Fatal(err)
	}
	gameengine.DrainStack(gs)
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == card {
			if n := p.Flags["parser_gap"]; n != 0 {
				t.Errorf("%s parser_gap flag = %d after entering, want 0", name, n)
			}
			gs.Active = 0
			return gs, p
		}
	}
	t.Fatalf("%s not on the battlefield", name)
	return nil, nil
}

func TestSiege_OutpostKhansImpulseEachUpkeep(t *testing.T) {
	gs, siege := siegeGame(t, "Outpost Siege")
	if siegeIsDragons(siege) {
		t.Fatalf("Outpost Siege should choose Khans")
	}
	exile := len(gs.Seats[0].Exile)
	gs.Phase, gs.Step = "beginning", "upkeep"
	gameengine.FirePhaseTriggers(gs, gs.Phase, gs.Step)
	gameengine.DrainStack(gs)
	if got := len(gs.Seats[0].Exile) - exile; got != 1 {
		t.Errorf("Outpost Siege exiled %d cards at upkeep, want 1", got)
	}
}

func TestSiege_CitadelKhansTwoCountersAtCombat(t *testing.T) {
	gs, _ := siegeGame(t, "Citadel Siege")
	bear := addPerm(gs, 0, "Grizzly Bears", "creature", "bear")
	bear.Card.BasePower, bear.Card.BaseToughness = 2, 2
	gameengine.CombatPhase(gs)
	gameengine.DrainStack(gs)
	if got := bear.Counters["+1/+1"]; got != 2 {
		t.Errorf("Citadel Siege put %d +1/+1 counters, want 2", got)
	}
}

func TestSiege_PalaceDragonsDrainsWithEmptyGraveyard(t *testing.T) {
	gs, siege := siegeGame(t, "Palace Siege")
	if !siegeIsDragons(siege) {
		t.Fatalf("Palace Siege with no creature cards in the graveyard should choose Dragons")
	}
	me, opp := gs.Seats[0].Life, gs.Seats[1].Life
	gs.Phase, gs.Step = "beginning", "upkeep"
	gameengine.FirePhaseTriggers(gs, gs.Phase, gs.Step)
	gameengine.DrainStack(gs)
	if gs.Seats[0].Life != me+2 || gs.Seats[1].Life != opp-2 {
		t.Errorf("Palace Siege Dragons: life %d->%d / %d->%d, want +2 / -2",
			me, gs.Seats[0].Life, opp, gs.Seats[1].Life)
	}
}

func TestSiege_MonasteryKhansLootsAtDraw(t *testing.T) {
	gs, _ := siegeGame(t, "Monastery Siege")
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, &gameengine.Card{Name: "Spare", Owner: 0, Types: []string{"sorcery"}})
	lib, gy := len(gs.Seats[0].Library), len(gs.Seats[0].Graveyard)
	gs.Phase, gs.Step = "beginning", "draw"
	gameengine.FirePhaseTriggers(gs, gs.Phase, gs.Step)
	gameengine.DrainStack(gs)
	if lib-len(gs.Seats[0].Library) != 1 || len(gs.Seats[0].Graveyard)-gy != 1 {
		t.Errorf("Monastery Siege Khans should draw 1 and discard 1 (library %d->%d, graveyard %d->%d)",
			lib, len(gs.Seats[0].Library), gy, len(gs.Seats[0].Graveyard))
	}
}

func TestSiege_MonasteryDragonsTaxesOpposingTargetedSpells(t *testing.T) {
	gs, siege := siegeGame(t, "Monastery Siege")
	siege.Flags[gameengine.SiegeDragonsFlag] = 1
	corpus, _ := astload.LoadReader(strings.NewReader(`{"name": "Shock", "oracle_text": "Shock deals 2 damage to any target.", "type_line": "Instant", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Shock", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": 2, "target": {"__ast_type__": "Filter", "base": "any_target", "quantifier": "one", "targeted": true}}], "layer": null}, "raw": "~ deals 2 damage to any target"}], "parse_errors": [], "fully_parsed": true}}`))
	ast, _ := corpus.Get("Shock")
	shock := &gameengine.Card{Name: "Shock", AST: ast, Owner: 1, Types: []string{"instant"}, CMC: 1, ManaCostString: "{R}"}
	if got := gameengine.CalculateTotalCost(gs, shock, 1); got != 3 {
		t.Errorf("opponent's targeted spell cost %d under Monastery Siege (Dragons), want 3", got)
	}
	if got := gameengine.CalculateTotalCost(gs, shock, 0); got != 1 {
		t.Errorf("the controller's own spell cost %d, want 1 (only opponents are taxed)", got)
	}
}

func TestSiege_FrontierKhansAddsGGEachMainPhase(t *testing.T) {
	gs, _ := siegeGame(t, "Frontier Siege")
	gs.Seats[0].ManaPool = 0
	gs.Seats[0].Mana = nil
	gameengine.FireCardTrigger(gs, "precombat_main_controller", map[string]interface{}{"active_seat": 0})
	gameengine.DrainStack(gs)
	if got := gs.Seats[0].ManaPool; got != 2 {
		t.Errorf("Frontier Siege added %d mana at the main phase, want 2", got)
	}
}
