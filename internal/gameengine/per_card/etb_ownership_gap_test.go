package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Live gap list (muninn/parser_gaps.json): each of these cards' printed
// self-ETB trigger is an intervening-if the generic AST path parses to an
// unresolvable conditional_effect -> parser_gap flag, while a per_card
// OnETB already implements the whole clause. Without OwnsETBTrigger both
// ran: a false gap every game (The One Ring alone: 373,372 observations)
// and, where the AST half did resolve, a double effect. Rows are verbatim
// prod ast_dataset.jsonl entries (export 2026-10-16).
const etbOwnershipRows = `
{"name": "The One Ring", "oracle_text": "Indestructible\nWhen The One Ring enters, if you cast it, you gain protection from everything until your next turn.\nAt the beginning of your upkeep, you lose 1 life for each burden counter on The One Ring.\n{T}: Put a burden counter on The One Ring, then draw a card for each burden counter on The One Ring.", "type_line": "Legendary Artifact", "mana_cost": "{4}", "cmc": 4.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "The One Ring", "abilities": [{"__ast_type__": "Keyword", "name": "indestructible", "args": [], "raw": "indestructible"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if you cast it, you gain protection from everything until your next turn"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when ~ enters, if you cast it, you gain protection from everything until your next turn"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "lose_life_per", "args": [1, "x"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, you lose 1 life for each burden counter on ~"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "burden", "target": {"__ast_type__": "Filter", "base": "thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{t}: put a burden counter on ~, then draw a card for each burden counter on ~"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Claim Jumper", "oracle_text": "Vigilance\nWhen this creature enters, if an opponent controls more lands than you, you may search your library for a Plains card and put it onto the battlefield tapped. Then if an opponent controls more lands than you, repeat this process once. If you search your library this way, shuffle.", "type_line": "Creature — Rabbit Mercenary", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Claim Jumper", "abilities": [{"__ast_type__": "Keyword", "name": "vigilance", "args": [], "raw": "vigilance"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if an opponent controls more lands than you, you may search your library for a plains card and put it onto the battlefield tapped"], "layer": null}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["an opponent controls more lands than you"]}, "body": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["repeat this process once"], "layer": null}, "else_body": null}]}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, if an opponent controls more lands than you, you may search your library for a plains card and put it onto the battlefield tapped. then if an opponent controls more lands than you, repeat this process once"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "shuffle_clause", "args": [], "layer": null}, "raw": "if you search your library this way, shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Wedding Ring", "oracle_text": "When this artifact enters, if it was cast, target opponent creates a token that's a copy of it.\nWhenever an opponent who controls an artifact named Wedding Ring draws a card during their turn, you draw a card.\nWhenever an opponent who controls an artifact named Wedding Ring gains life during their turn, you gain that much life.", "type_line": "Artifact", "mana_cost": "{2}{W}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Wedding Ring", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if it was cast, target opponent creates a token that's a copy of it"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this artifact enters, if it was cast, target opponent creates a token that's a copy of it"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "draw_event", "actor": {"__ast_type__": "Filter", "base": "opponent", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "target_filter": {"__ast_type__": "Filter", "base": "during", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an opponent who controls an artifact named ~ draws a card during their turn, you draw a card"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "filtered_opponent_gains_life", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["during their turn, you gain that much life"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an opponent who controls an artifact named ~ gains life during their turn, you gain that much life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Crackling Spellslinger", "oracle_text": "Flash\nWhen this creature enters, if you cast it, the next instant or sorcery spell you cast this turn has storm. (When you cast that spell, copy it for each spell cast before it this turn. You may choose new targets for the copies.)", "type_line": "Creature — Human Wizard", "mana_cost": "{3}{R}{R}", "cmc": 5.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Crackling Spellslinger", "abilities": [{"__ast_type__": "Keyword", "name": "flash", "args": [], "raw": "flash"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if you cast it, the next instant or sorcery spell you cast this turn has storm"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, if you cast it, the next instant or sorcery spell you cast this turn has storm"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Cyclone Summoner", "oracle_text": "When this creature enters, if you cast it from your hand, return all permanents to their owners' hands except for Giants, Wizards, and lands.", "type_line": "Creature — Giant Wizard", "mana_cost": "{5}{U}{U}", "cmc": 7.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Cyclone Summoner", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if you cast it from your hand, return all permanents to their owners' hands except for giants, wizards, and lands"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, if you cast it from your hand, return all permanents to their owners' hands except for giants, wizards, and lands"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Necromancy", "oracle_text": "You may cast this spell as though it had flash. If you cast it any time a sorcery couldn't have been cast, the controller of the permanent it becomes sacrifices it at the beginning of the next cleanup step.\nWhen this enchantment enters, if it's on the battlefield, it becomes an Aura with \"enchant creature put onto the battlefield with Necromancy.\" Put target creature card from a graveyard onto the battlefield under your control and attach this enchantment to it. When this enchantment leaves the battlefield, that creature's controller sacrifices it.", "type_line": "Enchantment", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Necromancy", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "grant_flash_self", "args": [], "layer": null}, "raw": "you may cast this spell as though it had flash"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "cast_timing_window", "args": ["sorcery_speed"], "layer": null}, "the controller of the permanent it becomes sacrifices it"], "layer": null}, "raw": "if you cast it any time a sorcery couldn't have been cast, the controller of the permanent it becomes sacrifices it"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "next_cleanup", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "trigger_fragment_step", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of the next cleanup step"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if it's on the battlefield, it becomes an aura with \"enchant creature put onto the battlefield with ~.\""], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this enchantment enters, if it's on the battlefield, it becomes an aura with \"enchant creature put onto the battlefield with ~.\""}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "any_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}], "layer": null}, "raw": "put target creature card from a graveyard onto the battlefield under your control and attach this enchantment to it"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "type_leaves_battlefield", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["that creature's controller sacrifices it"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this enchantment leaves the battlefield, that creature's controller sacrifices it"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Acererak the Archlich", "oracle_text": "When Acererak enters, if you haven't completed Tomb of Annihilation, return Acererak to its owner's hand and venture into the dungeon.\nWhenever Acererak attacks, for each opponent, you create a 2/2 black Zombie creature token unless that player sacrifices a creature of their choice.", "type_line": "Legendary Creature — Zombie Wizard", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Acererak the Archlich", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if you haven't completed tomb of annihilation, return acererak to its owner's hand and venture into the dungeon"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when acererak enters, if you haven't completed tomb of annihilation, return acererak to its owner's hand and venture into the dungeon"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "for_each", "args": ["opponent"]}, "body": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["you create a 2/2 black zombie creature token unless that player sacrifices a creature of their choice"], "layer": null}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever acererak attacks, for each opponent, you create a 2/2 black zombie creature token unless that player sacrifices a creature of their choice"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func castRealCard(t *testing.T, gs *gameengine.GameState, corpus *astload.Corpus, name string, types ...string) *gameengine.Permanent {
	t.Helper()
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	card := &gameengine.Card{Name: name, AST: ast, Types: types, Owner: 0, BasePower: 2, BaseToughness: 2}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	gs.Seats[0].ManaPool = 20
	if err := gameengine.CastSpell(gs, 0, card, nil); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	gameengine.DrainStack(gs)
	for _, s := range gs.Seats {
		for _, p := range s.Battlefield {
			if p != nil && p.Card == card {
				return p
			}
		}
	}
	return nil
}

func etbOwnershipCorpus(t *testing.T) *astload.Corpus {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(etbOwnershipRows)))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestETBOwnership_NoFalseParserGap(t *testing.T) {
	corpus := etbOwnershipCorpus(t)
	cases := []struct {
		name  string
		types []string
	}{
		{"The One Ring", []string{"legendary", "artifact"}},
		{"Wedding Ring", []string{"artifact"}},
		{"Crackling Spellslinger", []string{"creature", "human", "wizard"}},
		{"Cyclone Summoner", []string{"creature", "giant", "wizard"}},
		{"Claim Jumper", []string{"creature", "rabbit", "mercenary"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gs := newGame(t, 2)
			p := castRealCard(t, gs, corpus, tc.name, tc.types...)
			if p == nil {
				t.Fatalf("%s not on the battlefield after cast", tc.name)
			}
			if n := p.Flags["parser_gap"]; n != 0 {
				t.Errorf("%s parser_gap flag = %d, want 0 (per_card OnETB owns the ETB trigger)", tc.name, n)
			}
		})
	}
}

func TestETBOwnership_OneRingProtectionStillApplies(t *testing.T) {
	gs := newGame(t, 2)
	castRealCard(t, gs, etbOwnershipCorpus(t), "The One Ring", "legendary", "artifact")
	if gs.Seats[0].Flags["protection_from_everything"] == 0 {
		t.Errorf("casting The One Ring should still grant protection from everything (seat flags: %v)", gs.Seats[0].Flags)
	}
}

func TestETBOwnership_WeddingRingGiftsExactlyOneCopy(t *testing.T) {
	gs := newGame(t, 2)
	castRealCard(t, gs, etbOwnershipCorpus(t), "Wedding Ring", "artifact")
	n := 0
	for _, p := range gs.Seats[1].Battlefield {
		if p != nil && p.Card != nil && p.Card.Name == "Wedding Ring" {
			n++
		}
	}
	if n != 1 {
		t.Errorf("opponent Wedding Ring copies = %d, want exactly 1", n)
	}
}

func TestETBOwnership_ClaimJumperFetchesAtMostTwoPlains(t *testing.T) {
	gs := newGame(t, 2)
	for i := 0; i < 6; i++ {
		addPerm(gs, 1, "Forest", "land", "basic", "forest")
	}
	for i := 0; i < 5; i++ {
		gs.Seats[0].Library = append(gs.Seats[0].Library, &gameengine.Card{
			Name: "Plains", Owner: 0, Types: []string{"land", "basic", "plains"}, TypeLine: "Basic Land — Plains"})
	}
	castRealCard(t, gs, etbOwnershipCorpus(t), "Claim Jumper", "creature", "rabbit", "mercenary")
	n := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p != nil && p.Card != nil && p.Card.Name == "Plains" {
			n++
		}
	}
	if n != 2 {
		t.Errorf("Claim Jumper fetched %d Plains, want 2 (search, then repeat once)", n)
	}
}

func TestETBOwnership_NecromancyReanimatesWithoutGap(t *testing.T) {
	gs := newGame(t, 2)
	gs.Seats[1].Graveyard = append(gs.Seats[1].Graveyard, &gameengine.Card{
		Name: "Griselbrand", Owner: 1, Types: []string{"creature", "demon"}, CMC: 8, BasePower: 7, BaseToughness: 7})
	p := castRealCard(t, gs, etbOwnershipCorpus(t), "Necromancy", "enchantment")
	if p == nil {
		t.Fatal("Necromancy not on the battlefield")
	}
	if n := p.Flags["parser_gap"]; n != 0 {
		t.Errorf("Necromancy parser_gap flag = %d, want 0", n)
	}
	found := false
	for _, bp := range gs.Seats[0].Battlefield {
		if bp != nil && bp.Card != nil && bp.Card.Name == "Griselbrand" {
			found = true
		}
	}
	if !found {
		t.Errorf("Necromancy should put Griselbrand onto the battlefield under its controller")
	}
}
