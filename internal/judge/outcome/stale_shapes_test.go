package outcome

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Verbatim prod rows. Since #1703 astload reads Soul Salvage's "up to two
// target creature cards" as Count 2, and the engine returns both stocked
// creature cards; the interpreter still expected exactly one (graveyard
// -1 / hand +1 against an actual -2 / +2). Since #1706 Necroduality's "a
// copy of that creature" copies the triggering Zombie, which the scaffold
// never stages, so the engine copies nothing while the interpreter
// expected a token.
const staleShapeRows = `{"name": "Soul Salvage", "oracle_text": "Return up to two target creature cards from your graveyard to your hand.", "type_line": "Sorcery", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Soul Salvage", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Recurse", "kind": "recurse", "query": {"__ast_type__": "Filter", "base": "card", "quantifier": "up_to_n", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "your_graveyard", "destination": "hand"}], "layer": null}, "raw": "return up to two target creature cards from your graveyard to your hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Necroduality", "oracle_text": "Whenever a nontoken Zombie you control enters, create a token that's a copy of that creature.", "type_line": "Enchantment", "mana_cost": "{3}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Necroduality", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "ally_typed_etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CopyPermanent", "kind": "copy_permanent", "target": {"__ast_type__": "Filter", "base": "that", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "as_token": true}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a nontoken zombie you control enters, create a token that's a copy of that creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func staleShapeEffect(t *testing.T, name string) gameast.Effect {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(staleShapeRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	for _, ab := range ast.Abilities {
		switch a := ab.(type) {
		case *gameast.Triggered:
			if _, ok := a.Effect.(*gameast.CopyPermanent); ok {
				return a.Effect
			}
		case *gameast.Static:
			if a.Modification == nil {
				continue
			}
			for _, arg := range a.Modification.Args {
				if r, ok := arg.(*gameast.Recurse); ok {
					return r
				}
			}
		}
	}
	t.Fatalf("%s: no Recurse/CopyPermanent node", name)
	return nil
}

func TestOutcome_RecurseUpToTwoExpectsBothCards(t *testing.T) {
	eff := staleShapeEffect(t, "Soul Salvage")
	fd, ran := RunEffect("Soul Salvage", "", eff)
	if !ran {
		t.Fatal("Soul Salvage: expected in scope")
	}
	if fd != nil {
		t.Fatalf("Soul Salvage diverged: expected %s, actual %s", fd.Expected, fd.Actual)
	}
}

func TestOutcome_CopyOfThatCreatureIsOutOfScope(t *testing.T) {
	eff := staleShapeEffect(t, "Necroduality")
	if fd, ran := RunEffect("Necroduality", "", eff); ran {
		t.Fatalf("Necroduality: a copy of the triggering creature has no referent on the scaffold; want skip, got ran (finding %+v)", fd)
	}
}
