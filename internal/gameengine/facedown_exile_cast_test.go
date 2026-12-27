package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r23 g2205: S0 cast Arlinn Kord from exile with Rev, Tithe
// Extractor's permission. Rev exiles the card face down; CastFromZone never
// turned it face up (CR 406.3a: a card exiled face down is turned face up
// just before it is cast, unless it is being cast face down). Arlinn
// resolved still face down: a 2/2 creature with no planeswalker type. Its
// loyalty abilities then skipped every loyalty rule (38 activations in
// three turns, some on the opponent's turn, a -6 from 3 loyalty, loyalty
// never changing), it took creature pumps and it attacked. Verbatim prod
// rows, 4 seats.
func TestFaceDownExiledCardIsCastFaceUp(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(faceDownCastRows))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(2205)), nil)
	gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 38, "main", "postcombat_main"
	for i := 0; i < 4; i++ {
		for j := 0; j < 3; j++ {
			gs.Seats[i].Library = append(gs.Seats[i].Library, &Card{Name: "Filler", Owner: i, Types: []string{"land"}})
		}
	}
	ast, ok := corpus.Get("Arlinn Kord // Arlinn, Embraced by the Moon")
	if !ok {
		t.Fatal("no Arlinn row")
	}
	// Owned by seat 1, exiled face down by seat 0's Rev.
	arlinn := &Card{Name: "Arlinn Kord // Arlinn, Embraced by the Moon", AST: ast, Owner: 1,
		Types: []string{"legendary", "planeswalker", "arlinn"}, ManaCostString: "{2}{R}{G}", CMC: 4, FaceDown: true}
	gs.Seats[1].Exile = append(gs.Seats[1].Exile, arlinn)
	perm := &ZoneCastPermission{
		Zone:              "exile",
		Keyword:           "rev_tithe_extractor_impulse",
		ManaCost:          -1,
		RequireController: 0,
		SourceName:        "Rev, Tithe Extractor",
		Duration:          GrantWhileInZone,
	}
	gs.ZoneCastGrants = map[*Card]*ZoneCastPermission{arlinn: perm}
	AddMana(gs, gs.Seats[0], "R", 2, "probe")
	AddMana(gs, gs.Seats[0], "G", 2, "probe")
	if _, err := CastFromZone(gs, 0, arlinn, "exile", perm, nil); err != nil {
		t.Fatalf("cast from exile: %v", err)
	}
	var p *Permanent
	for _, q := range gs.Seats[0].Battlefield {
		if q.Card == arlinn {
			p = q
		}
	}
	if p == nil {
		t.Fatalf("Arlinn did not enter under seat 0")
	}
	if arlinn.FaceDown {
		t.Fatalf("Arlinn resolved face down (a 2/2 creature)")
	}
	if !p.IsPlaneswalker() || p.IsCreature() {
		t.Fatalf("Arlinn: planeswalker %v creature %v, want a planeswalker and not a creature", p.IsPlaneswalker(), p.IsCreature())
	}
	start := p.Counters["loyalty"]
	if err := ActivateAbility(gs, 0, p, 0, nil); err != nil {
		t.Fatalf("Arlinn's +1: %v", err)
	}
	DrainStack(gs)
	if got := p.Counters["loyalty"]; got != start+1 {
		t.Errorf("loyalty %d after +1, want %d", got, start+1)
	}
	if err := ActivateAbility(gs, 0, p, 3, nil); err == nil {
		t.Errorf("a second loyalty ability resolved in the same turn")
	}
}

const faceDownCastRows = `{"name": "Arlinn Kord // Arlinn, Embraced by the Moon", "oracle_text": "+1: Until end of turn, up to one target creature gets +2/+2 and gains vigilance and haste.\n0: Create a 2/2 green Wolf creature token. Transform Arlinn Kord.\n+1: Creatures you control get +1/+1 and gain trample until end of turn.\n−1: Arlinn deals 3 damage to any target. Transform Arlinn.\n−6: You get an emblem with \"Creatures you control have haste and '{T}: This creature deals damage equal to its power to any target.'\"", "type_line": "Legendary Planeswalker — Arlinn // Legendary Planeswalker — Arlinn", "mana_cost": "", "cmc": 4.0, "colors": ["G", "R"], "ast": {"__ast_type__": "CardAST", "name": "Arlinn Kord // Arlinn, Embraced by the Moon", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["+1"]}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["until end of turn, up to one target creature gets +2/+2 and gains vigilance and haste"], "layer": null}, "timing_restriction": null, "raw": "+1: until end of turn, up to one target creature gets +2/+2 and gains vigilance and haste"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["0"]}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [2, 2], "types": ["green", "wolf"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "0: create a 2/2 green wolf creature token"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "transform_self", "args": [], "layer": null}, "raw": "transform ~"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["+1"]}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Buff", "kind": "buff", "power": 1, "toughness": 1, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "permanent"}, {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "trample", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}]}, "timing_restriction": null, "raw": "+1: creatures you control get +1/+1 and gain trample until end of turn"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−1"]}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 3, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "−1: ~ deals 3 damage to any target"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "transform_self", "args": [], "layer": null}, "raw": "transform ~"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−6"]}, "effect": {"__ast_type__": "Modification", "kind": "emblem_typed", "args": ["creatures you control have haste and '{t}: this creature deals damage equal to its power to any target.'"], "layer": null}, "timing_restriction": null, "raw": "−6: you get an emblem with \"creatures you control have haste and '{t}: this creature deals damage equal to its power to any target.'\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Rev, Tithe Extractor", "oracle_text": "Whenever you attack, target creature gains deathtouch until end of turn.\nWhenever one or more creatures you control deal combat damage to a player, create a Treasure token, then look at the top card of that player's library and exile it face down. You may cast that card for as long as it remains exiled. (A Treasure token is an artifact with \"{T}, Sacrifice this token: Add one mana of any color.\")", "type_line": "Legendary Creature — Human Rogue", "mana_cost": "{3}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Rev, Tithe Extractor", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "you_attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "deathtouch", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you attack, target creature gains deathtouch until end of turn"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "group_combat_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["create a treasure token, then look at the top card of that player's library and exile it face down"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever one or more creatures you control deal combat damage to a player, create a treasure token, then look at the top card of that player's library and exile it face down"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "impulse_play", "args": ["you may cast that card for as long as it remains exiled"], "layer": null}], "layer": null}, "raw": "you may cast that card for as long as it remains exiled"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
