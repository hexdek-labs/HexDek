package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Planeswalker emblems (CR 114): emblem_typed had no resolve case, so no
// ultimate ever produced its emblem. Rows are verbatim prod
// ast_dataset.jsonl entries (export 2026-10-16); the emblem ability's own
// AST effect is resolved from a planeswalker on the battlefield.
const emblemRows = `
{"name": "Elspeth, Sun's Champion", "oracle_text": "+1: Create three 1/1 white Soldier creature tokens.\n−3: Destroy all creatures with power 4 or greater.\n−7: You get an emblem with \"Creatures you control get +2/+2 and have flying.\"", "type_line": "Legendary Planeswalker — Elspeth", "mana_cost": "{4}{W}{W}", "cmc": 6.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Elspeth, Sun's Champion", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["+1"]}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 3, "pt": [1, 1], "types": ["white", "soldier"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "+1: create three 1/1 white soldier creature tokens"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−3"]}, "effect": {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "−3: destroy all creatures with power 4 or greater"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−7"]}, "effect": {"__ast_type__": "Modification", "kind": "emblem_typed", "args": ["creatures you control get +2/+2 and have flying."], "layer": null}, "timing_restriction": null, "raw": "−7: you get an emblem with \"creatures you control get +2/+2 and have flying.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Professor Dellian Fel", "oracle_text": "+2: You gain 3 life.\n0: You draw a card and lose 1 life.\n−3: Destroy target creature.\n−6: You get an emblem with \"Whenever you gain life, target opponent loses that much life.\"", "type_line": "Legendary Planeswalker — Dellian", "mana_cost": "{2}{B}{G}", "cmc": 4.0, "colors": ["B", "G"], "ast": {"__ast_type__": "CardAST", "name": "Professor Dellian Fel", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["+2"]}, "effect": {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 3, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "+2: you gain 3 life"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["0"]}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "timing_restriction": null, "raw": "0: you draw a card and lose 1 life"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−3"]}, "effect": {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "−3: destroy target creature"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−6"]}, "effect": {"__ast_type__": "Modification", "kind": "emblem_typed", "args": ["whenever you gain life, target opponent loses that much life."], "layer": null}, "timing_restriction": null, "raw": "−6: you get an emblem with \"whenever you gain life, target opponent loses that much life.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Chandra, Torch of Defiance", "oracle_text": "+1: Exile the top card of your library. You may cast that card. If you don't, Chandra deals 2 damage to each opponent.\n+1: Add {R}{R}.\n−3: Chandra deals 4 damage to target creature.\n−7: You get an emblem with \"Whenever you cast a spell, this emblem deals 5 damage to any target.\"", "type_line": "Legendary Planeswalker — Chandra", "mana_cost": "{2}{R}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Chandra, Torch of Defiance", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["+1"]}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "library_top", "quantifier": "one", "count": 1, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, "timing_restriction": null, "raw": "+1: exile the top card of your library"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "paid_optional_cost", "args": ["cast that card"]}, "body": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["cast that card"], "layer": null}, "else_body": {"__ast_type__": "Damage", "kind": "damage", "amount": 2, "target": {"__ast_type__": "Filter", "base": "opponent", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}}], "layer": null}, "raw": "you may cast that card. if you don't, ~ deals 2 damage to each opponent"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["+1"]}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "+1: add {r}{r}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−3"]}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 4, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "−3: ~ deals 4 damage to target creature"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−7"]}, "effect": {"__ast_type__": "Modification", "kind": "emblem_typed", "args": ["whenever you cast a spell, this emblem deals 5 damage to any target."], "layer": null}, "timing_restriction": null, "raw": "−7: you get an emblem with \"whenever you cast a spell, this emblem deals 5 damage to any target.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Tezzeret, Cruel Captain", "oracle_text": "Whenever an artifact you control enters, put a loyalty counter on Tezzeret.\n0: Untap target artifact or creature. If it's an artifact creature, put a +1/+1 counter on it.\n−3: Search your library for an artifact card with mana value 1 or less, reveal it, put it into your hand, then shuffle.\n−7: You get an emblem with \"At the beginning of combat on your turn, put three +1/+1 counters on target artifact you control. If it's not a creature, it becomes a 0/0 Robot artifact creature.\"", "type_line": "Legendary Planeswalker — Tezzeret", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Tezzeret, Cruel Captain", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "artifact_you_control_enters", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "loyalty", "target": {"__ast_type__": "Filter", "base": "thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an artifact you control enters, put a loyalty counter on ~"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["0"]}, "effect": {"__ast_type__": "UntapEffect", "kind": "untap", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "0: untap target artifact or creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "card_type_check", "args": ["type:artifact_creature"], "layer": null}, "put a +1/+1 counter on it"], "layer": null}, "raw": "if it's an artifact creature, put a +1/+1 counter on it"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−3"]}, "effect": {"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "card", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["an artifact card with mana value 1 or less, reveal it"]}, "destination": "hand", "count": 1, "optional": false, "shuffle_after": true, "reveal": false, "rest": null}, "timing_restriction": null, "raw": "−3: search your library for an artifact card with mana value 1 or less, reveal it, put it into your hand, then shuffle"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−7"]}, "effect": {"__ast_type__": "Modification", "kind": "emblem_typed", "args": ["at the beginning of combat on your turn, put three +1/+1 counters on target artifact you control. if it's not a creature, it becomes a 0/0 robot artifact creature."], "layer": null}, "timing_restriction": null, "raw": "−7: you get an emblem with \"at the beginning of combat on your turn, put three +1/+1 counters on target artifact you control. if it's not a creature, it becomes a 0/0 robot artifact creature.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Kaito, Bane of Nightmares", "oracle_text": "Ninjutsu {1}{U}{B} ({1}{U}{B}, Return an unblocked attacker you control to hand: Put this card onto the battlefield from your hand tapped and attacking.)\nDuring your turn, as long as Kaito has one or more loyalty counters on him, he's a 3/4 Ninja creature and has hexproof.\n+1: You get an emblem with \"Ninjas you control get +1/+1.\"\n0: Surveil 2. Then draw a card for each opponent who lost life this turn.\n−2: Tap target creature. Put two stun counters on it.", "type_line": "Legendary Planeswalker — Kaito", "mana_cost": "{2}{U}{B}", "cmc": 4.0, "colors": ["B", "U"], "ast": {"__ast_type__": "CardAST", "name": "Kaito, Bane of Nightmares", "abilities": [{"__ast_type__": "Keyword", "name": "ninjutsu", "args": ["{1}{u}{b}"], "raw": "ninjutsu {1}{u}{b}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "phase_scoped_static", "args": ["during your turn, as long as ~ has one or more loyalty counters on him, he's a 3/4 ninja creature and has hexproof"], "layer": null}, "raw": "during your turn, as long as ~ has one or more loyalty counters on him, he's a 3/4 ninja creature and has hexproof"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["+1"]}, "effect": {"__ast_type__": "Modification", "kind": "emblem_typed", "args": ["ninjas you control get +1/+1."], "layer": null}, "timing_restriction": null, "raw": "+1: you get an emblem with \"ninjas you control get +1/+1.\""}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["0"]}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Surveil", "kind": "surveil", "count": 2}, {"__ast_type__": "Modification", "kind": "draw_per", "args": ["opponent who lost life this turn"], "layer": null}]}, "timing_restriction": null, "raw": "0: surveil 2. then draw a card for each opponent who lost life this turn"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−2"]}, "effect": {"__ast_type__": "TapEffect", "kind": "tap", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "−2: tap target creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 2, "counter_kind": "stun", "target": {"__ast_type__": "Filter", "base": "it", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "put two stun counters on it"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func resolveEmblemAbility(t *testing.T, gs *GameState, name string) *Permanent {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(emblemRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	pw := addBattlefieldWithAST(gs, 0, name, 0, 0, ast, "legendary", "planeswalker")
	for _, ab := range ast.Abilities {
		if a, ok := ab.(*gameast.Activated); ok {
			if me, ok := a.Effect.(*gameast.ModificationEffect); ok && me.ModKind == "emblem_typed" {
				ResolveEffect(gs, pw, a.Effect)
				return pw
			}
		}
	}
	t.Fatalf("%s has no emblem ability", name)
	return nil
}

func TestEmblem_ElspethAnthemAndFlyingForever(t *testing.T) {
	gs := newFixtureGame(t)
	pw := resolveEmblemAbility(t, gs, "Elspeth, Sun's Champion")
	bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
	opp := addBattlefield(gs, 1, "Opp Bears", 2, 2, "creature")
	if p := gs.PowerOf(bear); p != 4 || !gs.HasKeywordOf(bear, "flying") {
		t.Errorf("with Elspeth's emblem your creature should be 4/4 flying, got power %d flying=%v", p, gs.HasKeywordOf(bear, "flying"))
	}
	if gs.PowerOf(opp) != 2 {
		t.Errorf("the emblem must not pump the opponent's creatures")
	}
	if n := pw.Flags["parser_gap"]; n != 0 {
		t.Errorf("parser_gap flag = %d, want 0", n)
	}
	// The emblem outlives the planeswalker.
	gs.UnregisterContinuousEffectsForPermanent(pw)
	gs.InvalidateCharacteristicsCache()
	if gs.PowerOf(bear) != 4 {
		t.Errorf("the emblem's anthem must survive its planeswalker leaving")
	}
}

func TestEmblem_KaitoNinjaLord(t *testing.T) {
	gs := newFixtureGame(t)
	resolveEmblemAbility(t, gs, "Kaito, Bane of Nightmares")
	ninja := addBattlefield(gs, 0, "Ninja", 2, 2, "creature", "ninja")
	ninja.Card.TypeLine = "Creature — Human Ninja"
	bear := addBattlefield(gs, 0, "Bear", 2, 2, "creature", "bear")
	bear.Card.TypeLine = "Creature — Bear"
	if gs.PowerOf(ninja) != 3 || gs.PowerOf(bear) != 2 {
		t.Errorf("Kaito's emblem pumps ninjas only: ninja %d, bear %d", gs.PowerOf(ninja), gs.PowerOf(bear))
	}
}

func TestEmblem_DellianFelDrainsOnLifeGain(t *testing.T) {
	gs := newFixtureGame(t)
	resolveEmblemAbility(t, gs, "Professor Dellian Fel")
	opp := gs.Seats[1].Life
	GainLife(gs, 0, 3, "test")
	if got := opp - gs.Seats[1].Life; got != 3 {
		t.Errorf("gaining 3 life with Dellian Fel's emblem should drain 3, drained %d", got)
	}
}

func TestEmblem_ChandraDealsFiveOnCast(t *testing.T) {
	gs := newFixtureGame(t)
	resolveEmblemAbility(t, gs, "Chandra, Torch of Defiance")
	opp := gs.Seats[1].Life
	spell := &Card{Name: "Opt", Owner: 0, Types: []string{"instant"}, CMC: 1}
	gs.Seats[0].Hand = []*Card{spell}
	gs.Seats[0].ManaPool = 1
	if err := CastSpell(gs, 0, spell, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if got := opp - gs.Seats[1].Life; got != 5 {
		t.Errorf("casting a spell with Chandra's emblem should deal 5, dealt %d", got)
	}
}

func TestEmblem_TezzeretAnimatesArtifactAtCombat(t *testing.T) {
	gs := newFixtureGame(t)
	resolveEmblemAbility(t, gs, "Tezzeret, Cruel Captain")
	rock := addBattlefield(gs, 0, "Mind Stone", 0, 0, "artifact")
	FireCardTrigger(gs, "combat_begin", map[string]interface{}{"active_seat": 0})
	if !gs.IsCreatureOf(rock) || gs.PowerOf(rock) != 3 {
		t.Errorf("Tezzeret's emblem should make the artifact a 3/3 Robot (creature=%v power=%d)", gs.IsCreatureOf(rock), gs.PowerOf(rock))
	}
}
