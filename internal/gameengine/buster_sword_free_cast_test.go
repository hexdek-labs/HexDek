package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r11 g1002 #920 / #1361: Buster Sword's "draw a card, then you may
// cast a spell from your hand with mana value less than or equal to that
// damage without paying its mana cost" resolved as parsed_effect_residual:
// no card drawn, no cast offered. Verbatim prod row.
const busterSwordRow = `{"name": "Buster Sword", "oracle_text": "Equipped creature gets +3/+2.\nWhenever equipped creature deals combat damage to a player, draw a card, then you may cast a spell from your hand with mana value less than or equal to that damage without paying its mana cost.\nEquip {2}", "type_line": "Artifact — Equipment", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Buster Sword", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "equip_buff", "args": [3, 2, {"__ast_type__": "Filter", "base": "equipped_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "equipped creature gets +3/+2"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "combat_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["draw a card, then you may cast a spell from your hand with mana value less than or equal to that damage without paying its mana cost"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever equipped creature deals combat damage to a player, draw a card, then you may cast a spell from your hand with mana value less than or equal to that damage without paying its mana cost"}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{2}"], "raw": "equip {2}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func busterSwordGame(t *testing.T) (*GameState, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(busterSwordRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Buster Sword")
	if !ok {
		t.Fatal("no Buster Sword row")
	}
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 30, 3, "combat", "combat_damage"
	sword := addBattlefield(gs, 3, "Buster Sword", 0, 0, "artifact", "equipment")
	sword.Card.AST = ast
	bear := addBattlefield(gs, 3, "Bear", 2, 2, "creature")
	sword.AttachedTo = bear
	gs.Seats[3].Library = []*Card{{Name: "Drawn Card", Owner: 3, Types: []string{"instant"}, CMC: 9, ManaCostString: "{9}"}}
	return gs, bear
}

func TestBusterSword_DrawsThenCastsFreeSpellUpToDamage(t *testing.T) {
	gs, bear := busterSwordGame(t)
	ogre := &Card{Name: "Hill Ogre", Owner: 3, Types: []string{"creature"}, BasePower: 4, BaseToughness: 4, CMC: 5, ManaCostString: "{4}{R}"}
	giant := &Card{Name: "Big Giant", Owner: 3, Types: []string{"creature"}, BasePower: 6, BaseToughness: 6, CMC: 6, ManaCostString: "{5}{R}"}
	gs.Seats[3].Hand = []*Card{ogre, giant}
	fireCombatDamageTriggers(gs, bear, 5, "player", 0, nil)
	DrainStack(gs)
	drawn := false
	for _, c := range gs.Seats[3].Hand {
		if c.Name == "Drawn Card" {
			drawn = true
		}
	}
	if !drawn {
		t.Fatal("Buster Sword did not draw a card")
	}
	var ogreOut, giantOut bool
	for _, p := range gs.Seats[3].Battlefield {
		switch p.Card.Name {
		case "Hill Ogre":
			ogreOut = true
		case "Big Giant":
			giantOut = true
		}
	}
	if !ogreOut {
		t.Fatal("the mana value 5 creature was not cast for free off 5 damage")
	}
	if giantOut {
		t.Fatal("a mana value 6 spell was cast off 5 damage")
	}
	if gs.Seats[3].ManaPool != 0 {
		t.Fatalf("mana pool %d, want 0 (nothing to pay)", gs.Seats[3].ManaPool)
	}
}
