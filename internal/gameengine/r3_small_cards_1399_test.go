package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1399 — two round-3 card fixes in the engine package.

// Boromir, Warden of the Tower: "Sacrifice Boromir: Creatures you control
// gain indestructible until end of turn. The Ring tempts you." The export
// splits the last sentence into a bare Keyword, so the Ring never tempted.
// Row is the verbatim prod ast_dataset.jsonl entry.
const boromirRingRow = `
{"name": "Boromir, Warden of the Tower", "oracle_text": "Vigilance\nWhenever an opponent casts a spell, if no mana was spent to cast it, counter that spell.\nSacrifice Boromir: Creatures you control gain indestructible until end of turn. The Ring tempts you.", "type_line": "Legendary Creature — Human Soldier", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Boromir, Warden of the Tower", "abilities": [{"__ast_type__": "Keyword", "name": "vigilance", "args": [], "raw": "vigilance"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "no_mana_spent_to_cast", "args": []}, "body": {"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "spell", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "unless": null}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an opponent casts a spell, if no mana was spent to cast it, counter that spell"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "indestructible", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": null, "raw": "sacrifice ~: creatures you control gain indestructible until end of turn"}, {"__ast_type__": "Keyword", "name": "the ring tempts you", "args": [], "raw": "the ring tempts you"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestRingTemptsRider_BoromirSacrificeTempts(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(boromirRingRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Boromir, Warden of the Tower")
	gs := NewGameState(2, rand.New(rand.NewSource(3)), nil)
	gs.Active, gs.Turn = 0, 3
	gs.Phase, gs.Step = "main", "precombat_main"
	boromir := &Permanent{Card: &Card{Name: "Boromir, Warden of the Tower", AST: ast, Owner: 0,
		Types: []string{"legendary", "creature", "human", "soldier"}, BasePower: 3, BaseToughness: 3},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	bear := &Permanent{Card: &Card{Name: "Grizzly Bears", Owner: 0, Types: []string{"creature", "bear"}, BasePower: 2, BaseToughness: 2},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, boromir, bear)
	if err := ActivateAbility(gs, 0, boromir, 2, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if got := gs.Seats[0].Flags["ring_level"]; got != 1 {
		t.Fatalf("ring level %d after sacrificing Boromir, want 1 (the Ring tempts you)", got)
	}
}

// Mox Opal: "Metalcraft — {T}: Add one mana of any color. Activate only if
// you control three or more artifacts." It tapped as the only artifact.
func TestMoxOpal_MetalcraftRequired(t *testing.T) {
	gs := NewGameState(2, rand.New(rand.NewSource(3)), nil)
	art := func(name string) *Permanent {
		p := &Permanent{Card: &Card{Name: name, Owner: 0, Types: []string{"artifact"}}, Controller: 0, Owner: 0,
			Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, p)
		return p
	}
	mox := art("Mox Opal")
	if pips, ok := ApplyArtifactMana(gs, gs.Seats[0], mox); ok || pips != 0 || mox.Tapped {
		t.Fatalf("Mox Opal as the only artifact: pips=%d ok=%v tapped=%v, want no mana and untapped", pips, ok, mox.Tapped)
	}
	art("Ornithopter")
	art("Sol Ring")
	if pips, ok := ApplyArtifactMana(gs, gs.Seats[0], mox); !ok || pips != 1 {
		t.Fatalf("Mox Opal with three artifacts: pips=%d ok=%v, want 1 mana", pips, ok)
	}
}
