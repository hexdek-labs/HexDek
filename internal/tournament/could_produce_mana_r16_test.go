package tournament

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// Tape r16: "Add one mana of any color that a land an opponent controls
// could produce" (Exotic Orchard g1504, Fellwar Stone g1505) and "... any
// type that a land you control could produce" (Reflecting Pool g1503)
// made colours no qualifying land could produce, and paid for spells with
// them. A real main phase in a 4-seat game where every opponent has only
// basic Forests (or Swamps). Rows are verbatim prod ast_dataset.jsonl.

type cpPerm struct {
	name  string
	seat  int
	types []string
}

func couldProduceMainPhase(t *testing.T, perms []cpPerm, oppBasic string, hand ...*gameengine.Card) *gameengine.GameState {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(couldProduceRows)))
	if err != nil {
		t.Fatal(err)
	}
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(16)), nil)
	gs.EventPolicy = gameengine.EventLogFull
	gs.Active, gs.Turn = 0, 9
	gs.Phase, gs.Step = "main", "precombat_main"
	for i, s := range gs.Seats {
		s.Hat = &hat.GreedyHat{}
		s.Library = []*gameengine.Card{{Name: "Library Card", Owner: i}}
	}
	add := func(seat int, c *gameengine.Card) {
		gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, &gameengine.Permanent{Card: c, Controller: seat, Owner: seat,
			Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}})
	}
	for seat := 1; seat < 4; seat++ {
		for j := 0; j < 2; j++ {
			add(seat, &gameengine.Card{Name: oppBasic, Owner: seat, Types: []string{"basic", "land", strings.ToLower(oppBasic)}, TypeLine: "Basic Land — " + oppBasic})
		}
	}
	for _, p := range perms {
		c := &gameengine.Card{Name: p.name, Owner: p.seat, Types: p.types, TypeLine: strings.Join(p.types, " ")}
		if ast, ok := corpus.Get(p.name); ok {
			c.AST = ast
		}
		add(p.seat, c)
	}
	for _, h := range hand {
		h.Owner = 0
	}
	gs.Seats[0].Hand = hand
	runMainPhase(gs, 0, true)
	return gs
}

func cpSpell(name, cost string) *gameengine.Card {
	return &gameengine.Card{Name: name, Types: []string{"sorcery"}, TypeLine: "Sorcery", CMC: strings.Count(cost, "{"), ManaCostString: cost}
}

func cpInHand(gs *gameengine.GameState, name string) bool {
	for _, c := range gs.Seats[0].Hand {
		if c.Name == name {
			return true
		}
	}
	return false
}

func TestCouldProduce_ExoticOrchardCantMakeBlueAgainstForests(t *testing.T) {
	gs := couldProduceMainPhase(t, []cpPerm{{"Exotic Orchard", 0, []string{"land"}}}, "Forest", cpSpell("Blue Spell", "{U}"))
	if !cpInHand(gs, "Blue Spell") {
		t.Fatal("Exotic Orchard made {U} though every opponent has only Forests")
	}
}

func TestCouldProduce_ExoticOrchardMakesTheOpponentsColour(t *testing.T) {
	gs := couldProduceMainPhase(t, []cpPerm{{"Exotic Orchard", 0, []string{"land"}}}, "Forest", cpSpell("Green Spell", "{G}"))
	if cpInHand(gs, "Green Spell") {
		t.Fatal("Exotic Orchard didn't make {G} with opponents' Forests out")
	}
}

func TestCouldProduce_FellwarStoneCantMakeBlueAgainstSwamps(t *testing.T) {
	gs := couldProduceMainPhase(t, []cpPerm{{"Fellwar Stone", 0, []string{"artifact"}}}, "Swamp", cpSpell("Blue Spell", "{U}"))
	if !cpInHand(gs, "Blue Spell") {
		t.Fatal("Fellwar Stone made {U} though every opponent has only Swamps")
	}
	gs = couldProduceMainPhase(t, []cpPerm{{"Fellwar Stone", 0, []string{"artifact"}}}, "Swamp", cpSpell("Black Spell", "{B}"))
	if cpInHand(gs, "Black Spell") {
		t.Fatal("Fellwar Stone didn't make {B} with opponents' Swamps out")
	}
}

func TestCouldProduce_ReflectingPoolOnlyItsControllersColours(t *testing.T) {
	perms := []cpPerm{
		{"Reflecting Pool", 0, []string{"land"}},
		{"Island", 0, []string{"basic", "land", "island"}},
	}
	gs := couldProduceMainPhase(t, perms, "Plains", cpSpell("White Two", "{W}{U}"))
	if !cpInHand(gs, "White Two") {
		t.Fatal("Reflecting Pool made {W} though its controller's only other land is an Island")
	}
	gs = couldProduceMainPhase(t, perms, "Plains", cpSpell("Blue Two", "{U}{U}"))
	if cpInHand(gs, "Blue Two") {
		t.Fatal("Reflecting Pool + Island didn't pay {U}{U}")
	}
}

func TestCouldProduce_IncubationDruidOnlyItsControllersColours(t *testing.T) {
	perms := []cpPerm{
		{"Incubation Druid", 0, []string{"creature", "elf", "druid"}},
		{"Mountain", 0, []string{"basic", "land", "mountain"}},
	}
	gs := couldProduceMainPhase(t, perms, "Plains", cpSpell("White Two", "{W}{R}"))
	if !cpInHand(gs, "White Two") {
		t.Fatal("Incubation Druid made {W} though its controller's only land is a Mountain")
	}
}

const couldProduceRows = `
{"name": "Exotic Orchard", "oracle_text": "{T}: Add one mana of any color that a land an opponent controls could produce.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Exotic Orchard", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 1}, "timing_restriction": null, "raw": "{t}: add one mana of any color that a land an opponent controls could produce"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Incubation Druid", "oracle_text": "{T}: Add one mana of any type that a land you control could produce. If this creature has a +1/+1 counter on it, add three mana of that type instead.\n{3}{G}{G}: Adapt 3. (If this creature has no +1/+1 counters on it, put three +1/+1 counters on it.)", "type_line": "Creature — Elf Druid", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Incubation Druid", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 1}, "timing_restriction": null, "raw": "{t}: add one mana of any type that a land you control could produce"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["this creature has a +1/+1 counter on it", "add three mana of that type instead"], "layer": null}, "raw": "if this creature has a +1/+1 counter on it, add three mana of that type instead"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{3}", "generic": 3, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 3, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{3}{g}{g}: adapt 3"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Reflecting Pool", "oracle_text": "{T}: Add one mana of any type that a land you control could produce.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Reflecting Pool", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 1}, "timing_restriction": null, "raw": "{t}: add one mana of any type that a land you control could produce"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Fellwar Stone", "oracle_text": "{T}: Add one mana of any color that a land an opponent controls could produce.", "type_line": "Artifact", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Fellwar Stone", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 1}, "timing_restriction": null, "raw": "{t}: add one mana of any color that a land an opponent controls could produce"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
