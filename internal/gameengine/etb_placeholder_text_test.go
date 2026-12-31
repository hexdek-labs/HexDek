package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// The enter-trigger doubler / stopper statics are read from their text,
// but these cards export them as "<per-card:...>" placeholders, so neither
// applied: Elesh Norn, Mother of Machines let an opponent's Soul Warden
// trigger and did not double Wood Elves. The printed text now comes from
// AST.OracleText. Rows are verbatim; four seats.
const etbPlaceholderRows = `{"name": "Elesh Norn, Mother of Machines", "oracle_text": "Vigilance\nIf a permanent entering causes a triggered ability of a permanent you control to trigger, that ability triggers an additional time.\nPermanents entering don't cause abilities of permanents your opponents control to trigger.", "type_line": "Legendary Creature — Phyrexian Praetor", "mana_cost": "{4}{W}", "cmc": 5.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Elesh Norn, Mother of Machines", "abilities": [{"__ast_type__": "Keyword", "name": "vigilance", "args": [], "raw": "Vigilance"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["elesh_norn_mom_etb_triggers_extra"], "layer": null}, "raw": "<per-card:elesh_norn_mom_etb_triggers_extra>"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["elesh_norn_mom_opp_etb_no_trigger"], "layer": null}, "raw": "<per-card:elesh_norn_mom_opp_etb_no_trigger>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Wood Elves", "oracle_text": "When this creature enters, search your library for a Forest card, put that card onto the battlefield, then shuffle.", "type_line": "Creature — Elf Scout", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Wood Elves", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "forest_card", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "battlefield", "count": 1, "optional": false, "shuffle_after": true, "reveal": false, "rest": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, search your library for a forest card, put that card onto the battlefield, then shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Soul Warden", "oracle_text": "Whenever another creature enters, you gain 1 life.", "type_line": "Creature — Human Cleric", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Soul Warden", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "another_creature_enters", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever another creature enters, you gain 1 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Virtue of Knowledge // Vantress Visions", "oracle_text": "If a permanent entering causes a triggered ability of a permanent you control to trigger, that ability triggers an additional time.\nCopy target activated or triggered ability you control. You may choose new targets for the copy.", "type_line": "Enchantment // Instant — Adventure", "mana_cost": "{4}{U} // {1}{U}", "cmc": 5.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Virtue of Knowledge // Vantress Visions", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["virtue_knowledge_dfc_adventure"], "layer": null}, "raw": "<per-card:virtue_knowledge_dfc_adventure>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func etbPlaceholderGame(t *testing.T, permission string) (*GameState, *astload.Corpus) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(etbPlaceholderRows))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(603)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	for i := range gs.Seats {
		gs.Seats[i].Life = 40
	}
	ast, ok := c.Get(permission)
	if !ok {
		t.Fatalf("fixture missing %q", permission)
	}
	p := addBattlefieldWithAST(gs, 0, permission, 4, 7, ast, "creature")
	RegisterReplacementsForPermanent(gs, p)
	wardenAST, _ := c.Get("Soul Warden")
	w := addBattlefieldWithAST(gs, 1, "Soul Warden", 1, 1, wardenAST, "creature")
	RegisterReplacementsForPermanent(gs, w)
	for i := 0; i < 4; i++ {
		gs.Seats[0].Library = append(gs.Seats[0].Library, &Card{Name: "Forest", Owner: 0, Types: []string{"land", "basic", "forest"}})
	}
	ast2, _ := c.Get("Wood Elves")
	card := &Card{Name: "Wood Elves", Owner: 0, BasePower: 1, BaseToughness: 1, Types: []string{"creature", "elf"}, AST: ast2}
	if resolvePermanentSpellETB(gs, &StackItem{ID: 71, Controller: 0, Kind: "creature", Card: card}) == nil {
		t.Fatal("Wood Elves did not enter")
	}
	DrainStack(gs)
	return gs, c
}

func etbPlaceholderForests(gs *GameState) int {
	n := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card.Name == "Forest" {
			n++
		}
	}
	return n
}

func TestETBPlaceholder_EleshNornMotherOfMachines(t *testing.T) {
	gs, _ := etbPlaceholderGame(t, "Elesh Norn, Mother of Machines")
	if n := etbPlaceholderForests(gs); n != 2 {
		t.Fatalf("Wood Elves' enter trigger triggers an additional time: %d Forests, want 2", n)
	}
	if gs.Seats[1].Life != 40 {
		t.Fatalf("an opponent's Soul Warden does not trigger: life %d", gs.Seats[1].Life)
	}
}

// Sibling (not on the benchmark): Virtue of Knowledge doubles, and has no
// stopper, so the opponent's Soul Warden still triggers.
func TestETBPlaceholder_VirtueOfKnowledge(t *testing.T) {
	gs, _ := etbPlaceholderGame(t, "Virtue of Knowledge // Vantress Visions")
	if n := etbPlaceholderForests(gs); n != 2 {
		t.Fatalf("Virtue of Knowledge doubles Wood Elves: %d Forests, want 2", n)
	}
	if gs.Seats[1].Life != 41 {
		t.Fatalf("Soul Warden still triggers: life %d", gs.Seats[1].Life)
	}
}
