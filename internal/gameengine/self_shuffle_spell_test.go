package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Shuffle <this spell> into its owner's library." The Shuffle effect only
// shuffled a library, so the spell still went to the graveyard (Black
// Sun's Zenith). Rows are verbatim export entries.
const selfShuffleSpellRows = `{"name": "Black Sun's Zenith", "oracle_text": "Put X -1/-1 counters on each creature. Shuffle Black Sun's Zenith into its owner's library.", "type_line": "Sorcery", "mana_cost": "{X}{B}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Black Sun's Zenith", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": "x", "counter_kind": "-1/-1", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "put x -1/-1 counters on each creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Shuffle", "kind": "shuffle", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "shuffle ~ into its owner's library"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Beacon of Destruction", "oracle_text": "Beacon of Destruction deals 5 damage to any target. Shuffle Beacon of Destruction into its owner's library.", "type_line": "Instant", "mana_cost": "{3}{R}{R}", "cmc": 5.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Beacon of Destruction", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": 5, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "~ deals 5 damage to any target"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Shuffle", "kind": "shuffle", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "shuffle ~ into its owner's library"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func selfShuffleSpell(t *testing.T, name string) *Card {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(selfShuffleSpellRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return &Card{Name: name, Owner: 2, Types: []string{"sorcery"}, AST: ast}
}

func selfShuffleGame() *GameState {
	gs := NewGameState(4, rand.New(rand.NewSource(608)), nil)
	gs.Active, gs.Phase, gs.Step = 2, "main", "precombat_main"
	for i := 0; i < 20; i++ {
		gs.Seats[2].Library = append(gs.Seats[2].Library, &Card{Name: "Swamp", Owner: 2, Types: []string{"land"}})
	}
	return gs
}

func TestSelfShuffleSpell_BlackSunsZenith(t *testing.T) {
	gs := selfShuffleGame()
	wurm := addBattlefield(gs, 1, "Craw Wurm", 6, 4, "creature")
	wurm.Counters["+1/+1"] = 1
	bsz := selfShuffleSpell(t, "Black Sun's Zenith")
	PushStackItem(gs, &StackItem{Card: bsz, Controller: 2, Kind: "spell", Effect: collectSpellEffect(bsz), ChosenX: 1})
	ResolveStackTop(gs)
	StateBasedActions(gs)
	if cardIn(gs.Seats[2].Graveyard, bsz) {
		t.Fatalf("Black Sun's Zenith went to the graveyard; it shuffles itself into its owner's library")
	}
	if !cardIn(gs.Seats[2].Library, bsz) || len(gs.Seats[2].Library) != 21 {
		t.Fatalf("Black Sun's Zenith should be in its owner's library (21 cards), got %d", len(gs.Seats[2].Library))
	}
}

// Sibling (not on the benchmark): Beacon of Destruction.
func TestSelfShuffleSpell_BeaconOfDestruction(t *testing.T) {
	gs := selfShuffleGame()
	beacon := selfShuffleSpell(t, "Beacon of Destruction")
	beacon.Types = []string{"instant"}
	PushStackItem(gs, &StackItem{Card: beacon, Controller: 2, Kind: "spell", Effect: collectSpellEffect(beacon),
		Targets: []Target{{Kind: TargetKindSeat, Seat: 3}}})
	ResolveStackTop(gs)
	if gs.Seats[3].Life != 15 {
		t.Fatalf("Beacon should deal 5 to seat 3, life=%d", gs.Seats[3].Life)
	}
	if !cardIn(gs.Seats[2].Library, beacon) || cardIn(gs.Seats[2].Graveyard, beacon) {
		t.Fatalf("Beacon of Destruction should shuffle into its owner's library")
	}
}
