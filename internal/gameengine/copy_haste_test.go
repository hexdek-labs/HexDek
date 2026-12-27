package gameengine

import (
	"math/rand"
	"strings"
	"testing"
	"time"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Hasty temporary token copies: "Create a token that's a copy of target
// creature you control, except it has haste and "At the beginning of the
// end step, sacrifice this token."" (Heat Shimmer, Electroduplicate,
// Kindle the Inner Flame, Chandra, Flameshaper) and "Create a token
// that's a copy of … It gains haste. Sacrifice/Exile it at the beginning
// of the next end step." (Tempestra). The copy came without
// haste and never left: the export dropped the except-clause, the copy
// resolver ignored the token's keywords, and "sacrifice it" had no record
// of the token to name. 4 seats; verbatim prod ast_dataset.jsonl rows.

func copyHasteAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(copyHasteRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get(name)
	if ast == nil {
		t.Fatalf("no AST for %s", name)
	}
	return ast
}

func copyHasteGame() (*GameState, *Permanent) {
	gs := NewGameState(4, rand.New(rand.NewSource(41)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	for i := range gs.Seats {
		gs.Seats[i].Library = []*Card{{Name: "Library Card", Owner: i}}
		if i > 0 {
			o := addBattlefield(gs, i, "Opponent Bear", 2, 2, "creature")
			o.Owner, o.Card.Owner = i, i
		}
	}
	dragon := addBattlefield(gs, 0, "Shivan Dragon", 5, 5, "creature")
	gs.Seats[0].Graveyard = []*Card{{Name: "Junk Artifact", Owner: 0, Types: []string{"artifact"}}}
	addBattlefield(gs, 0, "Spare Artifact", 0, 0, "artifact")
	return gs, dragon
}

func copyHasteTokens(gs *GameState) []*Permanent {
	var out []*Permanent
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() {
			out = append(out, p)
		}
	}
	return out
}

func copyHasteActivatedIndex(ast *gameast.CardAST) int {
	for i, ab := range ast.Abilities {
		if a, ok := ab.(*gameast.Activated); ok {
			if ct, ok := a.Effect.(*gameast.CreateToken); ok && ct.IsCopyOf != nil {
				return i
			}
			if cp, ok := a.Effect.(*gameast.CopyPermanent); ok && cp.AsToken {
				return i
			}
		}
	}
	return -1
}

func TestCopyHaste_TokenHasHasteAndLeavesAtTheEndStep(t *testing.T) {
	cases := []struct {
		name    string
		spell   bool
		types   []string
		loyalty int
		exiled  bool // exile rather than sacrifice (no difference for a token)
	}{
		{"Heat Shimmer", true, []string{"sorcery"}, 0, true},
		{"Electroduplicate", true, []string{"sorcery"}, 0, false},
		{"Kindle the Inner Flame", true, []string{"kindred", "sorcery"}, 0, false},
		{"Chandra, Flameshaper", false, []string{"legendary", "planeswalker"}, 4, false},
		{"Tempestra, Dame of Games", false, []string{"legendary", "creature"}, 0, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ast := copyHasteAST(t, tc.name)
			gs, _ := copyHasteGame()
			done := make(chan struct{})
			go func() {
				defer close(done)
				if tc.spell {
					card := &Card{Name: tc.name, AST: ast, Owner: 0, Types: tc.types, CMC: 3}
					gs.Seats[0].Hand = []*Card{card}
					AddMana(gs, gs.Seats[0], "any", 6, "test")
					if err := CastSpell(gs, 0, card, nil); err != nil {
						t.Errorf("cast: %v", err)
						return
					}
				} else {
					src := addBattlefieldWithAST(gs, 0, tc.name, 2, 2, ast, tc.types...)
					src.Owner, src.Card.Owner = 0, 0
					src.SummoningSick = false
					src.Counters["loyalty"] = tc.loyalty
					gs.Seats[0].ManaPool = 6
					idx := copyHasteActivatedIndex(ast)
					if idx < 0 {
						t.Errorf("no copy ability")
						return
					}
					if err := ActivateAbility(gs, 0, src, idx, nil); err != nil {
						t.Errorf("activate: %v", err)
						return
					}
				}
				DrainStack(gs)
			}()
			select {
			case <-done:
			case <-time.After(10 * time.Second):
				t.Fatal("did not finish in 10s")
			}
			toks := copyHasteTokens(gs)
			if len(toks) != 1 {
				t.Fatalf("%d tokens after it resolved, want 1", len(toks))
			}
			if !gs.HasKeywordOf(toks[0], "haste") {
				t.Errorf("the token copy has no haste")
			}
			FireDelayedTriggers(gs, "ending", "end")
			DrainStack(gs)
			if n := len(copyHasteTokens(gs)); n != 0 {
				t.Errorf("%d tokens after the end step, want 0", n)
			}
		})
	}
}

// Bounded time (stability rule for copy/token changes): a creature whose
// ETB makes a hasty end-step copy, copied twice by Heat Shimmer. The
// change adds keywords and an end-step removal only — no new trigger —
// so the cast sequence and the end step finish promptly with a bounded
// number of tokens.
func TestCopyHaste_SelfCopyingCreatureIsBounded(t *testing.T) {
	ast := copyHasteAST(t, "Heat Shimmer")
	gs, dragon := copyHasteGame()
	// The Dragon itself has "When this creature enters, create a token
	// that's a copy of it, except it has haste and …" (a Heat Shimmer
	// body as an ETB trigger).
	var body gameast.Effect
	for _, ab := range ast.Abilities {
		if st, ok := ab.(*gameast.Static); ok && st.Modification != nil && st.Modification.ModKind == "typed_spell_effect" {
			body = st.Modification.Args[0].(gameast.Effect)
			break
		}
	}
	dragon.Card.AST = &gameast.CardAST{Name: "Shivan Dragon", Abilities: []gameast.Ability{
		&gameast.Triggered{Trigger: gameast.Trigger{Event: "etb"}, Effect: body, Raw: "when this creature enters, create a token that's a copy of target creature"},
	}}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 2; i++ {
			card := &Card{Name: "Heat Shimmer", AST: ast, Owner: 0, Types: []string{"sorcery"}, CMC: 3}
			gs.Seats[0].Hand = []*Card{card}
			AddMana(gs, gs.Seats[0], "any", 6, "test")
			if err := CastSpell(gs, 0, card, nil); err != nil {
				return
			}
			DrainStack(gs)
		}
	}()
	select {
	case <-done:
	case <-time.After(20 * time.Second):
		t.Fatal("self-copying chain did not finish in 20s")
	}
	if n := len(copyHasteTokens(gs)); n > 8 {
		t.Errorf("%d tokens after two casts, want a bounded handful", n)
	}
	FireDelayedTriggers(gs, "ending", "end")
	DrainStack(gs)
}

