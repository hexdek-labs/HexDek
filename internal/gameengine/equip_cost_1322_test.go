package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// equip_cost_1322_test.go — #1322. Assault Suit (equip {3}, per-card
// placeholder AST) and My Precious (equip—{2}, pay 2 life; the line is a
// parse error) were equipped for free: hasEquipAbility said yes (custom
// node / "equipped creature …" prefix) and EquipCost found no keyword and
// returned 0. An unreadable equip cost now refuses the activation; text
// costs the parser kept are paid.

func TestEquip_PlaceholderAST_IsNotFree(t *testing.T) {
	gs := r179RemovalGame(t)
	suit := r179Perm(gs, 0, "Assault Suit", "artifact", "equipment")
	suit.Card.AST = &gameast.CardAST{Name: "Assault Suit", Abilities: []gameast.Ability{
		&gameast.Static{Modification: &gameast.Modification{ModKind: "custom", Args: []interface{}{"assault_suit"}}, Raw: "<per-card:assault_suit>"},
	}}
	bear := r179Perm(gs, 0, "Grizzly Bears", "creature")
	AddMana(gs, gs.Seats[0], "C", 10, "test")
	if ActivateEquip(gs, 0, suit, bear) || suit.AttachedTo != nil {
		t.Fatal("Assault Suit equipped although its equip cost is unreadable (free equip)")
	}
}

func TestEquip_MyPrecious_PaysManaAndLife(t *testing.T) {
	gs := r179RemovalGame(t)
	ring := r179Perm(gs, 0, "My Precious // Allure of Power", "artifact", "equipment")
	ring.Card.AST = &gameast.CardAST{
		Name: "My Precious // Allure of Power",
		Abilities: []gameast.Ability{
			&gameast.Static{Modification: &gameast.Modification{ModKind: "equip_grant"}, Raw: "equipped creature has hexproof and can't be blocked"},
			&gameast.Keyword{Name: "adventure", Args: []interface{}{"{1}{B}"}, Raw: "Instant — Adventure"},
		},
		ParseErrors: []string{"equip-{2}, pay 2 life"},
	}
	bear := r179Perm(gs, 0, "Grizzly Bears", "creature")
	gs.Seats[0].Life = 20

	// No mana: refused (was free).
	if ActivateEquip(gs, 0, ring, bear) || ring.AttachedTo != nil {
		t.Fatal("My Precious equipped with no mana (free equip)")
	}
	AddMana(gs, gs.Seats[0], "C", 2, "test")
	if !ActivateEquip(gs, 0, ring, bear) {
		t.Fatal("My Precious should equip for {2} + 2 life")
	}
	if gs.Seats[0].Life != 18 {
		t.Fatalf("life = %d, want 18 (pay 2 life)", gs.Seats[0].Life)
	}
	if gs.Seats[0].ManaPool != 0 {
		t.Fatalf("mana pool = %d, want 0 after paying {2}", gs.Seats[0].ManaPool)
	}
}

func TestEquip_LifeOnlyCost(t *testing.T) {
	gs := r179RemovalGame(t)
	lash := r179Perm(gs, 0, "Nightmare Lash", "artifact", "equipment")
	lash.Card.CMC = 4
	lash.Card.AST = &gameast.CardAST{Name: "Nightmare Lash", Abilities: []gameast.Ability{
		&gameast.Keyword{Name: "equip", Args: []interface{}{"3 life"}, Raw: "equip-pay 3 life"},
	}}
	bear := r179Perm(gs, 0, "Grizzly Bears", "creature")
	gs.Seats[0].Life = 20
	if !ActivateEquip(gs, 0, lash, bear) {
		t.Fatal("Nightmare Lash should equip for 3 life and no mana")
	}
	if gs.Seats[0].Life != 17 {
		t.Fatalf("life = %d, want 17", gs.Seats[0].Life)
	}
}

func TestParseEquipCost_Shapes(t *testing.T) {
	cases := []struct {
		raw        string
		mana, life int
		ok         bool
	}{
		{"equip {3}", 3, 0, true},
		{"equip-{2}, pay 2 life", 2, 2, true},
		{"equip—pay 3 life", 0, 3, true},
		{"equip-pay {3} or discard a card", 3, 0, true},
		{"equip legendary creature {2}", 0, 0, false},
		{"equip-sacrifice a creature", 0, 0, false},
		{"equipped creature gets +2/+2", 0, 0, false},
	}
	for _, c := range cases {
		card := &Card{Name: "X", AST: &gameast.CardAST{Abilities: []gameast.Ability{&gameast.Activated{Raw: c.raw}}}}
		p, ok := ParseEquipCost(card)
		if ok != c.ok || (ok && (p.Mana != c.mana || p.Life != c.life)) {
			t.Errorf("%q: got %+v ok=%v, want mana=%d life=%d ok=%v", c.raw, p, ok, c.mana, c.life, c.ok)
		}
	}
}
