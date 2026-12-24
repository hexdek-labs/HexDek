package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1189 — Rule of Law family spell caps. Rows are the 2026-10 export's lines
// verbatim (cast_limit_one_per_turn for Rule of Law / Moderation, a
// parsed_tail for Deafening Silence).
const spellCapRows = `
{"name": "Rule of Law", "oracle_text": "Each player can't cast more than one spell each turn.", "type_line": "Enchantment", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Rule of Law", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "cast_limit_one_per_turn", "args": ["each_player"], "layer": null}, "raw": "each player can't cast more than one spell each turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Moderation", "oracle_text": "You can't cast more than one spell each turn.\nWhenever you cast a spell, draw a card.", "type_line": "Enchantment", "mana_cost": "{1}{W}{U}", "cmc": 3.0, "colors": ["U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Moderation", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "cast_limit_one_per_turn", "args": ["you"], "layer": null}, "raw": "you can't cast more than one spell each turn"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_any", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "cast_trigger_tail", "args": ["a spell, draw a card"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast a spell, draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Deafening Silence", "oracle_text": "Each player can't cast more than one noncreature spell each turn.", "type_line": "Enchantment", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Deafening Silence", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["each player can't cast more than one noncreature spell each turn"], "layer": null}, "raw": "each player can't cast more than one noncreature spell each turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func spellCapCorpus(t *testing.T) *astload.Corpus {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(spellCapRows)))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func newCapGame(t *testing.T) *GameState {
	t.Helper()
	gs := NewGameState(4, rand.New(rand.NewSource(1189)), nil)
	for _, s := range gs.Seats {
		s.Life = 40
		for j := 0; j < 20; j++ {
			s.Library = append(s.Library, &Card{Name: "Filler", Owner: s.Idx})
		}
	}
	return gs
}

func capTurn(gs *GameState, turn, active int) {
	gs.Turn, gs.Active = turn, active
	gs.Phase, gs.Step = "beginning", "untap"
	UntapAll(gs, active)
	gs.Phase, gs.Step = "precombat_main", ""
}

func capSpell(owner int, name string, types ...string) *Card {
	return &Card{Name: name, Owner: owner, Types: types, CMC: 1, AST: &gameast.CardAST{Name: name, Abilities: []gameast.Ability{
		&gameast.Static{Modification: &gameast.Modification{
			ModKind: "typed_spell_effect",
			Args:    []interface{}{&gameast.Draw{Count: *gameast.NumInt(1)}},
		}, Raw: "draw a card"},
	}}}
}

func tryCast(gs *GameState, seat int, c *Card) error {
	gs.Seats[seat].Hand = append(gs.Seats[seat].Hand, c)
	gs.Seats[seat].ManaPool += 1
	err := CastSpell(gs, seat, c, nil)
	DrainStack(gs)
	return err
}

func putCapPermanent(t *testing.T, gs *GameState, c *astload.Corpus, seat int, name string) {
	t.Helper()
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("%s missing from fixture", name)
	}
	gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, &Permanent{
		Card: &Card{Name: name, Owner: seat, Types: []string{"enchantment"}, AST: ast}, Controller: seat, Owner: seat,
		Timestamp: gs.NextTimestamp(), Flags: map[string]int{}, Counters: map[string]int{},
	})
}

// Rule of Law: "Each player can't cast more than one spell each turn." The
// count is per player per game turn, so a player who cast on their own turn
// can still cast one spell on each opponent's turn.
func TestSpellCap_RuleOfLawPerPlayerPerTurn(t *testing.T) {
	c := spellCapCorpus(t)
	gs := newCapGame(t)
	putCapPermanent(t, gs, c, 2, "Rule of Law")
	capTurn(gs, 1, 0)

	if err := tryCast(gs, 0, capSpell(0, "Ponder Lite", "sorcery")); err != nil {
		t.Fatalf("first spell refused: %v", err)
	}
	if err := tryCast(gs, 0, capSpell(0, "Ponder Lite", "sorcery")); err == nil {
		t.Fatalf("second spell this turn allowed under Rule of Law")
	}
	if err := tryCast(gs, 1, capSpell(1, "Opt Lite", "instant")); err != nil {
		t.Fatalf("seat 1's first spell this turn (on seat 0's turn) refused: %v", err)
	}
	if err := tryCast(gs, 1, capSpell(1, "Opt Lite", "instant")); err == nil {
		t.Fatalf("seat 1's second spell this turn allowed")
	}

	capTurn(gs, 2, 1)
	if err := tryCast(gs, 1, capSpell(1, "Ponder Lite", "sorcery")); err != nil {
		t.Fatalf("seat 1's first spell on its own turn refused (it cast on seat 0's turn, a different turn): %v", err)
	}
	if err := tryCast(gs, 0, capSpell(0, "Opt Lite", "instant")); err != nil {
		t.Fatalf("seat 0's first spell on seat 1's turn refused: %v", err)
	}
}

// Deafening Silence: only noncreature spells are capped.
func TestSpellCap_DeafeningSilenceNoncreatureOnly(t *testing.T) {
	c := spellCapCorpus(t)
	gs := newCapGame(t)
	putCapPermanent(t, gs, c, 3, "Deafening Silence")
	capTurn(gs, 1, 0)
	if err := tryCast(gs, 0, capSpell(0, "Ponder Lite", "sorcery")); err != nil {
		t.Fatalf("first noncreature spell refused: %v", err)
	}
	bear := capSpell(0, "Bear Cub", "creature")
	bear.BasePower, bear.BaseToughness = 2, 2
	bear.AST = nil
	if err := tryCast(gs, 0, bear); err != nil {
		t.Fatalf("creature spell refused under Deafening Silence: %v", err)
	}
	if err := tryCast(gs, 0, capSpell(0, "Ponder Lite", "sorcery")); err == nil {
		t.Fatalf("second noncreature spell allowed under Deafening Silence")
	}
}

// Moderation: "You can't cast more than one spell each turn." Only its
// controller is capped.
func TestSpellCap_ModerationOnlyController(t *testing.T) {
	c := spellCapCorpus(t)
	gs := newCapGame(t)
	putCapPermanent(t, gs, c, 0, "Moderation")
	capTurn(gs, 1, 0)
	if err := tryCast(gs, 0, capSpell(0, "Ponder Lite", "sorcery")); err != nil {
		t.Fatalf("first spell refused: %v", err)
	}
	if err := tryCast(gs, 0, capSpell(0, "Ponder Lite", "sorcery")); err == nil {
		t.Fatalf("Moderation's controller cast a second spell")
	}
	for i := 0; i < 2; i++ {
		if err := tryCast(gs, 1, capSpell(1, "Opt Lite", "instant")); err != nil {
			t.Fatalf("an opponent of Moderation's controller was capped: %v", err)
		}
	}
}
