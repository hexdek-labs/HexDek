package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1290 (remainder) — "is dealt damage" triggers never fired at all, and
// "deals damage" triggers never fired for non-combat damage or from an
// Aura ("enchanted creature deals damage"). Rows are verbatim prod
// ast_dataset.jsonl entries (2026-12-23 export).
const dealtDamageRows = `
{"name": "Hornet Nest", "oracle_text": "Defender (This creature can't attack.)\nWhenever this creature is dealt damage, create that many 1/1 green Insect creature tokens with flying and deathtouch. (Any amount of damage a creature with deathtouch deals to a creature is enough to destroy it.)", "type_line": "Creature — Insect", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Hornet Nest", "abilities": [{"__ast_type__": "Keyword", "name": "defender", "args": [], "raw": "defender"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "dealt_damage", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["create that many 1/1 green insect creature tokens with flying and deathtouch"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature is dealt damage, create that many 1/1 green insect creature tokens with flying and deathtouch"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Wrathful Red Dragon", "oracle_text": "Flying\nWhenever a Dragon you control is dealt damage, it deals that much damage to any target that isn't a Dragon.", "type_line": "Creature — Dragon", "mana_cost": "{3}{R}{R}", "cmc": 5.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Wrathful Red Dragon", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "dealt_damage", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": "var", "target": {"__ast_type__": "Filter", "base": "that", "quantifier": "any", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a dragon you control is dealt damage, it deals that much damage to any target that isn't a dragon"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Sun Droplet", "oracle_text": "Whenever you're dealt damage, put that many charge counters on this artifact.\nAt the beginning of each upkeep, you may remove a charge counter from this artifact. If you do, you gain 1 life.", "type_line": "Artifact", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Sun Droplet", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "you_dealt_damage", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["put that many charge counters on this artifact"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you're dealt damage, put that many charge counters on this artifact"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "paid_optional_cost", "args": ["remove a charge counter from this artifact"]}, "body": {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of each upkeep, you may remove a charge counter from this artifact. if you do, you gain 1 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Boros Reckoner", "oracle_text": "Whenever this creature is dealt damage, it deals that much damage to any target.\n{R/W}: This creature gains first strike until end of turn.", "type_line": "Creature — Minotaur Wizard", "mana_cost": "{R/W}{R/W}{R/W}", "cmc": 3.0, "colors": ["R", "W"], "ast": {"__ast_type__": "CardAST", "name": "Boros Reckoner", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "dealt_damage", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": "var", "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature is dealt damage, it deals that much damage to any target"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{r/w}", "generic": 0, "color": ["R", "W"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "first strike", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": null, "raw": "{r/w}: this creature gains first strike until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Coalhauler Swine", "oracle_text": "Whenever this creature is dealt damage, it deals that much damage to each player.", "type_line": "Creature — Boar Beast", "mana_cost": "{4}{R}{R}", "cmc": 6.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Coalhauler Swine", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "dealt_damage", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": "var", "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature is dealt damage, it deals that much damage to each player"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Spirit Link", "oracle_text": "Enchant creature (Target a creature as you cast this. This card enters attached to that creature.)\nWhenever enchanted creature deals damage, you gain that much life.", "type_line": "Enchantment — Aura", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Spirit Link", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "deals_damage", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "GainLife", "kind": "gain_life", "amount": "var", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever enchanted creature deals damage, you gain that much life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Darien, King of Kjeldor", "oracle_text": "Whenever you're dealt damage, you may create that many 1/1 white Soldier creature tokens.", "type_line": "Legendary Creature — Human Soldier", "mana_cost": "{4}{W}{W}", "cmc": 6.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Darien, King of Kjeldor", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "you_dealt_damage", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "CreateToken", "kind": "create_token", "count": "that_many", "pt": [1, 1], "types": ["white", "soldier"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you're dealt damage, you may create that many 1/1 white soldier creature tokens"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func dealtAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(dealtDamageRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return ast
}

func dealtSource(gs *GameState, seat int) *Permanent {
	return addBattlefield(gs, seat, "Prodigal Pyromancer", 1, 1, "creature")
}

// Coalhauler Swine dealt 2 by a non-combat source: it deals 2 to each player.
func TestDealtDamage_CoalhaulerSwineNoncombat(t *testing.T) {
	gs := sbGame(t)
	swine := addBattlefieldWithAST(gs, 0, "Coalhauler Swine", 4, 4, dealtAST(t, "Coalhauler Swine"), "creature")
	applyDamage(gs, dealtSource(gs, 1), Target{Kind: TargetKindPermanent, Permanent: swine}, 2)
	DrainStack(gs)
	if gs.Seats[0].Life != 18 || gs.Seats[1].Life != 18 {
		t.Errorf("life %d/%d, want 18/18 (swine deals that much to each player)", gs.Seats[0].Life, gs.Seats[1].Life)
	}
}

// Hornet Nest dealt 3 combat damage: three Insect tokens.
func TestDealtDamage_HornetNestCombat(t *testing.T) {
	gs := sbGame(t)
	nest := addBattlefieldWithAST(gs, 0, "Hornet Nest", 0, 2, dealtAST(t, "Hornet Nest"), "creature")
	attacker := addBattlefield(gs, 1, "Hill Giant", 3, 3, "creature")
	applyCombatDamageToCreature(gs, attacker, 3, nest)
	DrainStack(gs)
	n := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card != nil && strings.Contains(strings.ToLower(p.Card.Name), "insect") {
			n++
		}
	}
	if n != 3 {
		t.Errorf("%d insect tokens, want 3", n)
	}
}

// Sun Droplet: its controller is dealt 3 -> three charge counters.
func TestDealtDamage_SunDropletPlayerDamage(t *testing.T) {
	gs := sbGame(t)
	drop := addBattlefieldWithAST(gs, 0, "Sun Droplet", 0, 0, dealtAST(t, "Sun Droplet"), "artifact")
	applyDamage(gs, dealtSource(gs, 1), Target{Kind: TargetKindSeat, Seat: 0}, 3)
	DrainStack(gs)
	if got := drop.Counters["charge"]; got != 3 {
		t.Errorf("charge counters %d, want 3", got)
	}
}

// Spirit Link: the enchanted creature's combat and non-combat damage both
// gain its controller that much life.
func TestDealtDamage_SpiritLinkEnchantedDeals(t *testing.T) {
	gs := sbGame(t)
	bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
	link := addBattlefieldWithAST(gs, 0, "Spirit Link", 0, 0, dealtAST(t, "Spirit Link"), "enchantment", "aura")
	link.AttachedTo = bear
	applyCombatDamageToPlayer(gs, bear, 2, 1)
	DrainStack(gs)
	if got := gs.Seats[0].Life; got != 22 {
		t.Errorf("life after combat %d, want 22", got)
	}
	victim := addBattlefield(gs, 1, "Hill Giant", 3, 3, "creature")
	applyDamage(gs, bear, Target{Kind: TargetKindPermanent, Permanent: victim}, 2)
	DrainStack(gs)
	if got := gs.Seats[0].Life; got != 24 {
		t.Errorf("life after non-combat %d, want 24", got)
	}
}

// Boros Reckoner dealt 3 deals 3 to a target.
func TestDealtDamage_BorosReckonerRedirects(t *testing.T) {
	gs := sbGame(t)
	reck := addBattlefieldWithAST(gs, 0, "Boros Reckoner", 3, 3, dealtAST(t, "Boros Reckoner"), "creature")
	start := len(gs.EventLog)
	applyDamage(gs, dealtSource(gs, 1), Target{Kind: TargetKindPermanent, Permanent: reck}, 3)
	DrainStack(gs)
	found := false
	for _, e := range gs.EventLog[start:] {
		if e.Kind == "damage" && e.Source == "Boros Reckoner" && e.Amount == 3 {
			found = true
		}
	}
	if !found {
		t.Errorf("Boros Reckoner dealt no 3-damage after being dealt 3")
	}
}

// Darien, King of Kjeldor: dealt 3, create three Soldiers ("that_many").
func TestDealtDamage_DarienCreatesThatMany(t *testing.T) {
	gs := sbGame(t)
	addBattlefieldWithAST(gs, 0, "Darien, King of Kjeldor", 3, 3, dealtAST(t, "Darien, King of Kjeldor"), "creature", "human", "soldier")
	before := len(gs.Seats[0].Battlefield)
	applyDamage(gs, dealtSource(gs, 1), Target{Kind: TargetKindSeat, Seat: 0}, 3)
	DrainStack(gs)
	if got := len(gs.Seats[0].Battlefield) - before; got != 3 {
		t.Errorf("%d tokens, want 3", got)
	}
}

// Wrathful Red Dragon's recipient ("any target that isn't a Dragon") has no
// exported filter; the trigger must not fall back to hitting the damaged
// Dragon itself, which looped until the drain cap.
func TestDealtDamage_WrathfulRedDragonDoesNotLoop(t *testing.T) {
	gs := sbGame(t)
	dragon := addBattlefieldWithAST(gs, 0, "Wrathful Red Dragon", 5, 5, dealtAST(t, "Wrathful Red Dragon"), "creature", "dragon")
	start := len(gs.EventLog)
	applyDamage(gs, dealtSource(gs, 1), Target{Kind: TargetKindPermanent, Permanent: dragon}, 2)
	DrainStack(gs)
	for _, e := range gs.EventLog[start:] {
		if e.Kind == "loop_guard_fired" || (e.Kind == "damage" && e.Source == "Wrathful Red Dragon") {
			t.Fatalf("unexpected %s from %s", e.Kind, e.Source)
		}
	}
	if dragon.MarkedDamage != 2 {
		t.Errorf("dragon marked damage %d, want 2", dragon.MarkedDamage)
	}
}
