package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1292 — a destroy that names one target of each of several permanent
// types ("destroy target artifact, target creature, target enchantment,
// and target land") exported as a destroy of the first target only, so
// Decimate destroyed the artifact and left the other three. Rows are the
// prod ast_dataset.jsonl lines verbatim (export 2026-10-16).
const targetListRows = `
{"name": "Urgent Necropsy", "oracle_text": "As an additional cost to cast this spell, collect evidence X, where X is the total mana value of the permanents this spell targets.\nDestroy up to one target artifact, up to one target creature, up to one target enchantment, and up to one target planeswalker.", "type_line": "Instant", "mana_cost": "{2}{B}{G}", "cmc": 4.0, "colors": ["B", "G"], "ast": {"__ast_type__": "CardAST", "name": "Urgent Necropsy", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "additional_cost", "args": ["as an additional cost to cast this spell, collect evidence x, where x is the total mana value of the permanents this spell targets"], "layer": null}, "raw": "as an additional cost to cast this spell, collect evidence x, where x is the total mana value of the permanents this spell targets"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "up_to_n", "count": 1, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy up to one target artifact, up to one target creature, up to one target enchantment, and up to one target planeswalker"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Decimate", "oracle_text": "Destroy target artifact, target creature, target enchantment, and target land. (You can't cast this spell unless you have legal choices for all its targets.)", "type_line": "Sorcery", "mana_cost": "{2}{R}{G}", "cmc": 4.0, "colors": ["G", "R"], "ast": {"__ast_type__": "CardAST", "name": "Decimate", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target artifact, target creature, target enchantment, and target land"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Boom Box", "oracle_text": "{6}, {T}, Sacrifice this artifact: Destroy up to one target artifact, up to one target creature, and up to one target land.", "type_line": "Artifact", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Boom Box", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{6}", "generic": 6, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "up_to_n", "count": 1, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{6}, {t}, sacrifice this artifact: destroy up to one target artifact, up to one target creature, and up to one target land"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func targetListCorpus(t *testing.T) *astload.Corpus {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(targetListRows)))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// targetListBoard gives seat 1 one artifact, creature, enchantment, land
// and planeswalker, and returns them by type.
func targetListBoard(gs *GameState) map[string]*Permanent {
	out := map[string]*Permanent{}
	for _, ty := range []string{"artifact", "creature", "enchantment", "land", "planeswalker"} {
		p := &Permanent{
			Card:       &Card{Name: "Opp " + ty, Owner: 1, Types: []string{ty}, BasePower: 2, BaseToughness: 2},
			Controller: 1, Owner: 1,
			Timestamp: gs.NextTimestamp(),
			Flags:     map[string]int{}, Counters: map[string]int{},
		}
		if ty == "planeswalker" {
			p.Counters["loyalty"] = 3
		}
		gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, p)
		out[ty] = p
	}
	return out
}

func tlOnBattlefield(gs *GameState, p *Permanent) bool {
	for _, s := range gs.Seats {
		for _, q := range s.Battlefield {
			if q == p {
				return true
			}
		}
	}
	return false
}

func targetListGame() *GameState {
	gs := NewGameState(2, rand.New(rand.NewSource(1292)), nil)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "precombat_main", ""
	for i := range gs.Seats {
		for j := 0; j < 10; j++ {
			gs.Seats[i].Library = append(gs.Seats[i].Library, &Card{Name: "Filler", Owner: i})
		}
	}
	return gs
}

func checkDestroyed(t *testing.T, gs *GameState, board map[string]*Permanent, want []string, keep []string) {
	t.Helper()
	for _, ty := range want {
		if tlOnBattlefield(gs, board[ty]) {
			t.Errorf("the %s target was not destroyed", ty)
		}
	}
	for _, ty := range keep {
		if !tlOnBattlefield(gs, board[ty]) {
			t.Errorf("the %s was destroyed but the card does not name it", ty)
		}
	}
}

func TestTargetList_DecimateDestroysAllFour(t *testing.T) {
	c := targetListCorpus(t)
	ast, ok := c.Get("Decimate")
	if !ok {
		t.Fatal("Decimate missing from fixture")
	}
	gs := targetListGame()
	board := targetListBoard(gs)
	card := &Card{Name: "Decimate", Owner: 0, Types: []string{"sorcery"}, AST: ast, CMC: 4, ManaCostString: "{2}{R}{G}"}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	gs.Seats[0].Mana = &ColoredManaPool{R: 2, G: 2}
	gs.Seats[0].ManaPool = 4
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatalf("cast Decimate: %v", err)
	}
	DrainStack(gs)
	checkDestroyed(t, gs, board, []string{"artifact", "creature", "enchantment", "land"}, []string{"planeswalker"})
}

func TestTargetList_UrgentNecropsyUpToOneOfEach(t *testing.T) {
	c := targetListCorpus(t)
	ast, ok := c.Get("Urgent Necropsy")
	if !ok {
		t.Fatal("Urgent Necropsy missing from fixture")
	}
	var eff gameast.Effect
	for _, ab := range ast.Abilities {
		if st, ok := ab.(*gameast.Static); ok && st.Modification != nil && st.Modification.ModKind == "typed_spell_effect" {
			eff = st.Modification.Args[0].(gameast.Effect)
		}
	}
	if eff == nil {
		t.Fatal("no spell effect")
	}
	gs := targetListGame()
	board := targetListBoard(gs)
	src := &Permanent{Card: &Card{Name: "Urgent Necropsy", Owner: 0, Types: []string{"instant"}}, Controller: 0, Owner: 0, Flags: map[string]int{}}
	ResolveEffect(gs, src, eff)
	checkDestroyed(t, gs, board, []string{"artifact", "creature", "enchantment", "planeswalker"}, []string{"land"})
}

func TestTargetList_BoomBoxActivated(t *testing.T) {
	c := targetListCorpus(t)
	ast, ok := c.Get("Boom Box")
	if !ok {
		t.Fatal("Boom Box missing from fixture")
	}
	gs := targetListGame()
	board := targetListBoard(gs)
	box := &Permanent{
		Card:       &Card{Name: "Boom Box", Owner: 0, Types: []string{"artifact"}, AST: ast},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(),
		Flags: map[string]int{}, Counters: map[string]int{},
	}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, box)
	idx := -1
	for i, ab := range ast.Abilities {
		if _, ok := ab.(*gameast.Activated); ok {
			idx = i
		}
	}
	gs.Seats[0].ManaPool = 10
	if err := ActivateAbility(gs, 0, box, idx, nil); err != nil {
		t.Fatalf("activate Boom Box: %v", err)
	}
	DrainStack(gs)
	checkDestroyed(t, gs, board, []string{"artifact", "creature", "land"}, []string{"enchantment", "planeswalker"})
}
