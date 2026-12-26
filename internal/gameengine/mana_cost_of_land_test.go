package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// manaCostOf fell back to a card's first activated-ability mana cost when
// the card had no printed cost, so a utility land read its ability cost
// (Castle Ardenvale: 4) and an {X} artifact read its sacrifice cost
// (Engineered Explosives: 2) as their mana value. Rows are verbatim prod
// ast_dataset.jsonl entries; the Card fields mirror what the deck loader
// sets from the row (printed cost string, mana value, types).
const manaCostOfLandRows = `
{"name": "Karn, Silver Golem", "oracle_text": "Whenever Karn blocks or becomes blocked, it gets -4/+4 until end of turn.\n{1}: Target noncreature artifact becomes an artifact creature with power and toughness each equal to its mana value until end of turn.", "type_line": "Legendary Artifact Creature — Golem", "mana_cost": "{5}", "cmc": 5.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Karn, Silver Golem", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "block_or_becomes_blocked", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Buff", "kind": "buff", "power": -4, "toughness": 4, "target": {"__ast_type__": "Filter", "base": "pronoun_it", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "intervening_if": null, "timing_restriction": null, "raw": "whenever ~ blocks or becomes blocked, it gets -4/+4 until end of turn"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "becomes_creature_subject", "args": [["type", "artifact creature with power and toughness each equal to its mana value"], ["pt", ""]], "layer": null}, "timing_restriction": null, "raw": "{1}: target noncreature artifact becomes an artifact creature with power and toughness each equal to its mana value until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Engineered Explosives", "oracle_text": "Sunburst (This artifact enters with a charge counter on it for each color of mana spent to cast it.)\n{2}, Sacrifice this artifact: Destroy each nonland permanent with mana value equal to the number of charge counters on this artifact.", "type_line": "Artifact", "mana_cost": "{X}", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Engineered Explosives", "abilities": [{"__ast_type__": "Keyword", "name": "sunburst", "args": [], "raw": "sunburst"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "permanent", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["non-land"]}}, "timing_restriction": null, "raw": "{2}, sacrifice this artifact: destroy each nonland permanent with mana value equal to the number of charge counters on this artifact"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Castle Ardenvale", "oracle_text": "This land enters tapped unless you control a Plains.\n{T}: Add {W}.\n{2}{W}{W}, {T}: Create a 1/1 white Human creature token.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Castle Ardenvale", "abilities": [{"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "etb_tapped_unless", "args": ["you control a plains"]}, "modification": {"__ast_type__": "Modification", "kind": "etb_tapped_unless", "args": ["you control a plains"], "layer": null}, "raw": "this land enters tapped unless you control a plains"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {w}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["white", "human"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "{2}{w}{w}, {t}: create a 1/1 white human creature token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func manaCostOfLandCard(t *testing.T, name, cost string, cmc int, types ...string) *Card {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(manaCostOfLandRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no AST row for %q", name)
	}
	return &Card{Name: name, AST: ast, ManaCostString: cost, CMC: cmc, Types: types}
}

func TestManaCostOf_UtilityLandIsZero(t *testing.T) {
	c := manaCostOfLandCard(t, "Castle Ardenvale", "", 0, "land")
	if got := manaCostOf(c); got != 0 {
		t.Fatalf("manaCostOf(Castle Ardenvale) = %d, want 0 (a land has no mana cost)", got)
	}
}

func TestManaCostOf_XArtifactOffStackIsZero(t *testing.T) {
	c := manaCostOfLandCard(t, "Engineered Explosives", "{X}", 0, "artifact")
	if got := manaCostOf(c); got != 0 {
		t.Fatalf("manaCostOf(Engineered Explosives) = %d, want 0 (X is 0 off the stack)", got)
	}
}

// Karn, Silver Golem's animation picks the controller's noncreature
// artifact with the greatest mana value and never a mana value 0 one (it
// would die as a 0/0). With only Engineered Explosives out there is no
// legal pick.
func TestManaCostOf_KarnDoesNotAnimateEngineeredExplosives(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(3)), nil)
	gs.Turn, gs.Active = 4, 0
	for s := 1; s < 4; s++ {
		addCreature(gs, s, "Bear", 2, 2)
	}
	karn := addCreature(gs, 0, "Karn, Silver Golem", 4, 4)
	karn.Card = manaCostOfLandCard(t, "Karn, Silver Golem", "{5}", 5, "legendary", "artifact", "creature")
	ee := &Permanent{
		Card:       manaCostOfLandCard(t, "Engineered Explosives", "{X}", 0, "artifact"),
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(),
		Counters: map[string]int{}, Flags: map[string]int{},
	}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, ee)
	if animateTargetArtifactByManaValue(gs, karn) {
		t.Fatal("Karn animated Engineered Explosives (mana value 0) as if its mana value were its {2} activation cost")
	}
	if ee.IsCreature() {
		t.Fatal("Engineered Explosives became a creature")
	}
}
