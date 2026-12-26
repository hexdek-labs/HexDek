package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r11 g1002: Sword of Feast and Famine ("Whenever equipped creature
// deals combat damage to a player, ...") put a trigger on the stack for
// other players' creatures' combat damage, and while it was attached to
// nothing (#261, #338, #638 ... 12+ times). Varchild, Betrayer of
// Kjeldor ("Whenever Varchild deals combat damage to a player, ...")
// triggered once for each attacker that hit S3 while Varchild was not
// attacking (#2647-#2720, 15 triggers). Whether these trigger is decided
// when the damage is dealt (CR 603.2): only the equipped creature's /
// Varchild's own damage counts.

func fireCombatDamage(gs *gameengine.GameState, src *gameengine.Permanent, defender int) {
	gameengine.FireCardTrigger(gs, "combat_damage_player", map[string]interface{}{
		"source_seat":   src.Controller,
		"source_card":   src.Card.DisplayName(),
		"defender_seat": defender,
		"amount":        2,
		"source_perm":   src,
		"damage_seat":   src.Controller,
	})
}

const swordFeastFamineTriggerText = "whenever equipped creature deals combat damage to a player, that player discards a card and you untap all lands you control"

func TestPerCardScopeR11_SwordOnlyForTheEquippedCreature(t *testing.T) {
	gs := newGame(t, 4)
	sword := addPerm(gs, 1, "Sword of Feast and Famine", "artifact", "equipment")
	withText(sword, swordFeastFamineTriggerText)
	bearer := addPerm(gs, 1, "Grizzly Bears", "creature")
	other := addPerm(gs, 1, "Hill Giant", "creature")
	oppCreature := addPerm(gs, 0, "King of the Oathbreakers", "creature")

	// Unattached: nobody's damage triggers it.
	fireCombatDamage(gs, bearer, 3)
	fireCombatDamage(gs, oppCreature, 3)
	if got := perCardPushes(gs, "Sword of Feast and Famine"); got != 0 {
		t.Fatalf("an unattached Sword put %d trigger(s) on the stack, want 0", got)
	}

	sword.AttachedTo = bearer
	fireCombatDamage(gs, other, 3)
	fireCombatDamage(gs, oppCreature, 3)
	if got := perCardPushes(gs, "Sword of Feast and Famine"); got != 0 {
		t.Fatalf("the Sword triggered %d time(s) for creatures it doesn't equip, want 0", got)
	}

	fireCombatDamage(gs, bearer, 3)
	if got := perCardPushes(gs, "Sword of Feast and Famine"); got != 1 {
		t.Fatalf("the Sword triggered %d time(s) for its equipped creature, want 1", got)
	}
}

func TestPerCardScopeR11_VarchildOnlyForItsOwnDamage(t *testing.T) {
	gs := newGame(t, 4)
	varchild := addPerm(gs, 2, "Varchild, Betrayer of Kjeldor", "legendary", "creature")
	withText(varchild, "whenever varchild deals combat damage to a player, that player creates that many 1/1 red survivor creature tokens")
	ally := addPerm(gs, 2, "Goblin Guide", "creature")

	fireCombatDamage(gs, ally, 3)
	if got := perCardPushes(gs, "Varchild, Betrayer of Kjeldor"); got != 0 {
		t.Fatalf("Varchild triggered %d time(s) for another attacker's damage, want 0", got)
	}
	fireCombatDamage(gs, varchild, 3)
	if got := perCardPushes(gs, "Varchild, Betrayer of Kjeldor"); got != 1 {
		t.Fatalf("Varchild triggered %d time(s) for its own damage, want 1", got)
	}
}
