package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Cast triggers whose wording the raw matcher did not know never fired
// (observer_raw_dispatch.go castSpecFromRaw fails closed): a creature
// type in the spell phrase (Relic Amulet's "instant, sorcery, or Wizard
// spell", the 49 "Spirit or Arcane spell" cards) and a turn or cast-zone
// qualifier after it ("a spell from your graveyard", Thalia's
// Geistcaller; "a spell during an opponent's turn", Dream Spoilers).
// Verbatim live 2026-12-29 rows, 4 seats, the observer on seat 1.
func castSubjectSetup(t *testing.T, name string, types ...string) (*GameState, *Permanent) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(castSubjectRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(29)), nil)
	gs.Active, gs.Phase, gs.Step = 1, "main", "precombat_main"
	p := &Permanent{Card: &Card{Name: name, AST: ast, Owner: 1, Types: types, BasePower: 1, BaseToughness: 1},
		Controller: 1, Owner: 1, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, p)
	return gs, p
}

// castSubjectCast puts a spell cast from zone on the stack and fires the
// observer cast triggers, then resolves everything.
func castSubjectCast(gs *GameState, seat int, zone string, types ...string) {
	spell := &Card{Name: "Test Spell", Owner: seat, Types: types}
	gs.Stack = append(gs.Stack, &StackItem{ID: len(gs.Stack) + 100, Controller: seat, Card: spell, CastZone: zone})
	fireObserverCastTriggers(gs, seat, spell)
	DrainStack(gs)
}

func TestCastSubject_RelicAmuletCountsWizards(t *testing.T) {
	gs, amulet := castSubjectSetup(t, "Relic Amulet", "artifact")
	castSubjectCast(gs, 1, "", "instant")
	castSubjectCast(gs, 1, "", "creature", "wizard")
	castSubjectCast(gs, 1, "", "creature", "bear")
	if got := amulet.Counters["charge"]; got != 2 {
		t.Errorf("Relic Amulet has %d charge counters after an instant, a Wizard and a Bear, want 2", got)
	}
}

func TestCastSubject_GeistcallerFromGraveyardOnly(t *testing.T) {
	gs, _ := castSubjectSetup(t, "Thalia's Geistcaller", "creature", "human")
	before := len(gs.Seats[1].Battlefield)
	castSubjectCast(gs, 1, "", "sorcery")
	if len(gs.Seats[1].Battlefield) != before {
		t.Fatalf("a spell cast from the hand made a Spirit")
	}
	castSubjectCast(gs, 1, "graveyard", "sorcery")
	if len(gs.Seats[1].Battlefield) != before+1 {
		t.Errorf("a spell cast from the graveyard made %d tokens, want a Spirit", len(gs.Seats[1].Battlefield)-before)
	}
}

func TestCastSubject_DreamSpoilersOpponentsTurnOnly(t *testing.T) {
	gs, _ := castSubjectSetup(t, "Dream Spoilers", "creature", "faerie")
	victim := &Permanent{Card: &Card{Name: "Victim", Owner: 2, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2},
		Controller: 2, Owner: 2, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[2].Battlefield = append(gs.Seats[2].Battlefield, victim)
	castSubjectCast(gs, 1, "", "instant") // seat 1's own turn
	if victim.Power() != 2 {
		t.Fatalf("Dream Spoilers triggered on its controller's own turn")
	}
	gs.Active = 2
	castSubjectCast(gs, 1, "", "instant")
	if victim.Power() != 1 {
		t.Errorf("victim is %d/%d after a spell on an opponent's turn, want 1/1", victim.Power(), victim.Toughness())
	}
}

const castSubjectRows = `{"name": "Dream Spoilers", "oracle_text": "Flying\nWhenever you cast a spell during an opponent's turn, up to one target creature an opponent controls gets -1/-1 until end of turn.", "type_line": "Creature — Faerie Warlock", "mana_cost": "{3}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Dream Spoilers", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_any", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "cast_trigger_tail", "args": ["a spell during an opponent's turn, up to one target creature an opponent controls gets -1/-1 until end of turn"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast a spell during an opponent's turn, up to one target creature an opponent controls gets -1/-1 until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Relic Amulet", "oracle_text": "Whenever you cast an instant, sorcery, or Wizard spell, put a charge counter on this artifact.\n{2}, {T}, Remove all charge counters from this artifact: It deals that much damage to target creature.", "type_line": "Artifact", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Relic Amulet", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_any", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "cast_trigger_tail", "args": ["an instant, sorcery, or wizard spell, put a charge counter on this artifact"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast an instant, sorcery, or wizard spell, put a charge counter on this artifact"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["remove all charge counters from this artifact"]}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": "var", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "{2}, {t}, remove all charge counters from this artifact: it deals that much damage to target creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Thalia's Geistcaller", "oracle_text": "Lifelink\nWhenever you cast a spell from your graveyard, create a 1/1 white Spirit creature token with flying.\nSacrifice a Spirit: This creature gains indestructible until end of turn.", "type_line": "Creature — Human Cleric", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Thalia's Geistcaller", "abilities": [{"__ast_type__": "Keyword", "name": "lifelink", "args": [], "raw": "lifelink"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_any", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "cast_trigger_tail", "args": ["a spell from your graveyard, create a 1/1 white spirit creature token with flying"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast a spell from your graveyard, create a 1/1 white spirit creature token with flying"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "spirit", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "indestructible", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": null, "raw": "sacrifice a spirit: this creature gains indestructible until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
