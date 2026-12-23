package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// becomes_creature_subject (70 corpus nodes) fell to the parser_gap
// default: activating a keyrune / totem / Firdoch Core paid the cost and
// animated nothing. Rows are verbatim prod ast_dataset.jsonl entries
// (export 2026-10-16), activated through the real ActivateAbility path.
const becomesCreatureRows = `
{"name": "Firdoch Core", "oracle_text": "Changeling (This card is every creature type.)\n{T}: Add one mana of any color.\n{4}: This artifact becomes a 4/4 artifact creature until end of turn.", "type_line": "Kindred Artifact — Shapeshifter", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Firdoch Core", "abilities": [{"__ast_type__": "Keyword", "name": "changeling", "args": [], "raw": "changeling"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 1}, "timing_restriction": null, "raw": "{t}: add one mana of any color"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{4}", "generic": 4, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "becomes_creature_subject", "args": [["type", "artifact creature"], ["pt", "4/4"]], "layer": null}, "timing_restriction": null, "raw": "{4}: this artifact becomes a 4/4 artifact creature until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Azorius Keyrune", "oracle_text": "{T}: Add {W} or {U}.\n{W}{U}: This artifact becomes a 2/2 white and blue Bird artifact creature with flying until end of turn.", "type_line": "Artifact", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Azorius Keyrune", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{W}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{U}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}], "pick": 1, "or_more": false}, "timing_restriction": null, "raw": "{t}: add {w} or {u}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "becomes_creature_subject", "args": [["type", "white and blue bird artifact creature with flying"], ["pt", "2/2"]], "layer": null}, "timing_restriction": null, "raw": "{w}{u}: this artifact becomes a 2/2 white and blue bird artifact creature with flying until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Dimir Keyrune", "oracle_text": "{T}: Add {U} or {B}.\n{U}{B}: This artifact becomes a 2/2 blue and black Horror artifact creature until end of turn and can't be blocked this turn.", "type_line": "Artifact", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Dimir Keyrune", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{U}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{B}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}], "pick": 1, "or_more": false}, "timing_restriction": null, "raw": "{t}: add {u} or {b}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "becomes_creature_subject", "args": [["type", "blue and black horror artifact creature until end of turn and can't be blocked this turn"], ["pt", "2/2"]], "layer": null}, "timing_restriction": null, "raw": "{u}{b}: this artifact becomes a 2/2 blue and black horror artifact creature until end of turn and can't be blocked this turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func activateRealArtifact(t *testing.T, name string) (*GameState, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(becomesCreatureRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	gs := newFixtureGame(t)
	p := addBattlefieldWithAST(gs, 0, name, 0, 0, ast, "artifact")
	gs.Active = 0
	gs.Seats[0].ManaPool = 10
	idx := -1
	for i, ab := range ast.Abilities {
		if a, ok := ab.(*gameast.Activated); ok && strings.Contains(a.Raw, "becomes") {
			idx = i
		}
	}
	if idx < 0 {
		t.Fatalf("%s: no becomes-a-creature activated ability", name)
	}
	if err := ActivateAbility(gs, 0, p, idx, nil); err != nil {
		t.Fatalf("activate %s: %v", name, err)
	}
	DrainStack(gs)
	return gs, p
}

func TestBecomesCreature_FirdochCoreIsA44UntilEOT(t *testing.T) {
	gs, p := activateRealArtifact(t, "Firdoch Core")
	if !gs.IsCreatureOf(p) {
		t.Fatalf("Firdoch Core is not a creature after activation")
	}
	if pw, tg := gs.PowerOf(p), gs.ToughnessOf(p); pw != 4 || tg != 4 {
		t.Errorf("Firdoch Core = %d/%d, want 4/4", pw, tg)
	}
	if n := p.Flags["parser_gap"]; n != 0 {
		t.Errorf("parser_gap flag = %d, want 0", n)
	}
	ScanExpiredDurations(gs, "ending", "cleanup")
	gs.InvalidateCharacteristicsCache()
	if gs.IsCreatureOf(p) {
		t.Errorf("Firdoch Core should stop being a creature at cleanup")
	}
}

func TestBecomesCreature_AzoriusKeyruneBirdWithFlying(t *testing.T) {
	gs, p := activateRealArtifact(t, "Azorius Keyrune")
	if pw, tg := gs.PowerOf(p), gs.ToughnessOf(p); pw != 2 || tg != 2 {
		t.Errorf("Azorius Keyrune = %d/%d, want 2/2", pw, tg)
	}
	if !gs.HasKeywordOf(p, "flying") {
		t.Errorf("Azorius Keyrune should have flying while animated")
	}
	if !p.hasType("bird") {
		t.Errorf("Azorius Keyrune should be a Bird while animated (types %v)", p.Card.Types)
	}
}

func TestBecomesCreature_DimirKeyruneUnblockable(t *testing.T) {
	gs, p := activateRealArtifact(t, "Dimir Keyrune")
	if pw, tg := gs.PowerOf(p), gs.ToughnessOf(p); pw != 2 || tg != 2 {
		t.Errorf("Dimir Keyrune = %d/%d, want 2/2", pw, tg)
	}
	if !gs.HasKeywordOf(p, "unblockable") {
		t.Errorf("Dimir Keyrune should be unblockable this turn")
	}
}
