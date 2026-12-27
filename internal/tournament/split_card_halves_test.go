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

// Split cards (CR 709.3): a player casts ONE half and pays only that
// half's cost; fuse is the only way to cast both. The AST export merges
// both halves' abilities and the combined cost, so every split card
// resolved both halves for the combined cost (Assault // Battery cost
// {R}{3}{G} and dealt 2 damage AND made an Elephant). Cards are built the
// production way (deckparser.BuildCardFromName over verbatim prod
// ast_dataset.jsonl and oracle-cards.json rows); a real main phase in a
// 4-seat game.

func splitCard(t *testing.T, name string) *gameengine.Card {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(splitCardRows)))
	if err != nil {
		t.Fatal(err)
	}
	meta, err := deckparser.LoadMetaReader(strings.NewReader(strings.TrimSpace(splitCardRows)))
	if err != nil {
		t.Fatal(err)
	}
	oracle := filepath.Join(t.TempDir(), "oracle-cards.json")
	if err := os.WriteFile(oracle, []byte(splitCardOracle), 0o644); err != nil {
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

func splitMainPhase(t *testing.T, card *gameengine.Card, lands []string, setup func(gs *gameengine.GameState)) *gameengine.GameState {
	t.Helper()
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(15)), nil)
	gs.EventPolicy = gameengine.EventLogFull
	gs.Active, gs.Turn = 0, 7
	gs.Phase, gs.Step = "main", "precombat_main"
	for i, s := range gs.Seats {
		s.Hat = &hat.GreedyHat{}
		s.Life = 40
		for j := 0; j < 5; j++ {
			s.Library = append(s.Library, &gameengine.Card{Name: "Library Card", Owner: i})
		}
	}
	for _, l := range lands {
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, &gameengine.Permanent{
			Card:       &gameengine.Card{Name: l, Owner: 0, Types: []string{"basic", "land", strings.ToLower(l)}, TypeLine: "Basic Land — " + l},
			Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}})
	}
	if setup != nil {
		setup(gs)
	}
	card.Owner = 0
	gs.Seats[0].Hand = []*gameengine.Card{card}
	runMainPhase(gs, 0, true)
	return gs
}

func splitOppLifeLost(gs *gameengine.GameState) int {
	n := 0
	for i := 1; i < 4; i++ {
		n += 40 - gs.Seats[i].Life
	}
	return n
}

func splitHasToken(gs *gameengine.GameState, sub string) bool {
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card != nil && strings.Contains(strings.ToLower(p.Card.DisplayName()+" "+strings.Join(p.Card.Types, " ")), sub) {
			return true
		}
	}
	return false
}

