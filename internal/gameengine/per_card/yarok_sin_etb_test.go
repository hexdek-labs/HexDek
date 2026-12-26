package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r12 g1103 #737: with a Yarok token out, Sin, Spira's Punishment's
// "Whenever Sin enters or attacks" resolved once. Sin's trigger is a
// per_card OnETB handler, which ran outside the ETB-doubler chain.
// Verbatim prod rows.
const yarokSinRows = `{"name": "Sin, Spira's Punishment", "oracle_text": "Flying\nWhenever Sin enters or attacks, exile a permanent card from your graveyard at random, then create a tapped token that's a copy of that card. If the exiled card is a land card, repeat this process.", "type_line": "Legendary Creature — Leviathan Avatar", "mana_cost": "{4}{B}{G}{U}", "cmc": 7.0, "colors": ["B", "G", "U"], "ast": {"__ast_type__": "CardAST", "name": "Sin, Spira's Punishment", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "enter_or_attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["exile a permanent card from your graveyard at random, then create a tapped token that's a copy of that card"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever sin enters or attacks, exile a permanent card from your graveyard at random, then create a tapped token that's a copy of that card"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["the exiled card is a land card", "repeat this process"], "layer": null}, "raw": "if the exiled card is a land card, repeat this process"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Yarok, the Desecrated", "oracle_text": "Deathtouch, lifelink\nIf a permanent entering causes a triggered ability of a permanent you control to trigger, that ability triggers an additional time.", "type_line": "Legendary Creature — Elemental Horror", "mana_cost": "{2}{B}{G}{U}", "cmc": 5.0, "colors": ["B", "G", "U"], "ast": {"__ast_type__": "CardAST", "name": "Yarok, the Desecrated", "abilities": [{"__ast_type__": "Keyword", "name": "deathtouch", "args": [], "raw": "deathtouch"}, {"__ast_type__": "Keyword", "name": "lifelink", "args": [], "raw": "lifelink"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["a permanent entering causes a triggered ability of a permanent you control to trigger", "that ability triggers an additional time"], "layer": null}, "raw": "if a permanent entering causes a triggered ability of a permanent you control to trigger, that ability triggers an additional time"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func yarokSinAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(yarokSinRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	return ast
}

func sinTokensWith(t *testing.T, withYarok bool) int {
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 25, 0, "main", "precombat_main"
	if withYarok {
		y := addPerm(gs, 0, "Yarok, the Desecrated", "legendary", "creature", "elemental", "horror")
		y.Card.AST = yarokSinAST(t, "Yarok, the Desecrated")
		gameengine.RegisterReplacementsForPermanent(gs, y)
	}
	gs.Seats[0].Graveyard = []*gameengine.Card{
		{Name: "Horizon Explorer", Owner: 0, Types: []string{"creature"}, CMC: 3, BasePower: 2, BaseToughness: 2},
		{Name: "Wall of Roots", Owner: 0, Types: []string{"creature"}, CMC: 2, BasePower: 0, BaseToughness: 5},
	}
	sin := addPerm(gs, 0, "Sin, Spira's Punishment", "legendary", "creature", "leviathan", "avatar")
	sin.Card.AST = yarokSinAST(t, "Sin, Spira's Punishment")
	gameengine.FirePermanentETBTriggers(gs, sin)
	gameengine.DrainStack(gs)
	n := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() {
			n++
		}
	}
	return n
}

func TestYarok_DoublesSinsOwnPerCardETB(t *testing.T) {
	if got := sinTokensWith(t, false); got != 1 {
		t.Fatalf("%d tokens from Sin entering without Yarok, want 1", got)
	}
	if got := sinTokensWith(t, true); got != 2 {
		t.Fatalf("%d tokens from Sin entering with Yarok, want 2 (the ETB triggers an additional time)", got)
	}
}
