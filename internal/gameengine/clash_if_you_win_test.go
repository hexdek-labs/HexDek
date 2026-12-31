package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "Clash with an opponent. If you win, ..." (clash_if_you_win.go): the
// clash only logged who won and the "If you win" sentence was read by
// nothing. Verbatim live rows, 4 seats; seat 0 clashes with its first
// living opponent (seat 1).
func clashGame(t *testing.T, myTop, oppTop int) (*GameState, *astload.Corpus) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(clashRows))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(41)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "precombat_main", "main"
	for i, s := range gs.Seats {
		top := oppTop
		if i == 0 {
			top = myTop
		}
		s.Library = append(s.Library, &Card{Name: "Top", Owner: i, Types: []string{"sorcery"}, CMC: top},
			&Card{Name: "Under", Owner: i, Types: []string{"sorcery"}, CMC: 0})
	}
	return gs, c
}

func clashBoggart(t *testing.T, myTop, oppTop int) *Permanent {
	t.Helper()
	gs, c := clashGame(t, myTop, oppTop)
	ast, _ := c.Get("Adder-Staff Boggart")
	p := addBattlefieldWithAST(gs, 0, "Adder-Staff Boggart", 2, 1, ast, "creature", "goblin", "warrior")
	FirePermanentETBTriggers(gs, p)
	DrainStack(gs)
	return p
}

func TestClashIfYouWin_AdderStaffBoggart(t *testing.T) {
	if got := clashBoggart(t, 5, 1).Counters["+1/+1"]; got != 1 {
		t.Errorf("won the clash (5 vs 1): %d +1/+1 counters, want 1", got)
	}
	if got := clashBoggart(t, 1, 5).Counters["+1/+1"]; got != 0 {
		t.Errorf("lost the clash (1 vs 5): %d +1/+1 counters, want 0", got)
	}
}

func TestClashIfYouWin_SpringCleaning(t *testing.T) {
	// "Destroy target enchantment. Clash with an opponent. If you win,
	// destroy all enchantments your opponents control."
	gs, c := clashGame(t, 6, 0)
	ast, _ := c.Get("Spring Cleaning")
	for i := 1; i < 4; i++ {
		addBattlefieldWithAST(gs, i, "Aura", 0, 0, &gameast.CardAST{Name: "Aura"}, "enchantment")
	}
	mine := addBattlefieldWithAST(gs, 0, "My Ench", 0, 0, &gameast.CardAST{Name: "My Ench"}, "enchantment")
	src := &Permanent{Card: &Card{Name: "Spring Cleaning", AST: ast, Owner: 0, Types: []string{"instant"}}, Controller: 0, Owner: 0, Flags: map[string]int{}}
	eff := typedSpellBodyEffect(src.Card)
	if eff == nil {
		t.Fatalf("no spell body")
	}
	gs.Stack = append(gs.Stack, &StackItem{ID: 9, Controller: 0, Card: src.Card, Source: src, Effect: eff, Kind: "spell"})
	DrainStack(gs)
	left := 0
	for i := 1; i < 4; i++ {
		for _, p := range gs.Seats[i].Battlefield {
			if p.Card.Name == "Aura" {
				left++
			}
		}
	}
	if left != 0 {
		t.Errorf("won the clash: %d opponent enchantments left, want 0", left)
	}
	stillMine := false
	for _, p := range gs.Seats[0].Battlefield {
		if p == mine {
			stillMine = true
		}
	}
	if !stillMine {
		t.Errorf("my own enchantment was destroyed")
	}
}

const clashRows = `{"name": "Spring Cleaning", "oracle_text": "Destroy target enchantment. Clash with an opponent. If you win, destroy all enchantments your opponents control. (Each clashing player reveals the top card of their library, then puts that card on their choice of the top or bottom. A player wins if their card had a greater mana value.)", "type_line": "Instant", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Spring Cleaning", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "enchantment", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target enchantment"}, {"__ast_type__": "Keyword", "name": "clash with an opponent", "args": [], "raw": "clash with an opponent"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "state_flag_check", "args": ["you_win"], "layer": null}, "destroy all enchantments your opponents control"], "layer": null}, "raw": "if you win, destroy all enchantments your opponents control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Adder-Staff Boggart", "oracle_text": "When this creature enters, clash with an opponent. If you win, put a +1/+1 counter on this creature. (Each clashing player reveals the top card of their library, then puts that card on their choice of the top or bottom. A player wins if their card had a greater mana value.)", "type_line": "Creature — Goblin Warrior", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Adder-Staff Boggart", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "clash", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, clash with an opponent"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "state_flag_check", "args": ["you_win"], "layer": null}, "put a +1/+1 counter on this creature"], "layer": null}, "raw": "if you win, put a +1/+1 counter on this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
