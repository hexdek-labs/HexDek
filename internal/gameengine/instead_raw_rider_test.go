package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// The current export keeps an ability-word "instead" rider as raw text
// (ability_word [word, "condition_only", "<text>"]). A rider that restates
// the spell body with other numbers now resolves as that body with those
// numbers when the word's condition holds. Rows are verbatim
// ast_dataset.jsonl entries (Tragic Slip from the CI sample).
const insteadRawRows = `{"name": "Tragic Slip", "oracle_text": "Target creature gets -1/-1 until end of turn.\nMorbid — That creature gets -13/-13 until end of turn instead if a creature died this turn.", "type_line": "Instant", "mana_cost": "{B}", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Tragic Slip", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Buff", "kind": "buff", "power": -1, "toughness": -1, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}], "layer": null}, "raw": "target creature gets -1/-1 until end of turn"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "morbid", "args": []}, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["morbid", "condition_only", "that creature gets -13/-13 until end of turn instead if a creature died this turn"], "layer": null}, "raw": "morbid - that creature gets -13/-13 until end of turn instead if a creature died this turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Brimstone Volley", "oracle_text": "Brimstone Volley deals 3 damage to any target.\nMorbid — Brimstone Volley deals 5 damage instead if a creature died this turn.", "type_line": "Instant", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Brimstone Volley", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": 3, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "~ deals 3 damage to any target"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "morbid", "args": []}, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["morbid", "condition_only", "~ deals 5 damage instead if a creature died this turn"], "layer": null}, "raw": "morbid - ~ deals 5 damage instead if a creature died this turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}
{"name": "Grizzly Fate", "oracle_text": "Create two 2/2 green Bear creature tokens.\nThreshold — Create four 2/2 green Bear creature tokens instead if there are seven or more cards in your graveyard.\nFlashback {5}{G}{G} (You may cast this card from your graveyard for its flashback cost. Then exile it.)", "type_line": "Sorcery", "mana_cost": "{3}{G}{G}", "cmc": 5.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Grizzly Fate", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CreateToken", "kind": "create_token", "count": 2, "pt": [2, 2], "types": ["green", "bear"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}], "layer": null}, "raw": "create two 2/2 green bear creature tokens"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "threshold", "args": []}, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["threshold", "condition_only", "create four 2/2 green bear creature tokens instead if there are seven or more cards in your graveyard"], "layer": null}, "raw": "threshold - create four 2/2 green bear creature tokens instead if there are seven or more cards in your graveyard"}, {"__ast_type__": "Keyword", "name": "flashback", "args": ["{5}{g}{g}"], "raw": "flashback {5}{g}{g}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func insteadRawCard(t *testing.T, name string) *Card {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(insteadRawRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return &Card{Name: name, Owner: 0, AST: ast}
}

func insteadRawGame(morbid bool) *GameState {
	gs := NewGameState(4, rand.New(rand.NewSource(17)), nil)
	gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 6, "main", "precombat_main"
	if morbid {
		gs.TurnDeaths = 1
	}
	return gs
}

func insteadRawCast(t *testing.T, gs *GameState, c *Card, cost, colour string, cmc int, targets []Target) {
	t.Helper()
	c.ManaCostString, c.CMC = cost, cmc
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, c)
	AddMana(gs, gs.Seats[0], colour, cmc, "probe")
	if err := CastSpell(gs, 0, c, targets); err != nil {
		t.Fatalf("%s: %v", c.Name, err)
	}
	DrainStack(gs)
	StateBasedActions(gs)
}

func TestInsteadRaw_TragicSlipMorbid(t *testing.T) {
	for _, morbid := range []bool{false, true} {
		gs := insteadRawGame(morbid)
		wurm := addBattlefield(gs, 1, "Craw Wurm", 6, 4, "creature")
		slip := insteadRawCard(t, "Tragic Slip")
		slip.Types = []string{"instant"}
		insteadRawCast(t, gs, slip, "{B}", "B", 1, []Target{{Kind: TargetKindPermanent, Permanent: wurm, Seat: 1}})
		if morbid {
			if onBattlefield(gs, wurm) {
				t.Fatalf("morbid: Tragic Slip should give -13/-13 and kill Craw Wurm, it is %d/%d", gs.PowerOf(wurm), gs.ToughnessOf(wurm))
			}
		} else if !onBattlefield(gs, wurm) || gs.PowerOf(wurm) != 5 || gs.ToughnessOf(wurm) != 3 {
			t.Fatalf("no morbid: Craw Wurm should be 5/3, got %d/%d on=%v", gs.PowerOf(wurm), gs.ToughnessOf(wurm), onBattlefield(gs, wurm))
		}
	}
}

// Siblings (not on the benchmark): Brimstone Volley (morbid, 3 -> 5
// damage) and Grizzly Fate (threshold, two -> four Bears).
func TestInsteadRaw_BrimstoneVolleyMorbid(t *testing.T) {
	for _, morbid := range []bool{false, true} {
		gs := insteadRawGame(morbid)
		before := gs.Seats[2].Life
		bv := insteadRawCard(t, "Brimstone Volley")
		bv.Types = []string{"instant"}
		insteadRawCast(t, gs, bv, "{2}{R}", "R", 3, []Target{{Kind: TargetKindSeat, Seat: 2}})
		want := 3
		if morbid {
			want = 5
		}
		if got := before - gs.Seats[2].Life; got != want {
			t.Fatalf("morbid=%v: Brimstone Volley dealt %d, want %d", morbid, got, want)
		}
	}
}

func TestInsteadRaw_GrizzlyFateThreshold(t *testing.T) {
	for _, threshold := range []bool{false, true} {
		gs := insteadRawGame(false)
		if threshold {
			for i := 0; i < 7; i++ {
				gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, &Card{Name: "Filler", Owner: 0, Types: []string{"sorcery"}})
			}
		}
		gf := insteadRawCard(t, "Grizzly Fate")
		gf.Types = []string{"sorcery"}
		insteadRawCast(t, gs, gf, "{3}{G}{G}", "G", 5, nil)
		bears := 0
		for _, p := range gs.Seats[0].Battlefield {
			if p.IsToken() {
				bears++
			}
		}
		want := 2
		if threshold {
			want = 4
		}
		if bears != want {
			t.Fatalf("threshold=%v: %d Bears, want %d", threshold, bears, want)
		}
	}
}
