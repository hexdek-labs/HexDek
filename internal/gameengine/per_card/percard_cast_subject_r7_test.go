package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape review r7 (g605, g606), pattern 3: cast triggers ignored what was
// cast. Sai triggered on every spell, Rashmi and Ragavan on every spell of
// the turn. Both directions are checked for each.

func fireCast(gs *gameengine.GameState, seat int, card *gameengine.Card, castsThisTurn int) {
	gameengine.FireCardTrigger(gs, "spell_cast", map[string]interface{}{
		"caster_seat": seat, "spell_name": card.Name, "card": card,
		"casts_this_turn": castsThisTurn,
	})
}

func TestCastSubjectR7_SaiOnlyArtifactSpells(t *testing.T) {
	gs := newGame(t, 2)
	sai := addPerm(gs, 0, "Sai, Master Thopterist", "legendary", "creature")
	withText(sai,
		"whenever you cast an artifact spell, create a 1/1 colorless thopter artifact creature token with flying",
		"{1}{u}, sacrifice two artifacts: draw a card")
	fireCast(gs, 0, &gameengine.Card{Name: "Chaos Warp", Types: []string{"instant"}}, 1)
	if got := perCardPushes(gs, "Sai, Master Thopterist"); got != 0 {
		t.Fatalf("Sai put %d trigger(s) on the stack for an instant, want 0", got)
	}
	fireCast(gs, 0, &gameengine.Card{Name: "Sol Ring", Types: []string{"artifact"}}, 2)
	if got := perCardPushes(gs, "Sai, Master Thopterist"); got != 1 {
		t.Fatalf("Sai triggered %d time(s) for an artifact spell, want 1", got)
	}
}

func TestCastSubjectR7_RashmiOnlyFirstSpellOnYourTurn(t *testing.T) {
	gs := newGame(t, 2)
	gs.Active = 0
	r := addPerm(gs, 0, "Rashmi and Ragavan", "legendary", "creature")
	withText(r, "whenever you cast your first spell during each of your turns, exile the top card of target opponent's library and create a treasure token")
	addLibrary(gs, 1, "A", "B", "C")
	fireCast(gs, 0, &gameengine.Card{Name: "Second", Types: []string{"sorcery"}}, 2)
	if got := perCardPushes(gs, "Rashmi and Ragavan"); got != 0 {
		t.Fatalf("Rashmi put %d trigger(s) on the stack for the second spell, want 0", got)
	}
	gs.Active = 1
	fireCast(gs, 0, &gameengine.Card{Name: "Opponent's turn", Types: []string{"instant"}}, 1)
	if got := perCardPushes(gs, "Rashmi and Ragavan"); got != 0 {
		t.Fatalf("Rashmi put %d trigger(s) on the stack on an opponent's turn, want 0", got)
	}
	gs.Active = 0
	fireCast(gs, 0, &gameengine.Card{Name: "First", Types: []string{"sorcery"}}, 1)
	if got := perCardPushes(gs, "Rashmi and Ragavan"); got != 1 {
		t.Fatalf("Rashmi triggered %d time(s) for the first spell on its turn, want 1", got)
	}
}

func TestCastSubjectR7_ChosenType(t *testing.T) {
	gs := newGame(t, 2)
	chron := addPerm(gs, 0, "Chronicle of Victory", "legendary", "artifact")
	withText(chron, "whenever you cast a spell of the chosen type, draw a card")
	chron.ChosenCreatureType = "elf"
	fireCast(gs, 0, &gameengine.Card{Name: "Goblin", Types: []string{"creature", "goblin"}}, 1)
	if got := perCardPushes(gs, "Chronicle of Victory"); got != 0 {
		t.Fatalf("Chronicle triggered %d time(s) for a non-Elf, want 0", got)
	}
	fireCast(gs, 0, &gameengine.Card{Name: "Elf", Types: []string{"creature", "elf"}}, 2)
	if got := perCardPushes(gs, "Chronicle of Victory"); got != 1 {
		t.Fatalf("Chronicle triggered %d time(s) for an Elf, want 1", got)
	}
}

func TestCastSubjectR7_DaxosOnlyEnchantmentSpells(t *testing.T) {
	gs := newGame(t, 2)
	dax := addPerm(gs, 0, "Daxos the Returned", "legendary", "enchantment")
	withText(dax, "whenever you cast an enchantment spell, you get an experience counter")
	fireCast(gs, 0, &gameengine.Card{Name: "Bear", Types: []string{"creature"}}, 3)
	if got := perCardPushes(gs, "Daxos the Returned"); got != 0 {
		t.Fatalf("Daxos triggered %d time(s) for a creature, want 0", got)
	}
	fireCast(gs, 0, &gameengine.Card{Name: "Ethereal Armor", Types: []string{"enchantment", "aura"}}, 4)
	if got := perCardPushes(gs, "Daxos the Returned"); got != 1 {
		t.Fatalf("Daxos triggered %d time(s) for an enchantment, want 1", got)
	}
}
