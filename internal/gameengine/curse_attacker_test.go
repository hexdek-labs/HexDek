package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1473 (tape r4 g306): Curses that reward whoever attacks the enchanted
// player never triggered — Curse of Predation, attacked nine times, put
// no counters. Rows are the verbatim prod ast_dataset.jsonl entries.
const curseAttackerRows = `
{"name": "Curse of Inertia", "oracle_text": "Enchant player\nWhenever a player attacks enchanted player with one or more creatures, that attacking player may tap or untap target permanent of their choice.", "type_line": "Enchantment — Aura Curse", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Curse of Inertia", "abilities": [{"__ast_type__": "Keyword", "name": "enchant player", "args": [], "raw": "enchant player"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["enchanted player with one or more creatures, that attacking player may tap or untap target permanent of their choice"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a player attacks enchanted player with one or more creatures, that attacking player may tap or untap target permanent of their choice"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Curse of Predation", "oracle_text": "Enchant player\nWhenever a creature attacks enchanted player, put a +1/+1 counter on it.", "type_line": "Enchantment — Aura Curse", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Curse of Predation", "abilities": [{"__ast_type__": "Keyword", "name": "enchant player", "args": [], "raw": "enchant player"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["enchanted player, put a +1/+1 counter on it"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature attacks enchanted player, put a +1/+1 counter on it"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Curse of Chaos", "oracle_text": "Enchant player\nWhenever a player attacks enchanted player with one or more creatures, that attacking player may discard a card. If the player does, they draw a card.", "type_line": "Enchantment — Aura Curse", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Curse of Chaos", "abilities": [{"__ast_type__": "Keyword", "name": "enchant player", "args": [], "raw": "enchant player"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["enchanted player with one or more creatures, that attacking player may discard a card"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a player attacks enchanted player with one or more creatures, that attacking player may discard a card"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "prev_action_response", "args": ["the_player", "affirm"], "layer": null}, "they draw a card"], "layer": null}, "raw": "if the player does, they draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Curse of Shallow Graves", "oracle_text": "Enchant player\nWhenever a player attacks enchanted player with one or more creatures, that attacking player may create a tapped 2/2 black Zombie creature token.", "type_line": "Enchantment — Aura Curse", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Curse of Shallow Graves", "abilities": [{"__ast_type__": "Keyword", "name": "enchant player", "args": [], "raw": "enchant player"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["enchanted player with one or more creatures, that attacking player may create a tapped 2/2 black zombie creature token"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a player attacks enchanted player with one or more creatures, that attacking player may create a tapped 2/2 black zombie creature token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Curse of the Forsaken", "oracle_text": "Enchant player\nWhenever a creature attacks enchanted player, its controller gains 1 life.", "type_line": "Enchantment — Aura Curse", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Curse of the Forsaken", "abilities": [{"__ast_type__": "Keyword", "name": "enchant player", "args": [], "raw": "enchant player"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["enchanted player, its controller gains 1 life"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature attacks enchanted player, its controller gains 1 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

// curseAttackerGame: seat 2 controls the Curse on seat 1; seat 0 attacks.
func curseAttackerGame(t *testing.T, name string) *GameState {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(curseAttackerRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no AST row for %s", name)
	}
	gs := NewGameState(3, rand.New(rand.NewSource(16)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "combat", "declare_attackers"
	curse := addCreature(gs, 2, name, 0, 0)
	curse.Card.Types = []string{"enchantment", "aura", "curse"}
	curse.Card.AST = ast
	attachAuraToPlayer(gs, curse, 1)
	return gs
}

func curseAttack(gs *GameState, atks ...*Permanent) {
	set := map[*Permanent]struct{}{}
	for _, a := range atks {
		set[a] = struct{}{}
	}
	fireClassifiedAttackTriggers(gs, 0, atks, set)
	DrainStack(gs)
}

func TestCurseOfPredation_CounterOnEachCreatureAttackingEnchantedPlayer(t *testing.T) {
	gs := curseAttackerGame(t, "Curse of Predation")
	a := addCreature(gs, 0, "Bear A", 2, 2)
	b := addCreature(gs, 0, "Bear B", 2, 2)
	c := addCreature(gs, 0, "Bear C", 2, 2)
	setAttackerDefender(a, 1)
	setAttackerDefender(b, 1)
	setAttackerDefender(c, 2)
	curseAttack(gs, a, b, c)
	if a.Counters["+1/+1"] != 1 || b.Counters["+1/+1"] != 1 {
		t.Fatalf("attackers of the enchanted player have %d and %d +1/+1 counters, want 1 each", a.Counters["+1/+1"], b.Counters["+1/+1"])
	}
	if c.Counters["+1/+1"] != 0 {
		t.Fatalf("a creature attacking another player got %d counters, want 0", c.Counters["+1/+1"])
	}
}

func TestCurseOfTheForsaken_AttackersControllerGainsLife(t *testing.T) {
	gs := curseAttackerGame(t, "Curse of the Forsaken")
	gs.Seats[0].Life = 30
	a := addCreature(gs, 0, "Bear A", 2, 2)
	b := addCreature(gs, 0, "Bear B", 2, 2)
	setAttackerDefender(a, 1)
	setAttackerDefender(b, 1)
	curseAttack(gs, a, b)
	if gs.Seats[0].Life != 32 {
		t.Fatalf("attacking player life %d, want 32 (1 per creature attacking the enchanted player)", gs.Seats[0].Life)
	}
}

func TestCurseOfShallowGraves_AttackingPlayerGetsOneZombie(t *testing.T) {
	gs := curseAttackerGame(t, "Curse of Shallow Graves")
	a := addCreature(gs, 0, "Bear A", 2, 2)
	b := addCreature(gs, 0, "Bear B", 2, 2)
	setAttackerDefender(a, 1)
	setAttackerDefender(b, 1)
	curseAttack(gs, a, b)
	zombies := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() && cardHasType(p.Card, "zombie") {
			zombies++
			if !p.Tapped {
				t.Fatal("Zombie token entered untapped")
			}
		}
	}
	if zombies != 1 {
		t.Fatalf("attacking player has %d Zombie tokens after one attack with two creatures, want 1", zombies)
	}
	for _, p := range gs.Seats[2].Battlefield {
		if p.IsToken() {
			t.Fatal("the Curse's controller got a token; 'that attacking player' gets it")
		}
	}
}

func TestCurseOfChaos_AttackingPlayerLoots(t *testing.T) {
	gs := curseAttackerGame(t, "Curse of Chaos")
	gs.Seats[0].Hand = []*Card{{Name: "Junk", Owner: 0}}
	gs.Seats[0].Library = []*Card{{Name: "Fresh", Owner: 0}}
	a := addCreature(gs, 0, "Bear A", 2, 2)
	setAttackerDefender(a, 1)
	curseAttack(gs, a)
	if len(gs.Seats[0].Hand) != 1 || gs.Seats[0].Hand[0].Name != "Fresh" {
		t.Fatalf("attacking player's hand %v, want [Fresh] (discarded Junk, drew Fresh)", gs.Seats[0].Hand)
	}
}

func TestCurseOfInertia_TapsAPotentialBlocker(t *testing.T) {
	gs := curseAttackerGame(t, "Curse of Inertia")
	blocker := addCreature(gs, 1, "Wall", 0, 5)
	big := addCreature(gs, 1, "Big Blocker", 4, 4)
	a := addCreature(gs, 0, "Bear A", 2, 2)
	setAttackerDefender(a, 1)
	curseAttack(gs, a)
	if !big.Tapped {
		t.Fatal("Curse of Inertia did not tap the enchanted player's best untapped creature")
	}
	if blocker.Tapped {
		t.Fatal("Curse of Inertia tapped more than one permanent")
	}
}

func TestCurseAttacker_OtherPlayerAttackedDoesNothing(t *testing.T) {
	gs := curseAttackerGame(t, "Curse of Predation")
	a := addCreature(gs, 0, "Bear A", 2, 2)
	setAttackerDefender(a, 2)
	curseAttack(gs, a)
	if a.Counters["+1/+1"] != 0 {
		t.Fatalf("%d counters when the enchanted player was not attacked, want 0", a.Counters["+1/+1"])
	}
}
