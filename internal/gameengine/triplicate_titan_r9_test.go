package gameengine

import (
	"sort"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r9 g805: Triplicate Titan died and made one 3/3 Golem. Its text
// lists three Golems (flying / vigilance / trample); the export kept only
// the first. Row is the verbatim prod ast_dataset.jsonl entry.
const triplicateTitanRow = `
{"name": "Triplicate Titan", "oracle_text": "Flying, vigilance, trample\nWhen this creature dies, create a 3/3 colorless Golem artifact creature token with flying, a 3/3 colorless Golem artifact creature token with vigilance, and a 3/3 colorless Golem artifact creature token with trample.", "type_line": "Artifact Creature — Golem", "mana_cost": "{9}", "cmc": 9.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Triplicate Titan", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Keyword", "name": "vigilance", "args": [], "raw": "vigilance"}, {"__ast_type__": "Keyword", "name": "trample", "args": [], "raw": "trample"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "die", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [3, 3], "types": ["golem"], "color": ["colorless"], "keywords": ["flying"], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature dies, create a 3/3 colorless golem artifact creature token with flying, a 3/3 colorless golem artifact creature token with vigilance, and a 3/3 colorless golem artifact creature token with trample"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestTriplicateTitan_DiesMakesThreeGolems(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(triplicateTitanRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Triplicate Titan")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 5, 1
	titan := addBattlefield(gs, 2, "Triplicate Titan", 9, 9, "artifact", "creature", "golem")
	titan.Card.AST = ast
	DestroyPermanent(gs, titan, nil)
	DrainStack(gs)
	var kws []string
	for i, s := range gs.Seats {
		for _, p := range s.Battlefield {
			if !p.IsToken() {
				continue
			}
			if i != 2 {
				t.Fatalf("seat %d got a token", i)
			}
			if p.Power() != 3 || p.Toughness() != 3 {
				t.Fatalf("Golem is %d/%d, want 3/3", p.Power(), p.Toughness())
			}
			for _, k := range []string{"flying", "vigilance", "trample"} {
				if p.HasKeyword(k) {
					kws = append(kws, k)
				}
			}
		}
	}
	sort.Strings(kws)
	if strings.Join(kws, ",") != "flying,trample,vigilance" {
		t.Fatalf("Golem keywords %v, want one each of flying, vigilance, trample", kws)
	}
}
