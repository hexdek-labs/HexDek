package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Abilities that work from the hand: "Exile this card from your hand: Add
// {R}." and transmute. The engine activated abilities of permanents only.
// Rows are verbatim export entries; 4 seats.
const handAbilityRows = `
{"name": "Muddle the Mixture", "oracle_text": "Counter target instant or sorcery spell.\nTransmute {1}{U}{U} ({1}{U}{U}, Discard this card: Search your library for a card with the same mana value as this card, reveal it, put it into your hand, then shuffle. Transmute only as a sorcery.)", "type_line": "Instant", "mana_cost": "{U}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Muddle the Mixture", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "instant", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "unless": null}], "layer": null}, "raw": "counter target instant or sorcery spell"}, {"__ast_type__": "Keyword", "name": "transmute", "args": ["{1}{u}{u}"], "raw": "transmute {1}{u}{u}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Dimir House Guard", "oracle_text": "Fear (This creature can't be blocked except by artifact creatures and/or black creatures.)\nSacrifice a creature: Regenerate this creature.\nTransmute {1}{B}{B} ({1}{B}{B}, Discard this card: Search your library for a card with the same mana value as this card, reveal it, put it into your hand, then shuffle. Transmute only as a sorcery.)", "type_line": "Creature — Skeleton", "mana_cost": "{3}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Dimir House Guard", "abilities": [{"__ast_type__": "Keyword", "name": "fear", "args": [], "raw": "fear"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "regenerate_typed", "args": [{"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "timing_restriction": null, "raw": "sacrifice a creature: regenerate this creature"}, {"__ast_type__": "Keyword", "name": "transmute", "args": ["{1}{b}{b}"], "raw": "transmute {1}{b}{b}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Simian Spirit Guide", "oracle_text": "Exile this card from your hand: Add {R}.", "type_line": "Creature — Ape Spirit", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Simian Spirit Guide", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": true, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "exile this card from your hand: add {r}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Elvish Spirit Guide", "oracle_text": "Exile this card from your hand: Add {G}.", "type_line": "Creature — Elf Spirit", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Elvish Spirit Guide", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": true, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "exile this card from your hand: add {g}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func handAbilityGame(t *testing.T, name string, cmc int, types ...string) (*GameState, *Card) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(handAbilityRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(101)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	card := &Card{Name: name, Owner: 0, CMC: cmc, Types: types, AST: ast}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	return gs, card
}

func handAbilityIn(cards []*Card, c *Card) bool {
	for _, x := range cards {
		if x == c {
			return true
		}
	}
	return false
}

func TestHandExileAbility_SimianSpiritGuide(t *testing.T) {
	gs, card := handAbilityGame(t, "Simian Spirit Guide", 3, "creature", "ape", "spirit")
	if err := ActivateHandExileAbility(gs, 0, card); err != nil {
		t.Fatalf("activate from hand: %v", err)
	}
	if !handAbilityIn(gs.Seats[0].Exile, card) || handAbilityIn(gs.Seats[0].Hand, card) {
		t.Fatal("exiling the card from the hand is the cost")
	}
	if p := EnsureTypedPool(gs.Seats[0]); p.R != 1 {
		t.Fatalf("it adds {R}, pool R=%d", p.R)
	}
}

// Sibling (not on the benchmark): Elvish Spirit Guide adds {G}.
func TestHandExileAbility_ElvishSpiritGuide(t *testing.T) {
	gs, card := handAbilityGame(t, "Elvish Spirit Guide", 3, "creature", "elf", "spirit")
	if err := ActivateHandExileAbility(gs, 0, card); err != nil {
		t.Fatalf("activate from hand: %v", err)
	}
	if p := EnsureTypedPool(gs.Seats[0]); p.G != 1 || !handAbilityIn(gs.Seats[0].Exile, card) {
		t.Fatalf("it adds {G} and is exiled, pool G=%d", p.G)
	}
}

func transmuteLibrary(gs *GameState) {
	for _, c := range []*Card{
		{Name: "Craw Wurm", Owner: 0, CMC: 6, ManaCostString: "{4}{G}{G}", Types: []string{"creature"}},
		{Name: "Isochron Scepter", Owner: 0, CMC: 2, ManaCostString: "{2}", Types: []string{"artifact"}},
		{Name: "Phyrexian Arena", Owner: 0, CMC: 3, ManaCostString: "{1}{B}{B}", Types: []string{"enchantment"}},
		{Name: "Sol Ring", Owner: 0, CMC: 1, ManaCostString: "{1}", Types: []string{"artifact"}},
	} {
		gs.Seats[0].Library = append(gs.Seats[0].Library, c)
	}
}

func TestTransmute_MuddleTheMixtureFindsTwo(t *testing.T) {
	gs, card := handAbilityGame(t, "Muddle the Mixture", 2, "instant")
	card.ManaCostString = "{U}{U}"
	for i := 0; i < 3; i++ {
		addBattlefield(gs, 0, "Island", 0, 0, "land", "basic", "island")
	}
	transmuteLibrary(gs)
	if err := ActivateTransmute(gs, 0, card); err != nil {
		t.Fatalf("transmute: %v", err)
	}
	DrainStack(gs)
	if !handAbilityIn(gs.Seats[0].Graveyard, card) {
		t.Fatal("the card is discarded as the cost")
	}
	if len(gs.Seats[0].Hand) != 1 || gs.Seats[0].Hand[0].Name != "Isochron Scepter" {
		t.Fatalf("transmute finds the mana value 2 card, hand=%v", gs.Seats[0].Hand)
	}
	if len(gs.Seats[0].Library) != 3 {
		t.Fatalf("library %d, want 3", len(gs.Seats[0].Library))
	}
}

// Sibling (not on the benchmark): Dimir House Guard (mana value 4) finds
// the mana value 4 card, and cannot transmute outside a main phase.
func TestTransmute_DimirHouseGuard(t *testing.T) {
	gs, card := handAbilityGame(t, "Dimir House Guard", 4, "creature", "skeleton")
	card.ManaCostString = "{3}{B}"
	for i := 0; i < 3; i++ {
		addBattlefield(gs, 0, "Swamp", 0, 0, "land", "basic", "swamp")
	}
	transmuteLibrary(gs)
	gs.Seats[0].Library = append(gs.Seats[0].Library, &Card{Name: "Hill Giant", Owner: 0, CMC: 4, ManaCostString: "{3}{R}", Types: []string{"creature"}})
	if err := ActivateTransmute(gs, 0, card); err != nil {
		t.Fatalf("transmute: %v", err)
	}
	DrainStack(gs)
	if len(gs.Seats[0].Hand) != 1 || gs.Seats[0].Hand[0].Name != "Hill Giant" {
		t.Fatalf("transmute finds the mana value 4 card, hand=%v", gs.Seats[0].Hand)
	}
	gs.Phase, gs.Step = "combat", "begin_of_combat"
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	if err := ActivateTransmute(gs, 0, card); err == nil {
		t.Fatal("transmute only as a sorcery")
	}
}
