package per_card

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// A permanent that enters as a copy enters with the copied card's
// abilities, so the copied card's "when this enters" trigger triggers
// (CR 707.5). Mirror Image copying Elvish Visionary draws a card, exactly
// once. Real rows, CastSpell with the registered handlers, four seats.
func TestCopyEntersTrigger_CopiedCardsETBFires(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(copyETBRows))
	if err != nil {
		t.Fatal(err)
	}
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(89)), nil)
	gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 6, "main", "precombat_main"
	for i := 0; i < 10; i++ {
		gs.Seats[0].Library = append(gs.Seats[0].Library, &gameengine.Card{Name: "Forest", Owner: 0, Types: []string{"basic", "land", "forest"}})
	}
	evAST, _ := corpus.Get("Elvish Visionary")
	elf := &gameengine.Card{Name: "Elvish Visionary", AST: evAST, Owner: 0, Types: []string{"creature", "elf", "shaman"}, BasePower: 1, BaseToughness: 1}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, &gameengine.Permanent{Card: elf, Controller: 0, Owner: 0,
		Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}})
	miAST, _ := corpus.Get("Mirror Image")
	mi := &gameengine.Card{Name: "Mirror Image", AST: miAST, Owner: 0, Types: []string{"creature", "shapeshifter"}, ManaCostString: "{2}{U}", CMC: 3}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, mi)
	gameengine.AddMana(gs, gs.Seats[0], "U", 3, "probe")
	hand := len(gs.Seats[0].Hand) - 1
	if err := gameengine.CastSpell(gs, 0, mi, nil); err != nil {
		t.Fatalf("Mirror Image: %v", err)
	}
	gameengine.DrainStack(gs)
	copied := false
	for _, p := range gs.Seats[0].Battlefield {
		if p.OriginalCard == mi && p.Card.DisplayName() == "Elvish Visionary" {
			copied = true
		}
	}
	if !copied {
		t.Fatalf("Mirror Image did not enter as a copy of Elvish Visionary — fixture broken")
	}
	if got := len(gs.Seats[0].Hand) - hand; got != 1 {
		t.Errorf("the copy's \"when this enters, draw a card\" drew %d cards, want 1", got)
	}
}

const copyETBRows = `{"name": "Mirror Image", "oracle_text": "You may have this creature enter as a copy of a creature you control.", "type_line": "Creature — Shapeshifter", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Mirror Image", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "etb_may_copy", "args": ["a creature you control"], "layer": null}, "raw": "you may have this creature enter as a copy of a creature you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Elvish Visionary", "oracle_text": "When this creature enters, draw a card.", "type_line": "Creature — Elf Shaman", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Elvish Visionary", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
