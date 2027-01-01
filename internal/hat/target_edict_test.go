package hat

// Two text clauses modal modes use did nothing: "target opponent
// sacrifices a creature of their choice" (the residual reader knew "that
// player" and "each opponent" but not a targeted player) and "target
// opponent reveals their hand. you may choose a <kind> card from it. that
// player discards that card". Pharika's Libation / Silverquill Command
// rows are live; Extract the Truth's is from a candidate export without its
// inert per-card placeholder (not yet live). Four seats.

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

func edictCorpus(t *testing.T) *astload.Corpus {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(edictRows))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// Pharika's Libation: the opponent with a creature sacrifices it; the
// caster keeps theirs.
func TestTargetEdict_PharikasLibation(t *testing.T) {
	gs := modeSetGame(t, &GreedyHat{})
	mine := modeSetPerm(gs, 0, "Bear", []string{"creature", "bear"}, 2, 2)
	theirs := modeSetPerm(gs, 2, "Ogre", []string{"creature", "ogre"}, 3, 3)
	gameengine.AddMana(gs, gs.Seats[0], "B", 1, "test")
	gameengine.AddMana(gs, gs.Seats[0], "C", 1, "test")
	modeSetCast(t, gs, edictCorpus(t), "Pharika's Libation", "{1}{B}", 2, []string{"sorcery"})
	if !modeSetOnBF(gs, mine) || modeSetOnBF(gs, theirs) {
		t.Errorf("target opponent sacrifices a creature: own bear alive=%v, opposing ogre alive=%v", modeSetOnBF(gs, mine), modeSetOnBF(gs, theirs))
	}
}

// Silverquill Command's edict mode (choose two; not on the benchmark).
func TestTargetEdict_SilverquillCommand(t *testing.T) {
	gs := modeSetGame(t, &GreedyHat{})
	theirs := modeSetPerm(gs, 3, "Ogre", []string{"creature", "ogre"}, 3, 3)
	gameengine.AddMana(gs, gs.Seats[0], "W", 1, "test")
	gameengine.AddMana(gs, gs.Seats[0], "B", 1, "test")
	gameengine.AddMana(gs, gs.Seats[0], "C", 2, "test")
	modeSetCast(t, gs, edictCorpus(t), "Silverquill Command", "{2}{W}{B}", 4, []string{"sorcery"})
	if modeSetOnBF(gs, theirs) {
		t.Errorf("the opposing creature survived Silverquill Command")
	}
}

// Extract the Truth's first mode takes the opponent's best creature /
// enchantment / planeswalker card from hand.
func TestRevealDiscard_ExtractTheTruth(t *testing.T) {
	gs := modeSetGame(t, &GreedyHat{})
	big := &gameengine.Card{Name: "Big Beast", Owner: 2, Types: []string{"creature"}, CMC: 6}
	land := &gameengine.Card{Name: "Swamp", Owner: 2, Types: []string{"land"}}
	gs.Seats[2].Hand = append(gs.Seats[2].Hand, big, land)
	gameengine.AddMana(gs, gs.Seats[0], "B", 1, "test")
	gameengine.AddMana(gs, gs.Seats[0], "C", 1, "test")
	modeSetCast(t, gs, edictCorpus(t), "Extract the Truth", "{1}{B}", 2, []string{"sorcery"})
	for _, c := range gs.Seats[2].Hand {
		if c == big {
			t.Errorf("the creature card stayed in the opponent's hand")
		}
	}
}

const edictRows = `{"name": "Pharika's Libation", "oracle_text": "Choose one —\n• Target opponent sacrifices a creature of their choice.\n• Target opponent sacrifices an enchantment of their choice.", "type_line": "Instant", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Pharika's Libation", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["choose one — • target opponent sacrifices a creature of their choice. ; • target opponent sacrifices an enchantment of their choice"], "layer": null}, "raw": "choose one — • target opponent sacrifices a creature of their choice. ; • target opponent sacrifices an enchantment of their choice"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Silverquill Command", "oracle_text": "Choose two —\n• Target creature gets +3/+3 and gains flying until end of turn.\n• Return target creature card with mana value 2 or less from your graveyard to the battlefield.\n• Target player draws a card and loses 1 life.\n• Target opponent sacrifices a creature of their choice.", "type_line": "Sorcery", "mana_cost": "{2}{W}{B}", "cmc": 4.0, "colors": ["B", "W"], "ast": {"__ast_type__": "CardAST", "name": "Silverquill Command", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["choose two — • target creature gets +3/+3 and gains flying until end of turn. ; • return target creature card with mana value 2 or less from your graveyard to the battlefield. ; • target player draws a card and loses 1 life. ; • target opponent sacrifices a creature of their choice"], "layer": null}, "raw": "choose two — • target creature gets +3/+3 and gains flying until end of turn. ; • return target creature card with mana value 2 or less from your graveyard to the battlefield. ; • target player draws a card and loses 1 life. ; • target opponent sacrifices a creature of their choice"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Extract the Truth", "oracle_text": "Choose one —\n• Target opponent reveals their hand. You may choose a creature, enchantment, or planeswalker card from it. That player discards that card.\n• Target opponent sacrifices an enchantment of their choice.", "type_line": "Sorcery", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Extract the Truth", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["choose one — • target opponent reveals their hand. you may choose a creature, enchantment, or planeswalker card from it. that player discards that card. ; • target opponent sacrifices an enchantment of their choice"], "layer": null}, "raw": "choose one — • target opponent reveals their hand. you may choose a creature, enchantment, or planeswalker card from it. that player discards that card. ; • target opponent sacrifices an enchantment of their choice"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
