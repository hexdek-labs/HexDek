package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Enter-trigger doublers and stoppers read from their text. Elesh Norn,
// Mother of Machines was a per-card placeholder with no engine handler.
// Elesh Norn and Doorkeeper Thrull rows are from a candidate export; Soul
// Warden and Wood Elves live. 4 seats.
const etbTextRows = `
{"name": "Doorkeeper Thrull", "oracle_text": "Flash\nFlying\nArtifacts and creatures entering don't cause abilities to trigger.", "type_line": "Creature — Thrull", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Doorkeeper Thrull", "abilities": [{"__ast_type__": "Keyword", "name": "flash", "args": [], "raw": "flash"}, {"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["artifacts and creatures entering don't cause abilities to trigger"], "layer": null}, "raw": "artifacts and creatures entering don't cause abilities to trigger"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["doorkeeper_thrull"], "layer": null}, "raw": "<yield:long-tail:doorkeeper_thrull>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Elesh Norn, Mother of Machines", "oracle_text": "Vigilance\nIf a permanent entering causes a triggered ability of a permanent you control to trigger, that ability triggers an additional time.\nPermanents entering don't cause abilities of permanents your opponents control to trigger.", "type_line": "Legendary Creature — Phyrexian Praetor", "mana_cost": "{4}{W}", "cmc": 5.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Elesh Norn, Mother of Machines", "abilities": [{"__ast_type__": "Keyword", "name": "vigilance", "args": [], "raw": "vigilance"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["a permanent entering causes a triggered ability of a permanent you control to trigger", "that ability triggers an additional time"], "layer": null}, "raw": "if a permanent entering causes a triggered ability of a permanent you control to trigger, that ability triggers an additional time"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["permanents entering don't cause abilities of permanents your opponents control to trigger"], "layer": null}, "raw": "permanents entering don't cause abilities of permanents your opponents control to trigger"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Wood Elves", "oracle_text": "When this creature enters, search your library for a Forest card, put that card onto the battlefield, then shuffle.", "type_line": "Creature — Elf Scout", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Wood Elves", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "forest_card", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "battlefield", "count": 1, "optional": false, "shuffle_after": true, "reveal": false, "rest": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, search your library for a forest card, put that card onto the battlefield, then shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Soul Warden", "oracle_text": "Whenever another creature enters, you gain 1 life.", "type_line": "Creature — Human Cleric", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Soul Warden", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "another_creature_enters", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever another creature enters, you gain 1 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func etbTextGame(t *testing.T, permission string, seat int) (*GameState, *astload.Corpus) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(etbTextRows)))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(139)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	ast, _ := c.Get(permission)
	p := addBattlefieldWithAST(gs, seat, permission, 4, 7, ast, "creature")
	RegisterReplacementsForPermanent(gs, p)
	wardenAST, _ := c.Get("Soul Warden")
	w := addBattlefieldWithAST(gs, 1, "Soul Warden", 1, 1, wardenAST, "creature")
	RegisterReplacementsForPermanent(gs, w)
	for i := 0; i < 4; i++ {
		gs.Seats[0].Library = append(gs.Seats[0].Library, &Card{Name: "Forest", Owner: 0, Types: []string{"land", "basic", "forest"}})
	}
	return gs, c
}

func castWoodElves(t *testing.T, gs *GameState, c *astload.Corpus) {
	t.Helper()
	ast, _ := c.Get("Wood Elves")
	card := &Card{Name: "Wood Elves", Owner: 0, BasePower: 1, BaseToughness: 1, Types: []string{"creature", "elf"}, AST: ast}
	if resolvePermanentSpellETB(gs, &StackItem{ID: 71, Controller: 0, Kind: "creature", Card: card}) == nil {
		t.Fatal("Wood Elves did not enter")
	}
	DrainStack(gs)
}

func forestsOn(gs *GameState, seat int) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p.Card != nil && p.Card.Name == "Forest" {
			n++
		}
	}
	return n
}

func TestETBTriggerText_EleshNornDoublesAndStops(t *testing.T) {
	gs, c := etbTextGame(t, "Elesh Norn, Mother of Machines", 0)
	start := gs.Seats[1].Life
	castWoodElves(t, gs, c)
	if n := forestsOn(gs, 0); n != 2 {
		t.Fatalf("Wood Elves' enter ability triggers twice: %d Forests", n)
	}
	if life := gs.Seats[1].Life; life != start {
		t.Fatalf("Soul Warden (an opponent's) does not trigger: life %d", life)
	}
}

// Sibling (not on the benchmark): Doorkeeper Thrull stops every enter
// trigger of artifacts and creatures, its controller's included.
func TestETBTriggerText_DoorkeeperThrull(t *testing.T) {
	gs, c := etbTextGame(t, "Doorkeeper Thrull", 2)
	start := gs.Seats[1].Life
	castWoodElves(t, gs, c)
	if n := forestsOn(gs, 0); n != 0 {
		t.Fatalf("Wood Elves' enter ability does not trigger: %d Forests", n)
	}
	if life := gs.Seats[1].Life; life != start {
		t.Fatalf("Soul Warden does not trigger: life %d", life)
	}
}
