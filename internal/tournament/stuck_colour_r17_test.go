package tournament

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// Tape r17: a dual-colour land always made the first colour of its pair
// when the float pass reached it, before the single-colour lands had made
// theirs. A Forest under Urborg made {B} (Sin, {4}{B}{G}{U}, uncast for 8
// turns, g1604) and Vault of Champions made {W} (Queen Marchesa,
// {1}{R}{W}{B}, never cast, g1605). The hat logged "CMDR-CAST
// decision=cast" every turn and nothing happened. A real main phase in a
// 4-seat commander game; rows are verbatim prod ast_dataset.jsonl.

type stuckLand struct {
	name  string
	seat  int
	types []string
}

func stuckColourGame(t *testing.T, lands []stuckLand, cmdrCost string) *gameengine.GameState {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(stuckColourRows)))
	if err != nil {
		t.Fatal(err)
	}
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(17)), nil)
	gs.EventPolicy = gameengine.EventLogFull
	gs.CommanderFormat = true
	gs.Active, gs.Turn = 0, 9
	gs.Phase, gs.Step = "main", "precombat_main"
	for i, s := range gs.Seats {
		s.Hat = &hat.GreedyHat{}
		s.Library = []*gameengine.Card{{Name: "Library Card", Owner: i}}
	}
	for _, l := range lands {
		c := &gameengine.Card{Name: l.name, Owner: l.seat, Types: l.types, TypeLine: strings.Join(l.types, " ")}
		if ast, ok := corpus.Get(l.name); ok {
			c.AST = ast
		}
		p := &gameengine.Permanent{Card: c, Controller: l.seat, Owner: l.seat, Timestamp: gs.NextTimestamp(),
			Counters: map[string]int{}, Flags: map[string]int{}}
		gs.Seats[l.seat].Battlefield = append(gs.Seats[l.seat].Battlefield, p)
		gameengine.RegisterContinuousEffectsForPermanent(gs, p)
	}
	gs.InvalidateCharacteristicsCache()
	cmdr := &gameengine.Card{Name: "Test Commander", Owner: 0, Types: []string{"legendary", "creature", "human"},
		TypeLine: "Legendary Creature — Human", BasePower: 2, BaseToughness: 2,
		CMC: strings.Count(cmdrCost, "{"), ManaCostString: cmdrCost}
	gs.Seats[0].CommandZone = []*gameengine.Card{cmdr}
	gs.Seats[0].CommanderNames = []string{"Test Commander"}
	runMainPhase(gs, 0, true)
	return gs
}

func commanderOnBattlefield(gs *gameengine.GameState) bool {
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card != nil && p.Card.Name == "Test Commander" {
			return true
		}
	}
	return false
}

func TestStuckColour_ForestUnderUrborgStillMakesGreen(t *testing.T) {
	gs := stuckColourGame(t, []stuckLand{
		{"Forest", 0, []string{"basic", "land", "forest"}},
		{"Island", 0, []string{"basic", "land", "island"}},
		{"Swamp", 0, []string{"basic", "land", "swamp"}},
		{"Urborg, Tomb of Yawgmoth", 1, []string{"legendary", "land"}},
	}, "{B}{G}{U}")
	if !commanderOnBattlefield(gs) {
		t.Fatal("{B}{G}{U} commander not cast from Forest + Island + Swamp under an opponent's Urborg")
	}
}

func TestStuckColour_VaultOfChampionsMakesBlack(t *testing.T) {
	gs := stuckColourGame(t, []stuckLand{
		{"Vault of Champions", 0, []string{"land"}},
		{"Plains", 0, []string{"basic", "land", "plains"}},
		{"Mountain", 0, []string{"basic", "land", "mountain"}},
	}, "{R}{W}{B}")
	if !commanderOnBattlefield(gs) {
		t.Fatal("{R}{W}{B} commander not cast from Vault of Champions + Plains + Mountain")
	}
}

func TestStuckColour_FailedCommanderCastIsLogged(t *testing.T) {
	gs := stuckColourGame(t, []stuckLand{
		{"Plains", 0, []string{"basic", "land", "plains"}},
		{"Mountain", 0, []string{"basic", "land", "mountain"}},
		{"Mountain", 0, []string{"basic", "land", "mountain"}},
	}, "{R}{W}{B}")
	if commanderOnBattlefield(gs) {
		t.Fatal("cast a {R}{W}{B} commander with no black source")
	}
	for _, e := range gs.EventLog {
		if e.Kind == "commander_cast_failed" {
			return
		}
	}
	t.Error("the refused commander cast left no commander_cast_failed event")
}

const stuckColourRows = `
{"name": "Talisman of Hierarchy", "oracle_text": "{T}: Add {C}.\n{T}: Add {W} or {B}. This artifact deals 1 damage to you.", "type_line": "Artifact", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Talisman of Hierarchy", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{W}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{B}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}], "pick": 1, "or_more": false}, "timing_restriction": null, "raw": "{t}: add {w} or {b}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "painland_tail", "args": [], "layer": null}, "raw": "this artifact deals 1 damage to you"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Urborg, Tomb of Yawgmoth", "oracle_text": "Each land is a Swamp in addition to its other land types.", "type_line": "Legendary Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Urborg, Tomb of Yawgmoth", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["each land is a swamp in addition to its other land types"], "layer": null}, "raw": "each land is a swamp in addition to its other land types"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Vault of Champions", "oracle_text": "This land enters tapped unless you have two or more opponents.\n{T}: Add {W} or {B}.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Vault of Champions", "abilities": [{"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "etb_tapped_unless", "args": ["you have two or more opponents"]}, "modification": {"__ast_type__": "Modification", "kind": "etb_tapped_unless", "args": ["you have two or more opponents"], "layer": null}, "raw": "this land enters tapped unless you have two or more opponents"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{W}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{B}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}], "pick": 1, "or_more": false}, "timing_restriction": null, "raw": "{t}: add {w} or {b}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
