package hat

// Modal spells that let their caster choose HOW MANY modes ("choose one
// or more", "choose one or both", escalate) ran exactly one mode: the
// engine had no decision for extra modes. Rows verbatim from the live
// AST export; four seats, the opponent with the board is not seat 1.

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

func modeSetCorpus(t *testing.T) *astload.Corpus {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(modeSetRows))
	if err != nil {
		t.Fatal(err)
	}
	return corpus
}

func modeSetGame(t *testing.T, h gameengine.Hat) *gameengine.GameState {
	t.Helper()
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(7)), nil)
	gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 6, "main", "precombat_main"
	for i, s := range gs.Seats {
		s.Hat = &GreedyHat{}
		for k := 0; k < 10; k++ {
			s.Library = append(s.Library, &gameengine.Card{Name: "Wastes", Owner: i, Types: []string{"land", "basic"}})
		}
	}
	gs.Seats[0].Hat = h
	// The ride-along legality validator checks the escalate / entwine
	// mana is counted in the cost (CR 601.2f-h).
	gs.Legality = gameengine.NewLegalityValidator(7)
	return gs
}

func modeSetPerm(gs *gameengine.GameState, seat int, name string, types []string, p, tough int) *gameengine.Permanent {
	perm := &gameengine.Permanent{
		Card:       &gameengine.Card{Name: name, Owner: seat, Types: types, BasePower: p, BaseToughness: tough},
		Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(),
		Counters: map[string]int{}, Flags: map[string]int{},
	}
	if name == "Planeswalker" {
		perm.Counters["loyalty"] = 4
	}
	gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, perm)
	return perm
}

func modeSetOnBF(gs *gameengine.GameState, p *gameengine.Permanent) bool {
	for _, s := range gs.Seats {
		for _, q := range s.Battlefield {
			if q == p {
				return true
			}
		}
	}
	return false
}

func modeSetCast(t *testing.T, gs *gameengine.GameState, corpus *astload.Corpus, name, cost string, cmc int, types []string) {
	t.Helper()
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("%s not in corpus", name)
	}
	c := &gameengine.Card{Name: name, AST: ast, Owner: 0, Types: types, ManaCostString: cost, CMC: cmc}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, c)
	if err := gameengine.CastSpell(gs, 0, c, nil); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	for len(gs.Stack) > 0 {
		gameengine.ResolveStackTop(gs)
	}
	for _, v := range gs.Legality.Violations {
		if v.Rule == "601.2f-h" {
			t.Errorf("cost violation casting %s: %+v", name, v)
		}
	}
}

// Casualties of War: one permanent of each type on an opponent's board,
// every mode chosen, all five destroyed (CR 700.2a, 608.2c).
func TestModeSet_CasualtiesOfWarChoosesEveryUsefulMode(t *testing.T) {
	for _, tc := range []struct {
		name string
		hat  gameengine.Hat
	}{
		{"greedy", &GreedyHat{}},
		{"yggdrasil", NewYggdrasilHat(nil, 0)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			corpus := modeSetCorpus(t)
			gs := modeSetGame(t, tc.hat)
			opp := 2
			victims := []*gameengine.Permanent{
				modeSetPerm(gs, opp, "Relic", []string{"artifact"}, 0, 0),
				modeSetPerm(gs, opp, "Ogre", []string{"creature", "ogre"}, 3, 3),
				modeSetPerm(gs, opp, "Glyph", []string{"enchantment"}, 0, 0),
				modeSetPerm(gs, opp, "Field", []string{"land"}, 0, 0),
				modeSetPerm(gs, opp, "Planeswalker", []string{"planeswalker"}, 0, 0),
			}
			mine := modeSetPerm(gs, 0, "Bear", []string{"creature", "bear"}, 2, 2)
			gameengine.AddMana(gs, gs.Seats[0], "B", 2, "test")
			gameengine.AddMana(gs, gs.Seats[0], "G", 2, "test")
			gameengine.AddMana(gs, gs.Seats[0], "C", 2, "test")
			modeSetCast(t, gs, corpus, "Casualties of War", "{2}{B}{B}{G}{G}", 6, []string{"sorcery"})
			for _, v := range victims {
				if modeSetOnBF(gs, v) {
					t.Errorf("%s survived Casualties of War", v.Card.Name)
				}
			}
			if !modeSetOnBF(gs, mine) {
				t.Errorf("the caster's own creature was destroyed")
			}
		})
	}
}

