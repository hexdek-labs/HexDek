package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// CR 608.3c: an Aura spell resolves attached to the object it targeted.
// The resolver used to pick its own attachment (the caster's creatures
// first), so a Mind Control aimed at an opponent's creature ended up on the
// caster's own creature. And "you control enchanted creature" had no reader
// at all. Real rows, CastSpell with the announced target, four seats.
func TestAuraSpell_AttachesToItsTarget(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(auraTargetRows))
	if err != nil {
		t.Fatal(err)
	}
	get := func(name string, owner int, types ...string) *Card {
		ast, ok := corpus.Get(name)
		if !ok {
			t.Fatalf("no row for %s", name)
		}
		return &Card{Name: name, AST: ast, Owner: owner, Types: types}
	}
	cases := []struct{ aura, cost string }{
		{"Mind Control", "{3}{U}{U}"},
		{"Claustrophobia", "{1}{U}{U}"},
	}
	for _, tc := range cases {
		gs := NewGameState(4, rand.New(rand.NewSource(17)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 6, "main", "precombat_main"
		for i := range gs.Seats {
			gs.Seats[i].Life = 40
		}
		add := func(seat int, c *Card) *Permanent {
			c.BasePower, c.BaseToughness = 2, 2
			p := &Permanent{Card: c, Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(),
				Counters: map[string]int{}, Flags: map[string]int{}}
			gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
			return p
		}
		add(0, get("Grizzly Bears", 0, "creature", "bear"))
		giant := add(2, get("Hill Giant", 2, "creature", "giant"))
		aura := get(tc.aura, 0, "enchantment", "aura")
		aura.ManaCostString = tc.cost
		aura.CMC = strings.Count(tc.cost, "{") + 2*strings.Count(tc.cost, "{3}")
		gs.Seats[0].Hand = append(gs.Seats[0].Hand, aura)
		AddMana(gs, gs.Seats[0], "U", 5, "probe")
		if err := CastSpell(gs, 0, aura, []Target{{Kind: TargetKindPermanent, Permanent: giant, Seat: 2}}); err != nil {
			t.Fatalf("%s: %v", tc.aura, err)
		}
		var ap *Permanent
		for _, s := range gs.Seats {
			for _, p := range s.Battlefield {
				if p.Card == aura {
					ap = p
				}
			}
		}
		if ap == nil {
			t.Fatalf("%s is not on the battlefield", tc.aura)
		}
		if ap.AttachedTo != giant {
			name := "nothing"
			if ap.AttachedTo != nil {
				name = ap.AttachedTo.Card.DisplayName()
			}
			t.Errorf("%s targeted seat 2's Hill Giant but is attached to %s", tc.aura, name)
		}
		// "You control enchanted creature" (Mind Control) moves the Giant
		// to the Aura's controller while it is attached (CR 613.1b), and
		// back when the Aura leaves; Claustrophobia leaves control alone.
		wantCtrl := 2
		if tc.aura == "Mind Control" {
			wantCtrl = 0
		}
		if giant.Controller != wantCtrl {
			t.Errorf("%s on the Hill Giant: controlled by seat %d, want seat %d", tc.aura, giant.Controller, wantCtrl)
		}
		if tc.aura == "Mind Control" {
			DestroyPermanent(gs, ap, nil)
			StateBasedActions(gs)
			if giant.Controller != 2 {
				t.Errorf("Mind Control left the battlefield but the Hill Giant is still controlled by seat %d", giant.Controller)
			}
		}
	}
}

const auraTargetRows = `{"name": "Grizzly Bears", "oracle_text": "", "type_line": "Creature — Bear", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Grizzly Bears", "abilities": [], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Hill Giant", "oracle_text": "", "type_line": "Creature — Giant", "mana_cost": "{3}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Hill Giant", "abilities": [], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mind Control", "oracle_text": "Enchant creature\nYou control enchanted creature.", "type_line": "Enchantment — Aura", "mana_cost": "{3}{U}{U}", "cmc": 5.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Mind Control", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "aura_control_swap", "args": ["creature"], "layer": null}, "raw": "you control enchanted creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Claustrophobia", "oracle_text": "Enchant creature\nWhen this Aura enters, tap enchanted creature.\nEnchanted creature doesn't untap during its controller's untap step.", "type_line": "Enchantment — Aura", "mana_cost": "{1}{U}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Claustrophobia", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "TapEffect", "kind": "tap", "target": {"__ast_type__": "Filter", "base": "enchanted_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when this aura enters, tap enchanted creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "aura_no_untap", "args": [{"__ast_type__": "Filter", "base": "enchanted_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "enchanted creature doesn't untap during its controller's untap step"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
