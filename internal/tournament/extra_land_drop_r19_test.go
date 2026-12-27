package tournament

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// Tape r19 g1803: Cyclonic Rift bounced Aesi, Tyrant of Gyre Strait (T30)
// and its controller still played two lands on T31 and T35. "You may play
// an additional land on each of your turns" is a static ability; the
// per_card ETB stamped a seat counter nothing took back, while Exploration,
// Azusa, Oracle of Mul Daya and the rest granted nothing at all. 4 seats;
// rows are verbatim prod ast_dataset.jsonl.

func extraLandGame(t *testing.T) (*gameengine.GameState, *astload.Corpus) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(extraLandRows))
	if err != nil {
		t.Fatal(err)
	}
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(19)), nil)
	for i, s := range gs.Seats {
		s.Hat = &hat.GreedyHat{}
		s.Library = []*gameengine.Card{{Name: "Library Card", Owner: i}}
	}
	gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 31, "main", "precombat_main"
	return gs, corpus
}

func extraLandPerm(t *testing.T, gs *gameengine.GameState, corpus *astload.Corpus, name string, types ...string) *gameengine.Permanent {
	t.Helper()
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no row %q", name)
	}
	p := &gameengine.Permanent{Card: &gameengine.Card{Name: name, AST: ast, Owner: 0, Types: types, BasePower: 2, BaseToughness: 2},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, p)
	gameengine.InvokeETBHook(gs, p)
	return p
}

func TestExtraLandDropR19_AesiEndsWhenBounced(t *testing.T) {
	gs, corpus := extraLandGame(t)
	aesi := extraLandPerm(t, gs, corpus, "Aesi, Tyrant of Gyre Strait", "legendary", "creature")
	if got := landDropAllowance(gs, 0); got != 2 {
		t.Fatalf("with Aesi on the battlefield: %d land plays, want 2", got)
	}
	gameengine.BouncePermanent(gs, aesi, nil, "hand")
	if got := landDropAllowance(gs, 0); got != 1 {
		t.Fatalf("after Aesi was returned to hand: %d land plays, want 1 (tape: kept playing two)", got)
	}
}

// A second entry (flicker) doesn't stack a second extra land play.
func TestExtraLandDropR19_AesiFlickerDoesNotStack(t *testing.T) {
	gs, corpus := extraLandGame(t)
	aesi := extraLandPerm(t, gs, corpus, "Aesi, Tyrant of Gyre Strait", "legendary", "creature")
	gameengine.InvokeETBHook(gs, aesi)
	if got := landDropAllowance(gs, 0); got != 2 {
		t.Fatalf("Aesi entered twice: %d land plays, want 2", got)
	}
}

func TestExtraLandDropR19_StaticGranters(t *testing.T) {
	for _, tc := range []struct {
		name  string
		types []string
		want  int
	}{
		{"Exploration", []string{"enchantment"}, 2},
		{"Oracle of Mul Daya", []string{"creature"}, 2},
		{"Azusa, Lost but Seeking", []string{"legendary", "creature"}, 3},
	} {
		gs, corpus := extraLandGame(t)
		extraLandPerm(t, gs, corpus, tc.name, tc.types...)
		if got := landDropAllowance(gs, 0); got != tc.want {
			t.Errorf("%s: %d land plays, want %d", tc.name, got, tc.want)
		}
		// Only its controller's land plays.
		if got := landDropAllowance(gs, 1); got != 1 {
			t.Errorf("%s gave an opponent %d land plays", tc.name, got)
		}
	}
}

const extraLandRows = `{"name": "Exploration", "oracle_text": "You may play an additional land on each of your turns.", "type_line": "Enchantment", "mana_cost": "{G}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Exploration", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "extra_land_per_turn", "args": [1], "layer": null}], "layer": null}, "raw": "you may play an additional land on each of your turns"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Aesi, Tyrant of Gyre Strait", "oracle_text": "You may play an additional land on each of your turns.\nLandfall — Whenever a land you control enters, you may draw a card.", "type_line": "Legendary Creature — Serpent", "mana_cost": "{4}{G}{U}", "cmc": 6.0, "colors": ["G", "U"], "ast": {"__ast_type__": "CardAST", "name": "Aesi, Tyrant of Gyre Strait", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "extra_land_per_turn", "args": [1], "layer": null}], "layer": null}, "raw": "you may play an additional land on each of your turns"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["landfall", "triggered", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "tribe_you_control_etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a land you control enters, you may draw a card"}], "layer": null}, "raw": "landfall - whenever a land you control enters, you may draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Azusa, Lost but Seeking", "oracle_text": "You may play two additional lands on each of your turns.", "type_line": "Legendary Creature — Human Monk", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Azusa, Lost but Seeking", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "extra_land_typed", "args": [2], "layer": null}], "layer": null}, "raw": "you may play two additional lands on each of your turns"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Oracle of Mul Daya", "oracle_text": "You may play an additional land on each of your turns.\nPlay with the top card of your library revealed.\nYou may play lands from the top of your library.", "type_line": "Creature — Elf Shaman", "mana_cost": "{3}{G}", "cmc": 4.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Oracle of Mul Daya", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "extra_land_per_turn", "args": [1], "layer": null}], "layer": null}, "raw": "you may play an additional land on each of your turns"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "top_card_revealed", "args": [], "layer": null}, "raw": "play with the top card of your library revealed"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "play_from_top", "args": ["you may play lands from the top of your library"], "layer": null}, "raw": "you may play lands from the top of your library"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