// Collective Defiance: escalate {1} per mode beyond the first (CR
// 702.120a). With {1}{R}{R} + {1} it burns the creature and the opponent
// and pays the extra {1}; with only {1}{R}{R} it gets one mode.
func TestModeSet_CollectiveDefianceEscalate(t *testing.T) {
	for _, tc := range []struct {
		name      string
		extra     int
		wantModes int
	}{
		{"one escalate paid", 1, 2},
		{"no mana for escalate", 0, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			corpus := modeSetCorpus(t)
			gs := modeSetGame(t, &GreedyHat{})
			opp := 3
			ogre := modeSetPerm(gs, opp, "Ogre", []string{"creature", "ogre"}, 3, 3)
			gs.Seats[0].Hand = nil
			gameengine.AddMana(gs, gs.Seats[0], "R", 2, "test")
			gameengine.AddMana(gs, gs.Seats[0], "C", 1+tc.extra, "test")
			lifeBefore := make([]int, 4)
			for i, s := range gs.Seats {
				lifeBefore[i] = s.Life
			}
			modeSetCast(t, gs, corpus, "Collective Defiance", "{1}{R}{R}", 3, []string{"sorcery"})
			if got := gameengine.EnsureTypedPool(gs.Seats[0]).Total(); got != 0 {
				t.Errorf("pool %d after the cast, want 0 (escalate paid from the spare mana)", got)
			}
			modes := 0
			if !modeSetOnBF(gs, ogre) {
				modes++
			}
			burned := 0
			for i := 1; i < 4; i++ {
				if gs.Seats[i].Life == lifeBefore[i]-3 {
					burned++
				}
			}
			if burned > 1 {
				t.Fatalf("%d opponents lost 3 life, want at most 1", burned)
			}
			modes += burned
			if modes != tc.wantModes {
				t.Errorf("Collective Defiance ran %d damage modes, want %d", modes, tc.wantModes)
			}
		})
	}
}

// Branching Bolt ("choose one or both", not on the benchmark): an
// opposing flyer and an opposing ground creature, both modes, both dealt 3.
func TestModeSet_BranchingBoltChoosesBoth(t *testing.T) {
	corpus := modeSetCorpus(t)
	gs := modeSetGame(t, NewYggdrasilHat(nil, 0))
	a := modeSetPerm(gs, 2, "Ogre", []string{"creature", "ogre"}, 3, 3)
	b := modeSetPerm(gs, 3, "Roc", []string{"creature", "bird"}, 3, 3)
	addKeyword(b, "flying")
	gameengine.AddMana(gs, gs.Seats[0], "R", 1, "test")
	gameengine.AddMana(gs, gs.Seats[0], "G", 1, "test")
	gameengine.AddMana(gs, gs.Seats[0], "C", 1, "test")
	modeSetCast(t, gs, corpus, "Branching Bolt", "{1}{R}{G}", 3, []string{"instant"})
	if modeSetOnBF(gs, a) || modeSetOnBF(gs, b) {
		t.Errorf("Branching Bolt killed only one of two creatures (ogre alive=%v, roc alive=%v)", modeSetOnBF(gs, a), modeSetOnBF(gs, b))
	}
}

const modeSetRows = `{"name": "Casualties of War", "oracle_text": "Choose one or more —\n• Destroy target artifact.\n• Destroy target creature.\n• Destroy target enchantment.\n• Destroy target land.\n• Destroy target planeswalker.", "type_line": "Sorcery", "mana_cost": "{2}{B}{B}{G}{G}", "cmc": 6.0, "colors": ["B", "G"], "ast": {"__ast_type__": "CardAST", "name": "Casualties of War", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "enchantment", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "land", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "planeswalker", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "pick": "1+", "or_more": true}], "layer": null}, "raw": "choose one or more — • destroy target artifact. ; • destroy target creature. ; • destroy target enchantment. ; • destroy target land. ; • destroy target planeswalker"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Collective Defiance", "oracle_text": "Escalate {1} (Pay this cost for each mode chosen beyond the first.)\nChoose one or more —\n• Target player discards all the cards in their hand, then draws that many cards.\n• Collective Defiance deals 4 damage to target creature.\n• Collective Defiance deals 3 damage to target opponent or planeswalker.", "type_line": "Sorcery", "mana_cost": "{1}{R}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Collective Defiance", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "keyword_escalate", "args": ["{1}"], "layer": null}, "raw": "escalate {1}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "Modification", "kind": "targeted_effect", "args": ["target player discards all the cards in their hand, then draws that many cards"], "layer": null}, {"__ast_type__": "Damage", "kind": "damage", "amount": 4, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, {"__ast_type__": "Damage", "kind": "damage", "amount": 3, "target": {"__ast_type__": "Filter", "base": "opponent", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "pick": "1+", "or_more": true}], "layer": null}, "raw": "choose one or more — • target player discards all the cards in their hand, then draws that many cards. ; • ~ deals 4 damage to target creature. ; • ~ deals 3 damage to target opponent or planeswalker"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Branching Bolt", "oracle_text": "Choose one or both —\n• Branching Bolt deals 3 damage to target creature with flying.\n• Branching Bolt deals 3 damage to target creature without flying.", "type_line": "Instant", "mana_cost": "{1}{R}{G}", "cmc": 3.0, "colors": ["G", "R"], "ast": {"__ast_type__": "CardAST", "name": "Branching Bolt", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "Damage", "kind": "damage", "amount": 3, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, {"__ast_type__": "Damage", "kind": "damage", "amount": 3, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "pick": "1+", "or_more": true}], "layer": null}, "raw": "choose one or both — • ~ deals 3 damage to target creature with flying. ; • ~ deals 3 damage to target creature without flying"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
