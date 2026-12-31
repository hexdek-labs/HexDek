package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "When you cycle this card, ..." triggers from the graveyard the card was
// discarded to (CR 702.29c); the cycling path only scanned the battlefield,
// so ~50 such abilities never fired. Shark Typhoon's "Cycling {X}{1}{U}"
// could not be activated at all ({X} was not a supported cost). Rows are
// verbatim export entries.
const selfCycleRows = `{"name": "Shark Typhoon", "oracle_text": "Whenever you cast a noncreature spell, create an X/X blue Shark creature token with flying, where X is that spell's mana value.\nCycling {X}{1}{U} ({X}{1}{U}, Discard this card: Draw a card.)\nWhen you cycle this card, create an X/X blue Shark creature token with flying.", "type_line": "Enchantment", "mana_cost": "{5}{U}", "cmc": 6.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Shark Typhoon", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["create an x/x blue shark creature token with flying, where x is that spell's mana value"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast a noncreature spell, create an x/x blue shark creature token with flying, where x is that spell's mana value"}, {"__ast_type__": "Keyword", "name": "cycling", "args": ["{x}{1}{u}"], "raw": "cycling {x}{1}{u}"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cycle", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "cast_trigger_tail", "args": ["this card, create an x/x blue shark creature token with flying"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when you cycle this card, create an x/x blue shark creature token with flying"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Stir the Sands", "oracle_text": "Create three 2/2 black Zombie creature tokens.\nCycling {3}{B} ({3}{B}, Discard this card: Draw a card.)\nWhen you cycle this card, create a 2/2 black Zombie creature token.", "type_line": "Sorcery", "mana_cost": "{4}{B}{B}", "cmc": 6.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Stir the Sands", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CreateToken", "kind": "create_token", "count": 3, "pt": [2, 2], "types": ["black", "zombie"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}], "layer": null}, "raw": "create three 2/2 black zombie creature tokens"}, {"__ast_type__": "Keyword", "name": "cycling", "args": ["{3}{b}"], "raw": "cycling {3}{b}"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cycle", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "cast_trigger_tail", "args": ["this card, create a 2/2 black zombie creature token"], "layer": null}, "intervening_if": null, "raw": "when you cycle this card, create a 2/2 black zombie creature token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func selfCycleGame(t *testing.T, name string) (*GameState, *Card) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(selfCycleRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(29)), nil)
	gs.Active, gs.Phase, gs.Step = 1, "main", "precombat_main"
	c := &Card{Name: name, Owner: 1, AST: ast}
	gs.Seats[1].Hand = append(gs.Seats[1].Hand, c)
	for i := 0; i < 3; i++ {
		gs.Seats[1].Library = append(gs.Seats[1].Library, &Card{Name: "Wastes", Owner: 1, Types: []string{"basic", "land"}})
	}
	return gs, c
}

func tokensNamed(gs *GameState, seat int, sub string) []*Permanent {
	var out []*Permanent
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.Card != nil && strings.Contains(strings.ToLower(p.Card.Name), sub) {
			out = append(out, p)
		}
	}
	return out
}

func TestSelfCycle_SharkTyphoonXShark(t *testing.T) {
	gs, shark := selfCycleGame(t, "Shark Typhoon")
	AddMana(gs, gs.Seats[1], "U", 5, "probe")
	if err := ActivateCyclingX(gs, 1, shark, 3); err != nil {
		t.Fatalf("cycle Shark Typhoon for X=3: %v", err)
	}
	for len(gs.Stack) > 0 {
		ResolveStackTop(gs)
	}
	StateBasedActions(gs)
	sharks := tokensNamed(gs, 1, "shark")
	if len(sharks) != 1 {
		t.Fatalf("cycling for X=3 should make one Shark, got %d", len(sharks))
	}
	if p, tt := gs.PowerOf(sharks[0]), gs.ToughnessOf(sharks[0]); p != 3 || tt != 3 || !gs.HasKeywordOf(sharks[0], "flying") {
		t.Fatalf("the Shark should be a 3/3 flier, got %d/%d", p, tt)
	}
	if len(gs.Seats[1].Hand) != 1 || EnsureTypedPool(gs.Seats[1]).Total() != 0 {
		t.Fatalf("cycling draws one card and spends all five mana, hand=%d pool=%d",
			len(gs.Seats[1].Hand), EnsureTypedPool(gs.Seats[1]).Total())
	}
}

// Sibling (not on the benchmark): Stir the Sands' cycle trigger.
func TestSelfCycle_StirTheSandsZombie(t *testing.T) {
	gs, stir := selfCycleGame(t, "Stir the Sands")
	AddMana(gs, gs.Seats[1], "B", 4, "probe")
	if err := ActivateCycling(gs, 1, stir); err != nil {
		t.Fatalf("cycle Stir the Sands: %v", err)
	}
	for len(gs.Stack) > 0 {
		ResolveStackTop(gs)
	}
	if z := tokensNamed(gs, 1, "zombie"); len(z) != 1 {
		t.Fatalf("cycling Stir the Sands should make one Zombie, got %d", len(z))
	}
}
