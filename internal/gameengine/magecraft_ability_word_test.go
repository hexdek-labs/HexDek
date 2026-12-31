package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Magecraft — Whenever you cast or copy an instant or sorcery spell, …"
// exports as an ability_word static wrapping the Triggered node. The
// magecraft dispatcher only knew a Keyword form and per-card handlers, so a
// magecraft card without a handler did nothing, and even Archmage
// Emeritus's handler was never reached. Rows are verbatim export entries.
const magecraftRows = `{"name": "Archmage Emeritus", "oracle_text": "Magecraft — Whenever you cast or copy an instant or sorcery spell, draw a card.", "type_line": "Creature — Human Wizard", "mana_cost": "{2}{U}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Archmage Emeritus", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["magecraft", "triggered", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_any", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["or copy an instant or sorcery spell, draw a card"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast or copy an instant or sorcery spell, draw a card"}], "layer": null}, "raw": "magecraft - whenever you cast or copy an instant or sorcery spell, draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Clever Lumimancer", "oracle_text": "Magecraft — Whenever you cast or copy an instant or sorcery spell, this creature gets +2/+2 until end of turn.", "type_line": "Creature — Human Wizard", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Clever Lumimancer", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["magecraft", "triggered", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_any", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Buff", "kind": "buff", "power": 2, "toughness": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "intervening_if": null, "raw": "whenever you cast or copy an instant or sorcery spell, this creature gets +2/+2 until end of turn"}], "layer": null}, "raw": "magecraft - whenever you cast or copy an instant or sorcery spell, this creature gets +2/+2 until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func magecraftPerm(t *testing.T, gs *GameState, seat int, name string, pow, tough int) *Permanent {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(magecraftRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return addBattlefieldWithAST(gs, seat, name, pow, tough, ast, "creature")
}

func magecraftGame() *GameState {
	gs := NewGameState(4, rand.New(rand.NewSource(207)), nil)
	gs.Active, gs.Phase, gs.Step = 1, "main", "precombat_main"
	for i := 0; i < 5; i++ {
		gs.Seats[1].Library = append(gs.Seats[1].Library, &Card{Name: "Island", Owner: 1, Types: []string{"land"}})
	}
	return gs
}

func castBlankInstant(t *testing.T, gs *GameState, seat int) {
	t.Helper()
	c := &Card{Name: "Blank Instant", Owner: seat, Types: []string{"instant"}}
	gs.Seats[seat].Hand = append(gs.Seats[seat].Hand, c)
	if err := CastSpell(gs, seat, c, nil); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}
	DrainStack(gs)
}

func TestMagecraft_ArchmageEmeritusDraws(t *testing.T) {
	gs := magecraftGame()
	magecraftPerm(t, gs, 1, "Archmage Emeritus", 2, 2)
	castBlankInstant(t, gs, 1)
	if n := len(gs.Seats[1].Hand); n != 1 {
		t.Fatalf("Archmage Emeritus should draw a card for the instant; hand=%d", n)
	}
	// An opponent's instant does not trigger it.
	castBlankInstant(t, gs, 2)
	if n := len(gs.Seats[1].Hand); n != 1 {
		t.Fatalf("an opponent's instant must not trigger magecraft; hand=%d", n)
	}
}

// Sibling (not on the benchmark): Clever Lumimancer's magecraft pump.
func TestMagecraft_CleverLumimancerPumps(t *testing.T) {
	gs := magecraftGame()
	lumi := magecraftPerm(t, gs, 1, "Clever Lumimancer", 0, 1)
	castBlankInstant(t, gs, 1)
	if gs.PowerOf(lumi) != 2 || gs.ToughnessOf(lumi) != 3 {
		t.Fatalf("Clever Lumimancer should be 2/3 after an instant, got %d/%d", gs.PowerOf(lumi), gs.ToughnessOf(lumi))
	}
}
