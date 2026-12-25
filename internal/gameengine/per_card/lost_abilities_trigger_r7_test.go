package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r7 g605: Rashmi and Ragavan, enchanted by Song of the Dryads ("is a
// colorless Forest land", losing all other abilities), kept triggering on
// its controller's first spell each turn.
func TestLostAbilitiesR7_SongOfTheDryadsSilencesPerCardTriggers(t *testing.T) {
	gs := newGame(t, 2)
	gs.Active = 0
	r := addPerm(gs, 0, "Rashmi and Ragavan", "legendary", "creature")
	r.Card.BaseToughness = 4
	withText(r, "whenever you cast your first spell during each of your turns, exile the top card of target opponent's library and create a treasure token")
	addLibrary(gs, 1, "A", "B", "C")
	song := addPerm(gs, 1, "Song of the Dryads", "enchantment", "aura")
	song.Card.AST = &gameast.CardAST{Name: "Song of the Dryads", Abilities: []gameast.Ability{
		&gameast.Static{Modification: &gameast.Modification{ModKind: "aura_becomes_land"}, Raw: "enchanted permanent is a colorless forest land"},
	}}
	song.AttachedTo = r
	gameengine.RegisterContinuousEffectsForPermanent(gs, song)
	gs.InvalidateCharacteristicsCache()
	if !gs.HasLostAllAbilities(r) {
		t.Fatal("setup: Song of the Dryads should strip Rashmi's abilities")
	}
	fireCast(gs, 0, &gameengine.Card{Name: "First", Types: []string{"sorcery"}}, 1)
	if got := perCardPushes(gs, "Rashmi and Ragavan"); got != 0 {
		t.Fatalf("Rashmi (an enchanted Forest with no abilities) triggered %d time(s), want 0", got)
	}
}
