package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r4 (games 304, 306, 303): "Tap N untapped <permanents> you
// control" and "Exile X cards from your graveyard" activation costs were
// never paid. Cryptbreaker drew 39 cards in one game with one or two
// Zombies and nothing tapped; Clock of Omens untapped 78 times with no
// artifact tapped; Necropolis Fiend paid X=9 from an empty graveyard.
// Rows are verbatim prod ast_dataset.jsonl entries.
const tapCostRows = `
{"name": "Cryptbreaker", "oracle_text": "{1}{B}, {T}, Discard a card: Create a 2/2 black Zombie creature token.\nTap three untapped Zombies you control: You draw a card and you lose 1 life.", "type_line": "Creature — Zombie", "mana_cost": "{B}", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Cryptbreaker", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": 1, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [2, 2], "types": ["black", "zombie"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "{1}{b}, {t}, discard a card: create a 2/2 black zombie creature token"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["tap three untapped zombies you control"]}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "timing_restriction": null, "raw": "tap three untapped zombies you control: you draw a card and you lose 1 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Clock of Omens", "oracle_text": "Tap two untapped artifacts you control: Untap target artifact.", "type_line": "Artifact", "mana_cost": "{4}", "cmc": 4.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Clock of Omens", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["tap two untapped artifacts you control"]}, "effect": {"__ast_type__": "UntapEffect", "kind": "untap", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "tap two untapped artifacts you control: untap target artifact"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Necropolis Fiend", "oracle_text": "Delve (Each card you exile from your graveyard while casting this spell pays for {1}.)\nFlying\n{X}, {T}, Exile X cards from your graveyard: Target creature gets -X/-X until end of turn.", "type_line": "Creature — Demon", "mana_cost": "{7}{B}{B}", "cmc": 9.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Necropolis Fiend", "abilities": [{"__ast_type__": "Keyword", "name": "delve", "args": [], "raw": "delve"}, {"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{x}", "generic": 0, "color": [], "is_x": true, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["exile x cards from your graveyard"]}, "effect": {"__ast_type__": "Buff", "kind": "buff", "power": 0, "toughness": 0, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": null, "raw": "{x}, {t}, exile x cards from your graveyard: target creature gets -x/-x until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func tapCostAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(tapCostRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no AST row for %q", name)
	}
	return ast
}

func tapCostGame() *GameState {
	gs := NewGameState(2, rand.New(rand.NewSource(7)), nil)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	for s := 0; s < 2; s++ {
		for i := 0; i < 10; i++ {
			gs.Seats[s].Library = append(gs.Seats[s].Library, &Card{Name: "Swamp", Owner: s, Types: []string{"land"}})
		}
	}
	return gs
}

func tapCostZombie(gs *GameState, name string) *Permanent {
	p := addCreature(gs, 0, name, 2, 2)
	p.Card.Types = []string{"creature", "zombie"}
	return p
}

func TestTapUntappedCost_CryptbreakerNeedsThreeZombies(t *testing.T) {
	gs := tapCostGame()
	cb := tapCostZombie(gs, "Cryptbreaker")
	cb.Card.AST = tapCostAST(t, "Cryptbreaker")
	tapCostZombie(gs, "Zombie")
	hand, life := len(gs.Seats[0].Hand), gs.Seats[0].Life

	if err := ActivateAbility(gs, 0, cb, 1, nil); err == nil {
		t.Fatal("Cryptbreaker's tap-three-Zombies ability activated with two Zombies")
	}
	DrainStack(gs)
	if len(gs.Seats[0].Hand) != hand || gs.Seats[0].Life != life {
		t.Fatalf("refused activation still drew/drained: hand %d->%d life %d->%d", hand, len(gs.Seats[0].Hand), life, gs.Seats[0].Life)
	}

	z3 := tapCostZombie(gs, "Zombie")
	if err := ActivateAbility(gs, 0, cb, 1, nil); err != nil {
		t.Fatalf("activation with three untapped Zombies refused: %v", err)
	}
	DrainStack(gs)
	for _, p := range gs.Seats[0].Battlefield {
		if !p.Tapped {
			t.Fatalf("%s untapped after paying tap-three-Zombies", p.Card.Name)
		}
	}
	if len(gs.Seats[0].Hand) != hand+1 {
		t.Fatalf("hand %d, want %d", len(gs.Seats[0].Hand), hand+1)
	}
	_ = z3
	if err := ActivateAbility(gs, 0, cb, 1, nil); err == nil {
		t.Fatal("second activation succeeded with every Zombie tapped")
	}
}

func TestTapUntappedCost_ClockOfOmensTapsTwoArtifacts(t *testing.T) {
	gs := tapCostGame()
	clock := addCreature(gs, 0, "Clock of Omens", 0, 0)
	clock.Card.Types = []string{"artifact"}
	clock.Card.AST = tapCostAST(t, "Clock of Omens")
	signet := addCreature(gs, 0, "Izzet Signet", 0, 0)
	signet.Card.Types = []string{"artifact"}
	signet.Tapped = true

	// Only the Clock itself is untapped: one artifact, the cost needs two.
	if err := ActivateAbility(gs, 0, clock, 0, nil); err == nil {
		t.Fatal("Clock of Omens activated with one untapped artifact")
	}
	DrainStack(gs)
	if !signet.Tapped {
		t.Fatal("refused activation still untapped the Signet")
	}
}

func TestGraveyardExileXCost_NecropolisFiendEmptyGraveyard(t *testing.T) {
	gs := tapCostGame()
	fiend := addCreature(gs, 0, "Necropolis Fiend", 4, 5)
	fiend.Card.AST = tapCostAST(t, "Necropolis Fiend")
	victim := addCreature(gs, 1, "Hill Giant", 3, 3)
	gs.Seats[0].ManaPool = 9
	if err := ActivateAbility(gs, 0, fiend, 2, []Target{{Kind: TargetKindPermanent, Permanent: victim, Seat: 1}}); err == nil {
		DrainStack(gs)
		t.Fatalf("Necropolis Fiend activated with an empty graveyard (pool now %d)", gs.Seats[0].ManaPool)
	}
	if fiend.Tapped {
		t.Fatal("refused activation left the Fiend tapped")
	}

	// Two cards in the graveyard: X is at most 2 and both are exiled.
	for i := 0; i < 2; i++ {
		gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, &Card{Name: "Swamp", Owner: 0, Types: []string{"land"}})
	}
	if err := ActivateAbility(gs, 0, fiend, 2, []Target{{Kind: TargetKindPermanent, Permanent: victim, Seat: 1}}); err != nil {
		t.Fatalf("activation with two graveyard cards refused: %v", err)
	}
	DrainStack(gs)
	if len(gs.Seats[0].Graveyard) != 0 {
		t.Fatalf("graveyard holds %d cards, want 0 (X=2 exiled)", len(gs.Seats[0].Graveyard))
	}
	if gs.Seats[0].ManaPool != 7 {
		t.Fatalf("pool %d after X=2, want 7", gs.Seats[0].ManaPool)
	}
}
