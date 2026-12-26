package tournament

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// Tape r13: lands whose mana carries a spend restriction ("Spend this mana
// only to cast an artifact spell.") counted it as ordinary mana. Castle
// Doom's blue paid for a creature. These run a real main phase in a
// 4-seat game with the land as seat 0's only mana source. Rows are
// verbatim prod ast_dataset.jsonl.

func restrictedLandMainPhase(t *testing.T, land string, hand ...*gameengine.Card) *gameengine.GameState {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(restrictedLandRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(land)
	if !ok {
		t.Fatalf("no row %q", land)
	}
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(27)), nil)
	gs.EventPolicy = gameengine.EventLogFull
	gs.Active, gs.Turn = 0, 3
	gs.Phase, gs.Step = "main", "precombat_main"
	for i, s := range gs.Seats {
		s.Hat = &hat.GreedyHat{}
		s.Library = []*gameengine.Card{{Name: "Library Card", Owner: i}}
	}
	c := &gameengine.Card{Name: land, AST: ast, Owner: 0, Types: []string{"land"}, TypeLine: "Land"}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, &gameengine.Permanent{Card: c, Controller: 0, Owner: 0,
		Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}})
	for _, h := range hand {
		h.Owner = 0
	}
	gs.Seats[0].Hand = hand
	runMainPhase(gs, 0, true)
	return gs
}

func restrictedInHand(gs *gameengine.GameState, name string) bool {
	for _, c := range gs.Seats[0].Hand {
		if c.Name == name {
			return true
		}
	}
	return false
}

func blueCreature() *gameengine.Card {
	return &gameengine.Card{Name: "Blue Creature", Types: []string{"creature", "spirit"}, TypeLine: "Creature — Spirit",
		BasePower: 1, BaseToughness: 1, CMC: 1, ManaCostString: "{U}", Colors: []string{"U"}}
}

func TestCastleDoom_BlueCantPayForACreature(t *testing.T) {
	gs := restrictedLandMainPhase(t, "Castle Doom", blueCreature())
	if !restrictedInHand(gs, "Blue Creature") {
		t.Fatal("Castle Doom's artifact-only mana paid {U} for a creature")
	}
}

func TestCastleDoom_PaysForAnArtifactSpell(t *testing.T) {
	art := &gameengine.Card{Name: "Blue Artifact Creature", Types: []string{"artifact", "creature", "construct"},
		TypeLine: "Artifact Creature — Construct", BasePower: 1, BaseToughness: 1, CMC: 1, ManaCostString: "{U}", Colors: []string{"U"}}
	gs := restrictedLandMainPhase(t, "Castle Doom", art)
	if restrictedInHand(gs, "Blue Artifact Creature") {
		t.Fatal("Castle Doom's any-colour mana didn't pay {U} for an artifact spell")
	}
}

func TestAncientZiggurat_CreatureOnly(t *testing.T) {
	gs := restrictedLandMainPhase(t, "Ancient Ziggurat", blueCreature())
	if restrictedInHand(gs, "Blue Creature") {
		t.Fatal("Ancient Ziggurat didn't pay for a creature spell")
	}
	ench := &gameengine.Card{Name: "Red Enchantment", Types: []string{"enchantment"}, TypeLine: "Enchantment",
		CMC: 1, ManaCostString: "{R}", Colors: []string{"R"}}
	gs = restrictedLandMainPhase(t, "Ancient Ziggurat", ench)
	if !restrictedInHand(gs, "Red Enchantment") {
		t.Fatal("Ancient Ziggurat's creature-only mana paid for an enchantment")
	}
}

func TestMishrasWorkshop_ThreeManaForArtifactsOnly(t *testing.T) {
	art := &gameengine.Card{Name: "Three Artifact", Types: []string{"artifact"}, TypeLine: "Artifact", CMC: 3, ManaCostString: "{3}"}
	gs := restrictedLandMainPhase(t, "Mishra's Workshop", art)
	if restrictedInHand(gs, "Three Artifact") {
		t.Fatal("Mishra's Workshop ({C}{C}{C}) didn't pay for a three-mana artifact")
	}
	bear := &gameengine.Card{Name: "One Creature", Types: []string{"creature", "bear"}, TypeLine: "Creature — Bear",
		BasePower: 1, BaseToughness: 1, CMC: 1, ManaCostString: "{1}", Colors: []string{"G"}}
	gs = restrictedLandMainPhase(t, "Mishra's Workshop", bear)
	if !restrictedInHand(gs, "One Creature") {
		t.Fatal("Mishra's Workshop's artifact-only mana paid for a creature")
	}
}

func TestEldraziTemple_TwoManaForColorlessEldrazi(t *testing.T) {
	eldrazi := &gameengine.Card{Name: "Two Eldrazi", Types: []string{"creature", "eldrazi"}, TypeLine: "Creature — Eldrazi",
		BasePower: 2, BaseToughness: 2, CMC: 2, ManaCostString: "{2}"}
	gs := restrictedLandMainPhase(t, "Eldrazi Temple", eldrazi)
	if restrictedInHand(gs, "Two Eldrazi") {
		t.Fatal("Eldrazi Temple's {C}{C} didn't pay for a colorless Eldrazi")
	}
	other := &gameengine.Card{Name: "Two Construct", Types: []string{"artifact", "creature", "construct"},
		TypeLine: "Artifact Creature — Construct", BasePower: 2, BaseToughness: 2, CMC: 2, ManaCostString: "{2}"}
	gs = restrictedLandMainPhase(t, "Eldrazi Temple", other)
	if !restrictedInHand(gs, "Two Construct") {
		t.Fatal("Eldrazi Temple's Eldrazi-only {C}{C} paid for a non-Eldrazi")
	}
}

const restrictedLandRows = `
{"name": "Ancient Ziggurat", "oracle_text": "{T}: Add one mana of any color. Spend this mana only to cast a creature spell.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Ancient Ziggurat", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 1}, "timing_restriction": null, "raw": "{t}: add one mana of any color"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "mana_restriction", "args": [], "layer": null}, "raw": "spend this mana only to cast a creature spell"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Eldrazi Temple", "oracle_text": "{T}: Add {C}.\n{T}: Add {C}{C}. Spend this mana only to cast colorless Eldrazi spells or activate abilities of colorless Eldrazi.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Eldrazi Temple", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}{c}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "mana_restriction", "args": [], "layer": null}, "raw": "spend this mana only to cast colorless eldrazi spells or activate abilities of colorless eldrazi"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Castle Doom", "oracle_text": "{T}: Add {C}.\n{T}: Add one mana of any color. Spend this mana only to cast an artifact spell.\n{3}, {T}, Sacrifice an artifact: Create a 3/3 colorless Robot Villain artifact creature token named Doombot. Activate only as a sorcery.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Castle Doom", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 1}, "timing_restriction": null, "raw": "{t}: add one mana of any color"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "mana_restriction", "args": [], "layer": null}, "raw": "spend this mana only to cast an artifact spell"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{3}", "generic": 3, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["create a 3/3 colorless robot villain artifact creature token named doombot"], "layer": null}, "timing_restriction": "sorcery", "raw": "{3}, {t}, sacrifice an artifact: create a 3/3 colorless robot villain artifact creature token named doombot"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mishra's Workshop", "oracle_text": "{T}: Add {C}{C}{C}. Spend this mana only to cast artifact spells.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Mishra's Workshop", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}{c}{c}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "mana_restriction", "args": [], "layer": null}, "raw": "spend this mana only to cast artifact spells"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