const copyHasteRows = `
{"name": "Heat Shimmer", "oracle_text": "Create a token that's a copy of target creature, except it has haste and \"At the beginning of the end step, exile this token.\"", "type_line": "Sorcery", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Heat Shimmer", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": [], "color": [], "keywords": [], "is_copy_of": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "legendary": false, "tapped": false}], "layer": null}, "raw": "create a token that's a copy of target creature, except it has haste and \"at the beginning of the end step, exile this token.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Electroduplicate", "oracle_text": "Create a token that's a copy of target creature you control, except it has haste and \"At the beginning of the end step, sacrifice this token.\"\nFlashback {2}{R}{R} (You may cast this card from your graveyard for its flashback cost. Then exile it.)", "type_line": "Sorcery", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Electroduplicate", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": [], "color": [], "keywords": [], "is_copy_of": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "legendary": false, "tapped": false}], "layer": null}, "raw": "create a token that's a copy of target creature you control, except it has haste and \"at the beginning of the end step, sacrifice this token.\""}, {"__ast_type__": "Keyword", "name": "flashback", "args": ["{2}{r}{r}"], "raw": "flashback {2}{r}{r}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Kindle the Inner Flame", "oracle_text": "Create a token that's a copy of target creature you control, except it has haste and \"At the beginning of the end step, sacrifice this token.\"\nFlashback—{1}{R}, Behold three Elementals. (You may cast this card from your graveyard for its flashback cost. Then exile it. To behold an Elemental, choose an Elemental you control or reveal an Elemental card from your hand.)", "type_line": "Kindred Sorcery — Elemental", "mana_cost": "{3}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Kindle the Inner Flame", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": [], "color": [], "keywords": [], "is_copy_of": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "legendary": false, "tapped": false}], "layer": null}, "raw": "create a token that's a copy of target creature you control, except it has haste and \"at the beginning of the end step, sacrifice this token.\""}, {"__ast_type__": "Keyword", "name": "flashback", "args": ["{1}{r}, behold three elementals"], "raw": "flashback-{1}{r}, behold three elementals"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Chandra, Flameshaper", "oracle_text": "+2: Add {R}{R}{R}. Exile the top three cards of your library. Choose one. You may play that card this turn.\n+1: Create a token that's a copy of target creature you control, except it has haste and \"At the beginning of the end step, sacrifice this token.\"\n−4: Chandra deals 8 damage divided as you choose among any number of target creatures and/or planeswalkers.", "type_line": "Legendary Planeswalker — Chandra", "mana_cost": "{5}{R}{R}", "cmc": 7.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Chandra, Flameshaper", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["+2"]}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "+2: add {r}{r}{r}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "card", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}], "layer": null}, "raw": "exile the top three cards of your library"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "modal_header_orphan", "args": ["choose one"], "layer": null}, "raw": "choose one"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "may_play_exiled", "args": ["this_turn"], "layer": null}], "layer": null}, "raw": "you may play that card this turn"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["+1"]}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": [], "color": [], "keywords": [], "is_copy_of": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "+1: create a token that's a copy of target creature you control, except it has haste and \"at the beginning of the end step, sacrifice this token.\""}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−4"]}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 8, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": true}, "timing_restriction": null, "raw": "−4: ~ deals 8 damage divided as you choose among any number of target creatures and/or planeswalkers"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Tempestra, Dame of Games", "oracle_text": "{2}{R}, {T}, Sacrifice an artifact: Create a token that's a copy of another target creature you control, except it isn't legendary. It gains haste. Sacrifice it at the beginning of the next end step.", "type_line": "Legendary Creature — Elemental Illusion", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Tempestra, Dame of Games", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CopyPermanent", "kind": "copy_permanent", "target": {"__ast_type__": "Filter", "base": "another", "quantifier": "one", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "as_token": true}, "timing_restriction": null, "raw": "{2}{r}, {t}, sacrifice an artifact: create a token that's a copy of another target creature you control, except it isn't legendary"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "pronoun_grant_multi", "args": ["haste"], "layer": null}, "raw": "it gains haste"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "that_thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "controller"}], "layer": null}, "raw": "sacrifice it"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "delayed_trigger", "args": ["at the beginning of the next end step"], "layer": null}, "raw": "at the beginning of the next end step"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
