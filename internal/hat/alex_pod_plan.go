package hat

import (
	"slices"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// DeckPlan is how a player pilots one particular deck. It is opt-in: a hat
// without one plays by the default AI. Embed NoPlan and override what differs.
type DeckPlan interface {
	// AttackWith overrules the default AI on p attacking this defender.
	AttackWith(gs *pgs, seat int, p *pperm, defender int) Advice
	// HoldCard keeps a card out of the main phase (and the discard pile).
	HoldCard(gs *pgs, seat int, c *gameengine.Card) bool
	// FirstCard picks a card to cast before anything else, or nil.
	FirstCard(gs *pgs, seat int, castable []*gameengine.Card) *gameengine.Card
	// HoldAbility keeps an activated ability for later.
	HoldAbility(gs *pgs, seat int, a gameengine.Activation) bool
	// FirstActivation is an ability to pay for before anything else in the
	// main phase, or nil.
	FirstActivation(gs *pgs, seat int) *gameengine.Activation
	// ManaForCombat is how much mana to keep out of the first main phase. What
	// combat doesn't use is there for the second.
	ManaForCombat(gs *pgs, seat int) int
	// CombatStep may cast instants; it runs as each combat step gives priority.
	CombatStep(h *YggdrasilHat, gs *pgs, seat int)
	// Unblocked lists attackers this seat deliberately lets through.
	Unblocked(gs *pgs, a *pperm) bool
	// AbilityTarget aims an ability of source (nil: the default choice).
	AbilityTarget(gs *pgs, seat int, source *pperm, candidates []*pperm) *pperm
}

// Advice is a plan's say in a question the default AI also answers.
type Advice int

const (
	NoAdvice Advice = iota
	Do
	Dont
)

type NoPlan struct{}

func (NoPlan) AttackWith(*pgs, int, *pperm, int) Advice                 { return NoAdvice }
func (NoPlan) HoldCard(*pgs, int, *gameengine.Card) bool                { return false }
func (NoPlan) FirstCard(*pgs, int, []*gameengine.Card) *gameengine.Card { return nil }
func (NoPlan) HoldAbility(*pgs, int, gameengine.Activation) bool        { return false }
func (NoPlan) FirstActivation(*pgs, int) *gameengine.Activation         { return nil }
func (NoPlan) ManaForCombat(*pgs, int) int                              { return 0 }
func (NoPlan) CombatStep(*YggdrasilHat, *pgs, int)                      {}
func (NoPlan) Unblocked(*pgs, *pperm) bool                              { return false }
func (NoPlan) AbilityTarget(*pgs, int, *pperm, []*pperm) *pperm         { return nil }

// PlanFor returns a fresh plan for the deck with this commander, or nil.
func PlanFor(commander string) DeckPlan {
	switch commander {
	case "Nelly Borca, Impulsive Accuser":
		return &nellyPlan{}
	case terraName:
		return &terraPlan{}
	}
	return nil
}

// InstallCombatPlans gives planned seats their say in every combat step.
func InstallCombatPlans(gs *pgs) {
	for _, s := range gs.Seats {
		if h, ok := s.Hat.(*YggdrasilHat); ok && h.Plan != nil {
			prev := gs.StepHook
			gs.StepHook = func(gs *pgs) {
				if prev != nil {
					prev(gs)
				}
				for i, s := range gs.Seats {
					if h, ok := s.Hat.(*YggdrasilHat); ok && h.Plan != nil && !s.Lost && !s.LeftGame {
						h.Plan.CombatStep(h, gs, i)
					}
				}
			}
			return
		}
	}
}

// ChooseAbilityTarget implements gameengine.AbilityTargetChooser.
func (h *YggdrasilHat) ChooseAbilityTarget(gs *pgs, seat int, source *pperm, candidates []*pperm) *pperm {
	if h.Plan == nil {
		return nil
	}
	return h.Plan.AbilityTarget(gs, seat, source, candidates)
}

// planDefenders drops the defenders the plan advises against, unless that
// leaves none.
func (h *YggdrasilHat) planDefenders(gs *pgs, seat int, p *pperm, defenders []int) []int {
	out := slices.Clone(defenders)
	if h.Plan == nil || p == nil {
		return out
	}
	out = slices.DeleteFunc(out, func(o int) bool { return h.Plan.AttackWith(gs, seat, p, o) == Dont })
	if len(out) == 0 {
		return slices.Clone(defenders)
	}
	return out
}

// planAttackers applies the plan's advice to the attackers the AI chose.
func (h *YggdrasilHat) planAttackers(gs *pgs, seat int, legal, chosen []*pperm) (out []*pperm) {
	for _, p := range legal {
		if p == nil {
			continue
		}
		yes, no, opps := false, 0, gs.LivingOpponents(seat)
		for _, o := range opps {
			switch h.Plan.AttackWith(gs, seat, p, o) {
			case Do:
				yes = true
			case Dont:
				no++
			}
		}
		if yes || no < len(opps) && slices.Contains(chosen, p) {
			out = append(out, p)
		}
	}
	return
}

// FirstActivation is the plan's ability to use before casting spells.
func (h *YggdrasilHat) FirstActivation(gs *pgs, seat int) *gameengine.Activation {
	if h.Plan == nil {
		return nil
	}
	return h.Plan.FirstActivation(gs, seat)
}

// ManaForCombat is the mana the plan keeps out of the first main phase.
func (h *YggdrasilHat) ManaForCombat(gs *pgs, seat int) int {
	if h.Plan == nil {
		return 0
	}
	return h.Plan.ManaForCombat(gs, seat)
}

func (h *YggdrasilHat) planCastable(gs *pgs, seat int, cards []*gameengine.Card) []*gameengine.Card {
	out := make([]*gameengine.Card, 0, len(cards))
	for _, c := range cards {
		if c != nil && !h.Plan.HoldCard(gs, seat, c) {
			out = append(out, c)
		}
	}
	return out
}
