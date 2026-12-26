package tournament

import (
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/deckparser"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// #1305 — modal double-faced cards. The AST export merges both faces'
// abilities into one list, so on the battlefield a Pathway land had both
// faces' mana abilities (Brightclimb Pathway // Grimclimb Pathway tapped for
// {W} or {B}), and a spell // land MDFC played as its land carried the
// spell's text. CR 712.8f: a modal DFC permanent has only the
// characteristics of the face that's up. CR 712.12: a player playing one as
// a land chooses which land face is up.
//
// Cards are built the production way (deckparser.BuildCardFromName over
// verbatim prod ast_dataset.jsonl and oracle-cards.json rows).

func mdfcFaceCard(t *testing.T, name string) *gameengine.Card {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(mdfcFaceRows)))
	if err != nil {
		t.Fatal(err)
	}
	meta, err := deckparser.LoadMetaReader(strings.NewReader(strings.TrimSpace(mdfcFaceRows)))
	if err != nil {
		t.Fatal(err)
	}
	oracle := filepath.Join(t.TempDir(), "oracle-cards.json")
	if err := os.WriteFile(oracle, []byte(mdfcFaceOracle), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := meta.SupplementWithOracleJSON(oracle); err != nil {
		t.Fatal(err)
	}
	c := deckparser.BuildCardFromName(name, corpus, meta)
	if c == nil || c.AST == nil {
		t.Fatalf("could not build %q", name)
	}
	return c
}

func mdfcFaceGame(t *testing.T, land *gameengine.Card, hand ...*gameengine.Card) *gameengine.GameState {
	t.Helper()
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(1)), nil)
	gs.Active = 0
	gs.Phase, gs.Step = "main", "precombat_main"
	for i, s := range gs.Seats {
		s.Hat = &hat.GreedyHat{}
		s.Library = []*gameengine.Card{{Name: "Library Card", Owner: i}}
	}
	land.Owner = 0
	gs.Seats[0].Hand = append([]*gameengine.Card{land}, hand...)
	return gs
}

func spellNeeding(cost string) *gameengine.Card {
	return &gameengine.Card{Name: "Needs " + cost, Owner: 0, Types: []string{"sorcery"}, ManaCostString: cost, CMC: 3}
}

func playedPerm(t *testing.T, gs *gameengine.GameState, land *gameengine.Card) *gameengine.Permanent {
	t.Helper()
	if !tryPlayLand(gs, 0) {
		t.Fatal("land not played")
	}
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == land {
			return p
		}
	}
	t.Fatal("played land not on the battlefield")
	return nil
}

func TestMDFCLandFaces_PathwayMakesOnlyTheChosenFacesColour(t *testing.T) {
	// The hand wants black: the Pathway comes in as Grimclimb Pathway and
	// taps for {B} only.
	land := mdfcFaceCard(t, "Brightclimb Pathway // Grimclimb Pathway")
	gs := mdfcFaceGame(t, land, spellNeeding("{1}{B}{B}"))
	p := playedPerm(t, gs, land)
	if !gameengine.LandCanProduceColor(p.Card, "B") {
		t.Fatal("Grimclimb Pathway can't make {B}")
	}
	if gameengine.LandCanProduceColor(p.Card, "W") {
		t.Fatal("Grimclimb Pathway also makes {W}: the front face's mana ability came along (CR 712.8f)")
	}
}

func TestMDFCLandFaces_PathwayPlaysFrontFaceWhenThatColourIsNeeded(t *testing.T) {
	// The hand wants white: CR 712.12 lets the player choose Brightclimb.
	land := mdfcFaceCard(t, "Brightclimb Pathway // Grimclimb Pathway")
	gs := mdfcFaceGame(t, land, spellNeeding("{1}{W}{W}"))
	p := playedPerm(t, gs, land)
	if !gameengine.LandCanProduceColor(p.Card, "W") {
		t.Fatal("the Pathway was played without its {W} face although the hand needs white")
	}
	if gameengine.LandCanProduceColor(p.Card, "B") {
		t.Fatal("Brightclimb Pathway also makes {B}")
	}
	if p.Card.DisplayName() != "Brightclimb Pathway" {
		t.Fatalf("permanent is %q, want Brightclimb Pathway", p.Card.DisplayName())
	}
}

