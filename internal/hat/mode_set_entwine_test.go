package hat

// Entwine (CR 702.42a): the caster may choose every mode instead of the
// number specified, paying the entwine cost. Entwine spells export their
// modes as text plus an entwine keyword; nothing ever offered to entwine,
// so Rain of Rust destroyed an artifact OR a land, never both. Rows
// verbatim from the live AST export; four seats, the opponent with the
// board is not seat 1.

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

func entwineCorpus(t *testing.T) *astload.Corpus {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(entwineRows))
	if err != nil {
		t.Fatal(err)
	}
	return corpus
}

// Rain of Rust: with {3}{R}{R} + {3}{R} the caster entwines and both the
// artifact and the land go; with only {3}{R}{R}, one of them.
func TestEntwine_RainOfRust(t *testing.T) {
	for _, tc := range []struct {
		name     string
		entwine  bool
		wantGone int
		hat      gameengine.Hat
	}{
		{"greedy entwines", true, 2, &GreedyHat{}},
		{"yggdrasil entwines", true, 2, NewYggdrasilHat(nil, 0)},
		{"no mana for entwine", false, 1, &GreedyHat{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gs := modeSetGame(t, tc.hat)
			relic := modeSetPerm(gs, 2, "Relic", []string{"artifact"}, 0, 0)
			field := modeSetPerm(gs, 2, "Field", []string{"land"}, 0, 0)
			gameengine.AddMana(gs, gs.Seats[0], "R", 2, "test")
			gameengine.AddMana(gs, gs.Seats[0], "C", 3, "test")
			if tc.entwine {
				gameengine.AddMana(gs, gs.Seats[0], "R", 1, "test")
				gameengine.AddMana(gs, gs.Seats[0], "C", 3, "test")
			}
			modeSetCast(t, gs, entwineCorpus(t), "Rain of Rust", "{3}{R}{R}", 5, []string{"instant"})
			gone := 0
			for _, p := range []*gameengine.Permanent{relic, field} {
				if !modeSetOnBF(gs, p) {
					gone++
				}
			}
			if gone != tc.wantGone {
				t.Errorf("Rain of Rust destroyed %d of artifact+land, want %d", gone, tc.wantGone)
			}
			if got := gameengine.EnsureTypedPool(gs.Seats[0]).Total(); got != 0 {
				t.Errorf("pool %d after the cast, want 0", got)
			}
		})
	}
}

// Barbed Lightning (entwine {2}; not on the benchmark): entwined, it
// deals 3 to the opposing creature AND 3 to an opponent.
func TestEntwine_BarbedLightningBothModes(t *testing.T) {
	gs := modeSetGame(t, NewYggdrasilHat(nil, 0))
	ogre := modeSetPerm(gs, 3, "Ogre", []string{"creature", "ogre"}, 3, 3)
	before := make([]int, 4)
	for i, s := range gs.Seats {
		before[i] = s.Life
	}
	gameengine.AddMana(gs, gs.Seats[0], "R", 1, "test")
	gameengine.AddMana(gs, gs.Seats[0], "C", 4, "test")
	modeSetCast(t, gs, entwineCorpus(t), "Barbed Lightning", "{2}{R}", 3, []string{"sorcery"})
	if modeSetOnBF(gs, ogre) {
		t.Errorf("the creature mode did not happen")
	}
	burned := 0
	for i := 1; i < 4; i++ {
		if gs.Seats[i].Life == before[i]-3 {
			burned++
		}
	}
	if burned != 1 {
		t.Errorf("%d opponents took 3, want 1", burned)
	}
	if got := gameengine.EnsureTypedPool(gs.Seats[0]).Total(); got != 0 {
		t.Errorf("pool %d after the cast, want 0 (entwine {2} paid)", got)
	}
}

const entwineRows = `{"name": "Rain of Rust", "oracle_text": "Choose one —\n• Destroy target artifact.\n• Destroy target land.\nEntwine {3}{R} (Choose both if you pay the entwine cost.)", "type_line": "Instant", "mana_cost": "{3}{R}{R}", "cmc": 5.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Rain of Rust", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["choose one — • destroy target artifact. ; • destroy target land"], "layer": null}, "raw": "choose one — • destroy target artifact. ; • destroy target land"}, {"__ast_type__": "Keyword", "name": "entwine", "args": ["{3}{r}"], "raw": "entwine {3}{r}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Barbed Lightning", "oracle_text": "Choose one —\n• Barbed Lightning deals 3 damage to target creature.\n• Barbed Lightning deals 3 damage to target player or planeswalker.\nEntwine {2} (Choose both if you pay the entwine cost.)", "type_line": "Instant", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Barbed Lightning", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["choose one — • ~ deals 3 damage to target creature. ; • ~ deals 3 damage to target player or planeswalker"], "layer": null}, "raw": "choose one — • ~ deals 3 damage to target creature. ; • ~ deals 3 damage to target player or planeswalker"}, {"__ast_type__": "Keyword", "name": "entwine", "args": ["{2}"], "raw": "entwine {2}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
