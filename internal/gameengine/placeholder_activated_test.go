package gameengine

import (
	"math/rand"
	"strings"
	"testing"
	"time"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Permanents whose activated ability the exporter wrote as a lone
// <per-card:…> placeholder with no handler: Kiki-Jiki, Mirror Breaker,
// Orthion, Hero of Lavabrink and Cogwork Assembler had no activated
// ability at all. astload placeholder_sentences.go rebuilds
// "<cost>: <sentences>" lines from the nodes the engine runs for the same
// wording on parsed cards. 4 seats; verbatim prod ast_dataset.jsonl rows.

func placeholderActivatedAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(placeholderActivatedRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get(name)
	if ast == nil {
		t.Fatalf("no AST for %s", name)
	}
	return ast
}

func activatedIndexes(ast *gameast.CardAST) []int {
	var out []int
	for i, ab := range ast.Abilities {
		if _, ok := ab.(*gameast.Activated); ok {
			out = append(out, i)
		}
	}
	return out
}

func TestPlaceholderActivated_CopyAbilities(t *testing.T) {
	cases := []struct {
		name     string
		types    []string
		which    int    // which activated ability
		mana     int    // mana available
		copyType string // the permanent to copy
		tokens   int
		haste    bool
		sorcery  bool // "Activate only as a sorcery."
	}{
		{"Kiki-Jiki, Mirror Breaker", []string{"legendary", "creature"}, 0, 0, "creature", 1, true, false},
		{"Orthion, Hero of Lavabrink", []string{"legendary", "creature"}, 0, 2, "creature", 1, true, true},
		{"Orthion, Hero of Lavabrink", []string{"legendary", "creature"}, 1, 9, "creature", 5, true, true},
		{"Cogwork Assembler", []string{"artifact", "creature"}, 0, 7, "artifact", 1, true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ast := placeholderActivatedAST(t, tc.name)
			idx := activatedIndexes(ast)
			if len(idx) <= tc.which {
				t.Fatalf("%s has %d activated abilities, want > %d", tc.name, len(idx), tc.which)
			}
			if ab := ast.Abilities[idx[tc.which]].(*gameast.Activated); (ab.TimingRestriction == "sorcery") != tc.sorcery {
				t.Errorf("timing restriction %q, want sorcery=%v", ab.TimingRestriction, tc.sorcery)
			}
			gs := NewGameState(4, rand.New(rand.NewSource(43)), nil)
			gs.Turn, gs.Active = 5, 0
			gs.Phase, gs.Step = "main", "precombat_main"
			for i := range gs.Seats {
				gs.Seats[i].Library = []*Card{{Name: "Library Card", Owner: i}}
				if i > 0 {
					o := addBattlefield(gs, i, "Opponent Giant", 6, 6, "creature")
					o.Owner, o.Card.Owner = i, i
				}
			}
			src := addBattlefieldWithAST(gs, 0, tc.name, 2, 2, ast, tc.types...)
			src.SummoningSick = false
			model := addBattlefield(gs, 0, "Model", 3, 3, tc.copyType)
			model.Card.CMC = 3
			gs.Seats[0].ManaPool = tc.mana
			done := make(chan struct{})
			go func() {
				defer close(done)
				if err := ActivateAbility(gs, 0, src, idx[tc.which], nil); err != nil {
					t.Errorf("activate: %v", err)
					return
				}
				DrainStack(gs)
			}()
			select {
			case <-done:
			case <-time.After(10 * time.Second):
				t.Fatal("activation did not finish in 10s")
			}
			var toks []*Permanent
			for _, p := range gs.Seats[0].Battlefield {
				if p.IsToken() {
					toks = append(toks, p)
				}
			}
			if len(toks) != tc.tokens {
				t.Fatalf("%d tokens, want %d", len(toks), tc.tokens)
			}
			for _, tok := range toks {
				if tok.Card.Name != "Model" && tok.Card.Name != tc.name {
					t.Errorf("token is a copy of %q, want one of %s's own %ss", tok.Card.Name, "seat 0", tc.copyType)
				}
				if gs.HasKeywordOf(tok, "haste") != tc.haste {
					t.Errorf("token haste = %v, want %v", !tc.haste, tc.haste)
				}
			}
			if ab := ast.Abilities[idx[tc.which]].(*gameast.Activated); ab.Cost.Tap && !src.Tapped {
				t.Errorf("{T} cost not paid")
			}
			FireDelayedTriggers(gs, "ending", "end")
			DrainStack(gs)
			for _, p := range gs.Seats[0].Battlefield {
				if p.IsToken() {
					t.Fatalf("a token is still on the battlefield after the end step")
				}
			}
		})
	}
}

