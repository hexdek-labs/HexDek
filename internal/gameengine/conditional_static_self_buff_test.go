package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "As long as <condition>, this creature gets +X/+Y [and has <keyword>]"
// (conditional_static_self_buff.go) on verbatim prod ast_dataset.jsonl
// rows. 4 seats; the creature is on seat 1. Each card is checked with its
// condition unmet (base P/T, no keyword) and met (the bonus and keyword).

func condStaticLands(gs *GameState, seat, n int) {
	for i := 0; i < n; i++ {
		addBattlefield(gs, seat, "Forest", 0, 0, "land", "basic", "forest")
	}
}

func TestConditionalStaticSelfBuff_AppliesWhileConditionHolds(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(condStaticSelfBuffRows)))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		dp, dt int
		kw     string
		setup  func(gs *GameState, met bool)
	}{
		{"Gaelicat", 2, 0, "", func(gs *GameState, met bool) {
			addBattlefield(gs, 1, "Ornithopter", 0, 2, "artifact", "creature")
			if met {
				addBattlefield(gs, 1, "Sol Ring", 0, 0, "artifact")
			}
			// An opponent's artifacts never count.
			addBattlefield(gs, 2, "Opposing Relic", 0, 0, "artifact")
		}},
		{"Scorpion Sentinel", 3, 0, "", func(gs *GameState, met bool) {
			n := 6
			if met {
				n = 7
			}
			condStaticLands(gs, 1, n)
			condStaticLands(gs, 0, 9)
		}},
		{"Woodborn Behemoth", 4, 4, "trample", func(gs *GameState, met bool) {
			n := 7
			if met {
				n = 8
			}
			condStaticLands(gs, 1, n)
		}},
		{"Aerial Engineer", 2, 0, "flying", func(gs *GameState, met bool) {
			if met {
				addBattlefield(gs, 1, "Sol Ring", 0, 0, "artifact")
			}
			addBattlefield(gs, 3, "Opposing Relic", 0, 0, "artifact")
		}},
		{"Skirk Outrider", 2, 2, "trample", func(gs *GameState, met bool) {
			if met {
				addBattlefield(gs, 1, "Grizzly Beast", 2, 2, "creature", "beast")
			}
			addBattlefield(gs, 2, "Opposing Beast", 2, 2, "creature", "beast")
		}},
		{"Guul Draz Vampire", 2, 1, "intimidate", func(gs *GameState, met bool) {
			if met {
				gs.Seats[3].Life = 10
			}
			gs.Seats[1].Life = 5 // its controller's own life never counts
		}},
		{"Carnage Interpreter", 2, 2, "menace", func(gs *GameState, met bool) {
			gs.Seats[1].Hand = []*Card{{Name: "A", Owner: 1}}
			if !met {
				gs.Seats[1].Hand = append(gs.Seats[1].Hand, &Card{Name: "B", Owner: 1})
			}
		}},
		{"Ember Weaver", 1, 0, "first strike", func(gs *GameState, met bool) {
			// "you control a red permanent" reads colours, which are layered.
			c := addBattlefield(gs, 1, "Bear", 2, 2, "creature")
			if met {
				c.Card.Colors = []string{"R"}
			}
			o := addBattlefield(gs, 2, "Opposing Goblin", 1, 1, "creature")
			o.Card.Colors = []string{"R"}
		}},
		{"Gnarled Sage", 0, 2, "vigilance", func(gs *GameState, met bool) {
			gs.Seats[1].Turn.CardsDrawn = 1
			if met {
				gs.Seats[1].Turn.CardsDrawn = 2
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ast, ok := corpus.Get(tc.name)
			if !ok {
				t.Fatalf("fixture missing %q", tc.name)
			}
			type obs struct {
				p, t int
				kw   bool
			}
			var got [2]obs
			for i, met := range []bool{false, true} {
				gs := NewGameState(4, rand.New(rand.NewSource(36)), nil)
				gs.Active = 1
				tc.setup(gs, met)
				p := addBattlefieldWithAST(gs, 1, tc.name, 1, 1, ast, "creature")
				RegisterContinuousEffectsForPermanent(gs, p)
				gs.InvalidateCharacteristicsCache()
				got[i] = obs{gs.PowerOf(p), gs.ToughnessOf(p), tc.kw != "" && gs.HasKeywordOf(p, tc.kw)}
			}
			if got[0].p != 1 || got[0].t != 1 || got[0].kw {
				t.Errorf("condition unmet: %d/%d keyword=%v, want 1/1 and no %q", got[0].p, got[0].t, got[0].kw, tc.kw)
			}
			if got[1].p != 1+tc.dp || got[1].t != 1+tc.dt {
				t.Errorf("condition met: %d/%d, want %d/%d", got[1].p, got[1].t, 1+tc.dp, 1+tc.dt)
			}
			if tc.kw != "" && !got[1].kw {
				t.Errorf("condition met but no %s", tc.kw)
			}
		})
	}
}

