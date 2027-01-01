package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// An instant or sorcery whose whole text exported as one "<per-card:...>"
// placeholder, with no per_card handler, resolved doing nothing: Vines of
// Vastwood never protected its target, so the Doom Blade it answered still
// killed the Bears. Its printed sentences now resolve through the residual
// reader. Rows are verbatim; four seats.
const placeholderSpellRows = `{"name": "Doom Blade", "oracle_text": "Destroy target nonblack creature.", "type_line": "Instant", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Doom Blade", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": ["B"], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target nonblack creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Vines of Vastwood", "oracle_text": "Kicker {G} (You may pay an additional {G} as you cast this spell.)\nTarget creature can't be the target of spells or abilities your opponents control this turn. If this spell was kicked, that creature gets +4/+4 until end of turn.", "type_line": "Instant", "mana_cost": "{G}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Vines of Vastwood", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["vines_of_vastwood"], "layer": null}, "raw": "<per-card:vines_of_vastwood>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ideas Unbound", "oracle_text": "Draw three cards. Discard three cards at the beginning of the next end step.", "type_line": "Sorcery — Arcane", "mana_cost": "{U}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Ideas Unbound", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["ideas_unbound"], "layer": null}, "raw": "<long-tail:ideas_unbound>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func placeholderSpellGame(t *testing.T) (*GameState, func(string, int, string) *Card) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(placeholderSpellRows))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(6082)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	return gs, func(n string, owner int, typ string) *Card {
		a, ok := corpus.Get(n)
		if !ok {
			t.Fatalf("fixture missing %q", n)
		}
		return &Card{Name: n, Owner: owner, AST: a, Types: []string{typ}}
	}
}

func TestPlaceholderSpell_VinesFizzlesDoomBlade(t *testing.T) {
	gs, get := placeholderSpellGame(t)
	bears := addBattlefield(gs, 1, "Grizzly Bears", 2, 2, "creature", "bear")
	db := get("Doom Blade", 0, "instant")
	PushStackItem(gs, &StackItem{Kind: "spell", Card: db, Controller: 0, Effect: collectSpellEffect(db),
		Targets: []Target{{Kind: TargetKindPermanent, Permanent: bears, Seat: 1}}})
	v := get("Vines of Vastwood", 1, "instant")
	PushStackItem(gs, &StackItem{Kind: "spell", Card: v, Controller: 1, Effect: collectSpellEffect(v),
		Targets: []Target{{Kind: TargetKindPermanent, Permanent: bears, Seat: 1}}})
	DrainStack(gs)
	alive := false
	for _, p := range gs.Seats[1].Battlefield {
		if p == bears {
			alive = true
		}
	}
	if !alive {
		t.Fatal("Vines makes the Bears an illegal target for seat 0's Doom Blade")
	}
	if gs.PowerOf(bears) != 2 {
		t.Fatalf("unkicked: no +4/+4, power=%d", gs.PowerOf(bears))
	}
}

// Sibling (not on the benchmark): Ideas Unbound, "Draw three cards. ..."
func TestPlaceholderSpell_IdeasUnboundDraws(t *testing.T) {
	gs, get := placeholderSpellGame(t)
	for i := 0; i < 5; i++ {
		gs.Seats[0].Library = append(gs.Seats[0].Library, &Card{Name: "Wastes", Owner: 0, Types: []string{"basic", "land"}})
	}
	iu := get("Ideas Unbound", 0, "sorcery")
	PushStackItem(gs, &StackItem{Kind: "spell", Card: iu, Controller: 0, Effect: collectSpellEffect(iu)})
	DrainStack(gs)
	if len(gs.Seats[0].Hand) != 3 {
		t.Fatalf("draw three cards, hand=%d", len(gs.Seats[0].Hand))
	}
}
