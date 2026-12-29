package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1968 — prod OwnerImmutability: `card "Renata, Called to the Hunt"
// (battlefield@seat0) has Owner=0 but was minted with Owner=1`.
//
// A token's owner is the player who created it. mintTokens (the per_card
// token pipeline) sets the token Card's Owner to the creating seat, but a
// builder that minted the token's InstanceID first stamped it with the
// owner the Card had AT THAT MOMENT — for a copy, the copied card's owner.
// Ratadrabik of Urborg copies a legendary creature its controller
// controlled when it died; when that creature was stolen from another
// player, the copy's ID was minted for the creature's owner (seat 1)
// and then the token was handed to seat 0. The fix is engine-wide: a token
// entering the battlefield whose ID was minted for a different owner gets
// a fresh ID for its real owner.

// ownerInvariant returns the OwnerImmutability violation, or "".
func ownerInvariant(gs *gameengine.GameState) string {
	for _, v := range gameengine.RunAllInvariants(gs) {
		if v.Name == "OwnerImmutability" {
			return v.Message
		}
	}
	return ""
}

// stolenLegend puts a legendary creature owned by owner onto seat ctrl's
// battlefield (stolen), with an OG InstanceID minted for its owner.
func stolenLegend(gs *gameengine.GameState, owner, ctrl int, name string, colors ...string) *gameengine.Permanent {
	c := &gameengine.Card{Name: name, Owner: owner, Types: []string{"legendary", "creature"}, Colors: colors, CMC: 4, BasePower: 4, BaseToughness: 4}
	gameengine.MintOGInstanceID(gs, c)
	p := &gameengine.Permanent{Card: c, Controller: ctrl, Owner: owner, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[ctrl].Battlefield = append(gs.Seats[ctrl].Battlefield, p)
	return p
}

func copyTokenOn(gs *gameengine.GameState, seat int, name string) *gameengine.Permanent {
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.IsToken() && p.Card.DisplayName() == name {
			return p
		}
	}
	return nil
}

// Red on main with the prod message shape: the copy sits on seat 0's
// battlefield with Owner=0 but an InstanceID minted for seat 1.
func TestTokenOwnerAfterMint1968_RatadrabikCopiesAStolenLegend(t *testing.T) {
	gs := newGame(t, 4)
	gs.Turn, gs.Active = 10, 0
	rata := addPerm(gs, 0, "Ratadrabik of Urborg", "legendary", "creature", "zombie", "wizard")
	renata := stolenLegend(gs, 1, 0, "Renata, Called to the Hunt", "G")
	ratadrabikLegendaryDies(gs, rata, map[string]interface{}{
		"controller_seat": 0, "card": renata.Card, "perm": renata,
	})
	tok := copyTokenOn(gs, 0, "Renata, Called to the Hunt")
	if tok == nil {
		t.Fatal("Ratadrabik made no copy of the stolen Renata")
	}
	if tok.Card.Owner != 0 || tok.Owner != 0 {
		t.Errorf("copy owner Card=%d Permanent=%d, want 0 (the player who created it)", tok.Card.Owner, tok.Owner)
	}
	if !strings.HasPrefix(tok.Card.InstanceID, "h0TK") {
		t.Errorf("copy InstanceID %q, want a token ID minted for seat 0 (h0TK...)", tok.Card.InstanceID)
	}
	if msg := ownerInvariant(gs); msg != "" {
		t.Errorf("OwnerImmutability: %s", msg)
	}
}

// Every opponent seat: the copy belongs to its creator whoever owned
// the creature it copies.
func TestTokenOwnerAfterMint1968_EveryOwnerSeat(t *testing.T) {
	for owner := 1; owner < 4; owner++ {
		gs := newGame(t, 4)
		gs.Turn, gs.Active = 10, 0
		rata := addPerm(gs, 0, "Ratadrabik of Urborg", "legendary", "creature", "zombie", "wizard")
		legend := stolenLegend(gs, owner, 0, "Zacama, Primal Calamity", "R", "G", "W")
		ratadrabikLegendaryDies(gs, rata, map[string]interface{}{
			"controller_seat": 0, "card": legend.Card, "perm": legend,
		})
		if copyTokenOn(gs, 0, "Zacama, Primal Calamity") == nil {
			t.Fatalf("owner %d: no copy", owner)
		}
		if msg := ownerInvariant(gs); msg != "" {
			t.Errorf("owner %d: OwnerImmutability: %s", owner, msg)
		}
	}
}

// Sibling (coverage, same shape): Krothuss, Lord of the Deep copies
// another attacker by struct copy, keeping its InstanceID, and hands the
// copy to its own controller. Copying a creature token seat 0 stole from
// seat 2, the copy must be seat 0's, with an ID minted for seat 0.
func TestTokenOwnerAfterMint1968_KrothussCopiesAStolenToken(t *testing.T) {
	gs := newGame(t, 4)
	gs.Turn, gs.Active = 10, 0
	krothuss := addPerm(gs, 0, "Krothuss, Lord of the Deep", "legendary", "creature", "kraken", "horror")
	tokCard := &gameengine.Card{Name: "Beast Token", Owner: 2, Types: []string{"token", "creature", "beast"}, Colors: []string{"G"}, BasePower: 8, BaseToughness: 8}
	gameengine.MintTokenInstanceID(gs, tokCard, "", "")
	stolen := &gameengine.Permanent{Card: tokCard, Controller: 0, Owner: 2, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, stolen)
	declare(krothuss, stolen)
	krothussAttack(gs, krothuss, map[string]interface{}{"attacker_perm": krothuss})
	var cp *gameengine.Permanent
	for _, p := range gs.Seats[0].Battlefield {
		if p != stolen && p.Card != tokCard && p.IsToken() {
			cp = p
		}
	}
	if cp == nil {
		t.Fatal("Krothuss made no copy of the stolen token")
	}
	if cp.Card.Owner != 0 || cp.Owner != 0 || !strings.HasPrefix(cp.Card.InstanceID, "h0TK") {
		t.Errorf("copy owner Card=%d Permanent=%d id %q, want seat 0 with an h0TK id", cp.Card.Owner, cp.Owner, cp.Card.InstanceID)
	}
	if stolen.Card.Owner != 2 || stolen.Card.InstanceID == cp.Card.InstanceID {
		t.Errorf("the stolen token changed: owner %d id %q", stolen.Card.Owner, stolen.Card.InstanceID)
	}
	if msg := ownerInvariant(gs); msg != "" {
		t.Errorf("OwnerImmutability: %s", msg)
	}
}
