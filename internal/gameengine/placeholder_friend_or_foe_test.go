package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Friend-or-foe spells the exporter wrote as <per-card:…> placeholders
// with no handler (they did nothing): Pir's Whim, Virtus's Maneuver.
// astload placeholder_sentences.go rebuilds them with the caster as its
// own friend and every opponent a foe. 4 seats; verbatim prod
// ast_dataset.jsonl rows.

func friendOrFoeCast(t *testing.T, name string, setup func(gs *GameState)) *GameState {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(friendOrFoeRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get(name)
	if ast == nil {
		t.Fatalf("no AST for %s", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(109)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	for i := range gs.Seats {
		gs.Seats[i].Library = []*Card{
			{Name: "Library Card", Owner: i, Types: []string{"instant"}},
			{Name: "Library Forest", Owner: i, Types: []string{"basic", "land", "forest"}},
		}
	}
	setup(gs)
	card := &Card{Name: name, AST: ast, Owner: 0, Types: []string{"sorcery"}, CMC: 2}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	AddMana(gs, gs.Seats[0], "any", 6, "test")
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatalf("cast: %v", err)
	}
	DrainStack(gs)
	return gs
}

func TestFriendOrFoe_PirsWhim(t *testing.T) {
	var mine *Permanent
	var oppArt [4]*Permanent
	gs := friendOrFoeCast(t, "Pir's Whim", func(gs *GameState) {
		mine = addBattlefield(gs, 0, "My Relic", 0, 0, "artifact")
		for i := 1; i < 4; i++ {
			p := addBattlefield(gs, i, "Opponent Relic", 0, 0, "artifact")
			p.Owner, p.Card.Owner = i, i
			oppArt[i] = p
		}
	})
	lands := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card.Name == "Library Forest" {
			lands++
			if !p.Tapped {
				t.Errorf("the searched land entered untapped")
			}
		}
	}
	if lands != 1 {
		t.Errorf("caster searched %d lands onto the battlefield, want 1", lands)
	}
	if !permOnBattlefield(gs, mine) {
		t.Errorf("the caster (a friend) sacrificed its artifact")
	}
	for i := 1; i < 4; i++ {
		if permOnBattlefield(gs, oppArt[i]) {
			t.Errorf("seat %d (a foe) kept its artifact", i)
		}
	}
}

func TestFriendOrFoe_VirtussManeuver(t *testing.T) {
	dead := &Card{Name: "Dead Dragon", Owner: 0, Types: []string{"creature"}, BasePower: 5, BaseToughness: 5, CMC: 5}
	var mine *Permanent
	var opp [4]*Permanent
	gs := friendOrFoeCast(t, "Virtus's Maneuver", func(gs *GameState) {
		gs.Seats[0].Graveyard = []*Card{dead}
		mine = addBattlefield(gs, 0, "My Bear", 2, 2, "creature")
		for i := 1; i < 4; i++ {
			p := addBattlefield(gs, i, "Opponent Bear", 2, 2, "creature")
			p.Owner, p.Card.Owner = i, i
			opp[i] = p
		}
	})
	if !cardIn(gs.Seats[0].Hand, dead) {
		t.Errorf("the caster did not return the creature card to its hand")
	}
	if !permOnBattlefield(gs, mine) {
		t.Errorf("the caster sacrificed its creature")
	}
	for i := 1; i < 4; i++ {
		if permOnBattlefield(gs, opp[i]) {
			t.Errorf("seat %d kept its creature", i)
		}
	}
}

const friendOrFoeRows = `
{"name": "Pir's Whim", "oracle_text": "For each player, choose friend or foe. Each friend searches their library for a land card, puts it onto the battlefield tapped, then shuffles. Each foe sacrifices an artifact or enchantment of their choice.", "type_line": "Sorcery", "mana_cost": "{3}{G}", "cmc": 4.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Pir's Whim", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["friend_or_foe_each_player"], "layer": null}, "raw": "<per-card:friend_or_foe_each_player>"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["pirs_whim_friend_fetch_land_tapped"], "layer": null}, "raw": "<per-card:pirs_whim_friend_fetch_land_tapped>"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["pirs_whim_foe_sac_artifact_or_enchantment"], "layer": null}, "raw": "<per-card:pirs_whim_foe_sac_artifact_or_enchantment>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Virtus's Maneuver", "oracle_text": "For each player, choose friend or foe. Each friend returns a creature card from their graveyard to their hand. Each foe sacrifices a creature of their choice.", "type_line": "Sorcery", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Virtus's Maneuver", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["friend_or_foe_each_player"], "layer": null}, "raw": "<per-card:friend_or_foe_each_player>"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["virtuss_maneuver_friend_recur_creature"], "layer": null}, "raw": "<per-card:virtuss_maneuver_friend_recur_creature>"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["virtuss_maneuver_foe_sac_creature"], "layer": null}, "raw": "<per-card:virtuss_maneuver_foe_sac_creature>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