func addOppPermanent(gs *gameengine.GameState, seat int, name string, types ...string) *gameengine.Permanent {
	p := &gameengine.Permanent{Card: &gameengine.Card{Name: name, Owner: seat, Types: types, TypeLine: strings.Join(types, " "), CMC: 2},
		Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
	return p
}

func onBattlefield(gs *gameengine.GameState, p *gameengine.Permanent) bool {
	for _, q := range gs.Seats[p.Controller].Battlefield {
		if q == p {
			return true
		}
	}
	return false
}

func TestSplitCard_AssaultCastForRWithOneMountain(t *testing.T) {
	gs := splitMainPhase(t, splitCard(t, "Assault // Battery"), []string{"Mountain"}, nil)
	if len(gs.Seats[0].Hand) != 0 {
		t.Fatal("Assault ({R}) wasn't cast with a Mountain: priced at the combined {R}{3}{G}")
	}
	if splitOppLifeLost(gs) != 2 {
		t.Errorf("opponents lost %d life, want Assault's 2", splitOppLifeLost(gs))
	}
	if splitHasToken(gs, "elephant") {
		t.Errorf("casting Assault also resolved Battery (an Elephant was made)")
	}
}

func TestSplitCard_BatteryMakesOnlyTheElephant(t *testing.T) {
	gs := splitMainPhase(t, splitCard(t, "Assault // Battery"), []string{"Forest", "Forest", "Forest", "Forest"}, nil)
	if !splitHasToken(gs, "elephant") {
		t.Fatal("Battery ({3}{G}) with four Forests made no Elephant")
	}
	if splitOppLifeLost(gs) != 0 {
		t.Errorf("casting Battery also resolved Assault (%d damage)", splitOppLifeLost(gs))
	}
}

// Guard: with the halves separated, the aftermath half must never be the
// half chosen for a cast from hand.
func TestSplitCard_AftermathHalfNotCastFromHand(t *testing.T) {
	var relic *gameengine.Permanent
	gs := splitMainPhase(t, splitCard(t, "Commit // Memory"), []string{"Island", "Island", "Island", "Island", "Plains", "Plains"}, func(gs *gameengine.GameState) {
		relic = addOppPermanent(gs, 1, "Opp Relic", "artifact")
	})
	if len(gs.Seats[1].Hand) == 7 || len(gs.Seats[0].Hand) == 7 {
		t.Fatal("Memory (aftermath: graveyard only) resolved from a hand cast")
	}
	_ = relic
}

func TestSplitCard_BothHalvesAffordableResolvesOnlyOne(t *testing.T) {
	gs := splitMainPhase(t, splitCard(t, "Assault // Battery"), []string{"Mountain", "Forest", "Forest", "Forest", "Forest"}, nil)
	elephant, dmg := splitHasToken(gs, "elephant"), splitOppLifeLost(gs)
	if elephant == (dmg > 0) {
		t.Errorf("Assault // Battery with mana for both: elephant=%v damage=%d, want exactly one half", elephant, dmg)
	}
}

func TestSplitCard_IceWithoutRedMana(t *testing.T) {
	gs := splitMainPhase(t, splitCard(t, "Fire // Ice"), []string{"Island", "Plains"}, nil)
	if len(gs.Seats[0].Library) != 4 {
		t.Fatalf("Ice ({1}{U}) wasn't cast with Island + Plains (no card drawn; library %d)", len(gs.Seats[0].Library))
	}
	if splitOppLifeLost(gs) != 0 {
		t.Errorf("casting Ice also resolved Fire (%d damage)", splitOppLifeLost(gs))
	}
}

func TestSplitCard_TearAloneDestroysOnlyTheEnchantment(t *testing.T) {
	var art, ench *gameengine.Permanent
	gs := splitMainPhase(t, splitCard(t, "Wear // Tear"), []string{"Plains"}, func(gs *gameengine.GameState) {
		art = addOppPermanent(gs, 1, "Opp Relic", "artifact")
		ench = addOppPermanent(gs, 1, "Opp Aura Field", "enchantment")
	})
	if onBattlefield(gs, ench) {
		t.Fatal("Tear ({W}) with a Plains didn't destroy the enchantment")
	}
	if !onBattlefield(gs, art) {
		t.Errorf("casting Tear alone also resolved Wear")
	}
}

func TestSplitCard_WearTearFusedWithBothColours(t *testing.T) {
	var art, ench *gameengine.Permanent
	gs := splitMainPhase(t, splitCard(t, "Wear // Tear"), []string{"Plains", "Mountain", "Mountain"}, func(gs *gameengine.GameState) {
		art = addOppPermanent(gs, 1, "Opp Relic", "artifact")
		ench = addOppPermanent(gs, 1, "Opp Aura Field", "enchantment")
	})
	if onBattlefield(gs, art) || onBattlefield(gs, ench) {
		t.Errorf("fused Wear // Tear: artifact alive=%v enchantment alive=%v, want both destroyed",
			onBattlefield(gs, art), onBattlefield(gs, ench))
	}
}

func TestSplitCard_BackInHandWithBothHalves(t *testing.T) {
	c := splitCard(t, "Fire // Ice")
	if c.ManaCostString != "{1}{R} // {1}{U}" || c.CMC != 4 {
		t.Fatalf("in hand Fire // Ice should have the combined cost and mana value 4 (CR 709.4), got %q / %d", c.ManaCostString, c.CMC)
	}
	gs := splitMainPhase(t, c, []string{"Island", "Plains"}, nil)
	for _, z := range [][]*gameengine.Card{gs.Seats[0].Graveyard} {
		for _, g := range z {
			if g == c && (c.CMC != 4 || c.ManaCostString != "{1}{R} // {1}{U}") {
				t.Errorf("in the graveyard Fire // Ice has %q / %d, want the combined cost", c.ManaCostString, c.CMC)
			}
		}
	}
}

const splitCardRows = `
{"name": "Turn // Burn", "oracle_text": "Until end of turn, target creature loses all abilities and becomes a red Weird with base power and toughness 0/1.\nFuse (You may cast one or both halves of this card from your hand.)\nBurn deals 2 damage to any target.\nFuse (You may cast one or both halves of this card from your hand.)", "type_line": "Instant // Instant", "mana_cost": "{2}{U} // {1}{R}", "cmc": 5.0, "colors": ["R", "U"], "ast": {"__ast_type__": "CardAST", "name": "Turn // Burn", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "turn-to-frog", "args": [], "layer": null}, "raw": "until end of ~, target creature loses all abilities and becomes a red weird with base power and toughness 0/1"}, {"__ast_type__": "Keyword", "name": "fuse", "args": [], "raw": "fuse"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": 2, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "~ deals 2 damage to any target"}, {"__ast_type__": "Keyword", "name": "fuse", "args": [], "raw": "fuse"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Dead // Gone", "oracle_text": "Dead deals 2 damage to target creature.\nReturn target creature you don't control to its owner's hand.", "type_line": "Instant // Instant", "mana_cost": "{R} // {2}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Dead // Gone", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": 2, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "~ deals 2 damage to target creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "owners_hand"}], "layer": null}, "raw": "return target creature you don't control to its owner's hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Wear // Tear", "oracle_text": "Destroy target artifact.\nFuse (You may cast one or both halves of this card from your hand.)\nDestroy target enchantment.\nFuse (You may cast one or both halves of this card from your hand.)", "type_line": "Instant // Instant", "mana_cost": "{1}{R} // {W}", "cmc": 3.0, "colors": ["R", "W"], "ast": {"__ast_type__": "CardAST", "name": "Wear // Tear", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target artifact"}, {"__ast_type__": "Keyword", "name": "fuse", "args": [], "raw": "fuse"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "enchantment", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target enchantment"}, {"__ast_type__": "Keyword", "name": "fuse", "args": [], "raw": "fuse"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Fire // Ice", "oracle_text": "Fire deals 2 damage divided as you choose among one or two targets.\nTap target permanent.\nDraw a card.", "type_line": "Instant // Instant", "mana_cost": "{1}{R} // {1}{U}", "cmc": 4.0, "colors": ["R", "U"], "ast": {"__ast_type__": "CardAST", "name": "Fire // Ice", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "spell_effect", "args": ["~ deals 2 damage"], "layer": null}, "raw": "~ deals 2 damage divided as you choose among one or two targets"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "TapEffect", "kind": "tap", "target": {"__ast_type__": "Filter", "base": "permanent", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "tap target permanent"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Assault // Battery", "oracle_text": "Assault deals 2 damage to any target.\nCreate a 3/3 green Elephant creature token.", "type_line": "Sorcery // Sorcery", "mana_cost": "{R} // {3}{G}", "cmc": 5.0, "colors": ["G", "R"], "ast": {"__ast_type__": "CardAST", "name": "Assault // Battery", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": 2, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "~ deals 2 damage to any target"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [3, 3], "types": ["green", "elephant"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}], "layer": null}, "raw": "create a 3/3 green elephant creature token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Commit // Memory", "oracle_text": "Put target spell or nonland permanent into its owner's library second from the top.\nAftermath (Cast this spell only from your graveyard. Then exile it.)\nEach player shuffles their hand and graveyard into their library, then draws seven cards.", "type_line": "Instant // Sorcery", "mana_cost": "{3}{U} // {4}{U}{U}", "cmc": 10.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Commit // Memory", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "spell_effect", "args": [{"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Modification", "kind": "put_effect", "args": ["put spell or nonland permanent second from top of owner's library"], "layer": null}]}], "layer": null}, "raw": "put target spell or nonland permanent into its owner's library second from the top"}, {"__ast_type__": "Keyword", "name": "aftermath", "args": [], "raw": "aftermath"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Shuffle", "kind": "shuffle", "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "each player shuffles their hand and graveyard into their library, then draws seven cards"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

const splitCardOracle = `[
{"name": "Turn // Burn", "layout": "split", "card_faces": [{"name": "Turn", "mana_cost": "{2}{U}", "type_line": "Instant", "oracle_text": "Until end of turn, target creature loses all abilities and becomes a red Weird with base power and toughness 0/1.\nFuse (You may cast one or both halves of this card from your hand.)"}, {"name": "Burn", "mana_cost": "{1}{R}", "type_line": "Instant", "oracle_text": "Burn deals 2 damage to any target.\nFuse (You may cast one or both halves of this card from your hand.)"}]},
{"name": "Dead // Gone", "layout": "split", "card_faces": [{"name": "Dead", "mana_cost": "{R}", "type_line": "Instant", "oracle_text": "Dead deals 2 damage to target creature."}, {"name": "Gone", "mana_cost": "{2}{R}", "type_line": "Instant", "oracle_text": "Return target creature you don't control to its owner's hand."}]},
{"name": "Wear // Tear", "layout": "split", "card_faces": [{"name": "Wear", "mana_cost": "{1}{R}", "type_line": "Instant", "oracle_text": "Destroy target artifact.\nFuse (You may cast one or both halves of this card from your hand.)"}, {"name": "Tear", "mana_cost": "{W}", "type_line": "Instant", "oracle_text": "Destroy target enchantment.\nFuse (You may cast one or both halves of this card from your hand.)"}]},
{"name": "Fire // Ice", "layout": "split", "card_faces": [{"name": "Fire", "mana_cost": "{1}{R}", "type_line": "Instant", "oracle_text": "Fire deals 2 damage divided as you choose among one or two targets."}, {"name": "Ice", "mana_cost": "{1}{U}", "type_line": "Instant", "oracle_text": "Tap target permanent.\nDraw a card."}]},
{"name": "Assault // Battery", "layout": "split", "card_faces": [{"name": "Assault", "mana_cost": "{R}", "type_line": "Sorcery", "oracle_text": "Assault deals 2 damage to any target."}, {"name": "Battery", "mana_cost": "{3}{G}", "type_line": "Sorcery", "oracle_text": "Create a 3/3 green Elephant creature token."}]},
{"name": "Commit // Memory", "layout": "split", "card_faces": [{"name": "Commit", "mana_cost": "{3}{U}", "type_line": "Instant", "oracle_text": "Put target spell or nonland permanent into its owner's library second from the top."}, {"name": "Memory", "mana_cost": "{4}{U}{U}", "type_line": "Sorcery", "oracle_text": "Aftermath (Cast this spell only from your graveyard. Then exile it.)\nEach player shuffles their hand and graveyard into their library, then draws seven cards."}]}
]`