const condStaticSelfBuffRows = `
{"name": "Gaelicat", "oracle_text": "Flying, vigilance\nAs long as you control two or more artifacts, this creature gets +2/+0.", "type_line": "Creature — Cat", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Gaelicat", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Keyword", "name": "vigilance", "args": [], "raw": "vigilance"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as you control two or more artifacts, this creature gets +2/+0"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as you control two or more artifacts, this creature gets +2/+0"], "layer": null}, "raw": "as long as you control two or more artifacts, this creature gets +2/+0"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Scorpion Sentinel", "oracle_text": "As long as you control seven or more lands, this creature gets +3/+0.", "type_line": "Artifact Creature — Robot Scorpion", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Scorpion Sentinel", "abilities": [{"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as you control seven or more lands, this creature gets +3/+0"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as you control seven or more lands, this creature gets +3/+0"], "layer": null}, "raw": "as long as you control seven or more lands, this creature gets +3/+0"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Woodborn Behemoth", "oracle_text": "As long as you control eight or more lands, this creature gets +4/+4 and has trample. (It can deal excess combat damage to the player or planeswalker it's attacking.)", "type_line": "Creature — Elemental", "mana_cost": "{3}{G}{G}", "cmc": 5.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Woodborn Behemoth", "abilities": [{"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as you control eight or more lands, this creature gets +4/+4 and has trample"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as you control eight or more lands, this creature gets +4/+4 and has trample"], "layer": null}, "raw": "as long as you control eight or more lands, this creature gets +4/+4 and has trample"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Aerial Engineer", "oracle_text": "As long as you control an artifact, this creature gets +2/+0 and has flying.", "type_line": "Creature — Human Artificer", "mana_cost": "{2}{W}{U}", "cmc": 4.0, "colors": ["U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Aerial Engineer", "abilities": [{"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as you control an artifact, this creature gets +2/+0 and has flying"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as you control an artifact, this creature gets +2/+0 and has flying"], "layer": null}, "raw": "as long as you control an artifact, this creature gets +2/+0 and has flying"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Skirk Outrider", "oracle_text": "As long as you control a Beast, this creature gets +2/+2 and has trample.", "type_line": "Creature — Goblin", "mana_cost": "{3}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Skirk Outrider", "abilities": [{"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as you control a beast, this creature gets +2/+2 and has trample"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as you control a beast, this creature gets +2/+2 and has trample"], "layer": null}, "raw": "as long as you control a beast, this creature gets +2/+2 and has trample"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Guul Draz Vampire", "oracle_text": "As long as an opponent has 10 or less life, this creature gets +2/+1 and has intimidate. (It can't be blocked except by artifact creatures and/or creatures that share a color with it.)", "type_line": "Creature — Vampire Rogue", "mana_cost": "{B}", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Guul Draz Vampire", "abilities": [{"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as an opponent has 10 or less life, this creature gets +2/+1 and has intimidate"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as an opponent has 10 or less life, this creature gets +2/+1 and has intimidate"], "layer": null}, "raw": "as long as an opponent has 10 or less life, this creature gets +2/+1 and has intimidate"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Carnage Interpreter", "oracle_text": "When this creature enters, discard your hand, then investigate four times. (To investigate, create a Clue token. It's an artifact with \"{2}, Sacrifice this token: Draw a card.\")\nAs long as you have one or fewer cards in hand, this creature gets +2/+2 and has menace.", "type_line": "Creature — Devil Detective", "mana_cost": "{1}{B/R}{B/R}", "cmc": 3.0, "colors": ["B", "R"], "ast": {"__ast_type__": "CardAST", "name": "Carnage Interpreter", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "repeat_n", "args": [4]}, "body": {"__ast_type__": "Modification", "kind": "draw_discard_effect", "args": ["discard your hand, then investigate"], "layer": null}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, discard your hand, then investigate four times"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as you have one or fewer cards in hand, this creature gets +2/+2 and has menace"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as you have one or fewer cards in hand, this creature gets +2/+2 and has menace"], "layer": null}, "raw": "as long as you have one or fewer cards in hand, this creature gets +2/+2 and has menace"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ember Weaver", "oracle_text": "Reach (This creature can block creatures with flying.)\nAs long as you control a red permanent, this creature gets +1/+0 and has first strike.", "type_line": "Creature — Spider", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Ember Weaver", "abilities": [{"__ast_type__": "Keyword", "name": "reach", "args": [], "raw": "reach"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as you control a red permanent, this creature gets +1/+0 and has first strike"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as you control a red permanent, this creature gets +1/+0 and has first strike"], "layer": null}, "raw": "as long as you control a red permanent, this creature gets +1/+0 and has first strike"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Gnarled Sage", "oracle_text": "Reach (This creature can block creatures with flying.)\nAs long as you've drawn two or more cards this turn, this creature gets +0/+2 and has vigilance. (Attacking doesn't cause it to tap.)", "type_line": "Creature — Treefolk Druid", "mana_cost": "{3}{G}{G}", "cmc": 5.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Gnarled Sage", "abilities": [{"__ast_type__": "Keyword", "name": "reach", "args": [], "raw": "reach"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as you've drawn two or more cards this turn, this creature gets +0/+2 and has vigilance"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as you've drawn two or more cards this turn, this creature gets +0/+2 and has vigilance"], "layer": null}, "raw": "as long as you've drawn two or more cards this turn, this creature gets +0/+2 and has vigilance"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
