package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "You may cast this card from your graveyard [as long as you control a
// Zombie]" parsed to cast_from_gy and never became a permission, so
// Gravecrawler could not be cast from the graveyard (CR 601.3). Rows are
// verbatim; four seats.
const selfGraveyardRows = `{"name": "Gravecrawler", "oracle_text": "This creature can't block.\nYou may cast this card from your graveyard as long as you control a Zombie.", "type_line": "Creature — Zombie", "mana_cost": "{B}", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Gravecrawler", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["cant_block"], "layer": null}, "raw": "this creature can't block"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "cast_from_gy", "args": ["you may cast this card from your graveyard as long as you control a zombie"], "layer": null}, "raw": "you may cast this card from your graveyard as long as you control a zombie"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}
{"name": "Squee, the Immortal", "oracle_text": "You may cast this card from your graveyard or from exile.", "type_line": "Legendary Creature — Goblin", "mana_cost": "{1}{R}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Squee, the Immortal", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "cast_from_gy", "args": ["you may cast this card from your graveyard or from exile"], "layer": null}, "raw": "you may cast this card from your graveyard or from exile"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}
{"name": "Marang River Prowler", "oracle_text": "This creature can't block and can't be blocked.\nYou may cast this card from your graveyard as long as you control a black or green permanent.", "type_line": "Creature — Human Rogue", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Marang River Prowler", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "combat_isolated", "args": [], "layer": null}, "raw": "this creature can't block and can't be blocked"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "cast_from_gy", "args": ["you may cast this card from your graveyard as long as you control a black or green permanent"], "layer": null}, "raw": "you may cast this card from your graveyard as long as you control a black or green permanent"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func selfGraveyardGame(t *testing.T, name string, zone string) (*GameState, *Card) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(selfGraveyardRows))
	if err != nil {
		t.Fatal(err)
	}
	a, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(6013)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	c := &Card{Name: name, Owner: 0, AST: a, Types: []string{"creature"}, BasePower: 2, BaseToughness: 1, CMC: 1, ManaCostString: "{B}"}
	if zone == "exile" {
		gs.Seats[0].Exile = append(gs.Seats[0].Exile, c)
	} else {
		gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, c)
	}
	gs.Seats[0].ManaPool = 3
	return gs, c
}

func TestSelfGraveyardCast_Gravecrawler(t *testing.T) {
	gs, c := selfGraveyardGame(t, "Gravecrawler", "graveyard")
	if GetZoneCastGrant(gs, c) != nil {
		t.Fatal("no Zombie: Gravecrawler cannot be cast from the graveyard")
	}
	addBattlefield(gs, 0, "Walking Corpse", 2, 2, "creature", "zombie")
	g := GetZoneCastGrant(gs, c)
	if g == nil {
		t.Fatal("with a Zombie, Gravecrawler may be cast from the graveyard")
	}
	if _, err := CastFromZone(gs, 0, c, ZoneGraveyard, g, nil); err != nil {
		t.Fatalf("cast from graveyard: %v", err)
	}
	DrainStack(gs)
	on := false
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == c {
			on = true
		}
	}
	if !on {
		t.Fatal("Gravecrawler resolves onto the battlefield")
	}
}

// Sibling (not on the benchmark): Marang River Prowler, "as long as you
// control a black or green permanent".
func TestSelfGraveyardCast_MarangRiverProwler(t *testing.T) {
	gs, c := selfGraveyardGame(t, "Marang River Prowler", "graveyard")
	if GetZoneCastGrant(gs, c) != nil {
		t.Fatal("no black or green permanent: no permission")
	}
	p := addBattlefield(gs, 0, "Swamp Thing", 1, 1, "creature")
	p.Card.Colors = []string{"B"}
	gs.InvalidateCharacteristicsCache()
	if GetZoneCastGrant(gs, c) == nil {
		t.Fatal("with a black permanent, it may be cast from the graveyard")
	}
}

// Squee, the Immortal: "from your graveyard or from exile".
func TestSelfGraveyardCast_SqueeFromExile(t *testing.T) {
	gs, c := selfGraveyardGame(t, "Squee, the Immortal", "exile")
	g := GetZoneCastGrant(gs, c)
	if g == nil || g.Zone != ZoneExile {
		t.Fatal("Squee may be cast from exile")
	}
}
