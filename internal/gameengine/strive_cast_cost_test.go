package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Strive: "This spell costs {1}{W} more to cast for each target beyond the
// first." The cast path never charged it. And Call the Coppercoats' "X is
// the number of creatures those opponents control" counted nothing. Rows
// are verbatim export entries; 4 seats.
const striveRows = `
{"name": "Call the Coppercoats", "oracle_text": "Strive — This spell costs {1}{W} more to cast for each target beyond the first.\nChoose any number of target opponents. Create X 1/1 white Human Soldier creature tokens, where X is the number of creatures those opponents control.", "type_line": "Instant", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Call the Coppercoats", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["strive", "effect", {"__ast_type__": "Modification", "kind": "strive_rider", "args": [1, "W"], "layer": null}], "layer": null}, "raw": "strive - this spell costs {1}{w} more to cast for each target beyond the first"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["choose any number of target opponents"], "layer": null}], "layer": null}, "raw": "choose any number of target opponents"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CreateToken", "kind": "create_token", "count": "x", "pt": [1, 1], "types": ["human", "soldier"], "color": ["W"], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}], "layer": null}, "raw": "create x 1/1 white human soldier creature tokens, where x is the number of creatures those opponents control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ajani's Presence", "oracle_text": "Strive — This spell costs {2}{W} more to cast for each target beyond the first.\nAny number of target creatures each get +1/+1 and gain indestructible until end of turn. (Damage and effects that say \"destroy\" don't destroy them.)", "type_line": "Instant", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Ajani's Presence", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["strive", "effect", {"__ast_type__": "Modification", "kind": "strive_rider", "args": [2, "W"], "layer": null}], "layer": null}, "raw": "strive - this spell costs {2}{w} more to cast for each target beyond the first"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["any number of target <type> <verb>"], "layer": null}], "layer": null}, "raw": "any number of target creatures each get +1/+1 and gain indestructible until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func striveGame(t *testing.T, name, cost string, cmc, mana int) (*GameState, *Card) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(striveRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(151)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	seat := gs.Seats[0]
	seat.Mana = &ColoredManaPool{W: mana}
	seat.ManaPool = mana
	card := &Card{Name: name, Owner: 0, CMC: cmc, ManaCostString: cost, Types: []string{"instant"}, AST: ast}
	seat.Hand = append(seat.Hand, card)
	return gs, card
}

func TestStrive_CoppercoatsTwoOpponents(t *testing.T) {
	gs, card := striveGame(t, "Call the Coppercoats", "{2}{W}", 3, 5)
	addBattlefield(gs, 1, "Llanowar Elves", 1, 1, "creature")
	addBattlefield(gs, 1, "Craw Wurm", 6, 4, "creature")
	addBattlefield(gs, 1, "Ornithopter", 0, 2, "artifact", "creature")
	addBattlefield(gs, 2, "Serra Angel", 4, 4, "creature")
	addBattlefield(gs, 2, "Birds of Paradise", 0, 1, "creature")
	addBattlefield(gs, 3, "Grave Titan", 6, 6, "creature")
	targets := []Target{{Kind: TargetKindSeat, Seat: 1}, {Kind: TargetKindSeat, Seat: 2}}
	if err := CastSpell(gs, 0, card, targets); err != nil {
		t.Fatalf("cast: %v", err)
	}
	if p := gs.Seats[0].ManaPool; p != 0 {
		t.Fatalf("three plus two for the second target: %d mana left, want 0", p)
	}
	DrainStack(gs)
	n := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() {
			n++
		}
	}
	if n != 5 {
		t.Fatalf("three and two creatures make five Soldiers, got %d", n)
	}
}

// Sibling (not on the benchmark): Ajani's Presence with two targets costs
// {W} + {2}{W}; with three mana it cannot be cast.
func TestStrive_AjanisPresence(t *testing.T) {
	gs, card := striveGame(t, "Ajani's Presence", "{W}", 1, 3)
	a := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
	b := addBattlefield(gs, 0, "Hill Giant", 3, 3, "creature")
	targets := []Target{{Kind: TargetKindPermanent, Permanent: a, Seat: 0}, {Kind: TargetKindPermanent, Permanent: b, Seat: 0}}
	if err := CastSpell(gs, 0, card, targets); err == nil {
		t.Fatal("two targets cost four; three mana is not enough")
	}
	gs2, card2 := striveGame(t, "Ajani's Presence", "{W}", 1, 4)
	a2 := addBattlefield(gs2, 0, "Grizzly Bears", 2, 2, "creature")
	b2 := addBattlefield(gs2, 0, "Hill Giant", 3, 3, "creature")
	targets2 := []Target{{Kind: TargetKindPermanent, Permanent: a2, Seat: 0}, {Kind: TargetKindPermanent, Permanent: b2, Seat: 0}}
	if err := CastSpell(gs2, 0, card2, targets2); err != nil {
		t.Fatalf("four mana pays for two targets: %v", err)
	}
	if gs2.Seats[0].ManaPool != 0 {
		t.Fatalf("all four spent, %d left", gs2.Seats[0].ManaPool)
	}
}
