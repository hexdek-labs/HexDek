package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// "Whenever this creature or another <X> dies / enters" cards that ALSO
// have a per_card handler: with the AST rebound off {etb, attack} (astload
// dual_self_another.go) the handler must still be the only thing that
// fires — once per event, never on the bearer's own entry or attack for a
// dies trigger. Rows are verbatim prod ast_dataset.jsonl entries.
const dualSelfPCRows = `
{"name": "Zulaport Cutthroat", "oracle_text": "Whenever this creature or another creature you control dies, each opponent loses 1 life and you gain 1 life.", "type_line": "Creature — Human Rogue Ally", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Zulaport Cutthroat", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "self_and_another", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "opponent", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature or another creature you control dies, each opponent loses 1 life and you gain 1 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Blood Artist", "oracle_text": "Whenever this creature or another creature dies, target player loses 1 life and you gain 1 life.", "type_line": "Creature — Vampire", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Blood Artist", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "self_and_another", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature or another creature dies, target player loses 1 life and you gain 1 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Sethron, Hurloon General", "oracle_text": "Whenever Sethron or another nontoken Minotaur you control enters, create a 2/3 red Minotaur creature token.\n{2}{B/R}: Minotaurs you control get +1/+0 and gain menace and haste until end of turn. ({B/R} can be paid with either {B} or {R}.)", "type_line": "Legendary Creature — Minotaur Warrior", "mana_cost": "{3}{R}{R}", "cmc": 5.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Sethron, Hurloon General", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "self_and", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["another nontoken minotaur you control enters, create a 2/3 red minotaur creature token"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever ~ or another nontoken minotaur you control enters, create a 2/3 red minotaur creature token"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b/r}", "generic": 0, "color": ["B", "R"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["minotaurs you control get +1/+0 and gain menace and haste until end of turn"], "layer": null}, "timing_restriction": null, "raw": "{2}{b/r}: minotaurs you control get +1/+0 and gain menace and haste until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ayara, First of Locthwain", "oracle_text": "Whenever Ayara or another black creature you control enters, each opponent loses 1 life and you gain 1 life.\n{T}, Sacrifice another black creature: Draw a card.", "type_line": "Legendary Creature — Elf Noble", "mana_cost": "{B}{B}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Ayara, First of Locthwain", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "self_and", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["another black creature you control enters, each opponent loses 1 life and you gain 1 life"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever ~ or another black creature you control enters, each opponent loses 1 life and you gain 1 life"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "another", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{t}, sacrifice another black creature: draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Saradoc, Master of Buckland", "oracle_text": "Whenever Saradoc or another nontoken creature you control with power 2 or less enters, create a 1/1 white Halfling creature token.\nTap two other untapped Halflings you control: Saradoc gets +2/+0 and gains lifelink until end of turn.", "type_line": "Legendary Creature — Halfling Citizen", "mana_cost": "{3}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Saradoc, Master of Buckland", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "self_and", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["another nontoken creature you control with power 2 or less enters, create a 1/1 white halfling creature token"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever ~ or another nontoken creature you control with power 2 or less enters, create a 1/1 white halfling creature token"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["tap two other untapped halflings you control"]}, "effect": {"__ast_type__": "Modification", "kind": "stat_modification", "args": ["~ gets +2/+0 and gains lifelink until end of turn"], "layer": null}, "timing_restriction": null, "raw": "tap two other untapped halflings you control: ~ gets +2/+0 and gains lifelink until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func dualSelfPCPerm(t *testing.T, gs *gameengine.GameState, seat int, name string, p, th int, types ...string) *gameengine.Permanent {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(dualSelfPCRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	perm := addPerm(gs, seat, name, types...)
	perm.Card.AST = ast
	perm.Card.BasePower, perm.Card.BaseToughness = p, th
	return perm
}

func dualSelfPCEnter(gs *gameengine.GameState, p *gameengine.Permanent) {
	gameengine.FirePermanentETBTriggers(gs, p)
	gameengine.DrainStack(gs)
}

func TestDualSelfPC_ZulaportOncePerDeathNotOnEntry(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	zc := dualSelfPCPerm(t, gs, 0, "Zulaport Cutthroat", 1, 1, "creature", "human", "rogue", "ally")
	dualSelfPCEnter(gs, zc)
	if gs.Seats[1].Life != 20 {
		t.Fatalf("Zulaport drained on its own entry (opponent at %d)", gs.Seats[1].Life)
	}
	other := addPerm(gs, 0, "Fodder", "creature")
	other.Card.BasePower, other.Card.BaseToughness = 1, 1
	gameengine.DestroyPermanent(gs, other, nil)
	gameengine.DrainStack(gs)
	if gs.Seats[1].Life != 19 || gs.Seats[0].Life != 21 {
		t.Fatalf("another creature died: opponent %d, you %d; want 19 / 21 (one drain)", gs.Seats[1].Life, gs.Seats[0].Life)
	}
	gameengine.DestroyPermanent(gs, zc, nil)
	gameengine.DrainStack(gs)
	if gs.Seats[1].Life != 18 {
		t.Fatalf("Zulaport died: opponent at %d, want 18", gs.Seats[1].Life)
	}
}

func TestDualSelfPC_BloodArtistOncePerDeath(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	ba := dualSelfPCPerm(t, gs, 0, "Blood Artist", 0, 1, "creature", "vampire")
	dualSelfPCEnter(gs, ba)
	if gs.Seats[1].Life != 20 {
		t.Fatalf("Blood Artist drained on its own entry (opponent at %d)", gs.Seats[1].Life)
	}
	theirs := addPerm(gs, 1, "Their Bear", "creature")
	theirs.Card.BasePower, theirs.Card.BaseToughness = 2, 2
	gameengine.DestroyPermanent(gs, theirs, nil)
	gameengine.DrainStack(gs)
	if gs.Seats[1].Life != 19 || gs.Seats[0].Life != 21 {
		t.Fatalf("a creature died: opponent %d, you %d; want 19 / 21 (one drain)", gs.Seats[1].Life, gs.Seats[0].Life)
	}
}

func TestDualSelfPC_SethronOneTokenPerMinotaur(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	se := dualSelfPCPerm(t, gs, 0, "Sethron, Hurloon General", 3, 3, "creature", "minotaur", "warrior", "legendary")
	minos := func() int {
		n := 0
		for _, p := range gs.Seats[0].Battlefield {
			if p.IsToken() && cardHasType(p.Card, "minotaur") {
				n++
			}
		}
		return n
	}
	dualSelfPCEnter(gs, se)
	if got := minos(); got != 1 {
		t.Fatalf("Sethron entering made %d Minotaur tokens, want 1", got)
	}
	m := addPerm(gs, 0, "Another Minotaur", "creature", "minotaur")
	m.Card.BasePower, m.Card.BaseToughness = 2, 3
	dualSelfPCEnter(gs, m)
	if got := minos(); got != 2 {
		t.Fatalf("another nontoken Minotaur entering: %d Minotaur tokens, want 2", got)
	}
}

func TestDualSelfPC_AyaraOneDrainPerBlackCreature(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	ay := dualSelfPCPerm(t, gs, 0, "Ayara, First of Locthwain", 2, 3, "creature", "elf", "noble", "legendary")
	ay.Card.Colors = []string{"B"}
	dualSelfPCEnter(gs, ay)
	if gs.Seats[1].Life != 19 {
		t.Fatalf("Ayara entering: opponent at %d, want 19", gs.Seats[1].Life)
	}
	b := addPerm(gs, 0, "Black Bear", "creature")
	b.Card.BasePower, b.Card.BaseToughness = 2, 2
	b.Card.Colors = []string{"B"}
	dualSelfPCEnter(gs, b)
	if gs.Seats[1].Life != 18 {
		t.Fatalf("another black creature entering: opponent at %d, want 18", gs.Seats[1].Life)
	}
}

func TestDualSelfPC_SaradocOncePerSmallCreature(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	sa := dualSelfPCPerm(t, gs, 0, "Saradoc, Master of Buckland", 1, 2, "creature", "halfling", "citizen", "legendary")
	halflings := func() int {
		n := 0
		for _, p := range gs.Seats[0].Battlefield {
			if p.IsToken() && cardHasType(p.Card, "halfling") {
				n++
			}
		}
		return n
	}
	dualSelfPCEnter(gs, sa)
	if got := halflings(); got != 1 {
		t.Fatalf("Saradoc entering made %d Halflings, want 1", got)
	}
	s := addPerm(gs, 0, "Small Creature", "creature")
	s.Card.BasePower, s.Card.BaseToughness = 1, 1
	dualSelfPCEnter(gs, s)
	if got := halflings(); got != 2 {
		t.Fatalf("another small nontoken creature entering: %d Halflings, want 2", got)
	}
}
