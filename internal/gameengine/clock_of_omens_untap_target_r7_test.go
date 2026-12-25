package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r7 g606: Clock of Omens ("Tap two untapped artifacts you control:
// Untap target artifact.") announced an opponent's untapped Arcane Signet
// and resolution untapped a different artifact, one it had just tapped for
// the cost. The announcement now picks one of its controller's own tapped
// artifacts. AST shape from the prod dataset.
func TestClockOfOmens_AnnouncesAnOwnTappedArtifact(t *testing.T) {
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 3, 0, "main", "precombat_main"
	clock := addBattlefield(gs, 0, "Clock of Omens", 0, 0, "artifact")
	clock.Card.AST = &gameast.CardAST{Name: "Clock of Omens", Abilities: []gameast.Ability{
		&gameast.Activated{
			Cost:   gameast.Cost{Extra: []string{"tap two untapped artifacts you control"}},
			Effect: &gameast.UntapEffect{Target: gameast.Filter{Base: "artifact", Quantifier: "one", Targeted: true}},
			Raw:    "tap two untapped artifacts you control: untap target artifact",
		},
	}}
	vault := addBattlefield(gs, 0, "Mana Vault", 0, 0, "artifact")
	vault.Tapped = true
	addBattlefield(gs, 0, "Mind Stone", 0, 0, "artifact")
	addBattlefield(gs, 0, "Sol Ring", 0, 0, "artifact")
	addBattlefield(gs, 1, "Arcane Signet", 0, 0, "artifact")

	ts := AnnounceTargetsForEffect(gs, clock, 0, gameast.Filter{Base: "artifact", Quantifier: "one", Targeted: true},
		clock.Card.AST.Abilities[0].(*gameast.Activated).Effect)
	if len(ts) != 1 || ts[0].Permanent != vault {
		name := "none"
		if len(ts) == 1 && ts[0].Permanent != nil {
			name = ts[0].Permanent.Card.Name
		}
		t.Fatalf("Clock of Omens announced %s, want its controller's tapped Mana Vault", name)
	}
}
