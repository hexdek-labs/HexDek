package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Creatures your opponents control enter tapped." (Authority of the
// Consuls) and its siblings were statics nothing read. Rows are verbatim.
const othersTappedRows = `{"name": "Authority of the Consuls", "oracle_text": "Creatures your opponents control enter tapped.\nWhenever a creature an opponent controls enters, you gain 1 life.", "type_line": "Enchantment", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Authority of the Consuls", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "opp_creatures_enter_tapped", "args": [], "layer": null}, "raw": "creatures your opponents control enter tapped"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_creature_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature an opponent controls enters, you gain 1 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Archon of Emeria", "oracle_text": "Flying\nEach player can't cast more than one spell each turn.\nNonbasic lands your opponents control enter tapped.", "type_line": "Creature — Archon", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Archon of Emeria", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "cast_limit_one_per_turn", "args": ["each_player"], "layer": null}, "raw": "each player can't cast more than one spell each turn"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "opp_enter_tapped", "args": [], "layer": null}, "raw": "nonbasic lands your opponents control enter tapped"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func othersTappedSource(t *testing.T, gs *GameState, seat int, name string, types ...string) *Permanent {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(othersTappedRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return addBattlefieldWithAST(gs, seat, name, 0, 0, ast, types...)
}

func TestOthersEnterTapped_AuthorityTapsOpponentsHastyCreature(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(614)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	othersTappedSource(t, gs, 1, "Authority of the Consuls", "enchantment")
	gob := &Card{Name: "Raging Goblin", Owner: 0, Types: []string{"creature"}, BasePower: 1, BaseToughness: 1, ManaCostString: "{R}", CMC: 1,
		AST: nil}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, gob)
	AddMana(gs, gs.Seats[0], "R", 1, "probe")
	if err := CastSpell(gs, 0, gob, nil); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}
	DrainStack(gs)
	var p *Permanent
	for _, q := range gs.Seats[0].Battlefield {
		if q.Card == gob {
			p = q
		}
	}
	if p == nil || !p.Tapped {
		t.Fatalf("Raging Goblin should enter tapped under an opponent's Authority of the Consuls")
	}
	// Its controller's own creature is unaffected.
	mine := addBattlefield(gs, 1, "Grizzly Bears", 2, 2, "creature")
	applyOthersEnterTapped(gs, mine)
	if mine.Tapped {
		t.Fatalf("Authority's controller's creatures enter untapped")
	}
}

// Sibling (not on the benchmark): Archon of Emeria — an opponent's
// nonbasic land enters tapped, a basic one does not.
func TestOthersEnterTapped_ArchonOfEmeriaNonbasicLands(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(614)), nil)
	othersTappedSource(t, gs, 2, "Archon of Emeria", "creature")
	nonbasic := addBattlefield(gs, 3, "Command Tower", 0, 0, "land")
	basic := addBattlefield(gs, 3, "Island", 0, 0, "basic", "land")
	FirePermanentETBTriggers(gs, nonbasic)
	FirePermanentETBTriggers(gs, basic)
	if !nonbasic.Tapped {
		t.Fatalf("an opponent's nonbasic land should enter tapped under Archon of Emeria")
	}
	if basic.Tapped {
		t.Fatalf("a basic land should enter untapped under Archon of Emeria")
	}
}
