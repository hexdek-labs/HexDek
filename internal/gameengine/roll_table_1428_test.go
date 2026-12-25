package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1428 — "Roll a d20" result tables. The export splits each row into
// its own Static with no args, so a row resolved as an unhandled
// modification (parser_gap) and a sentence under a row resolved on every
// roll (Herald of Hadar's "create two Treasure tokens" belongs to the 20
// row only). Rows are verbatim prod ast_dataset.jsonl entries.
const rollTableRows = `
{"name": "Herald of Hadar", "oracle_text": "Circle of Death — {5}{B}: Roll a d20.\n1—9 | Each opponent loses 2 life.\n10—19 | Each opponent loses 2 life and you gain 2 life.\n20 | Each opponent loses 2 life and you gain 2 life. Create two Treasure tokens. (They're artifacts with \"{T}, Sacrifice this token: Add one mana of any color.\")", "type_line": "Creature — Human Warlock", "mana_cost": "{4}{B}", "cmc": 5.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Herald of Hadar", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["circle of death - {5}{b}"]}, "effect": {"__ast_type__": "Modification", "kind": "roll_die", "args": [20], "layer": null}, "timing_restriction": null, "raw": "circle of death - {5}{b}: roll a d20"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "roll_table_row", "args": [], "layer": null}], "layer": null}, "raw": "1-9 | each opponent loses 2 life"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Modification", "kind": "roll_table_row", "args": [], "layer": null}, {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}], "layer": null}, "raw": "10-19 | each opponent loses 2 life and you gain 2 life"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Modification", "kind": "roll_table_row", "args": [], "layer": null}, {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}], "layer": null}, "raw": "20 | each opponent loses 2 life and you gain 2 life"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CreateToken", "kind": "create_token", "count": 2, "pt": null, "types": ["treasure", "artifact", "token"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}], "layer": null}, "raw": "create two treasure tokens"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Cone of Cold", "oracle_text": "Roll a d20.\n1—9 | Tap all creatures your opponents control.\n10—19 | Tap all creatures your opponents control. Those creatures don't untap during their controllers' next untap steps.\n20 | Tap all creatures your opponents control. Those creatures don't untap during their controllers' next untap steps. Until your next turn, creatures your opponents control enter tapped.", "type_line": "Sorcery", "mana_cost": "{3}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Cone of Cold", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "roll_die", "args": [20], "layer": null}], "layer": null}, "raw": "roll a d20"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "roll_table_row", "args": [], "layer": null}], "layer": null}, "raw": "1-9 | tap all creatures your opponents control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "roll_table_row", "args": [], "layer": null}], "layer": null}, "raw": "10-19 | tap all creatures your opponents control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "no_untap", "args": [], "layer": null}, "raw": "those creatures don't untap during their controllers' next untap steps"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "roll_table_row", "args": [], "layer": null}], "layer": null}, "raw": "20 | tap all creatures your opponents control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "no_untap", "args": [], "layer": null}, "raw": "those creatures don't untap during their controllers' next untap steps"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "opp_enter_tapped", "args": [], "layer": null}, "raw": "until your next turn, creatures your opponents control enter tapped"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func rollTableAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(rollTableRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no AST row for %q", name)
	}
	return ast
}

// rollTableRng returns an Rng whose first Intn(20) roll is want.
func rollTableRng(t *testing.T, want int) *rand.Rand {
	t.Helper()
	for seed := int64(1); seed < 10000; seed++ {
		if rand.New(rand.NewSource(seed)).Intn(20)+1 == want {
			return rand.New(rand.NewSource(seed))
		}
	}
	t.Fatalf("no seed rolls %d", want)
	return nil
}

func rollTableGame(t *testing.T, roll int) *GameState {
	t.Helper()
	gs := NewGameState(2, rand.New(rand.NewSource(1)), nil)
	gs.Active, gs.Turn = 0, 3
	gs.Phase, gs.Step = "main", "precombat_main"
	for s := 0; s < 2; s++ {
		for i := 0; i < 5; i++ {
			gs.Seats[s].Library = append(gs.Seats[s].Library, &Card{Name: "Forest", Owner: s, Types: []string{"land"}})
		}
	}
	gs.Rng = rollTableRng(t, roll)
	return gs
}

func rollTableTreasures(gs *GameState, seat int) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		for _, ty := range p.Card.Types {
			if strings.EqualFold(ty, "treasure") {
				n++
				break
			}
		}
	}
	return n
}

// activateHerald resolves Herald of Hadar's "{5}{B}: Roll a d20" the way
// the activation path does: the ability's effect, then the sentences the
// parser split off after it.
func activateHerald(t *testing.T, roll int) (*GameState, *Permanent) {
	t.Helper()
	gs := rollTableGame(t, roll)
	ast := rollTableAST(t, "Herald of Hadar")
	src := &Permanent{Card: &Card{Name: "Herald of Hadar", AST: ast, Owner: 0, Types: []string{"creature", "human", "warlock"}, BasePower: 2, BaseToughness: 2},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, src)
	gs.Seats[0].Life, gs.Seats[1].Life = 40, 40
	idx := -1
	for i, ab := range ast.Abilities {
		if a, ok := ab.(*gameast.Activated); ok && strings.Contains(a.Raw, "d20") {
			idx = i
		}
	}
	if idx < 0 {
		t.Fatal("Herald of Hadar has no roll ability")
	}
	ResolveEffect(gs, src, ast.Abilities[idx].(*gameast.Activated).Effect)
	resolveContinuations(gs, src, idx)
	return gs, src
}

func TestRollTable_HeraldOfHadarLowRollOnlyDrains(t *testing.T) {
	gs, src := activateHerald(t, 5)
	if got := gs.Seats[1].Life; got != 38 {
		t.Fatalf("opponent life %d after a roll of 5, want 38 (1-9: each opponent loses 2 life)", got)
	}
	if got := gs.Seats[0].Life; got != 40 {
		t.Fatalf("controller life %d after a roll of 5, want 40 (the gain is the 10-19 / 20 rows)", got)
	}
	if got := rollTableTreasures(gs, 0); got != 0 {
		t.Fatalf("%d Treasures after a roll of 5, want 0 (Treasures are the 20 row only)", got)
	}
	if src.Flags["parser_gap"] != 0 {
		t.Fatalf("parser_gap=%d resolving a recognised row", src.Flags["parser_gap"])
	}
}

func TestRollTable_HeraldOfHadarTwentyMakesTreasure(t *testing.T) {
	gs, _ := activateHerald(t, 20)
	if got := gs.Seats[1].Life; got != 38 {
		t.Fatalf("opponent life %d after a 20, want 38", got)
	}
	if got := gs.Seats[0].Life; got != 42 {
		t.Fatalf("controller life %d after a 20, want 42", got)
	}
	if got := rollTableTreasures(gs, 0); got != 2 {
		t.Fatalf("%d Treasures after a 20, want 2", got)
	}
}

func TestRollTable_ConeOfColdTapsOpponents(t *testing.T) {
	gs := rollTableGame(t, 4)
	ast := rollTableAST(t, "Cone of Cold")
	bear := &Permanent{Card: &Card{Name: "Grizzly Bears", Owner: 1, Types: []string{"creature", "bear"}, BasePower: 2, BaseToughness: 2},
		Controller: 1, Owner: 1, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	mine := &Permanent{Card: &Card{Name: "Hill Giant", Owner: 0, Types: []string{"creature", "giant"}, BasePower: 3, BaseToughness: 3},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, bear)
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, mine)
	card := &Card{Name: "Cone of Cold", AST: ast, Owner: 0, Types: []string{"sorcery"}}
	eff := collectSpellEffect(card)
	if eff == nil {
		t.Fatal("Cone of Cold has no spell body")
	}
	src := &Permanent{Card: card, Controller: 0, Owner: 0, Flags: map[string]int{}}
	ResolveEffect(gs, src, eff)
	if !bear.Tapped {
		t.Fatal("opponent's creature untapped after Cone of Cold rolled 4 (1-9: tap all creatures your opponents control)")
	}
	if mine.Tapped {
		t.Fatal("Cone of Cold tapped its controller's creature")
	}
	if src.Flags["parser_gap"] != 0 {
		t.Fatalf("parser_gap=%d resolving a recognised row", src.Flags["parser_gap"])
	}
}
