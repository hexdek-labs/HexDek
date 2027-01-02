package hat

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Removal on the stack and no counterspell: the hat let it resolve. Now a
// sweeper is answered with a mass protector and removal on a key creature
// with a protector or a blink on it (MAS decision boards shield-the-board,
// new-blink-to-save). Siblings off the benchmark: Flawless Maneuver,
// Cloudshift. Four seats.
func protectGame(t *testing.T, spell *gameengine.Card) (*gameengine.GameState, *gameengine.Permanent) {
	t.Helper()
	gs := newTestGame(t, 4)
	gs.Active = 1
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, &gameengine.Permanent{
		Card: &gameengine.Card{Name: "Plains", Owner: 0, Types: []string{"land", "basic", "plains"}}, Controller: 0, Owner: 0, Flags: map[string]int{}},
		&gameengine.Permanent{Card: &gameengine.Card{Name: "Plains", Owner: 0, Types: []string{"land", "basic", "plains"}}, Controller: 0, Owner: 0, Flags: map[string]int{}})
	titan := &gameengine.Permanent{Card: &gameengine.Card{Name: "Sun Titan", Owner: 0, Types: []string{"creature"}, BasePower: 6, BaseToughness: 6}, Controller: 0, Owner: 0, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, titan)
	gs.Seats[0].Hand = []*gameengine.Card{spell}
	return gs, titan
}

func instant(name, raw string) *gameengine.Card {
	return &gameengine.Card{Name: name, Owner: 0, Types: []string{"instant"}, TypeLine: "Instant", CMC: 1, ManaCostString: "{W}",
		AST: &gameast.CardAST{Name: name, Abilities: []gameast.Ability{&gameast.Static{Raw: raw}}}}
}

func TestProtectResponse_MassProtectorAgainstSweeper(t *testing.T) {
	fm := instant("Flawless Maneuver", "creatures you control gain indestructible until end of turn")
	gs, _ := protectGame(t, fm)
	wrath := &gameengine.StackItem{Kind: "spell", Controller: 1, Card: &gameengine.Card{Name: "Wrath of God", Types: []string{"sorcery"},
		AST: &gameast.CardAST{Name: "Wrath of God", Abilities: []gameast.Ability{&gameast.Static{Raw: "destroy all creatures. they can't be regenerated"}}}}}
	gs.Stack = append(gs.Stack, wrath)
	resp := NewYggdrasilHatWithNoise(nil, 50, 0).ChooseResponse(gs, 0, wrath)
	if resp == nil || resp.Card != fm {
		t.Fatal("Flawless Maneuver answers Wrath of God")
	}
}

func TestProtectResponse_BlinkAgainstRemoval(t *testing.T) {
	cs := instant("Cloudshift", "exile target creature you control, then return that card to the battlefield under your control")
	gs, titan := protectGame(t, cs)
	murder := &gameengine.StackItem{Kind: "spell", Controller: 1, Card: &gameengine.Card{Name: "Murder", Types: []string{"instant"}},
		Effect:  &gameast.Destroy{Target: gameast.Filter{Base: "creature", Quantifier: "one", Targeted: true}},
		Targets: []gameengine.Target{{Kind: gameengine.TargetKindPermanent, Permanent: titan, Seat: 0}}}
	gs.Stack = append(gs.Stack, murder)
	resp := NewYggdrasilHatWithNoise(nil, 50, 0).ChooseResponse(gs, 0, murder)
	if resp == nil || resp.Card != cs || len(resp.Targets) != 1 || resp.Targets[0].Permanent != titan {
		t.Fatal("Cloudshift blinks Sun Titan out of Murder's way")
	}
}
