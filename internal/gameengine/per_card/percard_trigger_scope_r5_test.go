package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape review r5 (#1465 follow-up): per_card triggers still pushed for
// events their printed condition can't match — Temmet on opponents' draws,
// Waste Not on its controller's own discards, Skullclamp on every creature
// dying, Wayward Servant on lands and artifacts entering. Both directions
// are checked for each.

func TestPerCardScopeR5_TemmetOnlyYourDraws(t *testing.T) {
	gs := newGame(t, 2)
	temmet := addPerm(gs, 0, "Temmet, Naktamun's Will", "legendary", "creature")
	withText(temmet,
		"whenever you attack, draw a card, then discard a card",
		"whenever you draw a card, zombies you control get +1/+1 until end of turn")
	draw := func(seat int) {
		gameengine.FireCardTrigger(gs, "player_would_draw", map[string]interface{}{"draw_seat": seat, "count": 1})
	}
	draw(1)
	if got := perCardPushes(gs, "Temmet, Naktamun's Will"); got != 0 {
		t.Fatalf("Temmet put %d trigger(s) on the stack for an opponent's draw, want 0", got)
	}
	draw(0)
	if got := perCardPushes(gs, "Temmet, Naktamun's Will"); got != 1 {
		t.Fatalf("Temmet triggered %d time(s) for its controller's draw, want 1", got)
	}
}

func TestPerCardScopeR5_WasteNotOnlyOpponentsDiscards(t *testing.T) {
	gs := newGame(t, 2)
	wn := addPerm(gs, 0, "Waste Not", "enchantment")
	withText(wn,
		"whenever an opponent discards a creature card, create a 2/2 black zombie creature token",
		"whenever an opponent discards a land card, add {b}{b}",
		"whenever an opponent discards a noncreature, nonland card, draw a card")
	addLibrary(gs, 0, "A", "B")
	discard := func(seat int) {
		c := &gameengine.Card{Name: "Opt", Owner: seat, Types: []string{"instant"}}
		gameengine.FireCardTrigger(gs, "card_discarded", map[string]interface{}{"card": c, "card_name": "Opt", "discarder_seat": seat})
	}
	discard(0)
	if got := perCardPushes(gs, "Waste Not"); got != 0 {
		t.Fatalf("Waste Not put %d trigger(s) on the stack for its controller's own discard, want 0", got)
	}
	discard(1)
	if got := perCardPushes(gs, "Waste Not"); got != 1 {
		t.Fatalf("Waste Not triggered %d time(s) for an opponent's discard, want 1", got)
	}
}

func TestPerCardScopeR5_SkullclampOnlyEquippedCreature(t *testing.T) {
	gs := newGame(t, 2)
	clamp := addPerm(gs, 0, "Skullclamp", "artifact", "equipment")
	withText(clamp, "equipped creature gets +1/-1", "whenever equipped creature dies, draw two cards", "equip {1}")
	fireETB(gs, clamp)
	addLibrary(gs, 0, "A", "B", "C", "D")
	other := addPerm(gs, 0, "Bystander", "creature")
	other.Card.BaseToughness = 3
	equipped := addPerm(gs, 0, "Clamped", "creature")
	equipped.Card.BaseToughness = 3
	clamp.AttachedTo = equipped
	dies := func(p *gameengine.Permanent) {
		gameengine.FireCardTrigger(gs, "creature_dies", map[string]interface{}{
			"perm": p, "card": p.Card, "controller_seat": p.Controller, "to_zone": "graveyard",
		})
	}
	dies(other)
	if got := perCardPushes(gs, "Skullclamp"); got != 0 {
		t.Fatalf("Skullclamp put %d trigger(s) on the stack for an unequipped creature dying, want 0", got)
	}
	// The equipped creature leaves: the engine detaches the Equipment
	// before the dies event fires.
	gameengine.DestroyPermanent(gs, equipped, nil)
	if got := perCardPushes(gs, "Skullclamp"); got != 1 {
		t.Fatalf("Skullclamp triggered %d time(s) for its equipped creature dying, want 1", got)
	}
}

func TestPerCardScopeR5_WaywardServantOnlyZombies(t *testing.T) {
	gs := newGame(t, 2)
	ws := addPerm(gs, 0, "Wayward Servant", "creature", "zombie")
	withText(ws, "whenever another zombie you control enters, each opponent loses 1 life and you gain 1 life")
	etb := func(e *gameengine.Permanent) {
		gameengine.FireCardTrigger(gs, "permanent_etb", map[string]interface{}{
			"perm": e, "controller_seat": e.Controller, "card": e.Card,
		})
	}
	etb(addPerm(gs, 0, "Swamp", "land"))
	etb(addPerm(gs, 0, "Wand of Orcus", "artifact", "equipment"))
	if got := perCardPushes(gs, "Wayward Servant"); got != 0 {
		t.Fatalf("Wayward Servant put %d trigger(s) on the stack for a land / an artifact entering, want 0", got)
	}
	z := addPerm(gs, 0, "Walking Corpse", "creature", "zombie")
	z.Card.BaseToughness = 2
	etb(z)
	if got := perCardPushes(gs, "Wayward Servant"); got != 1 {
		t.Fatalf("Wayward Servant triggered %d time(s) for a Zombie entering, want 1", got)
	}
}
