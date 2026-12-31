package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Harmonic Prodigy: "If a triggered ability of a Shaman or another Wizard
// you control triggers, that ability triggers an additional time." The
// source-doubler parser skipped "<a> or another <b>" subjects, so nothing
// was doubled. Rows are verbatim export entries.
const prodigyRows = `{"name": "Harmonic Prodigy", "oracle_text": "Prowess (Whenever you cast a noncreature spell, this creature gets +1/+1 until end of turn.)\nIf a triggered ability of a Shaman or another Wizard you control triggers, that ability triggers an additional time.", "type_line": "Creature — Human Wizard", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Harmonic Prodigy", "abilities": [{"__ast_type__": "Keyword", "name": "prowess", "args": [], "raw": "prowess"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["a triggered ability of a shaman or another wizard you control triggers", "that ability triggers an additional time"], "layer": null}, "raw": "if a triggered ability of a shaman or another wizard you control triggers, that ability triggers an additional time"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Young Pyromancer", "oracle_text": "Whenever you cast an instant or sorcery spell, create a 1/1 red Elemental creature token.", "type_line": "Creature — Human Shaman", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Young Pyromancer", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["red", "elemental"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "raw": "whenever you cast an instant or sorcery spell, create a 1/1 red elemental creature token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}
{"name": "Talrand, Sky Summoner", "oracle_text": "Whenever you cast an instant or sorcery spell, create a 2/2 blue Drake creature token with flying.", "type_line": "Legendary Creature — Merfolk Wizard", "mana_cost": "{2}{U}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Talrand, Sky Summoner", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [2, 2], "types": ["drake"], "color": ["U"], "keywords": ["flying"], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "raw": "whenever you cast an instant or sorcery spell, create a 2/2 blue drake creature token with flying"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func prodigyPerm(t *testing.T, gs *GameState, seat int, name, typeLine string, pow, tough int) *Permanent {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(prodigyRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	p := addBattlefieldWithAST(gs, seat, name, pow, tough, ast, "creature")
	p.Card.TypeLine = typeLine
	return p
}

func prodigyTokens(gs *GameState, seat int) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p.IsToken() {
			n++
		}
	}
	return n
}

func TestProdigy_DoublesShamanAndOtherWizardTriggers(t *testing.T) {
	for _, withProdigy := range []bool{false, true} {
		gs := NewGameState(4, rand.New(rand.NewSource(603)), nil)
		gs.Active, gs.Phase, gs.Step = 1, "main", "precombat_main"
		if withProdigy {
			prodigyPerm(t, gs, 1, "Harmonic Prodigy", "Creature — Human Wizard", 1, 3)
		}
		prodigyPerm(t, gs, 1, "Young Pyromancer", "Creature — Human Shaman", 2, 1)
		prodigyPerm(t, gs, 1, "Talrand, Sky Summoner", "Legendary Creature — Merfolk Wizard", 2, 2)
		c := &Card{Name: "Blank Instant", Owner: 1, Types: []string{"instant"}}
		gs.Seats[1].Hand = append(gs.Seats[1].Hand, c)
		if err := CastSpell(gs, 1, c, nil); err != nil {
			t.Fatalf("CastSpell: %v", err)
		}
		DrainStack(gs)
		want := 2 // one Elemental, one Drake
		if withProdigy {
			want = 4 // each triggers an additional time
		}
		if got := prodigyTokens(gs, 1); got != want {
			t.Fatalf("prodigy=%v: want %d tokens, got %d", withProdigy, want, got)
		}
	}
}