func TestMDFCLandFaces_SpellLandHasOnlyItsLandText(t *testing.T) {
	land := mdfcFaceCard(t, "Emeria's Call // Emeria, Shattered Skyclave")
	gs := mdfcFaceGame(t, land)
	p := playedPerm(t, gs, land)
	if n := len(p.Card.AST.Abilities); n != 2 {
		t.Fatalf("Emeria, Shattered Skyclave has %d abilities, want its 2 land abilities", n)
	}
	// Back to the hand it is the whole card again (both faces readable).
	gameengine.BouncePermanent(gs, p, nil, "hand")
	if n := len(land.AST.Abilities); n != 4 {
		t.Fatalf("after leaving the battlefield the card has %d abilities, want the merged 4", n)
	}
}

// Verbatim prod ast_dataset.jsonl rows.
const mdfcFaceRows = `
{"name": "Brightclimb Pathway // Grimclimb Pathway", "oracle_text": "{T}: Add {W}.\n{T}: Add {B}.", "type_line": "Land // Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Brightclimb Pathway // Grimclimb Pathway", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {w}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {b}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Tangled Florahedron // Tangled Vale", "oracle_text": "{T}: Add {G}.\nThis land enters tapped.\n{T}: Add {G}.", "type_line": "Creature — Elemental // Land", "mana_cost": "", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Tangled Florahedron // Tangled Vale", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {g}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_enters_tapped", "args": [], "layer": null}, "raw": "this land enters tapped"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {g}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Emeria's Call // Emeria, Shattered Skyclave", "oracle_text": "Create two 4/4 white Angel Warrior creature tokens with flying. Non-Angel creatures you control gain indestructible until your next turn.\nAs this land enters, you may pay 3 life. If you don't, it enters tapped.\n{T}: Add {W}.", "type_line": "Sorcery // Land", "mana_cost": "", "cmc": 7.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Emeria's Call // Emeria, Shattered Skyclave", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CreateToken", "kind": "create_token", "count": 2, "pt": [4, 4], "types": ["angel", "warrior"], "color": ["W"], "keywords": ["flying"], "is_copy_of": null, "legendary": false, "tapped": false}], "layer": null}, "raw": "create two 4/4 white angel warrior creature tokens with flying"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_you_control_have", "args": ["non-angel creatures", "indestructible until your next turn"], "layer": null}, "raw": "non-angel creatures you control gain indestructible until your next turn"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "paid_optional_cost", "args": ["pay 3 life"]}, "body": {"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 3, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": {"__ast_type__": "Modification", "kind": "self_enters_tapped", "args": [], "layer": null}}, "intervening_if": null, "timing_restriction": null, "raw": "as this land enters, you may pay 3 life. if you don't, it enters tapped"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {w}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

// oracle-cards.json rows (prod copy), trimmed to the fields deckparser reads.
const mdfcFaceOracle = `[
{"name": "Brightclimb Pathway // Grimclimb Pathway", "layout": "modal_dfc", "card_faces": [{"name": "Brightclimb Pathway", "mana_cost": "", "type_line": "Land", "oracle_text": "{T}: Add {W}.", "colors": []}, {"name": "Grimclimb Pathway", "mana_cost": "", "type_line": "Land", "oracle_text": "{T}: Add {B}.", "colors": []}]},
{"name": "Tangled Florahedron // Tangled Vale", "layout": "modal_dfc", "card_faces": [{"name": "Tangled Florahedron", "mana_cost": "{1}{G}", "type_line": "Creature — Elemental", "oracle_text": "{T}: Add {G}.", "colors": ["G"], "power": "1", "toughness": "1"}, {"name": "Tangled Vale", "mana_cost": "", "type_line": "Land", "oracle_text": "This land enters tapped.\n{T}: Add {G}.", "colors": []}]},
{"name": "Emeria's Call // Emeria, Shattered Skyclave", "layout": "modal_dfc", "card_faces": [{"name": "Emeria's Call", "mana_cost": "{4}{W}{W}{W}", "type_line": "Sorcery", "oracle_text": "Create two 4/4 white Angel Warrior creature tokens with flying. Non-Angel creatures you control gain indestructible until your next turn.", "colors": ["W"]}, {"name": "Emeria, Shattered Skyclave", "mana_cost": "", "type_line": "Land", "oracle_text": "As this land enters, you may pay 3 life. If you don't, it enters tapped.\n{T}: Add {W}.", "colors": []}]}
]`
