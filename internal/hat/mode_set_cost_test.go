package hat

// Non-mana escalate and entwine costs: "tap an untapped creature you
// control" (Collective Effort) and "sacrifice three lands" (Betrayal of
// Flesh) were not modelled, so those spells could never take more than
// one mode. They now go through the shared additional-cost reader (CR
// 702.120a, 702.42a; paid like any additional cost, CR 601.2f-h). Four
// seats, the opponent with the board is not seat 1.

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

func costCorpus(t *testing.T) *astload.Corpus {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(costRows))
	if err != nil {
		t.Fatal(err)
	}
	return corpus
}

// Betrayal of Flesh (live row): entwined by sacrificing three lands, it
// destroys the opposing creature AND returns the creature card.
func TestModeCost_BetrayalOfFleshEntwinesBySacrificingLands(t *testing.T) {
	gs := modeSetGame(t, &GreedyHat{})
	ogre := modeSetPerm(gs, 2, "Ogre", []string{"creature", "ogre"}, 3, 3)
	var lands []*gameengine.Permanent
	for i := 0; i < 3; i++ {
		lands = append(lands, modeSetPerm(gs, 0, "Swamp", []string{"land", "basic", "swamp"}, 0, 0))
	}
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, &gameengine.Card{Name: "Old Bear", Owner: 0, Types: []string{"creature", "bear"}, BasePower: 2, BaseToughness: 2})
	gameengine.AddMana(gs, gs.Seats[0], "B", 1, "test")
	gameengine.AddMana(gs, gs.Seats[0], "C", 3, "test")
	modeSetCast(t, gs, costCorpus(t), "Betrayal of Flesh", "{3}{B}", 4, []string{"instant"})
	if modeSetOnBF(gs, ogre) {
		t.Errorf("the destroy mode did not happen")
	}
	back := false
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card != nil && p.Card.Name == "Old Bear" {
			back = true
		}
	}
	if !back {
		t.Errorf("the return mode did not happen")
	}
	for _, l := range lands {
		if modeSetOnBF(gs, l) {
			t.Errorf("a land was not sacrificed for entwine")
		}
	}
}

// Collective Effort (not on the benchmark): escalate by tapping creatures.
// Its row is from a candidate export without its per-card stub (a Choice
// plus an escalate keyword "tap an untapped creature you control"), not
// yet live.
func TestModeCost_CollectiveEffortEscalatesByTapping(t *testing.T) {
	gs := modeSetGame(t, &GreedyHat{})
	glyph := modeSetPerm(gs, 3, "Glyph", []string{"enchantment"}, 0, 0)
	big := modeSetPerm(gs, 3, "Giant", []string{"creature", "giant"}, 5, 5)
	a := modeSetPerm(gs, 0, "Bear", []string{"creature", "bear"}, 2, 2)
	b := modeSetPerm(gs, 0, "Cub", []string{"creature", "bear"}, 1, 1)
	gameengine.AddMana(gs, gs.Seats[0], "W", 2, "test")
	gameengine.AddMana(gs, gs.Seats[0], "C", 2, "test")
	modeSetCast(t, gs, costCorpus(t), "Collective Effort", "{1}{W}{W}", 3, []string{"sorcery"})
	if modeSetOnBF(gs, glyph) || modeSetOnBF(gs, big) {
		t.Errorf("escalated modes missing: enchantment alive=%v, power-5 creature alive=%v", modeSetOnBF(gs, glyph), modeSetOnBF(gs, big))
	}
	if tapped := btoi(a.Tapped) + btoi(b.Tapped); tapped < 1 {
		t.Errorf("no creature tapped to pay escalate")
	}
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

const costRows = `{"name": "Betrayal of Flesh", "oracle_text": "Choose one —\n• Destroy target creature.\n• Return target creature card from your graveyard to the battlefield.\nEntwine—Sacrifice three lands. (Choose both if you pay the entwine cost.)", "type_line": "Instant", "mana_cost": "{5}{B}", "cmc": 6.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Betrayal of Flesh", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["choose one — • destroy target creature. ; • return target creature card from your graveyard to the battlefield"], "layer": null}, "raw": "choose one — • destroy target creature. ; • return target creature card from your graveyard to the battlefield"}, {"__ast_type__": "Keyword", "name": "entwine", "args": ["sacrifice three lands"], "raw": "entwine-sacrifice three lands"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Collective Effort", "oracle_text": "Escalate—Tap an untapped creature you control. (Pay this cost for each mode chosen beyond the first.)\nChoose one or more —\n• Destroy target creature with power 4 or greater.\n• Destroy target enchantment.\n• Put a +1/+1 counter on each creature target player controls.", "type_line": "Sorcery", "mana_cost": "{1}{W}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Collective Effort", "abilities": [{"__ast_type__": "Keyword", "name": "escalate", "args": ["tap an untapped creature you control"], "raw": "escalate-tap an untapped creature you control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "enchantment", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "pick": "1+", "or_more": true}], "layer": null}, "raw": "choose one or more — • destroy target creature with power 4 or greater. ; • destroy target enchantment. ; • put a +1/+1 counter on each creature target player controls"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
