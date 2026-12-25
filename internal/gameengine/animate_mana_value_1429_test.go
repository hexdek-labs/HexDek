package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1429: "Target noncreature artifact becomes an artifact creature with
// power and toughness each equal to its mana value until end of turn"
// (Sydri, Galvanic Genius; Karn's Touch) exports as becomes_creature_subject
// with no P/T, which resolveBecomesCreatureSubject only handled for
// self-animations with a printed N/M, so it was a parser gap that did
// nothing. Rows are verbatim prod ast_dataset.jsonl entries.
const animateMVRows = `
{"name": "Sydri, Galvanic Genius", "oracle_text": "{U}: Target noncreature artifact becomes an artifact creature with power and toughness each equal to its mana value until end of turn.\n{W}{B}: Target artifact creature gains deathtouch and lifelink until end of turn.", "type_line": "Legendary Creature — Human Artificer", "mana_cost": "{W}{U}{B}", "cmc": 3.0, "colors": ["B", "U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Sydri, Galvanic Genius", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "becomes_creature_subject", "args": [["type", "artifact creature with power and toughness each equal to its mana value"], ["pt", ""]], "layer": null}, "timing_restriction": null, "raw": "{u}: target noncreature artifact becomes an artifact creature with power and toughness each equal to its mana value until end of turn"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "deathtouch and lifelink", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": null, "raw": "{w}{b}: target artifact creature gains deathtouch and lifelink until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Karn's Touch", "oracle_text": "Target noncreature artifact becomes an artifact creature with power and toughness each equal to its mana value until end of turn. (It retains its abilities.)", "type_line": "Instant", "mana_cost": "{U}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Karn's Touch", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "becomes_creature_subject", "args": [["type", "artifact creature with power and toughness each equal to its mana value"], ["pt", ""]], "layer": null}], "layer": null}, "raw": "target noncreature artifact becomes an artifact creature with power and toughness each equal to its mana value until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func animateMVGame(t *testing.T) (*GameState, *Permanent, *Permanent) {
	t.Helper()
	gs := NewGameState(2, rand.New(rand.NewSource(8)), nil)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	solRing := addCreature(gs, 0, "Sol Ring", 0, 0)
	solRing.Card.Types = []string{"artifact"}
	solRing.Card.CMC = 1
	stone := addCreature(gs, 0, "Mind Stone", 0, 0)
	stone.Card.Types = []string{"artifact"}
	stone.Card.CMC = 2
	return gs, solRing, stone
}

func animateMVAST(t *testing.T, name string) *Card {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(animateMVRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no AST row for %q", name)
	}
	return &Card{Name: name, AST: ast, Owner: 0}
}

func TestAnimateByManaValue_SydriAnimatesAnArtifact(t *testing.T) {
	gs, solRing, stone := animateMVGame(t)
	sydri := addCreature(gs, 0, "Sydri, Galvanic Genius", 2, 2)
	sydri.Card.AST = animateMVAST(t, "Sydri, Galvanic Genius").AST
	sydri.SummoningSick = false
	gs.Seats[0].ManaPool = 1
	EnsureTypedPool(gs.Seats[0])
	gs.Seats[0].Mana.U = 1
	if err := ActivateAbility(gs, 0, sydri, 0, nil); err != nil {
		t.Fatalf("activation refused: %v", err)
	}
	DrainStack(gs)
	if !stone.IsCreature() {
		t.Fatal("Mind Stone is not a creature after Sydri's {U} ability")
	}
	if p, th := gs.PowerOf(stone), gs.ToughnessOf(stone); p != 2 || th != 2 {
		t.Fatalf("Mind Stone is %d/%d, want 2/2 (its mana value)", p, th)
	}
	if solRing.IsCreature() {
		t.Fatal("Sol Ring was animated too")
	}
	if sydri.Flags["parser_gap"] != 0 {
		t.Fatalf("parser_gap=%d", sydri.Flags["parser_gap"])
	}
}

func TestAnimateByManaValue_KarnsTouch(t *testing.T) {
	gs, _, stone := animateMVGame(t)
	card := animateMVAST(t, "Karn's Touch")
	card.Types = []string{"instant"}
	eff := collectSpellEffect(card)
	if eff == nil {
		t.Fatal("Karn's Touch has no spell body")
	}
	ResolveEffect(gs, &Permanent{Card: card, Controller: 0, Owner: 0, Flags: map[string]int{}}, eff)
	if !stone.IsCreature() || gs.PowerOf(stone) != 2 {
		t.Fatalf("Mind Stone creature=%v power=%d after Karn's Touch, want a 2/2", stone.IsCreature(), gs.PowerOf(stone))
	}
}
