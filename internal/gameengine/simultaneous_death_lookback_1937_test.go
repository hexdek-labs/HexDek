package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1937 — creatures that leave the battlefield in one event all see each
// other leave (CR 603.10a: leaves-the-battlefield abilities look back in
// time; its example has an artifact with "Whenever a creature dies, you
// gain 1 life" triggering twice when it and two creatures are destroyed by
// one spell). Before the fix a watcher destroyed first in the group was
// already off the battlefield when the later deaths were announced, so how
// often it triggered depended on battlefield order.
//
// Falkenrath Noble ("Whenever Falkenrath Noble or another creature dies,
// target player loses 1 life and you gain 1 life") is a watcher driven
// purely by its AST row (no per-card handler); real rows, four seats.

func simulDeathGame(t *testing.T, noblePos int) (*GameState, *Permanent, []*Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(simulDeathRows))
	if err != nil {
		t.Fatal(err)
	}
	get := func(name string, owner int, types ...string) *Card {
		ast, ok := corpus.Get(name)
		if !ok {
			t.Fatalf("no row for %s", name)
		}
		return &Card{Name: name, AST: ast, Owner: owner, Types: types}
	}
	gs := NewGameState(4, rand.New(rand.NewSource(7)), nil)
	gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 9, "main", "precombat_main"
	for i := 0; i < 4; i++ {
		gs.Seats[i].Life = 40
		for j := 0; j < 3; j++ {
			gs.Seats[i].Library = append(gs.Seats[i].Library, &Card{Name: "Filler", Owner: i, Types: []string{"land"}})
		}
	}
	add := func(seat int, c *Card) *Permanent {
		p := &Permanent{Card: c, Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(),
			Counters: map[string]int{}, Flags: map[string]int{}}
		gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
		return p
	}
	var noble *Permanent
	var others []*Permanent
	for i := 0; i < 3; i++ {
		if i == noblePos {
			c := get("Falkenrath Noble", 0, "creature", "vampire")
			c.BasePower, c.BaseToughness = 2, 2
			noble = add(0, c)
			continue
		}
		c := get("Grizzly Bears", 0, "creature", "bear")
		c.BasePower, c.BaseToughness = 2, 2
		others = append(others, add(0, c))
	}
	c := get("Grizzly Bears", 2, "creature", "bear")
	c.BasePower, c.BaseToughness = 2, 2
	others = append(others, add(2, c))
	return gs, noble, others
}

// Every creature died, and the Noble's controller gained 1 life per death.
func checkSimulDeaths(t *testing.T, gs *GameState, noble *Permanent, others []*Permanent, deaths int) {
	t.Helper()
	for _, p := range append([]*Permanent{noble}, others...) {
		for _, s := range gs.Seats {
			for _, q := range s.Battlefield {
				if q == p {
					t.Fatalf("%s is still on the battlefield", p.Card.DisplayName())
				}
			}
		}
	}
	if got := gs.Seats[0].Life - 40; got != deaths {
		t.Errorf("Falkenrath Noble triggered %d times for %d creatures dying together, want %d", got, deaths, deaths)
	}
}

func TestSimultaneousDeaths_WrathOfGod_WatcherFirstMiddleLast(t *testing.T) {
	for pos, name := range []string{"first", "middle", "last"} {
		t.Run(name, func(t *testing.T) {
			gs, noble, others := simulDeathGame(t, pos)
			wrath := &Card{Name: "Wrath of God", Owner: 1, Types: []string{"sorcery"}}
			corpus, _ := astload.LoadReader(strings.NewReader(simulDeathRows))
			wrath.AST, _ = corpus.Get("Wrath of God")
			item := &StackItem{Controller: 1, Card: wrath}
			gs.Active = 1
			eff := collectSpellEffect(wrath)
			if eff == nil {
				t.Fatal("Wrath of God has no spell effect")
			}
			ResolveEffect(gs, &Permanent{Card: wrath, Controller: 1, Owner: 1, Flags: map[string]int{}}, eff)
			_ = item
			StateBasedActions(gs)
			DrainStack(gs)
			checkSimulDeaths(t, gs, noble, others, 4)
		})
	}
}

func TestSimultaneousDeaths_OneStateBasedCheck(t *testing.T) {
	for pos, name := range []string{"first", "middle", "last"} {
		t.Run(name, func(t *testing.T) {
			gs, noble, others := simulDeathGame(t, pos)
			for _, p := range append([]*Permanent{noble}, others...) {
				p.MarkedDamage = 5
			}
			StateBasedActions(gs)
			DrainStack(gs)
			checkSimulDeaths(t, gs, noble, others, 4)
		})
	}
}

func TestSimultaneousDeaths_EachPlayerSacrifices(t *testing.T) {
	gs, noble, others := simulDeathGame(t, 0)
	// Only the Noble is left on seat 0, so "each player sacrifices a
	// creature" takes it together with seat 2's creature.
	for _, p := range others[:2] {
		DestroyPermanent(gs, p, nil)
	}
	DrainStack(gs)
	before := gs.Seats[0].Life
	corpus, _ := astload.LoadReader(strings.NewReader(simulDeathRows))
	blood := &Card{Name: "Innocent Blood", Owner: 1, Types: []string{"sorcery"}}
	blood.AST, _ = corpus.Get("Innocent Blood")
	ResolveEffect(gs, &Permanent{Card: blood, Controller: 1, Owner: 1, Flags: map[string]int{}}, collectSpellEffect(blood))
	StateBasedActions(gs)
	DrainStack(gs)
	if got := gs.Seats[0].Life - before; got != 2 {
		t.Errorf("Falkenrath Noble sacrificed together with another creature triggered %d times, want 2", got)
	}
	_ = noble
}

// A death outside the group is not seen by a watcher that already left.
func TestSimultaneousDeaths_SeparateEventsDoNotLookBack(t *testing.T) {
	gs, noble, others := simulDeathGame(t, 0)
	DestroyPermanent(gs, noble, nil)
	DrainStack(gs)
	for _, p := range others {
		DestroyPermanent(gs, p, nil)
		DrainStack(gs)
	}
	if got := gs.Seats[0].Life - 40; got != 1 {
		t.Errorf("Falkenrath Noble triggered %d times after it had died on its own, want 1 (its own death)", got)
	}
}

const simulDeathRows = `{"name": "Grizzly Bears", "oracle_text": "", "type_line": "Creature — Bear", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Grizzly Bears", "abilities": [], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Wrath of God", "oracle_text": "Destroy all creatures. They can't be regenerated.", "type_line": "Sorcery", "mana_cost": "{2}{W}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Wrath of God", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy all creatures"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "no_regen_tail", "args": [], "layer": null}, "raw": "they can't be regenerated"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Falkenrath Noble", "oracle_text": "Flying\nWhenever this creature or another creature dies, target player loses 1 life and you gain 1 life.", "type_line": "Creature — Vampire Noble", "mana_cost": "{3}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Falkenrath Noble", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "self_and_another", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature or another creature dies, target player loses 1 life and you gain 1 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Innocent Blood", "oracle_text": "Each player sacrifices a creature of their choice.", "type_line": "Sorcery", "mana_cost": "{B}", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Innocent Blood", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "each_player"}], "layer": null}, "raw": "each player sacrifices a creature of their choice"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
