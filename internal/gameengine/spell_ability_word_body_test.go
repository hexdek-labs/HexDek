package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Instants and sorceries whose whole body sits behind an ability word
// ("Domain - ...") resolved doing nothing; the domain count is worked out
// as the sentence resolves. Rows from a candidate export of main; 4 seats.
const domainRows = `
{"name": "Planar Despair", "oracle_text": "Domain — All creatures get -1/-1 until end of turn for each basic land type among lands you control.", "type_line": "Sorcery", "mana_cost": "{3}{B}{B}", "cmc": 5.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Planar Despair", "abilities": [{"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "domain", "args": []}, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["domain", "condition_only", "all creatures get -1/-1 until end of turn for each basic land type among lands you control"], "layer": null}, "raw": "domain - all creatures get -1/-1 until end of turn for each basic land type among lands you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Wandering Stream", "oracle_text": "Domain — You gain 2 life for each basic land type among lands you control.", "type_line": "Sorcery", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Wandering Stream", "abilities": [{"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "domain", "args": []}, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["domain", "condition_only", "you gain 2 life for each basic land type among lands you control"], "layer": null}, "raw": "domain - you gain 2 life for each basic land type among lands you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Spore Burst", "oracle_text": "Domain — Create a 1/1 green Saproling creature token for each basic land type among lands you control.", "type_line": "Sorcery", "mana_cost": "{3}{G}", "cmc": 4.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Spore Burst", "abilities": [{"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "domain", "args": []}, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["domain", "condition_only", "create a 1/1 green saproling creature token for each basic land type among lands you control"], "layer": null}, "raw": "domain - create a 1/1 green saproling creature token for each basic land type among lands you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Gaea's Might", "oracle_text": "Domain — Target creature gets +1/+1 until end of turn for each basic land type among lands you control.", "type_line": "Instant", "mana_cost": "{G}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Gaea's Might", "abilities": [{"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "domain", "args": []}, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["domain", "condition_only", "target creature gets +1/+1 until end of turn for each basic land type among lands you control"], "layer": null}, "raw": "domain - target creature gets +1/+1 until end of turn for each basic land type among lands you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Voices from the Void", "oracle_text": "Domain — Target player discards a card for each basic land type among lands you control.", "type_line": "Sorcery", "mana_cost": "{4}{B}", "cmc": 5.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Voices from the Void", "abilities": [{"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "domain", "args": []}, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["domain", "condition_only", "target player discards a card for each basic land type among lands you control"], "layer": null}, "raw": "domain - target player discards a card for each basic land type among lands you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Tribal Flames", "oracle_text": "Domain — Tribal Flames deals X damage to any target, where X is the number of basic land types among lands you control.", "type_line": "Sorcery", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Tribal Flames", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["domain", "raw", "~ deals x damage to any target, where x is the number of basic land types among lands you control"], "layer": null}, "raw": "domain - ~ deals x damage to any target, where x is the number of basic land types among lands you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ordered Migration", "oracle_text": "Domain — Create a 1/1 blue Bird creature token with flying for each basic land type among lands you control.", "type_line": "Sorcery", "mana_cost": "{3}{W}{U}", "cmc": 5.0, "colors": ["U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Ordered Migration", "abilities": [{"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "domain", "args": []}, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["domain", "condition_only", "create a 1/1 blue bird creature token with flying for each basic land type among lands you control"], "layer": null}, "raw": "domain - create a 1/1 blue bird creature token with flying for each basic land type among lands you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func domainGame(t *testing.T, name string) (*GameState, *Card) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(domainRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(505)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	for s := 0; s < 4; s++ {
		gs.Seats[s].Life = 40
		for i := 0; i < 10; i++ {
			gs.Seats[s].Library = append(gs.Seats[s].Library, &Card{Name: "Filler", Owner: s, Types: []string{"land"}})
		}
	}
	// Three basic land types (two Forests count once).
	for _, ty := range []string{"forest", "forest", "island", "swamp"} {
		addBattlefield(gs, 0, strings.Title(ty), 0, 0, "land", ty)
	}
	return gs, &Card{Name: name, Owner: 0, Types: []string{"sorcery"}, AST: ast}
}

func castDomain(gs *GameState, card *Card, targets ...Target) {
	PushStackItem(gs, &StackItem{Controller: 0, Card: card, Kind: "spell", Effect: CollectSpellEffectOf(card), Targets: targets})
	ResolveStackTop(gs)
	DrainStack(gs)
}

func TestDomainSpell_WanderingStream(t *testing.T) {
	gs, card := domainGame(t, "Wandering Stream")
	castDomain(gs, card)
	if gs.Seats[0].Life != 46 {
		t.Fatalf("2 life for each of 3 basic land types: life %d, want 46", gs.Seats[0].Life)
	}
}

func TestDomainSpell_GaeasMight(t *testing.T) {
	gs, card := domainGame(t, "Gaea's Might")
	bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
	castDomain(gs, card, Target{Kind: TargetKindPermanent, Permanent: bear, Seat: 0})
	if gs.PowerOf(bear) != 5 || gs.ToughnessOf(bear) != 5 {
		t.Fatalf("+1/+1 for each of 3 types: %d/%d, want 5/5", gs.PowerOf(bear), gs.ToughnessOf(bear))
	}
}

func TestDomainSpell_SporeBurst(t *testing.T) {
	gs, card := domainGame(t, "Spore Burst")
	castDomain(gs, card)
	n := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() {
			n++
		}
	}
	if n != 3 {
		t.Fatalf("a Saproling for each of 3 types: %d tokens", n)
	}
}

func TestDomainSpell_PlanarDespair(t *testing.T) {
	gs, card := domainGame(t, "Planar Despair")
	ogre := addBattlefield(gs, 1, "Hill Giant", 3, 3, "creature")
	big := addBattlefield(gs, 2, "Craw Wurm", 6, 4, "creature")
	castDomain(gs, card)
	StateBasedActions(gs)
	if permanentOnBattlefield(gs, ogre) {
		t.Fatal("Hill Giant gets -3/-3 and dies")
	}
	if gs.PowerOf(big) != 3 {
		t.Fatalf("Craw Wurm gets -3/-3: power %d", gs.PowerOf(big))
	}
}
