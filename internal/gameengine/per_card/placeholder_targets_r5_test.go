package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape review r5 (#1465 pattern 2): placeholder-AST cards' targets live
// only in their oracle text, so the engine saw none — The Black Gate and
// Minas Morgul were activated with no creature anywhere, and Reality Shift
// was cast with no target announced, so its handler failed with creatures
// on the battlefield. Rows are the verbatim prod ast_dataset.jsonl entries.
const placeholderTargetRows = `
{"name": "The Black Gate", "oracle_text": "As The Black Gate enters, you may pay 3 life. If you don't, it enters tapped.\n{T}: Add {B}.\n{1}{B}, {T}: Choose a player with the most life or tied for most life. Target creature can't be blocked by creatures that player controls this turn.", "type_line": "Legendary Land — Gate", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "The Black Gate", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["black_gate_etb_pay_3_life_or_tapped"], "layer": null}, "raw": "<per-card:black_gate_etb_pay_3_life_or_tapped>"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{B}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{T}: Add {B}."}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["{1}{B}"]}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["<per-card:black_gate_creature_unblockable_by_richest>"], "layer": null}, "timing_restriction": null, "raw": "<per-card:black_gate_creature_unblockable_by_richest>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Reality Shift", "oracle_text": "Exile target creature. Its controller manifests the top card of their library. (That player puts the top card of their library onto the battlefield face down as a 2/2 creature. If it's a creature card, it can be turned face up any time for its mana cost.)", "type_line": "Instant", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Reality Shift", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["reality_shift_exile_target_creature"], "layer": null}, "raw": "<per-card:reality_shift_exile_target_creature>"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["reality_shift_controller_manifests_top"], "layer": null}, "raw": "<per-card:reality_shift_controller_manifests_top>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Minas Morgul, Dark Fortress", "oracle_text": "Minas Morgul enters tapped.\n{T}: Add {B}.\n{3}{B}, {T}: Put a shadow counter on target creature. For as long as that creature has a shadow counter on it, it's a Wraith in addition to its other types. (A creature with shadow can block or be blocked by only creatures with shadow.)", "type_line": "Legendary Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Minas Morgul, Dark Fortress", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["minas_morgul_etb_tapped"], "layer": null}, "raw": "<per-card:minas_morgul_etb_tapped>"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{B}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{T}: Add {B}."}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["{3}{B}"]}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["<per-card:minas_morgul_shadow_counter_target>"], "layer": null}, "timing_restriction": null, "raw": "<per-card:minas_morgul_shadow_counter_target>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func placeholderTargetAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(placeholderTargetRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no AST row for %s", name)
	}
	return ast
}

func realityShiftCard(t *testing.T) *gameengine.Card {
	return &gameengine.Card{Name: "Reality Shift", Owner: 0, Types: []string{"instant"},
		CMC: 2, Colors: []string{"U"}, ManaCostString: "{1}{U}", AST: placeholderTargetAST(t, "Reality Shift")}
}

func TestPlaceholderTargets_RealityShiftNeedsACreature(t *testing.T) {
	gs := newGame(t, 2)
	spell := realityShiftCard(t)
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, spell)
	gameengine.AddMana(gs, gs.Seats[0], "U", 2, "probe")
	if err := gameengine.CastSpell(gs, 0, spell, nil); err == nil {
		t.Fatal("Reality Shift was cast with no creature on the battlefield")
	}
}

func TestPlaceholderTargets_RealityShiftExilesItsAnnouncedTarget(t *testing.T) {
	gs := newGame(t, 2)
	addLibrary(gs, 1, "Top Card")
	victim := addPerm(gs, 1, "Serra Angel", "creature")
	victim.Card.BasePower, victim.Card.BaseToughness = 4, 4
	spell := realityShiftCard(t)
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, spell)
	gameengine.AddMana(gs, gs.Seats[0], "U", 2, "probe")
	if err := gameengine.CastSpell(gs, 0, spell, nil); err != nil {
		t.Fatalf("cast Reality Shift: %v", err)
	}
	gameengine.DrainStack(gs)
	for _, p := range gs.Seats[1].Battlefield {
		if p == victim {
			t.Fatal("Reality Shift did not exile the opponent's creature")
		}
	}
}

func TestPlaceholderTargets_BlackGateAndMinasMorgulNeedACreature(t *testing.T) {
	for _, name := range []string{"The Black Gate", "Minas Morgul, Dark Fortress"} {
		gs := newGame(t, 2)
		land := addPerm(gs, 0, name, "legendary", "land")
		land.Card.AST = placeholderTargetAST(t, name)
		idx := -1
		for i, ab := range land.Card.AST.Abilities {
			if a, ok := ab.(*gameast.Activated); ok && strings.HasPrefix(a.Raw, "<") {
				idx = i
			}
		}
		if idx < 0 {
			t.Fatalf("%s: no placeholder activated ability", name)
		}
		if gameengine.ActivationTargetsAvailable(gs, 0, land, idx) {
			t.Fatalf("%s: activation offered with no creature on the battlefield", name)
		}
		gameengine.AddMana(gs, gs.Seats[0], "B", 4, "probe")
		if err := gameengine.ActivateAbility(gs, 0, land, idx, nil); err == nil {
			t.Fatalf("%s: activated with no creature on the battlefield", name)
		}
		addPerm(gs, 0, "Grizzly Bears", "creature").Card.BaseToughness = 2
		if !gameengine.ActivationTargetsAvailable(gs, 0, land, idx) {
			t.Fatalf("%s: activation not offered with a creature on the battlefield", name)
		}
	}
}
