package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "<Players> can't cast <type> spells <duration>" was never enforced:
// Single Combat's second sentence (parsed_tail), Silence (opp_cant_cast)
// and Ranger-Captain of Eos (cant_cast_typed) resolved and nobody was
// stopped from casting anything. Rows are the verbatim prod
// ast_dataset.jsonl entries.
const castBanRows = `
{"name": "Single Combat", "oracle_text": "Each player chooses a creature or planeswalker they control, then sacrifices the rest. Players can't cast creature or planeswalker spells until the end of your next turn.", "type_line": "Sorcery", "mana_cost": "{3}{W}{W}", "cmc": 5.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Single Combat", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["each_player_chooses:1:creature or planeswalker they control, then sacrifices the rest"], "layer": null}], "layer": null}, "raw": "each player chooses a creature or planeswalker they control, then sacrifices the rest"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["players can't cast creature or planeswalker spells until the end of your next turn"], "layer": null}, "raw": "players can't cast creature or planeswalker spells until the end of your next turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Silence", "oracle_text": "Your opponents can't cast spells this turn.", "type_line": "Instant", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Silence", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "opp_cant_cast", "args": ["spells this turn"], "layer": null}, "raw": "your opponents can't cast spells this turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ranger-Captain of Eos", "oracle_text": "When this creature enters, you may search your library for a creature card with mana value 1 or less, reveal it, put it into your hand, then shuffle.\nSacrifice this creature: Your opponents can't cast noncreature spells this turn.", "type_line": "Creature — Human Soldier Ranger", "mana_cost": "{1}{W}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Ranger-Captain of Eos", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "card", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["a creature card with mana value 1 or less, reveal it"]}, "destination": "hand", "count": 1, "optional": false, "shuffle_after": true, "reveal": false, "rest": null}}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, you may search your library for a creature card with mana value 1 or less, reveal it, put it into your hand, then shuffle"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "cant_cast_typed", "args": ["opponents", "this_turn"], "layer": null}, "timing_restriction": null, "raw": "sacrifice this creature: your opponents can't cast noncreature spells this turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func castBanCard(t *testing.T, name string, types ...string) *Card {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(castBanRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	return &Card{Name: name, Owner: 0, AST: ast, Types: types}
}

var (
	banBear  = &Card{Name: "Bear", Types: []string{"creature"}}
	banJace  = &Card{Name: "Jace", Types: []string{"planeswalker"}}
	banBolt  = &Card{Name: "Bolt", Types: []string{"instant"}}
	banStone = &Card{Name: "Stone", Types: []string{"artifact"}}
)

func blocked(gs *GameState, seat int, c *Card) bool {
	b, _ := SpellCapBlocksCast(gs, seat, c)
	return b
}

func castBanGame(t *testing.T) *GameState {
	gs := newTestGame(t, 3)
	gs.Turn, gs.Active = 4, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	return gs
}

func endTurnAndPass(gs *GameState, next int) {
	ScanExpiredDurations(gs, "ending", "cleanup")
	gs.Turn++
	gs.Active = next
	ScanExpiredDurations(gs, "beginning", "untap")
}

func TestCastBan_SingleCombatStopsCreatureAndPlaneswalkerSpellsUntilTheEndOfYourNextTurn(t *testing.T) {
	gs := castBanGame(t)
	sc := castBanCard(t, "Single Combat", "sorcery")
	sc.CMC, sc.Colors, sc.ManaCostString = 5, []string{"W"}, "{3}{W}{W}"
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, sc)
	AddMana(gs, gs.Seats[0], "W", 5, "probe")
	if err := CastSpell(gs, 0, sc, nil); err != nil {
		t.Fatalf("cast: %v", err)
	}
	DrainStack(gs)
	for _, seat := range []int{0, 1, 2} {
		if !blocked(gs, seat, banBear) || !blocked(gs, seat, banJace) {
			t.Fatalf("seat %d may still cast creature/planeswalker spells", seat)
		}
		if blocked(gs, seat, banBolt) || blocked(gs, seat, banStone) {
			t.Fatalf("seat %d was stopped from casting a noncreature, nonplaneswalker spell", seat)
		}
	}
	endTurnAndPass(gs, 1)
	endTurnAndPass(gs, 2)
	if !blocked(gs, 2, banBear) {
		t.Fatal("the ban ended before the caster's next turn")
	}
	endTurnAndPass(gs, 0)
	if !blocked(gs, 0, banBear) {
		t.Fatal("the ban ended at the start of the caster's next turn, not its end")
	}
	endTurnAndPass(gs, 1)
	if blocked(gs, 1, banBear) {
		t.Fatal("the ban outlived the end of the caster's next turn")
	}
}

func TestCastBan_SilenceStopsOpponentsThisTurnOnly(t *testing.T) {
	gs := castBanGame(t)
	si := castBanCard(t, "Silence", "instant")
	si.CMC, si.Colors, si.ManaCostString = 1, []string{"W"}, "{W}"
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, si)
	AddMana(gs, gs.Seats[0], "W", 1, "probe")
	if err := CastSpell(gs, 0, si, nil); err != nil {
		t.Fatalf("cast: %v", err)
	}
	DrainStack(gs)
	if !blocked(gs, 1, banBolt) || !blocked(gs, 2, banBear) {
		t.Fatal("an opponent may still cast spells this turn")
	}
	if blocked(gs, 0, banBolt) {
		t.Fatal("Silence stopped its own caster")
	}
	endTurnAndPass(gs, 1)
	if blocked(gs, 1, banBolt) {
		t.Fatal("Silence lasted past its turn")
	}
}

func TestCastBan_RangerCaptainStopsOpponentsNoncreatureSpells(t *testing.T) {
	gs := castBanGame(t)
	rc := castBanCard(t, "Ranger-Captain of Eos", "creature")
	src := addBattlefield(gs, 0, "Ranger-Captain of Eos", 3, 3, "creature")
	src.Card.AST = rc.AST
	var eff gameast.Effect
	for _, ab := range rc.AST.Abilities {
		if a, ok := ab.(*gameast.Activated); ok {
			eff = a.Effect
		}
	}
	ResolveEffect(gs, src, eff)
	if !blocked(gs, 1, banBolt) {
		t.Fatal("an opponent may still cast a noncreature spell")
	}
	if blocked(gs, 1, banBear) {
		t.Fatal("an opponent was stopped from casting a creature spell")
	}
	if blocked(gs, 0, banBolt) {
		t.Fatal("Ranger-Captain stopped its own controller")
	}
}
