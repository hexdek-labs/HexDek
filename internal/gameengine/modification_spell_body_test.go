package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// typed_spell_effect bodies whose inner node is a Modification decode to
// *gameast.Modification (not an Effect), so collectSpellEffect returned nil
// and ~1,050 instants/sorceries resolved doing nothing. Rows are verbatim
// prod ast_dataset.jsonl entries (export 2026-10-16).
const modBodyRows = `
{"name": "Traumatize", "oracle_text": "Target player mills half their library, rounded down.", "type_line": "Sorcery", "mana_cost": "{3}{U}{U}", "cmc": 5.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Traumatize", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["target player mills half their library, rounded down"], "layer": null}], "layer": null}, "raw": "target player mills half their library, rounded down"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Thunderclap", "oracle_text": "You may sacrifice a Mountain rather than pay this spell's mana cost.\nThunderclap deals 3 damage to target creature.", "type_line": "Instant", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Thunderclap", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "alt_cost_sacrifice", "args": ["mountain"], "layer": null}], "layer": null}, "raw": "you may sacrifice a mountain rather than pay this spell's mana cost"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": 3, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "~ deals 3 damage to target creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Theft of Dreams", "oracle_text": "Draw a card for each tapped creature target opponent controls.", "type_line": "Sorcery", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Theft of Dreams", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "draw_per", "args": ["tapped creature target opponent controls"], "layer": null}], "layer": null}, "raw": "draw a card for each tapped creature target opponent controls"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func modBodyCorpus(t *testing.T) *astload.Corpus {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(modBodyRows)))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestModificationSpellBody_TraumatizeMillsHalf(t *testing.T) {
	corpus := modBodyCorpus(t)
	gs := newFixtureGame(t)
	for i := 0; i < 31; i++ {
		gs.Seats[1].Library = append(gs.Seats[1].Library, &Card{Name: "Filler", Owner: 1})
	}
	ast, _ := corpus.Get("Traumatize")
	card := &Card{Name: "Traumatize", AST: ast, Types: []string{"sorcery"}, Owner: 0, CMC: 5}
	effect := collectSpellEffect(card)
	mill, ok := effect.(*gameast.Mill)
	if !ok {
		t.Fatalf("legacy Traumatize spell body = %T, want *gameast.Mill", effect)
	}
	if !mill.Target.Targeted || mill.Target.Base != "player" ||
		!mill.Count.IsStr || mill.Count.Str != halfTargetLibraryRoundedDown {
		t.Fatalf("legacy Traumatize must target a player and round down: %+v", mill)
	}
	gs.Seats[0].Hand = []*Card{card}
	gs.Seats[0].ManaPool = 5
	if err := CastSpell(gs, 0, card, []Target{{Kind: TargetKindSeat, Seat: 1}}); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if got := len(gs.Seats[1].Library); got != 16 {
		t.Errorf("opponent library after Traumatize = %d, want 16", got)
	}
}

// A spell whose typed body exists as an Effect keeps it: Thunderclap's
// first typed_spell_effect is its alternative cost (alt_cost_sacrifice),
// which must never become the body.
func TestModificationSpellBody_ThunderclapKeepsDamageBody(t *testing.T) {
	corpus := modBodyCorpus(t)
	ast, _ := corpus.Get("Thunderclap")
	card := &Card{Name: "Thunderclap", AST: ast, Types: []string{"instant"}, Owner: 0, CMC: 3}
	if _, ok := collectSpellEffect(card).(*gameast.Damage); !ok {
		t.Errorf("Thunderclap spell body = %T, want *gameast.Damage (the alt cost must not be promoted)", collectSpellEffect(card))
	}
}

func TestModificationSpellBody_TheftOfDreamsDraws(t *testing.T) {
	corpus := modBodyCorpus(t)
	gs := newFixtureGame(t)
	for i := 0; i < 10; i++ {
		gs.Seats[0].Library = append(gs.Seats[0].Library, &Card{Name: "Filler", Owner: 0})
	}
	for i := 0; i < 3; i++ {
		p := addBattlefield(gs, 1, "Tapped Bear", 2, 2, "creature")
		p.Tapped = true
	}
	ast, _ := corpus.Get("Theft of Dreams")
	card := &Card{Name: "Theft of Dreams", AST: ast, Types: []string{"sorcery"}, Owner: 0, CMC: 3}
	gs.Seats[0].Hand = []*Card{card}
	gs.Seats[0].ManaPool = 5
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if got := len(gs.Seats[0].Hand); got != 3 {
		t.Errorf("hand after Theft of Dreams = %d, want 3 (one per tapped opposing creature)", got)
	}
}
