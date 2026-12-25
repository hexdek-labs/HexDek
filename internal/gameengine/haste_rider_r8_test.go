package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r8 g702/g705: "That token gains haste until end of turn" (Loyal
// Apprentice) and "They gain haste until end of turn" (Wake the Past) were
// exported as separate Statics that never reached the objects. Rows from
// the prod ast_dataset.jsonl.
const hasteRiderRows = `{"name": "Loyal Apprentice", "oracle_text": "Haste\nLieutenant — At the beginning of combat on your turn, if you control your commander, create a 1/1 colorless Thopter artifact creature token with flying. That token gains haste until end of turn.", "type_line": "Creature — Human Artificer", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Loyal Apprentice", "abilities": [{"__ast_type__": "Keyword", "name": "haste", "args": [], "raw": "haste"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["lieutenant", "triggered", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "combat_start_yours", "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["you control your commander"]}, "body": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["thopter"], "color": ["colorless"], "keywords": ["flying"], "is_copy_of": null, "legendary": false, "tapped": false}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of combat on your turn, if you control your commander, create a 1/1 colorless thopter artifact creature token with flying"}], "layer": null}, "raw": "lieutenant - at the beginning of combat on your turn, if you control your commander, create a 1/1 colorless thopter artifact creature token with flying"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["that token gains haste until end of turn"], "layer": null}], "layer": null}, "raw": "that token gains haste until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Wake the Past", "oracle_text": "Return all artifact cards from your graveyard to the battlefield. They gain haste until end of turn.", "type_line": "Sorcery", "mana_cost": "{5}{R}{W}", "cmc": 7.0, "colors": ["R", "W"], "ast": {"__ast_type__": "CardAST", "name": "Wake the Past", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "all", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "any_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}], "layer": null}, "raw": "return all artifact cards from your graveyard to the battlefield"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "pronoun_grant_multi", "args": ["haste"], "layer": null}, "raw": "they gain haste until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func hasteRiderCorpus(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(hasteRiderRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no %s row", name)
	}
	return ast
}

func TestHasteRider_LoyalApprenticeThopterHasHaste(t *testing.T) {
	ast := hasteRiderCorpus(t, "Loyal Apprentice")
	st := ast.Abilities[1].(*gameast.Static)
	trig := st.Modification.Args[2].(*gameast.Triggered)
	tok := trig.Effect.(*gameast.Conditional).Body.(*gameast.CreateToken)
	has := false
	for _, k := range tok.Keywords {
		has = has || k == "haste"
	}
	if !has {
		t.Fatalf("Thopter token keywords %v, want haste", tok.Keywords)
	}
	for _, ab := range ast.Abilities {
		if s, ok := ab.(*gameast.Static); ok && strings.Contains(s.Raw, "gains haste") {
			t.Fatal("the folded rider Static is still on the card")
		}
	}
}

func TestHasteRider_WakeThePastReturnsHastyCreatures(t *testing.T) {
	ast := hasteRiderCorpus(t, "Wake the Past")
	body := ast.Abilities[0].(*gameast.Static).Modification.Args[0].(*gameast.Reanimate)
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active, gs.Phase = 3, 0, "main"
	src := addBattlefield(gs, 0, "Wake the Past", 0, 0, "sorcery")
	welder := &Card{Name: "Voyager Quickwelder", Owner: 0, Types: []string{"artifact", "creature"}, BasePower: 2, BaseToughness: 2}
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, welder)
	resolveReanimate(gs, src, body)
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == welder {
			if !gs.HasKeywordOf(p, "haste") {
				t.Fatal("the returned artifact creature should have haste this turn")
			}
			return
		}
	}
	t.Fatal("Wake the Past didn't return the artifact creature")
}
