package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// A target that became illegal before resolution is not replaced by a new
// object: that part of the effect does nothing (CR 608.2b). Decimate's
// creature sacrificed in response made the "target creature" part pick
// another creature (Viscera Seer) instead of doing nothing.

func illegalTargetGame() *GameState {
	gs := NewGameState(4, rand.New(rand.NewSource(608)), nil)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	for i := range gs.Seats {
		for j := 0; j < 10; j++ {
			gs.Seats[i].Library = append(gs.Seats[i].Library, &Card{Name: "Filler", Owner: i})
		}
	}
	return gs
}

// pushTargetedSpell puts card on the stack with its announced targets, as
// a cast does, so a response can happen before it resolves.
func pushTargetedSpell(gs *GameState, card *Card, targets []Target) {
	PushStackItem(gs, &StackItem{Card: card, Controller: 0, Kind: "spell", Effect: collectSpellEffect(card), Targets: targets})
}

const stompAndHowlRow = `{"name": "Stomp and Howl", "oracle_text": "Destroy target artifact and target enchantment.", "type_line": "Sorcery", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Stomp and Howl", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target artifact and target enchantment"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func TestIllegalTarget_DecimateCreatureGoneHitsNoOtherCreature(t *testing.T) {
	ast, ok := targetListCorpus(t).Get("Decimate")
	if !ok {
		t.Fatal("Decimate missing from fixture")
	}
	gs := illegalTargetGame()
	board := targetListBoard(gs)
	seer := addBattlefield(gs, 1, "Viscera Seer", 1, 1, "creature")
	card := &Card{Name: "Decimate", Owner: 0, Types: []string{"sorcery"}, AST: ast, CMC: 4, ManaCostString: "{2}{R}{G}"}
	var targets []Target
	for _, ty := range []string{"artifact", "creature", "enchantment", "land"} {
		targets = append(targets, Target{Kind: TargetKindPermanent, Permanent: board[ty], Seat: 1})
	}
	pushTargetedSpell(gs, card, targets)
	SacrificePermanent(gs, board["creature"], "activation_cost") // in response
	DrainStack(gs)
	for _, ty := range []string{"artifact", "enchantment", "land"} {
		if tlOnBattlefield(gs, board[ty]) {
			t.Fatalf("Decimate should still destroy the %s", ty)
		}
	}
	if !tlOnBattlefield(gs, seer) {
		t.Fatalf("Decimate destroyed Viscera Seer, which it never targeted")
	}
}

// Sibling (not on the benchmark): Stomp and Howl, "destroy target artifact
// and target enchantment", with its enchantment gone.
func TestIllegalTarget_StompAndHowlEnchantmentGone(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(stompAndHowlRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Stomp and Howl")
	gs := illegalTargetGame()
	board := targetListBoard(gs)
	other := addBattlefield(gs, 2, "Rhystic Study", 0, 0, "enchantment")
	card := &Card{Name: "Stomp and Howl", Owner: 0, Types: []string{"sorcery"}, AST: ast, CMC: 3, ManaCostString: "{2}{G}"}
	targets := []Target{
		{Kind: TargetKindPermanent, Permanent: board["artifact"], Seat: 1},
		{Kind: TargetKindPermanent, Permanent: board["enchantment"], Seat: 1},
	}
	pushTargetedSpell(gs, card, targets)
	SacrificePermanent(gs, board["enchantment"], "test")
	DrainStack(gs)
	if tlOnBattlefield(gs, board["artifact"]) {
		t.Fatalf("Stomp and Howl should still destroy the artifact")
	}
	if !tlOnBattlefield(gs, other) {
		t.Fatalf("Stomp and Howl destroyed an enchantment it never targeted")
	}
}
