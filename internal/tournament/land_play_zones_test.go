package tournament

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// "You may play lands from your graveyard" (Crucible of Worlds) and "You
// may play lands from the top of your library" (Courser of Kruphix): the
// land play took lands from the hand only. Rows are verbatim export
// entries; 4 seats.
const landZoneRows = `
{"name": "Crucible of Worlds", "oracle_text": "You may play lands from your graveyard.", "type_line": "Artifact", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Crucible of Worlds", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "play_lands_from_zone", "args": ["graveyard"], "layer": null}, "raw": "you may play lands from your graveyard"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Courser of Kruphix", "oracle_text": "Play with the top card of your library revealed.\nYou may play lands from the top of your library.\nLandfall — Whenever a land you control enters, you gain 1 life.", "type_line": "Enchantment Creature — Centaur", "mana_cost": "{1}{G}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Courser of Kruphix", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "top_card_revealed", "args": [], "layer": null}, "raw": "play with the top card of your library revealed"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "play_from_top", "args": ["you may play lands from the top of your library"], "layer": null}, "raw": "you may play lands from the top of your library"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["landfall", "triggered", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "tribe_you_control_etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a land you control enters, you gain 1 life"}], "layer": null}, "raw": "landfall - whenever a land you control enters, you gain 1 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func landZoneGame(t *testing.T, permission string) *gameengine.GameState {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(landZoneRows)))
	if err != nil {
		t.Fatal(err)
	}
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(103)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	if permission != "" {
		ast, ok := c.Get(permission)
		if !ok {
			t.Fatalf("fixture missing %q", permission)
		}
		card := &gameengine.Card{Name: permission, Owner: 0, Types: []string{"artifact"}, AST: ast}
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, &gameengine.Permanent{
			Card: card, Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(),
			Flags: map[string]int{}, Counters: map[string]int{},
		})
	}
	return gs
}

func landCard(name string) *gameengine.Card {
	return &gameengine.Card{Name: name, Owner: 0, Types: []string{"land", "basic", strings.ToLower(name)}}
}

func onBattlefieldCard(gs *gameengine.GameState, c *gameengine.Card) bool {
	for _, p := range gs.Seats[0].Battlefield {
		if p != nil && p.Card == c {
			return true
		}
	}
	return false
}

func TestPlayLandFromZone_CrucibleOfWorlds(t *testing.T) {
	gs := landZoneGame(t, "Crucible of Worlds")
	forest, island := landCard("Forest"), landCard("Island")
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, forest, island)
	if !PlayLandFromZone(gs, 0, forest, "graveyard") || !onBattlefieldCard(gs, forest) {
		t.Fatal("Crucible of Worlds lets a land be played from the graveyard")
	}
	if PlayLandFromZone(gs, 0, island, "graveyard") {
		t.Fatal("it is still the one land play of the turn")
	}
}

func TestPlayLandFromZone_NoPermission(t *testing.T) {
	gs := landZoneGame(t, "")
	forest := landCard("Forest")
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, forest)
	if PlayLandFromZone(gs, 0, forest, "graveyard") {
		t.Fatal("without a permission a land cannot be played from the graveyard")
	}
}

// Sibling (not on the benchmark): Courser of Kruphix plays the top card of
// the library when it is a land, and only the top one.
func TestPlayLandFromZone_CourserOfKruphix(t *testing.T) {
	gs := landZoneGame(t, "Courser of Kruphix")
	top, second := landCard("Forest"), landCard("Island")
	gs.Seats[0].Library = append(gs.Seats[0].Library, top, second)
	if PlayLandFromZone(gs, 0, second, "library") {
		t.Fatal("only the top card of the library")
	}
	if !PlayLandFromZone(gs, 0, top, "library") || !onBattlefieldCard(gs, top) || len(gs.Seats[0].Library) != 1 {
		t.Fatal("Courser of Kruphix lets the top land be played")
	}
}

// The turn's land drop offers those lands to the AI too: with an empty
// hand and Crucible of Worlds, it plays the land from its graveyard.
func TestPlayLandFromZone_TurnLandDropUsesGraveyard(t *testing.T) {
	gs := landZoneGame(t, "Crucible of Worlds")
	gs.Seats[0].Hat = &hat.GreedyHat{}
	forest := landCard("Forest")
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, forest)
	if !tryPlayLand(gs, 0) || !onBattlefieldCard(gs, forest) {
		t.Fatal("the land drop plays the graveyard land under Crucible of Worlds")
	}
}