// Bounded time: Kiki-Jiki with Deceiver Exarch / Pestermite (each copy
// untaps Kiki-Jiki on entering) is an unbounded loop if activated forever.
// Driven 1,000 times, it must end — the per-turn token-copy cap
// (runaway_budget.go) ends the game as a loop draw — within the deadline.
func TestPlaceholderActivated_KikiExarchLoopIsBounded(t *testing.T) {
	for _, partner := range []string{"Deceiver Exarch", "Pestermite"} {
		t.Run(partner, func(t *testing.T) {
			kiki := placeholderActivatedAST(t, "Kiki-Jiki, Mirror Breaker")
			gs := NewGameState(4, rand.New(rand.NewSource(47)), nil)
			gs.Turn, gs.Active = 5, 0
			gs.Phase, gs.Step = "main", "precombat_main"
			for i := range gs.Seats {
				gs.Seats[i].Library = []*Card{{Name: "Library Card", Owner: i}}
			}
			src := addBattlefieldWithAST(gs, 0, "Kiki-Jiki, Mirror Breaker", 2, 2, kiki, "legendary", "creature")
			src.SummoningSick = false
			addBattlefieldWithAST(gs, 0, partner, 1, 4, placeholderActivatedAST(t, partner), "creature")
			idx := activatedIndexes(kiki)[0]
			done := make(chan int)
			go func() {
				n := 0
				for ; n < 1000; n++ {
					if gs.Flags["ended"] == 1 || src.Tapped || !permOnBattlefield(gs, src) {
						break
					}
					if err := ActivateAbility(gs, 0, src, idx, nil); err != nil {
						break
					}
					DrainStack(gs)
				}
				done <- n
			}()
			select {
			case n := <-done:
				t.Logf("%s: %d activations, ended=%d", partner, n, gs.Flags["ended"])
				if n >= 1000 {
					t.Errorf("loop ran 1000 activations without the copy cap ending it")
				}
			case <-time.After(60 * time.Second):
				t.Fatal("Kiki-Jiki loop did not end in 60s")
			}
		})
	}
}

const placeholderActivatedRows = `
{"name": "Kiki-Jiki, Mirror Breaker", "oracle_text": "Haste\n{T}: Create a token that's a copy of target nonlegendary creature you control, except it has haste. Sacrifice it at the beginning of the next end step.", "type_line": "Legendary Creature — Goblin Shaman", "mana_cost": "{2}{R}{R}{R}", "cmc": 5.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Kiki-Jiki, Mirror Breaker", "abilities": [{"__ast_type__": "Keyword", "name": "haste", "args": [], "raw": "Haste"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["kiki_jiki_mirror_breaker"], "layer": null}, "raw": "<per-card:kiki_jiki_mirror_breaker>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Orthion, Hero of Lavabrink", "oracle_text": "{1}{R}, {T}: Create a token that's a copy of another target creature you control. It gains haste. Sacrifice it at the beginning of the next end step. Activate only as a sorcery.\n{6}{R}{R}{R}, {T}: Create five tokens that are copies of another target creature you control. They gain haste. Sacrifice them at the beginning of the next end step. Activate only as a sorcery.", "type_line": "Legendary Creature — Human Soldier", "mana_cost": "{3}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Orthion, Hero of Lavabrink", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["orthion_hero_of_lavabrink"], "layer": null}, "raw": "<per-card:orthion_hero_of_lavabrink>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Cogwork Assembler", "oracle_text": "{7}: Create a token that's a copy of target artifact. That token gains haste. Exile it at the beginning of the next end step.", "type_line": "Artifact Creature — Assembly-Worker", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Cogwork Assembler", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["cogwork_assembler"], "layer": null}, "raw": "<per-card:cogwork_assembler>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Deceiver Exarch", "oracle_text": "Flash (You may cast this spell any time you could cast an instant.)\nWhen this creature enters, choose one —\n• Untap target permanent you control.\n• Tap target permanent an opponent controls.", "type_line": "Creature — Phyrexian Cleric", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Deceiver Exarch", "abilities": [{"__ast_type__": "Keyword", "name": "flash", "args": [], "raw": "flash"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "UntapEffect", "kind": "untap", "target": {"__ast_type__": "Filter", "base": "permanent", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "TapEffect", "kind": "tap", "target": {"__ast_type__": "Filter", "base": "permanent", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": true, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "pick": 1, "or_more": false}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, choose one — • untap target permanent you control. ; • tap target permanent an opponent controls"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Pestermite", "oracle_text": "Flash\nFlying\nWhen this creature enters, you may tap or untap target permanent.", "type_line": "Creature — Faerie Rogue", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Pestermite", "abilities": [{"__ast_type__": "Keyword", "name": "flash", "args": [], "raw": "flash"}, {"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Modification", "kind": "tap_or_untap", "args": ["permanent"], "layer": null}}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, you may tap or untap target permanent"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
