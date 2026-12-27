package gameengine

import (
	"math/rand"
	"strings"
	"testing"
	"time"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Molten Duplication was a lone <per-card:molten_duplication> placeholder
// with no handler: the spell did nothing. astload placeholder_sentences.go
// now rebuilds "Create a token that's a copy of target artifact or creature
// you control, except it's an artifact in addition to its other types. It
// gains haste until end of turn. Sacrifice it at the beginning of the next
// end step." and the token-copy resolver adds the excepted type to the
// copy (CR 707.9b). 4 seats; verbatim prod row. Bounded by a deadline: a
// copy spell must not loop.
func TestPlaceholderCopy_MoltenDuplication(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(moltenDuplicationRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Molten Duplication")
	if ast == nil {
		t.Fatal("no AST for Molten Duplication")
	}
	gs := NewGameState(4, rand.New(rand.NewSource(707)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	for i := range gs.Seats {
		gs.Seats[i].Library = []*Card{{Name: "Library Card", Owner: i}}
		if i > 0 {
			o := addBattlefield(gs, i, "Opponent Giant", 6, 6, "creature")
			o.Owner, o.Card.Owner = i, i
		}
	}
	model := addBattlefield(gs, 0, "Model", 3, 3, "creature")
	model.Card.CMC = 3
	card := &Card{Name: "Molten Duplication", AST: ast, Owner: 0, Types: []string{"sorcery"}, CMC: 2}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	AddMana(gs, gs.Seats[0], "any", 4, "test")
	done := make(chan struct{})
	go func() {
		defer close(done)
		if err := CastSpell(gs, 0, card, nil); err != nil {
			t.Errorf("cast: %v", err)
			return
		}
		DrainStack(gs)
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Molten Duplication did not finish resolving in 10s")
	}
	var toks []*Permanent
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() {
			toks = append(toks, p)
		}
	}
	if len(toks) != 1 {
		t.Fatalf("%d tokens on the caster's battlefield, want 1", len(toks))
	}
	tok := toks[0]
	if tok.Card.Name != "Model" {
		t.Errorf("the token copies %q, want the caster's Model", tok.Card.Name)
	}
	if !tok.IsCreature() || !gs.HasTypeOf(tok, "artifact") {
		t.Errorf("the token is not an artifact creature (types %v)", tok.Card.Types)
	}
	if !gs.HasKeywordOf(tok, "haste") {
		t.Errorf("the token has no haste")
	}
	if gs.HasTypeOf(model, "artifact") {
		t.Errorf("the original became an artifact too")
	}
	for i := 1; i < 4; i++ {
		for _, p := range gs.Seats[i].Battlefield {
			if p.IsToken() {
				t.Errorf("seat %d got a token", i)
			}
		}
	}
	FireDelayedTriggers(gs, "ending", "end")
	DrainStack(gs)
	if permOnBattlefield(gs, tok) {
		t.Errorf("the token is still on the battlefield after the end step")
	}
	if !permOnBattlefield(gs, model) {
		t.Errorf("the original was sacrificed")
	}
}

const moltenDuplicationRow = `
{"name": "Molten Duplication", "oracle_text": "Create a token that's a copy of target artifact or creature you control, except it's an artifact in addition to its other types. It gains haste until end of turn. Sacrifice it at the beginning of the next end step.", "type_line": "Sorcery", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Molten Duplication", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["molten_duplication"], "layer": null}, "raw": "<per-card:molten_duplication>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

// The "except it's an artifact in addition to its other types" exception
// rides on the copy-token node (astload copy_except_types.go and the
// placeholder copy rule): one table over verbatim prod rows. For a modal
// spell only the mode that says it (Saheeli's Artistry's creature mode)
// carries it.
func TestCopyExceptTypes_AST(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(moltenDuplicationRow) + "\n" + strings.TrimSpace(saheeliCopyRows)))
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string][]string{
		"Molten Duplication":            {"artifact"},
		"Saheeli Rai":                   {"artifact"},
		"Saheeli, the Sun's Brilliance": {"artifact"},
		"Saheeli's Artistry":            {"", "artifact"},
	}
	for name, want := range cases {
		ast, _ := c.Get(name)
		if ast == nil {
			t.Fatalf("no AST for %s", name)
		}
		var got []string
		var walk func(v interface{})
		walk = func(v interface{}) {
			switch e := v.(type) {
			case *gameast.CreateToken:
				if e.IsCopyOf != nil {
					got = append(got, strings.Join(e.Types, ","))
				}
			case *gameast.Choice:
				for _, o := range e.Options {
					walk(o)
				}
			case *gameast.Sequence:
				for _, it := range e.Items {
					walk(it)
				}
			}
		}
		for _, ab := range ast.Abilities {
			switch a := ab.(type) {
			case *gameast.Activated:
				walk(a.Effect)
			case *gameast.Triggered:
				walk(a.Effect)
			case *gameast.Static:
				if a.Modification != nil {
					for _, arg := range a.Modification.Args {
						walk(arg)
					}
				}
			}
		}
		if strings.Join(got, "|") != strings.Join(want, "|") {
			t.Errorf("%s: copy-token added types %q, want %q", name, got, want)
		}
	}
}

// Saheeli, the Sun's Brilliance was a lone placeholder too: "{U}{R}, {T}:
// Create a token that's a copy of another target creature or artifact you
// control, except it's an artifact in addition to its other types. It
// gains haste. Sacrifice it at the beginning of the next end step."
func TestPlaceholderCopy_SaheeliSunsBrilliance(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(saheeliCopyRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Saheeli, the Sun's Brilliance")
	idx := activatedIndexes(ast)
	if len(idx) != 1 {
		t.Fatalf("%d activated abilities, want 1", len(idx))
	}
	gs := NewGameState(4, rand.New(rand.NewSource(709)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	for i := range gs.Seats {
		gs.Seats[i].Library = []*Card{{Name: "Library Card", Owner: i}}
		if i > 0 {
			o := addBattlefield(gs, i, "Opponent Giant", 6, 6, "creature")
			o.Owner, o.Card.Owner = i, i
		}
	}
	src := addBattlefieldWithAST(gs, 0, "Saheeli, the Sun's Brilliance", 2, 2, ast, "legendary", "creature")
	src.SummoningSick = false
	model := addBattlefield(gs, 0, "Model", 3, 3, "creature")
	AddMana(gs, gs.Seats[0], "any", 2, "test")
	done := make(chan struct{})
	go func() {
		defer close(done)
		if err := ActivateAbility(gs, 0, src, idx[0], nil); err != nil {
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
	if len(toks) != 1 {
		t.Fatalf("%d tokens, want 1", len(toks))
	}
	tok := toks[0]
	if tok.Card.Name != "Model" {
		t.Errorf("the token copies %q, want Model (another creature)", tok.Card.Name)
	}
	if !gs.HasTypeOf(tok, "artifact") || !tok.IsCreature() {
		t.Errorf("the token is not an artifact creature (types %v)", tok.Card.Types)
	}
	if !gs.HasKeywordOf(tok, "haste") {
		t.Errorf("the token has no haste")
	}
	if !src.Tapped {
		t.Errorf("{T} cost not paid")
	}
	FireDelayedTriggers(gs, "ending", "end")
	DrainStack(gs)
	if permOnBattlefield(gs, tok) {
		t.Errorf("the token is still on the battlefield after the end step")
	}
	if !permOnBattlefield(gs, model) {
		t.Errorf("the original was sacrificed")
	}
}

const saheeliCopyRows = `
{"name": "Saheeli's Artistry", "oracle_text": "Choose one or both —\n• Create a token that's a copy of target artifact.\n• Create a token that's a copy of target creature, except it's an artifact in addition to its other types.", "type_line": "Sorcery", "mana_cost": "{4}{U}{U}", "cmc": 6.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Saheeli's Artistry", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": [], "color": [], "keywords": [], "is_copy_of": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "legendary": false, "tapped": false}, {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": [], "color": [], "keywords": [], "is_copy_of": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "legendary": false, "tapped": false}], "pick": "1+", "or_more": true}], "layer": null}, "raw": "choose one or both — • create a token that's a copy of target artifact. ; • create a token that's a copy of target creature, except it's an artifact in addition to its other types"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Saheeli, the Sun's Brilliance", "oracle_text": "{U}{R}, {T}: Create a token that's a copy of another target creature or artifact you control, except it's an artifact in addition to its other types. It gains haste. Sacrifice it at the beginning of the next end step.", "type_line": "Legendary Creature — Human Artificer", "mana_cost": "{U}{R}", "cmc": 2.0, "colors": ["R", "U"], "ast": {"__ast_type__": "CardAST", "name": "Saheeli, the Sun's Brilliance", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["saheeli_the_sun_s_brilliance"], "layer": null}, "raw": "<long-tail:saheeli_the_sun_s_brilliance>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Saheeli Rai", "oracle_text": "+1: Scry 1. Saheeli Rai deals 1 damage to each opponent.\n−2: Create a token that's a copy of target artifact or creature you control, except it's an artifact in addition to its other types. That token gains haste. Exile it at the beginning of the next end step.\n−7: Search your library for up to three artifact cards with different names, put them onto the battlefield, then shuffle.", "type_line": "Legendary Planeswalker — Saheeli", "mana_cost": "{1}{U}{R}", "cmc": 3.0, "colors": ["R", "U"], "ast": {"__ast_type__": "CardAST", "name": "Saheeli Rai", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["+1"]}, "effect": {"__ast_type__": "Scry", "kind": "scry", "count": 1}, "timing_restriction": null, "raw": "+1: scry 1"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "opponent", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "~ deals 1 damage to each opponent"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−2"]}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": [], "color": [], "keywords": [], "is_copy_of": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "−2: create a token that's a copy of target artifact or creature you control, except it's an artifact in addition to its other types"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["that token gains haste"], "layer": null}], "layer": null}, "raw": "that token gains haste"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "that_thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}], "layer": null}, "raw": "exile it"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "delayed_trigger", "args": ["at the beginning of the next end step"], "layer": null}, "raw": "at the beginning of the next end step"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−7"]}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["search your library for up to three artifact cards with different names, put them onto the battlefield, then shuffle"], "layer": null}, "timing_restriction": null, "raw": "−7: search your library for up to three artifact cards with different names, put them onto the battlefield, then shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
