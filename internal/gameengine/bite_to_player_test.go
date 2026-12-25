package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// A bite whose damage goes to a player ("it deals damage equal to its power
// to target player or planeswalker / each opponent / any target") exported
// as Fight{A: that_creature, B: target creature}. Stalking Vengeance dealt
// ITS OWN power to an opponent's creature whenever an ally died; Heartfire
// Hero's death trigger bit a creature instead of each opponent. Rows are
// the prod ast_dataset.jsonl lines verbatim (export 2026-10-16).
const biteToPlayerRows = `
{"name": "Heartfire Hero", "oracle_text": "Valiant — Whenever this creature becomes the target of a spell or ability you control for the first time each turn, put a +1/+1 counter on it.\nWhen this creature dies, it deals damage equal to its power to each opponent.", "type_line": "Creature — Mouse Soldier", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Heartfire Hero", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["valiant"], "layer": null}, "raw": "valiant - whenever this creature becomes the target of a spell or ability you control for the first time each turn, put a +1/+1 counter on it"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "die", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Fight", "kind": "fight", "a": {"__ast_type__": "Filter", "base": "that_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "b": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature dies, it deals damage equal to its power to each opponent"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Fireblade Charger", "oracle_text": "As long as this creature is equipped, it has haste.\nWhen this creature dies, it deals damage equal to its power to any target.", "type_line": "Creature — Goblin Warrior", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Fireblade Charger", "abilities": [{"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as this creature is equipped, it has haste"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as this creature is equipped, it has haste"], "layer": null}, "raw": "as long as this creature is equipped, it has haste"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "die", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Fight", "kind": "fight", "a": {"__ast_type__": "Filter", "base": "that_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "b": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature dies, it deals damage equal to its power to any target"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Stalking Vengeance", "oracle_text": "Haste\nWhenever another creature you control dies, it deals damage equal to its power to target player or planeswalker.", "type_line": "Creature — Avatar", "mana_cost": "{5}{R}{R}", "cmc": 7.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Stalking Vengeance", "abilities": [{"__ast_type__": "Keyword", "name": "haste", "args": [], "raw": "haste"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "another_creature_dies", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Fight", "kind": "fight", "a": {"__ast_type__": "Filter", "base": "that_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "b": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever another creature you control dies, it deals damage equal to its power to target player or planeswalker"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Gravitic Punch", "oracle_text": "Target creature you control deals damage equal to its power to target player.\nJump-start (You may cast this card from your graveyard by discarding a card in addition to paying its other costs. Then exile this card.)", "type_line": "Sorcery", "mana_cost": "{3}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Gravitic Punch", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Fight", "kind": "fight", "a": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "b": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "target creature you control deals damage equal to its power to target player"}, {"__ast_type__": "Keyword", "name": "jump-start", "args": [], "raw": "jump-start"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func biteGame(t *testing.T, seats int) (*GameState, *astload.Corpus) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(biteToPlayerRows)))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(seats, rand.New(rand.NewSource(7)), nil)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "precombat_main", ""
	for i := range gs.Seats {
		gs.Seats[i].Life = 40
		for j := 0; j < 10; j++ {
			gs.Seats[i].Library = append(gs.Seats[i].Library, &Card{Name: "Filler", Owner: i})
		}
	}
	return gs, c
}

func biteCard(t *testing.T, gs *GameState, c *astload.Corpus, seat int, name string, pow, tough int) *Permanent {
	t.Helper()
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("%s missing from fixture", name)
	}
	return addBattlefieldWithAST(gs, seat, name, pow, tough, ast, "creature")
}

func TestBiteToPlayer_StalkingVengeance(t *testing.T) {
	gs, c := biteGame(t, 2)
	sv := biteCard(t, gs, c, 0, "Stalking Vengeance", 5, 5)
	ally := addBattlefield(gs, 0, "Ally Ogre", 3, 3, "creature")
	opp := addBattlefield(gs, 1, "Opp Bear", 2, 2, "creature")

	DestroyPermanent(gs, ally, nil)
	DrainStack(gs)

	if got := 40 - gs.Seats[1].Life; got != 3 {
		t.Errorf("opponent lost %d life, want 3 (the dead ally's power)", got)
	}
	if opp.MarkedDamage != 0 || !tlOnBattlefieldBite(gs, opp) {
		t.Errorf("an opponent's creature was hit (marked %d); the card targets a player or planeswalker", opp.MarkedDamage)
	}
	if sv.MarkedDamage != 0 {
		t.Errorf("Stalking Vengeance took %d damage", sv.MarkedDamage)
	}
}

func TestBiteToPlayer_HeartfireHeroEachOpponent(t *testing.T) {
	gs, c := biteGame(t, 3)
	hero := biteCard(t, gs, c, 0, "Heartfire Hero", 1, 1)
	hero.Counters["+1/+1"] = 3
	addBattlefield(gs, 1, "Opp Bear", 2, 2, "creature")

	DestroyPermanent(gs, hero, nil)
	DrainStack(gs)

	for _, s := range []int{1, 2} {
		if got := 40 - gs.Seats[s].Life; got != 4 {
			t.Errorf("opponent seat %d lost %d life, want 4 (Heartfire Hero's last power)", s, got)
		}
	}
	if gs.Seats[0].Life != 40 {
		t.Errorf("controller lost life: %d", gs.Seats[0].Life)
	}
}

func TestBiteToPlayer_GraviticPunch(t *testing.T) {
	gs, c := biteGame(t, 2)
	ast, ok := c.Get("Gravitic Punch")
	if !ok {
		t.Fatal("Gravitic Punch missing from fixture")
	}
	var eff gameast.Effect
	for _, ab := range ast.Abilities {
		if st, ok := ab.(*gameast.Static); ok && st.Modification != nil && st.Modification.ModKind == "typed_spell_effect" {
			eff, _ = st.Modification.Args[0].(gameast.Effect)
		}
	}
	if eff == nil {
		t.Fatal("no spell effect")
	}
	addBattlefield(gs, 0, "My Giant", 4, 4, "creature")
	opp := addBattlefield(gs, 1, "Opp Bear", 2, 2, "creature")
	src := &Permanent{Card: &Card{Name: "Gravitic Punch", Owner: 0, Types: []string{"sorcery"}}, Controller: 0, Owner: 0, Flags: map[string]int{}}
	ResolveEffect(gs, src, eff)
	if got := 40 - gs.Seats[1].Life; got != 4 {
		t.Errorf("target player lost %d life, want 4", got)
	}
	if opp.MarkedDamage != 0 {
		t.Errorf("a creature was hit for %d; the card targets a player", opp.MarkedDamage)
	}
}

func tlOnBattlefieldBite(gs *GameState, p *Permanent) bool {
	for _, s := range gs.Seats {
		for _, q := range s.Battlefield {
			if q == p {
				return true
			}
		}
	}
	return false
}
