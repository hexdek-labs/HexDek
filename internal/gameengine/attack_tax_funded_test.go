package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Propaganda's attack tax was paid only from floating mana, so an attacker
// with untapped lands could never attack into it. The tax is a cost to
// attack (CR 508.1h, 508.1i): the attacking player taps sources for it.

func attackTaxGame(t *testing.T, taxer string) (*GameState, *Permanent, []*Permanent) {
	t.Helper()
	gs := NewGameState(4, rand.New(rand.NewSource(508)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "combat", "declare_attackers"
	gs.Seats[2].Lost, gs.Seats[3].Lost = true, true // seat 1 is the only defender
	tp := addBattlefield(gs, 1, taxer, 0, 0, "enchantment")
	tp.Card.AST = attackTaxAST(t, taxer)
	wurm := addBattlefield(gs, 0, "Craw Wurm", 6, 4, "creature")
	var lands []*Permanent
	for i := 0; i < 2; i++ {
		l := addBattlefield(gs, 0, "Wastes", 0, 0, "basic", "land")
		l.Card.TypeLine = "Basic Land"
		lands = append(lands, l)
	}
	return gs, wurm, lands
}

func TestAttackTax_PropagandaPaidWithLands(t *testing.T) {
	gs, wurm, lands := attackTaxGame(t, "Propaganda")
	DeclareAttackers(gs, 0)
	if !wurm.IsAttacking() {
		t.Fatalf("Craw Wurm should attack, paying Propaganda's {2} with the two Wastes")
	}
	for _, l := range lands {
		if !l.Tapped {
			t.Fatalf("both Wastes should be tapped for the tax")
		}
	}
}

// Sibling (not on the benchmark): Ghostly Prison; with one land the tax
// can't be paid and the creature doesn't attack.
func TestAttackTax_GhostlyPrisonUnaffordable(t *testing.T) {
	gs, wurm, lands := attackTaxGame(t, "Ghostly Prison")
	gs.Seats[0].Battlefield = removePerm(gs.Seats[0].Battlefield, lands[1])
	DeclareAttackers(gs, 0)
	if wurm.IsAttacking() || lands[0].Tapped {
		t.Fatalf("with one land the {2} can't be paid: no attack and no land tapped (attacking=%v tapped=%v)", wurm.IsAttacking(), lands[0].Tapped)
	}
	gs2, wurm2, _ := attackTaxGame(t, "Ghostly Prison")
	DeclareAttackers(gs2, 0)
	if !wurm2.IsAttacking() {
		t.Fatalf("with two lands Ghostly Prison's tax is paid and Craw Wurm attacks")
	}
}

func removePerm(list []*Permanent, p *Permanent) []*Permanent {
	out := list[:0]
	for _, q := range list {
		if q != p {
			out = append(out, q)
		}
	}
	return out
}

func attackTaxAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(attackTaxRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	return ast
}

// The tax is read off each card's printed sentence (attack_tax_printed.go):
// Baird charges {1} (the name table charged {2}), Archangel of Tithes {1}
// only while untapped (it charged nothing), Sphere of Safety {1} per
// enchantment. 4 seats; verbatim live rows.
func TestAttackTax_PrintedAmounts(t *testing.T) {
	cases := []struct {
		name   string
		tapped bool
		extra  int // extra enchantments seat 1 controls
		want   int
	}{
		{"Propaganda", false, 0, 2},
		{"Baird, Steward of Argive", false, 0, 1},
		{"Archangel of Tithes", false, 0, 1},
		{"Archangel of Tithes", true, 0, 0},
		{"Sphere of Safety", false, 2, 3},
	}
	for _, tc := range cases {
		gs := NewGameState(4, rand.New(rand.NewSource(509)), nil)
		p := addBattlefield(gs, 1, tc.name, 1, 1, "enchantment")
		p.Card.AST = attackTaxAST(t, tc.name)
		p.Tapped = tc.tapped
		for i := 0; i < tc.extra; i++ {
			addBattlefield(gs, 1, "Some Enchantment", 0, 0, "enchantment")
		}
		if got := propagandaTaxFor(gs, 1); got != tc.want {
			t.Errorf("%s (tapped=%v): tax %d, want %d", tc.name, tc.tapped, got, tc.want)
		}
	}
}

const attackTaxRows = `
{"name": "Baird, Steward of Argive", "oracle_text": "Vigilance\nCreatures can't attack you or planeswalkers you control unless their controller pays {1} for each of those creatures.", "type_line": "Legendary Creature — Human Soldier", "mana_cost": "{2}{W}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Baird, Steward of Argive", "abilities": [{"__ast_type__": "Keyword", "name": "vigilance", "args": [], "raw": "vigilance"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["creatures can't attack you or planeswalkers you control unless their controller pays {1} for each of those creatures"], "layer": null}, "raw": "creatures can't attack you or planeswalkers you control unless their controller pays {1} for each of those creatures"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Sphere of Safety", "oracle_text": "Creatures can't attack you or planeswalkers you control unless their controller pays {X} for each of those creatures, where X is the number of enchantments you control.", "type_line": "Enchantment", "mana_cost": "{4}{W}", "cmc": 5.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Sphere of Safety", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["creatures can't attack you or planeswalkers you control unless their controller pays {x} for each of those creatures, where x is the number of enchantments you control"], "layer": null}, "raw": "creatures can't attack you or planeswalkers you control unless their controller pays {x} for each of those creatures, where x is the number of enchantments you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ghostly Prison", "oracle_text": "Creatures can't attack you unless their controller pays {2} for each creature they control that's attacking you.", "type_line": "Enchantment", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Ghostly Prison", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["creatures can't attack you unless their controller pays {2} for each creature they control that's attacking you"], "layer": null}, "raw": "creatures can't attack you unless their controller pays {2} for each creature they control that's attacking you"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Propaganda", "oracle_text": "Creatures can't attack you unless their controller pays {2} for each creature they control that's attacking you.", "type_line": "Enchantment", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Propaganda", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["creatures can't attack you unless their controller pays {2} for each creature they control that's attacking you"], "layer": null}, "raw": "creatures can't attack you unless their controller pays {2} for each creature they control that's attacking you"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Archangel of Tithes", "oracle_text": "Flying\nAs long as this creature is untapped, creatures can't attack you or planeswalkers you control unless their controller pays {1} for each of those creatures.\nAs long as this creature is attacking, creatures can't block unless their controller pays {1} for each of those creatures.", "type_line": "Creature — Angel", "mana_cost": "{1}{W}{W}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Archangel of Tithes", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as this creature is untapped, creatures can't attack you or planeswalkers you control unless their controller pays {1} for each of those creatures"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as this creature is untapped, creatures can't attack you or planeswalkers you control unless their controller pays {1} for each of those creatures"], "layer": null}, "raw": "as long as this creature is untapped, creatures can't attack you or planeswalkers you control unless their controller pays {1} for each of those creatures"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["as long as this creature is attacking, creatures can't block unless their controller pays {1} for each of those creatures"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["as long as this creature is attacking, creatures can't block unless their controller pays {1} for each of those creatures"], "layer": null}, "raw": "as long as this creature is attacking, creatures can't block unless their controller pays {1} for each of those creatures"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
