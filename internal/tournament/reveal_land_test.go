package tournament

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// "As this land enters, you may reveal an Island or Swamp card from your
// hand. If you don't, this land enters tapped." The land play read "this
// land enters tapped" as unconditional. Rows are verbatim; four seats.
const revealLandRows = `{"name": "Choked Estuary", "oracle_text": "As this land enters, you may reveal an Island or Swamp card from your hand. If you don't, this land enters tapped.\n{T}: Add {U} or {B}.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Choked Estuary", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "paid_optional_cost", "args": ["reveal an island or swamp card from your hand"]}, "body": {"__ast_type__": "Reveal", "kind": "reveal", "source": "your_hand", "count": 1, "actor": "controller"}, "else_body": {"__ast_type__": "Replacement", "kind": "replacement", "trigger_event": "self_etb", "replacement": {"__ast_type__": "Replacement", "kind": "replacement", "trigger_event": "self_etb", "replacement": {"__ast_type__": "Modification", "kind": "enters_tapped", "args": [], "layer": null}}}}, "intervening_if": null, "timing_restriction": null, "raw": "as this land enters, you may reveal an island or swamp card from your hand. if you don't, this land enters tapped"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{U}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{B}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}], "pick": 1, "or_more": false}, "timing_restriction": null, "raw": "{t}: add {u} or {b}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Gilt-Leaf Palace", "oracle_text": "As this land enters, you may reveal an Elf card from your hand. If you don't, this land enters tapped.\n{T}: Add {B} or {G}.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Gilt-Leaf Palace", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "paid_optional_cost", "args": ["reveal an elf card from your hand"]}, "body": {"__ast_type__": "Reveal", "kind": "reveal", "source": "your_hand", "count": 1, "actor": "controller"}, "else_body": {"__ast_type__": "Replacement", "kind": "replacement", "trigger_event": "self_etb", "replacement": {"__ast_type__": "Replacement", "kind": "replacement", "trigger_event": "self_etb", "replacement": {"__ast_type__": "Modification", "kind": "enters_tapped", "args": [], "layer": null}}}}, "intervening_if": null, "raw": "as this land enters, you may reveal an elf card from your hand. if you don't, this land enters tapped"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{B}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{G}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}], "pick": 1, "or_more": false}, "timing_restriction": null, "raw": "{t}: add {b} or {g}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func revealLandPlay(t *testing.T, land string, hand ...*gameengine.Card) *gameengine.Permanent {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(revealLandRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(land)
	if !ok {
		t.Fatalf("fixture missing %q", land)
	}
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(305)), nil)
	gs.Active, gs.Phase, gs.Step = 1, "main", "precombat_main"
	c := &gameengine.Card{Name: land, Owner: 1, AST: ast, Types: []string{"land"}}
	gs.Seats[1].Hand = append(append(gs.Seats[1].Hand, hand...), c)
	if !PlayLandFromHand(gs, 1, c) {
		t.Fatalf("play %s refused", land)
	}
	for _, p := range gs.Seats[1].Battlefield {
		if p.Card == c {
			return p
		}
	}
	t.Fatalf("%s not on the battlefield", land)
	return nil
}

func TestRevealLand_ChokedEstuary(t *testing.T) {
	island := &gameengine.Card{Name: "Island", Owner: 1, Types: []string{"basic", "land", "island"}}
	if p := revealLandPlay(t, "Choked Estuary", island); p.Tapped {
		t.Fatal("revealing an Island: Choked Estuary enters untapped")
	}
	forest := &gameengine.Card{Name: "Forest", Owner: 1, Types: []string{"basic", "land", "forest"}}
	if p := revealLandPlay(t, "Choked Estuary", forest); !p.Tapped {
		t.Fatal("nothing to reveal: Choked Estuary enters tapped")
	}
}

// Sibling (not on the benchmark): Gilt-Leaf Palace reveals an Elf.
func TestRevealLand_GiltLeafPalace(t *testing.T) {
	elf := &gameengine.Card{Name: "Llanowar Elves", Owner: 1, Types: []string{"creature", "elf", "druid"}}
	if p := revealLandPlay(t, "Gilt-Leaf Palace", elf); p.Tapped {
		t.Fatal("revealing an Elf: Gilt-Leaf Palace enters untapped")
	}
	if p := revealLandPlay(t, "Gilt-Leaf Palace"); !p.Tapped {
		t.Fatal("no Elf: Gilt-Leaf Palace enters tapped")
	}
}
